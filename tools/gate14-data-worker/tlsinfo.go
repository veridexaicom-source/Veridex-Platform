package main

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"os"
)

// tlsInfo is what the evidence records about a connection's TLS. The
// harness refuses to write a PASS unless Verified is true.
type tlsInfo struct {
	Version    string `json:"version"`
	Verified   bool   `json:"verified"`
	ServerName string `json:"server_name"`
	PeerCN     string `json:"peer_cn,omitempty"`
}

// loadCA reads a PEM CA bundle. An empty or unparsable file is an error:
// a client with no roots would fall back to nothing, not to "any".
func loadCA(path string) (*x509.CertPool, error) {
	pem, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read CA file: %w", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pem) {
		return nil, fmt.Errorf("CA file %s holds no PEM certificate", path)
	}
	return pool, nil
}

// clientTLS is the one TLS configuration every client uses: the service's
// own CA as the only root, and the server name checked. InsecureSkipVerify
// is never set anywhere in this program.
func clientTLS(caFile, serverName string, minVersion uint16) (*tls.Config, error) {
	if caFile == "" {
		return nil, errors.New("a CA file is required: TLS verification cannot be disabled")
	}
	pool, err := loadCA(caFile)
	if err != nil {
		return nil, err
	}
	return &tls.Config{RootCAs: pool, ServerName: serverName, MinVersion: minVersion}, nil
}

func describeTLS(st tls.ConnectionState) tlsInfo {
	info := tlsInfo{
		Version:    tls.VersionName(st.Version),
		Verified:   len(st.VerifiedChains) > 0,
		ServerName: st.ServerName,
	}
	if len(st.PeerCertificates) > 0 {
		info.PeerCN = st.PeerCertificates[0].Subject.CommonName
	}
	return info
}
