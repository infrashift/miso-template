// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"bytes"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/pkg/errors"
)

// Return type containing PEMs as strings
type PemEncoded struct {
	Cert, Key, CA string
	CAChain       []string
}

func (a PemEncoded) Equals(b PemEncoded) bool {
	if a.CA != b.CA || a.Cert != b.Cert || a.Key != b.Key {
		return false
	}

	if len(a.CAChain) != len(b.CAChain) {
		return false
	}

	for i, v := range a.CAChain {
		if v != b.CAChain[i] {
			return false
		}
	}
	return true
}

func (a PemEncoded) CaChainContains(item string) bool {
	for _, v := range a.CAChain {
		if v == item {
			return true
		}
	}
	return false
}

// a wrapper to mimic v2 secrets Data wrapper
func (a PemEncoded) Data() PemEncoded {
	return a
}

// OpenBaoPKIQuery is the dependency to OpenBao for a secret
type OpenBaoPKIQuery struct {
	stopCh  chan struct{}
	sleepCh chan time.Duration

	pkiPath  string
	data     map[string]interface{}
	filePath string
}

// NewOpenBaoPKIQuery creates a new dependency for a certificate.
func NewOpenBaoPKIQuery(urlpath, filepath string, data map[string]interface{}) (*OpenBaoPKIQuery, error) {
	urlpath = strings.TrimSpace(urlpath)
	urlpath = strings.Trim(urlpath, "/")
	if urlpath == "" {
		return nil, fmt.Errorf("openbao.read: invalid format: %q", urlpath)
	}

	secretURL, err := url.Parse(urlpath)
	if err != nil {
		return nil, err
	}

	return &OpenBaoPKIQuery{
		stopCh:   make(chan struct{}, 1),
		sleepCh:  make(chan time.Duration, 1),
		pkiPath:  secretURL.Path,
		data:     data,
		filePath: filepath,
	}, nil
}

// Fetch queries the OpenBao API
func (d *OpenBaoPKIQuery) Fetch(clients *ClientSet, _ *QueryOptions) (interface{}, *ResponseMetadata, error) {
	select {
	case <-d.stopCh:
		return nil, nil, ErrStopped
	default:
	}
	select {
	case dur := <-d.sleepCh:
		time.Sleep(dur)
	default:
	}

	needsRenewal := fmt.Errorf("needs renewal")
	getPEMs := func(renew bool) (PemEncoded, error) {
		rawPems, err := os.ReadFile(d.filePath)
		if renew || err != nil || len(rawPems) == 0 {
			rawPems, err = d.fetchPEMs(clients)
			// no need to write cert to file as it is the template dest
		}
		if err != nil {
			return PemEncoded{}, err
		}

		encPems, cert, err := pemsCert(rawPems)
		if err != nil {
			return encPems, err
		}

		if sleepFor, ok := goodFor(cert, clients.OpenBaoLease()); ok {
			d.sleepCh <- sleepFor
			return encPems, nil
		}
		return encPems, needsRenewal
	}

	encPems, err := getPEMs(false)
	switch err {
	case nil:
	case needsRenewal:
		encPems, err = getPEMs(true)
		if err != nil {
			return PemEncoded{}, nil, err
		}
	default:
		return PemEncoded{}, nil, err
	}
	return respWithMetadata(encPems)
}

// returns time left in ~90% of the original lease and a boolean
// that returns false if cert needs renewing, true otherwise
func goodFor(cert *x509.Certificate, lease OpenBaoLease) (time.Duration, bool) {
	// If we got called with a cert that doesn't exist, just say there's no
	// time left, and it needs to be renewed
	if cert == nil {
		return 0, false
	}
	start, end := cert.NotBefore.UTC(), cert.NotAfter.UTC()
	now := time.Now().UTC()
	if end.Before(now) || end.Equal(now) { // already expired
		return 0, false
	}

	// The lease settings give the part of the life of the certificate that
	// passes before the rotation.
	lifespan := float64(end.Sub(start))
	rotationTime := start.Add(time.Duration(lifespan * lease.renewalPart(certificateSpread)))

	// after we have the 'time the certificate should be rotated', figure out how
	// far it is from now to sleep
	sleepFor := rotationTime.Sub(now)
	if sleepFor <= 0 {
		return 0, false
	}

	return sleepFor, true
}

