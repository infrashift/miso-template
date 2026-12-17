// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"encoding/base64"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/openbao/openbao/api/v2"
	"github.com/stretchr/testify/assert"
)

func TestNewOpenBaoWriteQuery(t *testing.T) {
	cases := []struct {
		name string
		i    string
		d    map[string]any
		exp  *OpenBaoWriteQuery
		err  bool
	}{
		{
			"empty",
			"",
			nil,
			nil,
			true,
		},
		{
			"path",
			"path",
			nil,
			&OpenBaoWriteQuery{
				path:     "path",
				data:     nil,
				dataHash: "e3b0c442",
			},
			false,
		},
		{
			"data",
			"data",
			map[string]any{
				"foo": "bar",
			},
			&OpenBaoWriteQuery{
				path: "data",
				data: map[string]any{
					"foo": "bar",
				},
				dataHash: "384d367e",
			},
			false,
		},
	}

	for i, tc := range cases {
		t.Run(fmt.Sprintf("%d_%s", i, tc.name), func(t *testing.T) {
			act, err := NewOpenBaoWriteQuery(tc.i, tc.d)
			if (err != nil) != tc.err {
				t.Fatal(err)
			}

			if act != nil {
				act.stopCh = nil
				act.sleepCh = nil
			}

			assert.Equal(t, tc.exp, act)
		})
	}
}

func TestOpenBaoWriteSecretKV_Fetch(t *testing.T) {
	// previously triggered a nil-pointer-deref panic in wq.Fetch() with KVv1
	// because writeSecret() returned nil for openbaoSecret
	// see GH-1252
	t.Run("write_secret_v1", func(t *testing.T) {
		clients, openbao := testOpenBaoServer(t, "write_secret_v1", "1")
		secretsPath := openbao.secretsPath

		path := secretsPath + "/foo"
		exp := map[string]any{
			"bar": "zed",
		}

		wq, err := NewOpenBaoWriteQuery(path, exp)
		if err != nil {
			t.Fatal(err)
		}

		_, _, err = wq.Fetch(clients, &QueryOptions{})
		if err != nil {
			fmt.Println(err)
		}

		rq, err := NewOpenBaoReadQuery(path)
		if err != nil {
			t.Fatal(err)
		}
		act, err := rq.readSecret(clients, testLog())
		if err != nil {
			t.Fatal(err)
		}
		assert.Equal(t, exp, act.Data)
	})

	// A KVv2 engine needs the data in a map with the key "data". Without this
	// map, OpenBao returns "no data provided".
	// see GH-1252
	t.Run("write_secret_v2", func(t *testing.T) {
		clients, openbao := testOpenBaoServer(t, "write_secret_v2", "2")
		secretsPath := openbao.secretsPath

		path := secretsPath + "/data/foo"
		exp := map[string]any{
			"bar": "zed",
		}

		wq, err := NewOpenBaoWriteQuery(path, exp)
		if err != nil {
			t.Fatal(err)
		}

		_, _, err = wq.Fetch(clients, &QueryOptions{})
		if err != nil {
			fmt.Println(err)
		}

		rq, err := NewOpenBaoReadQuery(path)
		if err != nil {
			t.Fatal(err)
		}
		act, err := rq.readSecret(clients, testLog())
		if err != nil {
			t.Fatal(err)
		}
		assert.Equal(t, exp, act.Data["data"])
	})

	// OpenBaoWriteQuery adds /data/ to the path of a KVv2 secret if the path does
	// not contain it.
	t.Run("write_secret_v2_without_data_in_path", func(t *testing.T) {
		clients, openbao := testOpenBaoServer(t, "write_secret_v2_without_data_in_path", "2")
		secretsPath := openbao.secretsPath

		path := secretsPath + "/foo"
		exp := map[string]any{
			"bar": "zed",
		}

		wq, err := NewOpenBaoWriteQuery(path, exp)
		if err != nil {
			t.Fatal(err)
		}

		_, _, err = wq.Fetch(clients, &QueryOptions{})
		if err != nil {
			fmt.Println(err)
		}

		rq, err := NewOpenBaoReadQuery(path)
		if err != nil {
			t.Fatal(err)
		}
		act, err := rq.readSecret(clients, testLog())
		if err != nil {
			t.Fatal(err)
		}
		assert.Equal(t, exp, act.Data["data"])
	})
}

