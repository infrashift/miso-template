// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package watch

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"

	"github.com/hashicorp/consul-template/config"
	dep "github.com/hashicorp/consul-template/dependency"
	"github.com/openbao/openbao/api/v2"
)

// OpenBaoTokenWatcher monitors the OpenBao token for updates
func OpenBaoTokenWatcher(
	clients *dep.ClientSet, c *config.OpenBaoConfig, doneCh chan struct{},
) (*Watcher, error) {
	// The config package looks for a token in all the possible places. If there
	// is no token here, the program uses no token.
	raw_token := strings.TrimSpace(config.StringVal(c.Token))
	if raw_token == "" {
		return nil, nil
	}

	unwrap := config.BoolVal(c.UnwrapToken)
	openbao := clients.OpenBao()
	// get/set token once when kicked off, async after that..
	token, err := unpackToken(openbao, raw_token, unwrap)
	if err != nil {
		return nil, fmt.Errorf("openbaowatcher: %w", err)
	}
	openbao.SetToken(token)

	var once sync.Once
	var watcher *Watcher
	getWatcher := func() *Watcher {
		once.Do(func() {
			watcher = NewWatcher(&NewWatcherInput{
				Clients:          clients,
				RetryFuncOpenBao: RetryFunc(c.Retry.RetryFunc()),
			})
		})
		return watcher
	}

	// OpenBao Agent Token File process //
	tokenFile := strings.TrimSpace(config.StringVal(c.OpenBaoAgentTokenFile))
	if tokenFile != "" {
		w := getWatcher()
		watchLoop, err := watchTokenFile(w, tokenFile, raw_token, unwrap, doneCh)
		if err != nil {
			return nil, fmt.Errorf("openbaowatcher: %w", err)
		}
		go watchLoop()
	}

	// OpenBao Token Renewal process //
	renewOpenBao := openbao.Token() != "" && config.BoolVal(c.RenewToken)
	if renewOpenBao {
		w := getWatcher()
		vt, err := dep.NewOpenBaoTokenQuery(token)
		if err != nil {
			w.Stop()
			return nil, fmt.Errorf("openbaowatcher: %w", err)
		}
		if _, err := w.Add(vt); err != nil {
			w.Stop()
			return nil, fmt.Errorf("openbaowatcher: %w", err)
		}
	}

	return watcher, nil
}

func watchTokenFile(
	w *Watcher, tokenFile, raw_token string, unwrap bool, doneCh chan struct{},
) (func(), error) {
	// watcher, tokenFile, raw_token, unwrap, doneCh
	atf, err := dep.NewOpenBaoAgentTokenQuery(tokenFile)
	if err != nil {
		return nil, fmt.Errorf("openbaowatcher: %w", err)
	}
	if _, err := w.Add(atf); err != nil {
		w.Stop()
		return nil, fmt.Errorf("openbaowatcher: %w", err)
	}
	openbao := w.clients.OpenBao()
	return func() {
		for running := true; running; {
			select {
			case v := <-w.DataCh():
				new_raw_token := strings.TrimSpace(v.Data().(string))
				if new_raw_token == raw_token {
					break
				}
				token, err := unpackToken(openbao, new_raw_token, unwrap)
				switch err {
				case nil:
					raw_token = new_raw_token
					openbao.SetToken(token)
				default:
					log.Printf("[INFO] %s", err)
				}
			case <-doneCh:
				running = false
			}
		}
	}, nil
}

type openbaoClient interface {
	SetToken(string)
	Logical() *api.Logical
}

// unpackToken grabs the real token from raw_token (unwrap, etc)
func unpackToken(client openbaoClient, token string, unwrap bool) (string, error) {
	// If the OpenBao agent has a wrap_ttl for the token, the agent writes a
	// SecretWrapInfo in JSON, not the token. Get the token from that JSON.
	var wrapinfo api.SecretWrapInfo
	if err := json.Unmarshal([]byte(token), &wrapinfo); err == nil {
		token = wrapinfo.Token
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return "", fmt.Errorf("empty token")
	}

	if unwrap {
		client.SetToken(token) // needs to be set to unwrap
		secret, err := client.Logical().Unwrap(token)
		switch {
		case err != nil:
			return token, fmt.Errorf("openbao unwrap: %w", err)
		case secret == nil:
			return token, fmt.Errorf("openbao unwrap: no secret")
		case secret.Auth == nil:
			return token, fmt.Errorf("openbao unwrap: no secret auth")
		case secret.Auth.ClientToken == "":
			return token, fmt.Errorf("openbao unwrap: no token returned")
		default:
			token = secret.Auth.ClientToken
		}
	}
	return token, nil
}
