// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package manager

import (
	"fmt"
	"log/slog"

	"github.com/infrashift/miso-template/config"
	dep "github.com/infrashift/miso-template/dependency"
	"github.com/infrashift/miso-template/watch"
)

// NewClientSet makes the clients for OpenMiso and OpenBao. Each field of the
// configuration must have a value: see config.Config.Finalize. The clients and
// the dependencies write their records to the logger. A nil logger writes no
// record.
func NewClientSet(c *config.Config, logger *slog.Logger) (*dep.ClientSet, error) {
	clients := dep.NewClientSet(logger)
	if err := clients.CreateMisoClient(misoInput(c.Miso)); err != nil {
		return nil, fmt.Errorf("runner: %w", err)
	}
	if err := clients.CreateOpenBaoClient(openBaoInput(c.OpenBao)); err != nil {
		return nil, fmt.Errorf("runner: %w", err)
	}
	return clients, nil
}

// misoInput gives the options of the OpenMiso client.
func misoInput(c *config.MisoConfig) *dep.CreateMisoClientInput {
	return &dep.CreateMisoClientInput{
		Address:                      config.StringVal(c.Address),
		Namespace:                    config.StringVal(c.Namespace),
		Token:                        config.StringVal(c.Token),
		TokenFile:                    config.StringVal(c.TokenFile),
		DisableEnvironment:           c.DisableEnvironment,
		AuthEnabled:                  config.BoolVal(c.Auth.Enabled),
		AuthUsername:                 config.StringVal(c.Auth.Username),
		AuthPassword:                 config.StringVal(c.Auth.Password),
		SSLEnabled:                   config.BoolVal(c.SSL.Enabled),
		SSLVerify:                    config.BoolVal(c.SSL.Verify),
		SSLCert:                      config.StringVal(c.SSL.Cert),
		SSLKey:                       config.StringVal(c.SSL.Key),
		SSLCACert:                    config.StringVal(c.SSL.CaCert),
		SSLCAPath:                    config.StringVal(c.SSL.CaPath),
		ServerName:                   config.StringVal(c.SSL.ServerName),
		TransportDialKeepAlive:       config.TimeDurationVal(c.Transport.DialKeepAlive),
		TransportDialTimeout:         config.TimeDurationVal(c.Transport.DialTimeout),
		TransportDisableKeepAlives:   config.BoolVal(c.Transport.DisableKeepAlives),
		TransportIdleConnTimeout:     config.TimeDurationVal(c.Transport.IdleConnTimeout),
		TransportMaxIdleConns:        config.IntVal(c.Transport.MaxIdleConns),
		TransportMaxIdleConnsPerHost: config.IntVal(c.Transport.MaxIdleConnsPerHost),
		TransportMaxConnsPerHost:     config.IntVal(c.Transport.MaxConnsPerHost),
		TransportTLSHandshakeTimeout: config.TimeDurationVal(c.Transport.TLSHandshakeTimeout),
	}
}

// openBaoInput gives the options of the OpenBao client.
func openBaoInput(c *config.OpenBaoConfig) *dep.CreateOpenBaoClientInput {
	return &dep.CreateOpenBaoClientInput{
		Address:                      config.StringVal(c.Address),
		Namespace:                    config.StringVal(c.Namespace),
		Token:                        config.StringVal(c.Token),
		UnwrapToken:                  config.BoolVal(c.UnwrapToken),
		SSLEnabled:                   config.BoolVal(c.SSL.Enabled),
		SSLVerify:                    config.BoolVal(c.SSL.Verify),
		SSLCert:                      config.StringVal(c.SSL.Cert),
		SSLKey:                       config.StringVal(c.SSL.Key),
		SSLCACert:                    config.StringVal(c.SSL.CaCert),
		SSLCACertBytes:               config.StringVal(c.SSL.CaCertBytes),
		SSLCAPath:                    config.StringVal(c.SSL.CaPath),
		ServerName:                   config.StringVal(c.SSL.ServerName),
		ClientUserAgent:              config.StringVal(c.ClientUserAgent),
		TLSConfig:                    c.TLSConfig,
		TransportCustomDialer:        c.Transport.CustomDialer,
		TransportDialKeepAlive:       config.TimeDurationVal(c.Transport.DialKeepAlive),
		TransportDialTimeout:         config.TimeDurationVal(c.Transport.DialTimeout),
		TransportDisableKeepAlives:   config.BoolVal(c.Transport.DisableKeepAlives),
		TransportIdleConnTimeout:     config.TimeDurationVal(c.Transport.IdleConnTimeout),
		TransportMaxIdleConns:        config.IntVal(c.Transport.MaxIdleConns),
		TransportMaxIdleConnsPerHost: config.IntVal(c.Transport.MaxIdleConnsPerHost),
		TransportMaxConnsPerHost:     config.IntVal(c.Transport.MaxConnsPerHost),
		TransportTLSHandshakeTimeout: config.TimeDurationVal(c.Transport.TLSHandshakeTimeout),
		K8SAuthRoleName:              config.StringVal(c.K8SAuthRoleName),
		K8SServiceAccountTokenPath:   config.StringVal(c.K8SServiceAccountTokenPath),
		K8SServiceAccountToken:       config.StringVal(c.K8SServiceAccountToken),
		K8SServiceMountPath:          config.StringVal(c.K8SServiceMountPath),
	}
}

// newWatcher creates a new watcher. The watcher and its views write their
// records to the logger.
func newWatcher(c *config.Config, clients *dep.ClientSet, logger *slog.Logger) *watch.Watcher {
	logger.Info("creating watcher", "component", "runner")

	// RetryFuncDefault has no value. So the program does not try again to read a local
	// file.
	return watch.NewWatcher(&watch.NewWatcherInput{
		Clients:            clients,
		MaxStale:           config.TimeDurationVal(c.MaxStale),
		Once:               c.Once,
		BlockQueryWaitTime: config.TimeDurationVal(c.BlockQueryWaitTime),
		RetryFuncMiso:      watch.RetryFunc(c.Miso.Retry.RetryFunc()),
		FailLookupErrors:   c.ErrOnFailedLookup,
		RetryFuncOpenBao:   watch.RetryFunc(c.OpenBao.Retry.RetryFunc()),
		Logger:             logger,
	})
}
