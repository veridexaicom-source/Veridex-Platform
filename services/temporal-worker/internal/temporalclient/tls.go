// Package temporalclient builds the Temporal client connection options shared
// by every worker binary (worker plan D4).
package temporalclient

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"os"
)

// TLSConfig verifies the frontend against the given CA only: never the system
// roots, never InsecureSkipVerify. There is no plaintext mode: an empty
// caFile is an error (gate ledger O21, condition 4).
//
// Client certificates are not sent: the frontend does not require them today
// (requireClientAuth: false). Temporal client mTLS is a T1a prerequisite
// (scope §2.3) and will add a certificate here as configuration.
func TLSConfig(caFile, serverName string) (*tls.Config, error) {
	if caFile == "" {
		return nil, errors.New("no CA file: the Temporal connection always uses TLS")
	}
	pem, err := os.ReadFile(caFile)
	if err != nil {
		return nil, err
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pem) {
		return nil, fmt.Errorf("%s holds no PEM certificate", caFile)
	}
	return &tls.Config{RootCAs: pool, ServerName: serverName, MinVersion: tls.VersionTLS13}, nil
}
