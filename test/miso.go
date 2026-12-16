// SPDX-License-Identifier: MPL-2.0

package test

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// WaitForMisoLeader waits until the OpenMiso test server at the address has a
// leader and the node is in the catalog. The server answers requests before it
// has a leader, but then a write can wait for some seconds.
func WaitForMisoLeader(address string) error {
	ctx, cancel := context.WithTimeout(context.Background(), startTimeout)
	defer cancel()

	url := "http://" + address + "/v1/catalog/nodes"
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return fmt.Errorf("leader check of %s: %w", address, err)
	}
	for ctx.Err() == nil {
		ready, err := hasLeader(request)
		if err == nil && ready {
			return nil
		}
		time.Sleep(pollInterval)
	}
	return fmt.Errorf("miso at %s has no leader after %s", address, startTimeout)
}

// hasLeader reports that the response is correct and comes from a server with a
// leader.
func hasLeader(request *http.Request) (bool, error) {
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return false, err
	}
	leader := response.Header.Get("X-Miso-KnownLeader") == "true"
	return leader && response.StatusCode == http.StatusOK, response.Body.Close()
}
