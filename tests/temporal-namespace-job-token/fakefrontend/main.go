// Fake Temporal frontend for tests/temporal-namespace-job-token/run.sh.
//
// TLS gRPC on :7233 with a throwaway CA it generates at start-up; it writes
// the CA to /certs/ca.crt for the Job to trust. Every call is appended to
// /log/calls.log as "<method>\t<authorization header>". MODE:
//
//	missing  DescribeNamespace -> NotFound; RegisterNamespace -> OK
//	exists   DescribeNamespace -> a namespace `veridex`
//	deny     every call -> PermissionDenied (Temporal's authorizer refusing)
package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	nspb "go.temporal.io/api/namespace/v1"
	replpb "go.temporal.io/api/replication/v1"
	"go.temporal.io/api/workflowservice/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/emptypb"
)

const serverName = "temporal-frontend.veridex-messaging.svc"

func serverTLS() *tls.Config {
	caKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	ca := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test-ca"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, ca, ca, &caKey.PublicKey, caKey)
	if err != nil {
		panic(err)
	}
	caCert, _ := x509.ParseCertificate(caDER)
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	leaf := &x509.Certificate{
		SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: serverName},
		DNSNames:  []string{serverName},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	leafDER, err := x509.CreateCertificate(rand.Reader, leaf, caCert, &key.PublicKey, caKey)
	if err != nil {
		panic(err)
	}
	caPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER})
	if err := os.WriteFile("/certs/ca.crt", caPEM, 0o644); err != nil {
		panic(err)
	}
	return &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{leafDER}, PrivateKey: key}}}
}

func main() {
	mode := os.Getenv("MODE")
	var mu sync.Mutex
	h := func(_ any, ss grpc.ServerStream) error {
		m, _ := grpc.MethodFromServerStream(ss)
		md, _ := metadata.FromIncomingContext(ss.Context())
		var in emptypb.Empty
		_ = ss.RecvMsg(&in)
		mu.Lock()
		f, _ := os.OpenFile("/log/calls.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o666)
		fmt.Fprintf(f, "%s\t%s\n", m, strings.Join(md.Get("authorization"), ","))
		f.Close()
		mu.Unlock()
		short := m[strings.LastIndex(m, "/")+1:]
		switch {
		case mode == "deny":
			return status.Error(codes.PermissionDenied, "Request unauthorized.")
		case short == "DescribeNamespace" && mode == "missing":
			return status.Error(codes.NotFound, "Namespace veridex is not found.")
		case short == "DescribeNamespace":
			return ss.SendMsg(&workflowservice.DescribeNamespaceResponse{
				NamespaceInfo:     &nspb.NamespaceInfo{Name: "veridex", Id: "test"},
				Config:            &nspb.NamespaceConfig{WorkflowExecutionRetentionTtl: durationpb.New(720 * time.Hour)},
				ReplicationConfig: &replpb.NamespaceReplicationConfig{ActiveClusterName: "active"},
			})
		default:
			return ss.SendMsg(&emptypb.Empty{})
		}
	}
	// Listen before writing the CA: the harness starts the Job once the CA
	// file exists, so the port must already accept connections by then.
	l, err := net.Listen("tcp", ":7233")
	if err != nil {
		panic(err)
	}
	s := grpc.NewServer(grpc.Creds(credentials.NewTLS(serverTLS())), grpc.UnknownServiceHandler(h))
	_ = s.Serve(l)
}
