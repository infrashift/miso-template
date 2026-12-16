// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package watch

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/openbao/openbao/api/v2"

	"github.com/infrashift/miso-template/config"
	dep "github.com/infrashift/miso-template/dependency"
)

// OpenBaoTokenWatcher gives the token of the configuration to the OpenBao
// client. The watcher then renews the token and reads the token file again after
// each change. The result is nil if there is nothing to watch.
func OpenBaoTokenWatcher(clients *dep.ClientSet, c *config.OpenBaoConfig) (*Watcher, error) {
	// The config package looks for a token in all the possible places. If there
	// is no token here, the program uses no token.
	rawToken := strings.TrimSpace(config.StringVal(c.Token))
	if rawToken == "" {
		return nil, nil //nolint:nilnil // The methods of a nil watcher are safe.
	}
	client := clients.OpenBao()
	unwrap := config.BoolVal(c.UnwrapToken)
	token, err := unpackToken(client, rawToken, unwrap)
	if err != nil {
		return nil, fmt.Errorf("openbao token: %w", err)
	}
	client.SetToken(token)

	tokenFile := strings.TrimSpace(config.StringVal(c.OpenBaoAgentTokenFile))
	renew := config.BoolVal(c.RenewToken)
	if tokenFile == "" && !renew {
		return nil, nil //nolint:nilnil // The methods of a nil watcher are safe.
	}

	watcher := NewWatcher(&NewWatcherInput{
		Clients:          clients,
		RetryFuncOpenBao: RetryFunc(c.Retry.RetryFunc()),
	})
	// The program does not read this channel. The views write the errors to the
	// log, and the last error goes to ErrCh.
	watcher.serverErrCh = nil

	if tokenFile != "" {
		query, err := dep.NewOpenBaoAgentTokenQuery(tokenFile)
		if err != nil {
			watcher.Stop()
			return nil, fmt.Errorf("openbao token file: %w", err)
		}
		watcher.Add(query)
		go watcher.updateToken(client, rawToken, unwrap)
	}
	if renew {
		query, err := dep.NewOpenBaoTokenQuery(token)
		if err != nil {
			watcher.Stop()
			return nil, fmt.Errorf("openbao token renewal: %w", err)
		}
		watcher.Add(query)
	}
	return watcher, nil
}

// updateToken gives each new token of the token file to the client. It ends when
// the watcher stops.
func (w *Watcher) updateToken(client *api.Client, rawToken string, unwrap bool) {
	for w.running() {
		select {
		case <-w.stopCh:
		case view := <-w.DataCh():
			text, ok := view.Data().(string)
			newToken := strings.TrimSpace(text)
			if !ok || newToken == rawToken {
				continue
			}
			token, err := unpackToken(client, newToken, unwrap)
			if err != nil {
				log.Printf("[WARN] (watcher) the program cannot use the new openbao token: %s", err)
				continue
			}
			rawToken = newToken
			client.SetToken(token)
		}
	}
}

func (w *Watcher) running() bool {
	select {
	case <-w.stopCh:
		return false
	default:
		return true
	}
}

// unpackToken gets the token from the text of the configuration or the token
// file. The OpenBao agent can write the token in JSON, with a wrap_ttl.
func unpackToken(client *api.Client, text string, unwrap bool) (string, error) {
	token := text
	var wrapInfo api.SecretWrapInfo
	if err := json.Unmarshal([]byte(text), &wrapInfo); err == nil {
		token = wrapInfo.Token
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return "", errors.New("empty token")
	}
	if !unwrap {
		return token, nil
	}

	// The request needs the wrapped token as its token. Use a copy of the client,
	// because other queries use the client at the same time.
	unwrapper, err := dep.CopyOpenBaoClient(client)
	if err != nil {
		return "", fmt.Errorf("openbao unwrap: %w", err)
	}
	unwrapper.SetToken(token)
	secret, err := unwrapper.Logical().Unwrap(token)
	switch {
	case err != nil:
		return "", fmt.Errorf("openbao unwrap: %w", err)
	case secret == nil || secret.Auth == nil || secret.Auth.ClientToken == "":
		return "", errors.New("openbao unwrap: the response has no token")
	}
	return secret.Auth.ClientToken, nil
}