// loops through all pem encoded blocks in the byte stream
// returning the CA, Certificate and Private Key PEM strings
// also returns the cert for the Certificate as we have it and need it
func pemsCert(encoded []byte) (PemEncoded, *x509.Certificate, error) {
	var block *pem.Block
	var cert *x509.Certificate
	var encPems PemEncoded
	var aPem []byte

	for {
		aPem, encoded = nextPem(encoded)
		// scan, find and parse PEM blocks
		block, _ = pem.Decode(aPem)

		switch {
		case block == nil: // end of scan, no more PEMs found
			return encPems, cert, nil
		case strings.HasSuffix(block.Type, "PRIVATE KEY"):
			// PKCS#1 and PKCS#8 matching to find private key
			encPems.Key = string(pem.EncodeToMemory(block))
			continue
		}
		// CERTIFICATE PEM blocks (Cert and CA) are left
		maybeCert, err := x509.ParseCertificate(block.Bytes)
		switch {
		case err != nil:
			return PemEncoded{}, nil, err
		case maybeCert.IsCA:
			if encPems.CA == "" {
				// set the first CA found to CA to be backward compatible
				encPems.CA = string(pem.EncodeToMemory(block))
			}
			if !encPems.CaChainContains(string(pem.EncodeToMemory(block))) {
				encPems.CAChain = append(encPems.CAChain, string(pem.EncodeToMemory(block)))
			}
		default: // the certificate
			cert = maybeCert
			encPems.Cert = string(pem.EncodeToMemory(block))
		}
	}
}

// find the next PEM in the byte stream
func nextPem(encoded []byte) (aPem []byte, theRest []byte) {
	start := bytes.Index(encoded, []byte("-----BEGIN"))
	if start >= 0 { // finds the PEM and pulls it to decode
		encoded = encoded[start:] // clip pre-pem junk
		// find the end
		end := bytes.Index(encoded, []byte("-----END")) + 8
		end = end + bytes.Index(encoded[end:], []byte("-----")) + 5
		// the PEM padded with newlines (what pem.Decode likes)
		aPem = append([]byte("\n"), encoded[:end]...)
		aPem = append(aPem, []byte("\n")...)
		theRest = encoded[end:] // the rest
	}
	return aPem, theRest
}

// fetchPEMs requests a new certificate and returns all the PEM blocks of the
// response.
func (d *OpenBaoPKIQuery) fetchPEMs(clients *ClientSet) ([]byte, error) {
	openbaoSecret, err := clients.OpenBao().Logical().Write(d.pkiPath, d.data)
	switch {
	case err != nil:
		return nil, errors.Wrap(err, d.String())
	case openbaoSecret == nil:
		return nil, fmt.Errorf("no secret exists at %s", d.pkiPath)
	}
	printOpenBaoWarnings(d, openbaoSecret.Warnings)
	return pemData(openbaoSecret.Data), nil
}

// pemData joins the strings of the response and the strings of its ca_chain.
func pemData(data map[string]interface{}) []byte {
	var pems bytes.Buffer
	for _, v := range data {
		if text, ok := v.(string); ok {
			pems.WriteString(text + "\n")
		}
	}
	chain, ok := data["ca_chain"].([]interface{})
	if !ok {
		return pems.Bytes()
	}
	for _, item := range chain {
		if text, ok := item.(string); ok {
			pems.WriteString(text + "\n")
		}
	}
	return pems.Bytes()
}

// CanShare returns if this dependency is shareable.
func (d *OpenBaoPKIQuery) CanShare() bool {
	return false
}

// Stop halts the given dependency's fetch.
func (d *OpenBaoPKIQuery) Stop() {
	close(d.stopCh)
}

// String returns the human-friendly version of this dependency.
func (d *OpenBaoPKIQuery) String() string {
	return fmt.Sprintf("openbao.pki(%s->%s)", d.pkiPath, d.filePath)
}

// Type returns the type of this dependency.
func (d *OpenBaoPKIQuery) Type() Type {
	return TypeOpenBao
}
