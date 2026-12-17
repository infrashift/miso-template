// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package dependency

import (
	"encoding/json"
	"errors"
	"math/rand"
	"time"
)

const (
	// DefaultOpenBaoLeaseDuration is the duration for a secret without a lease
	// duration.
	DefaultOpenBaoLeaseDuration = 5 * time.Minute

	// DefaultOpenBaoLeaseRenewalThreshold is the part of a lease that passes
	// before the program gets a new secret.
	DefaultOpenBaoLeaseRenewalThreshold = .90

	// leaseSpread and certificateSpread are the widths of the random part of
	// the threshold. Many clients then do not call OpenBao at the same time.
	leaseSpread       = 0.10
	certificateSpread = 0.06
)

// OpenBaoLease contains the lease settings of a client set.
type OpenBaoLease struct {
	// DefaultDuration applies to a secret without a lease duration.
	DefaultDuration time.Duration

	// RenewalThreshold is the part of a lease that passes before the program
	// gets a new secret. It applies to a lease that the server cannot renew.
	RenewalThreshold float64
}

// SetOpenBaoLease sets the lease settings of this set.
func (c *ClientSet) SetOpenBaoLease(l OpenBaoLease) {
	c.lock.Lock()
	defer c.lock.Unlock()
	c.openbaoLease = l
}

// OpenBaoLease returns the lease settings of this set.
func (c *ClientSet) OpenBaoLease() OpenBaoLease {
	c.lock.RLock()
	defer c.lock.RUnlock()
	return c.openbaoLease
}

// renewalPart returns the renewal threshold with a random change of at most half
// of spread. If the result is not between 0 and 1, it returns the threshold.
func (l OpenBaoLease) renewalPart(spread float64) float64 {
	f := l.RenewalThreshold + (rand.Float64()-0.5)*spread //nolint:gosec // G404: the number spreads the load. It is not a secret.
	if f >= 1.0 || f <= 0.0 {
		return l.RenewalThreshold
	}
	return f
}

// wait returns the time to wait before the next request for the secret. It
// returns an error if the server rotates the secret at this moment.
func (l OpenBaoLease) wait(s *Secret, dlog depLog) (time.Duration, error) {
	ttl, rotates, err := rotationTTL(s, dlog)
	if err != nil {
		return 0, err
	}
	if !rotates {
		ttl = leaseTTL(s, dlog)
	}
	if ttl <= 0 {
		ttl = l.DefaultDuration
	}

	switch {
	case openbaoSecretRenewable(s):
		// Renew after one sixth to one third of the lease. If the first renewal
		// fails, there is time for a second renewal.
		part := (rand.Float64() + 1) / 6.0 //nolint:gosec // G404: the number spreads the load. It is not a secret.
		return time.Duration(float64(ttl) * part), nil
	case rotates:
		return ttl, nil
	default:
		return time.Duration(float64(ttl) * l.renewalPart(leaseSpread)), nil
	}
}

// leaseTTL returns the lease duration of a secret. A certificate and an AppRole
// secret_id can have no lease. Their data then contains the duration.
func leaseTTL(s *Secret, dlog depLog) time.Duration {
	if s.LeaseID == "" {
		if ttl, ok := secretIDTTL(s, dlog); ok {
			return ttl
		}
		if ttl, ok := certificateTTL(s, dlog); ok {
			return ttl
		}
	}
	if s.Auth != nil && s.Auth.LeaseDuration > 0 {
		return time.Duration(s.Auth.LeaseDuration) * time.Second
	}
	return time.Duration(s.LeaseDuration) * time.Second
}

// secretIDTTL returns the life of an AppRole secret_id, and false if the secret
// has none.
func secretIDTTL(s *Secret, dlog depLog) (time.Duration, bool) {
	if _, ok := s.Data["secret_id"]; !ok {
		return 0, false
	}
	seconds, ok := dataInt(s, "secret_id_ttl")
	if !ok || seconds <= 0 {
		return 0, false
	}
	dlog.Debug("found an AppRole secret_id: set the lease duration", "seconds", seconds+1)
	return time.Duration(seconds+1) * time.Second, true
}

// certificateTTL returns the time to the end of a certificate, and false if the
// secret has none.
func certificateTTL(s *Secret, dlog depLog) (time.Duration, bool) {
	if _, ok := s.Data["certificate"]; !ok {
		return 0, false
	}
	expiration, ok := dataInt(s, "expiration")
	if !ok {
		return 0, false
	}
	seconds := expiration - time.Now().Unix()
	dlog.Debug("found a certificate: set the lease duration", "seconds", seconds)
	return time.Duration(seconds) * time.Second, true
}

// rotationTTL returns the time to the next rotation of a secret,
// and false if the server does not rotate the secret.
func rotationTTL(s *Secret, dlog depLog) (ttl time.Duration, rotates bool, err error) {
	if _, ok := s.Data["rotation_period"]; !ok || s.LeaseID != "" {
		return 0, false, nil
	}
	seconds, ok := dataInt(s, "ttl")
	switch {
	case !ok || seconds < 0:
		return 0, false, nil
	case seconds == 0:
		dlog.Debug("found a rotation_period with ttl=0: return an error to try again")
		return 0, false, errors.New("openbao rotating secret returned ttl=0, will retry")
	default:
		// Wait one more second, so that the new secret is ready.
		dlog.Debug("found a rotation_period: set the lease duration", "seconds", seconds)
		return time.Duration(seconds+1) * time.Second, true, nil
	}
}

// dataInt returns an integer from the data of a secret.
func dataInt(s *Secret, key string) (int64, bool) {
	number, ok := s.Data[key].(json.Number)
	if !ok {
		return 0, false
	}
	value, err := number.Int64()
	return value, err == nil
}
