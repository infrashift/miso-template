// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"fmt"
	"log"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/openbao/openbao/api/v2"
)

// OpenBaoReadQuery is the dependency to OpenBao for a secret
type OpenBaoReadQuery struct {
	stopCh  chan struct{}
	sleepCh chan time.Duration

	rawPath     string
	queryValues url.Values
	secret      *Secret
	isKVv2      *bool
	secretPath  string

	// openbaoSecret is the secret of the API that this query renews.
	openbaoSecret *api.Secret
}

// NewOpenBaoReadQuery creates a new datacenter dependency.
func NewOpenBaoReadQuery(s string) (*OpenBaoReadQuery, error) {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, "/")
	if s == "" {
		return nil, fmt.Errorf("openbao.read: invalid format: %q", s)
	}

	secretURL, err := url.Parse(s)
	if err != nil {
		return nil, err
	}

	return &OpenBaoReadQuery{
		stopCh:      make(chan struct{}, 1),
		sleepCh:     make(chan time.Duration, 1),
		rawPath:     secretURL.Path,
		queryValues: secretURL.Query(),
	}, nil
}

// Fetch queries the OpenBao API
func (d *OpenBaoReadQuery) Fetch(clients *ClientSet, _ *QueryOptions,
) (any, *ResponseMetadata, error) {
	if err := pauseNext(d.stopCh, d.sleepCh); err != nil {
		return nil, nil, err
	}

	if d.secret != nil && openbaoSecretRenewable(d.secret) {
		if err := renewSecret(clients, d); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", d, err)
		}
	}

	err := d.fetchSecret(clients)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", d, err)
	}

	if !openbaoSecretRenewable(d.secret) {
		dur, err := clients.OpenBaoLease().wait(d.secret)
		if err != nil {
			// TTL=0 case - return error to trigger retry mechanism
			return nil, nil, err
		}
		log.Printf("[TRACE] %s: non-renewable secret, set sleep for %s", d, dur)
		d.sleepCh <- dur
	}

	return respWithMetadata(d.secret)
}

func (d *OpenBaoReadQuery) fetchSecret(clients *ClientSet) error {
	openbaoSecret, err := d.readSecret(clients)
	if err == nil {
		printOpenBaoWarnings(d, openbaoSecret.Warnings)
		d.openbaoSecret = openbaoSecret
		// The templates use this copy.
		d.secret = transformSecret(openbaoSecret)
	}
	return err
}

func (d *OpenBaoReadQuery) stopChan() <-chan struct{} {
	return d.stopCh
}

func (d *OpenBaoReadQuery) rawSecret() *api.Secret {
	return d.openbaoSecret
}

// CanShare returns if this dependency is shareable.
func (d *OpenBaoReadQuery) CanShare() bool {
	return false
}

// Stop halts the given dependency's fetch.
func (d *OpenBaoReadQuery) Stop() {
	close(d.stopCh)
}

// String returns the human-friendly version of this dependency.
func (d *OpenBaoReadQuery) String() string {
	if v := d.queryValues["version"]; len(v) > 0 {
		return fmt.Sprintf("openbao.read(%s.v%s)", d.rawPath, v[0])
	}
	return fmt.Sprintf("openbao.read(%s)", d.rawPath)
}

// Type returns the type of this dependency.
func (d *OpenBaoReadQuery) Type() Type {
	return TypeOpenBao
}

func (d *OpenBaoReadQuery) readSecret(clients *ClientSet) (*api.Secret, error) {
	openbaoClient := clients.OpenBao()

	// Check whether this secret refers to a KV v2 entry if we haven't yet.
	if d.isKVv2 == nil {
		mountPath, isV2 := kvMount(d, openbaoClient, d.rawPath)
		d.secretPath = d.rawPath
		if isV2 {
			d.secretPath = shimKVv2Path(d.rawPath, mountPath, openbaoClient.Namespace())
		}
		d.isKVv2 = &isV2
	}

	queryString := d.queryValues.Encode()

	log.Printf("[TRACE] %s: GET %s", d, &url.URL{
		Path:     "/v1/" + d.secretPath,
		RawQuery: queryString,
	})
	openbaoSecret, err := openbaoClient.Logical().ReadWithData(d.secretPath,
		d.queryValues)
	if err != nil {
		return nil, err
	}
	if openbaoSecret == nil || deletedKVv2(openbaoSecret) {
		return nil, fmt.Errorf("no secret exists at %s", d.secretPath)
	}
	return openbaoSecret, nil
}

// deletedKVv2 reports that the server deleted the secret.
func deletedKVv2(s *api.Secret) bool {
	metadata, ok := s.Data["metadata"].(map[string]any)
	if !ok {
		return false
	}
	text, ok := metadata["deletion_time"].(string)
	if !ok {
		return false
	}
	// The text is empty for an active secret.
	deletion, err := time.Parse(time.RFC3339, text)
	return err == nil && time.Now().After(deletion)
}

// shimKVv2Path aligns the supported legacy path to KV v2 specs by inserting
// /data/ into the path for reading secrets. Paths for metadata are not modified.
func shimKVv2Path(rawPath, mountPath, clientNamespace string) string {
	switch {
	case rawPath == mountPath, rawPath == strings.TrimSuffix(mountPath, "/"):
		return path.Join(mountPath, "data")
	default:
		// Canonicalize the client namespace path to always having a '/' suffix
		if !strings.HasSuffix(clientNamespace, "/") {
			clientNamespace += "/"
		}

		rawPathNsAndMountPath := mountPath

		// Extract client namespace from mount path if it exists.
		// If the mount path only contains one /, then it will _just_ contain the mount path
		// and as a result, we don't need to do any trimming.
		// Similarly, we only want to trim here if the trimming will leave a remaining string.
		// Trimming to 'nothing' is wrong.
		if strings.Count(mountPath, "/") > 1 && (len(mountPath) > len(clientNamespace)) {
			rawPathNsAndMountPath = strings.TrimPrefix(mountPath, clientNamespace)
			if rawPathNsAndMountPath != mountPath {
				log.Printf("[TRACE] trimmed '%s' from '%s' to avoid the namespace being prepended twice", clientNamespace, mountPath)
			}
		}

		// Trim (mount path - client namespace) from the raw path
		p := strings.TrimPrefix(rawPath, rawPathNsAndMountPath)

		// Only add /data/ prefix to the path if neither /data/, or /metadata/ or /subkeys/ are
		// present.
		if strings.HasPrefix(p, "data/") || strings.HasPrefix(p, "metadata/") || strings.HasPrefix(p, "subkeys/") {
			return rawPath
		}

		return path.Join(rawPathNsAndMountPath, "data", p)
	}
}