func TestOpenBaoWriteQuery_Fetch(t *testing.T) {
	clients := testClients

	if err := clients.OpenBao().Sys().Mount("transit", &api.MountInput{
		Type: "transit",
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := clients.OpenBao().Logical().Write("transit/keys/test", nil); err != nil {
		t.Fatal(err)
	}

	b64 := func(s string) string {
		return base64.StdEncoding.EncodeToString([]byte(s))
	}

	cases := []struct {
		name string
		i    string
		d    map[string]any
		exp  any
		err  bool
	}{
		{
			"encrypt",
			"transit/encrypt/test",
			map[string]any{
				"plaintext": b64("test"),
			},
			&Secret{
				Data: map[string]any{
					"ciphertext":  "",
					"key_version": "",
				},
			},
			false,
		},
		{
			"no_exist",
			"not/a/real/path/like/ever",
			nil,
			nil,
			true,
		},
	}

	for i, tc := range cases {
		t.Run(fmt.Sprintf("%d_%s", i, tc.name), func(t *testing.T) {
			d, err := NewOpenBaoWriteQuery(tc.i, tc.d)
			if err != nil {
				t.Fatal(err)
			}

			act, _, err := d.Fetch(clients, nil)
			if (err != nil) != tc.err {
				t.Fatal(err)
			}

			if act != nil {
				cast[*Secret](t, act).RequestID = ""
				cast[*Secret](t, act).LeaseID = ""
				cast[*Secret](t, act).LeaseDuration = 0
				cast[*Secret](t, act).Renewable = false
				if cast[*Secret](t, act).Data["ciphertext"] != "" {
					cast[*Secret](t, act).Data["ciphertext"] = ""
					cast[*Secret](t, act).Data["key_version"] = ""
				}
			}

			assert.Equal(t, tc.exp, act)
		})
	}

	t.Run("stops", func(t *testing.T) {
		d, err := NewOpenBaoWriteQuery("transit/encrypt/test", map[string]any{
			"plaintext": b64("test"),
		})
		if err != nil {
			t.Fatal(err)
		}

		dataCh := make(chan any, 1)
		errCh := make(chan error, 1)
		go func() {
			for {
				data, _, err := d.Fetch(clients, nil)
				if err != nil {
					errCh <- err
					return
				}
				select {
				case dataCh <- data:
				case <-d.stopCh:
				}
			}
		}()

		select {
		case err := <-errCh:
			t.Fatal(err)
		case <-dataCh:
		}

		d.Stop()

		select {
		case err := <-errCh:
			if !errors.Is(err, ErrStopped) {
				t.Fatal(err)
			}
		case <-time.After(100 * time.Millisecond):
			t.Errorf("did not stop")
		}
	})

	t.Run("fires_changes", func(t *testing.T) {
		d, err := NewOpenBaoWriteQuery("transit/encrypt/test", map[string]any{
			"plaintext": b64("test"),
		})
		if err != nil {
			t.Fatal(err)
		}

		_, qm, err := d.Fetch(clients, nil)
		if err != nil {
			t.Fatal(err)
		}

		dataCh := make(chan any, 1)
		errCh := make(chan error, 1)
		go func() {
			data, _, err := d.Fetch(clients, &QueryOptions{WaitIndex: qm.LastIndex})
			if err != nil {
				errCh <- err
				return
			}
			dataCh <- data
		}()

		select {
		case err := <-errCh:
			t.Fatal(err)
		case <-dataCh:
		}
	})

	t.Run("nonrenewable-sleeper", func(t *testing.T) {
		d, err := NewOpenBaoWriteQuery("transit/encrypt/test",
			map[string]any{
				"plaintext": b64("test"),
			})
		if err != nil {
			t.Fatal(err)
		}

		_, qm, err := d.Fetch(clients, nil)
		if err != nil {
			t.Fatal(err)
		}

		errCh := make(chan error, 1)
		go func() {
			_, _, err := d.Fetch(clients,
				&QueryOptions{WaitIndex: qm.LastIndex})
			if err != nil {
				errCh <- err
			}
			close(errCh)
		}()

		if err := <-errCh; err != nil {
			t.Fatal(err)
		}
		if len(d.sleepCh) != 1 {
			t.Fatalf("sleep channel has len %v, expected 1", len(d.sleepCh))
		}
		dur := <-d.sleepCh
		if dur > 0 {
			t.Fatalf("duration of sleep should be > 0")
		}
	})
}

func TestOpenBaoWriteQuery_String(t *testing.T) {
	cases := []struct {
		name string
		i    string
		d    map[string]any
		exp  string
	}{
		{
			"path_nil_data",
			"path",
			nil,
			"openbao.write(path -> e3b0c442)",
		},
		{
			"path_data",
			"path",
			map[string]any{
				"foo": "bar",
			},
			"openbao.write(path -> 384d367e)",
		},
	}

	for i, tc := range cases {
		t.Run(fmt.Sprintf("%d_%s", i, tc.name), func(t *testing.T) {
			d, err := NewOpenBaoWriteQuery(tc.i, tc.d)
			if err != nil {
				t.Fatal(err)
			}
			assert.Equal(t, tc.exp, d.String())
		})
	}
}
