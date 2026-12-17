// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"bytes"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"
)

// PemEncoded contains the PEM blocks of a certificate as text.
type PemEncoded struct {
	Cert, Key, CA string
	CAChain       []string
}

// Equals reports that the two values contain the same blocks.
func (a PemEncoded) Equals(b PemEncoded) bool {
	return a.CA == b.CA && a.Cert == b.Cert && a.Key == b.Key && slices.Equal(a.CAChain, b.CAChain)
}

// CaChainContains reports that the chain contains the block.
func (a PemEncoded) CaChainContains(item string) bool {
	return slices.Contains(a.CAChain, item)
}

// Data gives the same value. A template can then use .Data for a certificate and
// for a secret.
func (a PemEncoded) Data() PemEncoded {
	return a
}

// OpenBaoPKIQuery is the dependency to OpenBao for a secret
type OpenBaoPKIQuery struct {
	stopCh  chan struct{}
	sleepCh chan time.Duration

	pkiPath  string
	data     map[string]any
	filePath string
}

// NewOpenBaoPKIQuery creates a new dependency for a certificate.
func NewOpenBaoPKIQuery(urlpath, filepath string, data map[string]any) (*OpenBaoPKIQuery, error) {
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

// Fetch gives the certificate in the file while the file is correct. Then it gets
// a new certificate from OpenBao.
func (d *OpenBaoPKIQuery) Fetch(clients *ClientSet, _ *QueryOptions) (any, *ResponseMetadata, error) {
	dlog := clients.logFor(d)
	if err := pauseNext(d.stopCh, d.sleepCh); err != nil {
		return nil, nil, err
	}

	if raw, err := os.ReadFile(d.filePath); err == nil && len(raw) > 0 {
		pems, ok, err := d.usePEMs(raw, clients.OpenBaoLease(), dlog)
		if err != nil {
			return nil, nil, err
		}
		if ok {
			return respWithMetadata(pems)
		}
	}

	raw, err := d.fetchPEMs(clients, dlog)
	if err != nil {
		return nil, nil, err
	}
	pems, ok, err := d.usePEMs(raw, clients.OpenBaoLease(), dlog)
	if err != nil {
		return nil, nil, err
	}
	if !ok {
		return nil, nil, fmt.Errorf("%s: the new certificate needs renewal", d)
	}
	return respWithMetadata(pems)
}

// usePEMs reads the PEM blocks. If the certificate is valid for some time, the
// next fetch waits for that time and the result is true.
func (d *OpenBaoPKIQuery) usePEMs(raw []byte, lease OpenBaoLease, dlog depLog) (pems PemEncoded, ok bool, err error) {
	pems, cert, err := pemsCert(raw, dlog.Logger)
	if err != nil {
		return PemEncoded{}, false, fmt.Errorf("%s: %w", d, err)
	}
	wait, ok := goodFor(cert, lease)
	if ok {
		d.sleepCh <- wait
	}
	return pems, ok, nil
}

// goodFor gives the time to the rotation of the certificate. The result is false
// if the certificate needs a renewal now.
func goodFor(cert *x509.Certificate, lease OpenBaoLease) (time.Duration, bool) {
	// Without a certificate, there is no time.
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

	// The sleep ends at the time of the rotation.
	sleepFor := rotationTime.Sub(now)
	if sleepFor <= 0 {
		return 0, false
	}

	return sleepFor, true
}

// pemsCert reads all the PEM blocks in the text. It gives the CA certificates, the
// certificate and the key. It also gives the parsed certificate.
func pemsCert(text []byte, logger *slog.Logger) (PemEncoded, *x509.Certificate, error) {
	var pems PemEncoded
	var cert *x509.Certificate
	for block, rest := nextPem(text, logger); block != nil; block, rest = nextPem(rest, logger) {
		encoded := string(pem.EncodeToMemory(block))
		if strings.HasSuffix(block.Type, "PRIVATE KEY") {
			pems.Key = encoded
			continue
		}
		next, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return PemEncoded{}, nil, err
		}
		if !next.IsCA {
			cert = next
			pems.Cert = encoded
			continue
		}
		// The first CA certificate is also in the field CA.
		if pems.CA == "" {
			pems.CA = encoded
		}
		if !pems.CaChainContains(encoded) {
			pems.CAChain = append(pems.CAChain, encoded)
		}
	}
	return pems, cert, nil
}

// nextPem finds the next PEM block in the text. Other text can be on the same line
// as the block. The result is nil if there is no correct block.
func nextPem(text []byte, logger *slog.Logger) (block *pem.Block, rest []byte) {
	start := bytes.Index(text, []byte("-----BEGIN"))
	if start < 0 {
		return nil, nil
	}
	_, afterStart, found := bytes.Cut(text[start:], []byte("-----END"))
	if !found {
		return nil, nil
	}
	endLine := bytes.Index(afterStart, []byte("-----"))
	if endLine < 0 {
		return nil, nil
	}
	rest = afterStart[endLine+len("-----"):]
	encoded := text[start : len(text)-len(rest)]
	// The package pem needs a new line before and after the block.
	block, unread := pem.Decode(slices.Concat([]byte("\n"), encoded, []byte("\n")))
	if block == nil {
		logger.Warn("a PEM block is not correct", "bytes", len(unread))
	}
	return block, rest
}

// fetchPEMs requests a new certificate and returns all the PEM blocks of the
// response.
func (d *OpenBaoPKIQuery) fetchPEMs(clients *ClientSet, dlog depLog) ([]byte, error) {
	openbaoSecret, err := clients.OpenBao().Logical().Write(d.pkiPath, d.data)
	switch {
	case err != nil:
		return nil, fmt.Errorf("%s: %w", d, err)
	case openbaoSecret == nil:
		return nil, fmt.Errorf("no secret exists at %s", d.pkiPath)
	}
	printOpenBaoWarnings(dlog, openbaoSecret.Warnings)
	return pemData(openbaoSecret.Data), nil
}

// pemData joins the strings of the response and the strings of its ca_chain.
func pemData(data map[string]any) []byte {
	var pems bytes.Buffer
	for _, v := range data {
		if text, ok := v.(string); ok {
			pems.WriteString(text + "\n")
		}
	}
	chain, ok := data["ca_chain"].([]any)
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
