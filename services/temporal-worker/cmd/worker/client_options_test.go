package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"go.temporal.io/api/workflowservice/v1"
	"go.temporal.io/sdk/client"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"github.com/veridexaicom-source/veridex-platform/services/temporal-worker/internal/config"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

// Off by default: no token provider, so calls carry no authorization header
// (today's behaviour).
func TestClientSendsNoTokenUnlessConfigured(t *testing.T) {
	opts, err := clientOptions(config.Config{Address: "x:7233", Namespace: "veridex"}, nil, quiet, prometheus.NewRegistry())
	if err != nil {
		t.Fatal(err)
	}
	if opts.HeadersProvider != nil {
		t.Error("token provider set with TEMPORAL_AUTH_TOKEN_URL unset")
	}
}

// On: the client's HeadersProvider is the auth-service exchange.
func TestClientSendsTheExchangedTokenWhenConfigured(t *testing.T) {
	auth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer sa" {
			http.Error(w, "", http.StatusUnauthorized)
			return
		}
		fmt.Fprint(w, `{"access_token":"temporal-token","token_type":"Bearer","expires_in":300}`)
	}))
	defer auth.Close()
	file := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(file, []byte("sa"), 0o600); err != nil {
		t.Fatal(err)
	}
	opts, err := clientOptions(config.Config{Address: "x:7233", Namespace: "veridex", AuthTokenURL: auth.URL, AuthSATokenFile: file}, nil, quiet, prometheus.NewRegistry())
	if err != nil {
		t.Fatal(err)
	}
	if opts.HeadersProvider == nil {
		t.Fatal("no token provider with TEMPORAL_AUTH_TOKEN_URL set")
	}
	h, err := opts.HeadersProvider.GetHeaders(context.Background())
	if err != nil || h["authorization"] != "Bearer temporal-token" {
		t.Fatalf("headers %v, err %v", h, err)
	}
}

// frontend records the authorization metadata of each call it receives.
type frontend struct {
	workflowservice.UnimplementedWorkflowServiceServer
	mu   sync.Mutex
	auth [][]string
}

func (f *frontend) GetSystemInfo(ctx context.Context, _ *workflowservice.GetSystemInfoRequest) (*workflowservice.GetSystemInfoResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	f.mu.Lock()
	f.auth = append(f.auth, md.Get("authorization"))
	f.mu.Unlock()
	return &workflowservice.GetSystemInfoResponse{}, nil
}

// Through the real SDK and a real gRPC connection: with the provider on,
// the frontend receives exactly one "authorization: Bearer <token>"; off,
// none.
func TestTokenReachesTheFrontendOnTheWire(t *testing.T) {
	auth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"access_token":"temporal-token","token_type":"Bearer","expires_in":300}`)
	}))
	defer auth.Close()
	file := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(file, []byte("sa"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		url  string
		want []string
	}{
		"on":  {auth.URL, []string{"Bearer temporal-token"}},
		"off": {"", nil},
	} {
		t.Run(name, func(t *testing.T) {
			lis, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			fe := &frontend{}
			srv := grpc.NewServer()
			workflowservice.RegisterWorkflowServiceServer(srv, fe)
			go func() { _ = srv.Serve(lis) }()
			defer srv.Stop()

			opts, err := clientOptions(config.Config{Address: lis.Addr().String(), Namespace: "veridex", AuthTokenURL: tc.url, AuthSATokenFile: file}, nil, quiet, prometheus.NewRegistry())
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			c, err := client.DialContext(ctx, opts)
			if err != nil {
				t.Fatal(err)
			}
			c.Close()
			fe.mu.Lock()
			defer fe.mu.Unlock()
			if len(fe.auth) == 0 {
				t.Fatal("the frontend saw no call")
			}
			for _, got := range fe.auth {
				if !slices.Equal(got, tc.want) {
					t.Errorf("authorization metadata %q, want %q", got, tc.want)
				}
			}
		})
	}
}
