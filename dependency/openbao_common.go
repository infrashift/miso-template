// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/openbao/openbao/api/v2"
)

// Secret is the structure returned for every secret within OpenBao.
type Secret struct {
	// The request ID that generated this response
	RequestID string

	LeaseID       string
	LeaseDuration int
	Renewable     bool

	// Data is the actual contents of the secret. The format of the data
	// is arbitrary and up to the secret backend.
	Data map[string]any

	// Warnings are the messages of the server. The request was successful.
	Warnings []string

	// Auth is the data of a login. It can be nil.
	Auth *SecretAuth

	// WrapInfo is the data of a wrapped response. It can be nil.
	WrapInfo *SecretWrapInfo
}

// SecretAuth is the data of a login.
type SecretAuth struct {
	ClientToken string
	Accessor    string
	Policies    []string
	Metadata    map[string]string

	LeaseDuration int
	Renewable     bool
}

// SecretWrapInfo is the data of a wrapped response. If the response is a token,
// WrappedAccessor is the accessor of that token.
type SecretWrapInfo struct {
	Token           string
	TTL             int
	CreationTime    time.Time
	WrappedAccessor string
}

// renewer is a dependency with a secret that OpenBao can renew.
type renewer interface {
	Dependency
	stopChan() <-chan struct{}
	rawSecret() *api.Secret
}

// renewSecret renews the secret until OpenBao cannot renew it or until a stop. It
// does not change the Secret that the templates use.
func renewSecret(clients *ClientSet, d renewer) error {
	dlog := clients.logFor(d)
	dlog.trace("start the renewer")

	renewer, err := clients.OpenBao().NewLifetimeWatcher(&api.LifetimeWatcherInput{
		Secret: d.rawSecret(),
		// After an error, the watcher tries again after 10 seconds to 5 minutes,
		// until the lease ends.
		RenewBehavior: api.RenewBehaviorIgnoreErrors,
	})
	if err != nil {
		return err
	}
	go renewer.Renew()
	defer renewer.Stop()

	for renewing := true; renewing; {
		select {
		case err := <-renewer.DoneCh():
			if err != nil {
				dlog.Warn("failed to renew", "error", err)
			}
			dlog.Warn("the renewer stopped: the lease can be at its end")
			renewing = false
		case renewal := <-renewer.RenewCh():
			dlog.trace("renewed the secret")
			printOpenBaoWarnings(dlog, renewal.Secret.Warnings)
		case <-d.stopChan():
			return ErrStopped
		}
	}
	return nil
}

// printOpenBaoWarnings writes the warnings of OpenBao to the log of a dependency.
func printOpenBaoWarnings(dlog depLog, warnings []string) {
	for _, w := range warnings {
		dlog.Warn("OpenBao gave a warning", "warning", w)
	}
}

// openbaoSecretRenewable determines if the given secret is renewable.
func openbaoSecretRenewable(s *Secret) bool {
	if s.Auth != nil {
		return s.Auth.Renewable
	}
	return s.Renewable
}

// transformSecret copies a secret of the API into a secret of this package. The
// two secrets share their maps and slices. Do not change the secret of the API
// after this call.
func transformSecret(theirs *api.Secret) *Secret {
	ours := &Secret{
		RequestID:     theirs.RequestID,
		LeaseID:       theirs.LeaseID,
		LeaseDuration: theirs.LeaseDuration,
		Renewable:     theirs.Renewable,
		Data:          theirs.Data,
		Warnings:      theirs.Warnings,
	}
	if auth := theirs.Auth; auth != nil {
		ours.Auth = &SecretAuth{
			ClientToken:   auth.ClientToken,
			Accessor:      auth.Accessor,
			Policies:      auth.Policies,
			Metadata:      auth.Metadata,
			LeaseDuration: auth.LeaseDuration,
			Renewable:     auth.Renewable,
		}
	}
	if wrap := theirs.WrapInfo; wrap != nil {
		ours.WrapInfo = &SecretWrapInfo{
			Token:           wrap.Token,
			TTL:             wrap.TTL,
			CreationTime:    wrap.CreationTime,
			WrappedAccessor: wrap.WrappedAccessor,
		}
	}
	return ours
}

// isKVv2 gives the mount path of a secret path. It also reports if the mount is
// a KV version 2 engine.
func isKVv2(client *api.Client, path string) (mountPath string, isV2 bool, err error) {
	// The response must not be a wrapped secret. Use a copy, because other queries
	// use the client at the same time.
	plain, err := CopyOpenBaoClient(client)
	if err != nil {
		return "", false, err
	}
	plain.SetWrappingLookupFunc(nil)

	mount, err := readMount(plain, path)
	if err != nil || mount == nil {
		return "", false, err
	}
	mountPath, hasPath := mount.Data["path"].(string)
	mountType, hasType := mount.Data["type"].(string)
	options, hasOptions := mount.Data["options"].(map[string]any)
	if !hasPath || !hasType || !hasOptions {
		return mountPath, false, nil
	}
	return mountPath, mountType == "kv" && options["version"] == "2", nil
}

// readMount gets the data of the mount of a path. The result is nil if the
// server does not give this data.
func readMount(client *api.Client, path string) (mount *api.Secret, err error) {
	resp, err := client.Logical().ReadRaw("sys/internal/ui/mounts/" + path)
	if resp != nil {
		defer func() { err = errors.Join(err, resp.Body.Close()) }()
	}
	if err != nil {
		// A server without this endpoint returns 404. Use version 1. The server can
		// refuse this path for a request without a token.
		noEndpoint := resp != nil && resp.StatusCode == http.StatusNotFound
		if noEndpoint || client.Token() == "" {
			return nil, nil //nolint:nilnil // The comment of the function describes this result.
		}
		return nil, err
	}

	mount, err = api.ParseSecret(resp.Body)
	if err == nil && mount == nil {
		err = fmt.Errorf("secret at path %s does not exist", path)
	}
	return mount, err
}

// kvMount returns the mount path of a secret path, and true if the mount is a
// KV version 2 engine. If the query fails, it writes a warning and returns
// false.
func kvMount(dlog depLog, client *api.Client, path string) (mountPath string, isV2 bool) {
	mountPath, isV2, err := isKVv2(client, path)
	if err != nil {
		dlog.Warn("failed to check for KV version 2: assume version 1", "path", path, "error", err)
		return "", false
	}
	return mountPath, isV2
}
