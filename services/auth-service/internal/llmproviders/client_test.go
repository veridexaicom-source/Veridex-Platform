package llmproviders

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClient_Discover(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-Internal-API-Key"); got != "internal-key" {
			t.Errorf("expected internal API key header, got %q", got)
		}
		if r.URL.Path != "/internal/v1/llm-providers/discover" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Write([]byte(`{"models":[{"id":"gpt-4o"}]}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "internal-key")
	models, err := c.Discover(context.Background(), DiscoverRequest{ProviderType: "openai", APIKey: "sk-test"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(models) != 1 || models[0].ID != "gpt-4o" {
		t.Fatalf("unexpected models: %+v", models)
	}
}

func TestClient_AddModel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"model_id":"litellm-id","model_name":"my-model"}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "internal-key")
	added, err := c.AddModel(context.Background(), AddModelRequest{ProviderType: "openai", APIKey: "sk-test", ModelID: "gpt-4o", DisplayName: "my-model"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if added.ModelID != "litellm-id" {
		t.Fatalf("unexpected result: %+v", added)
	}
}

func TestClient_DeleteModel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		if r.URL.Path != "/internal/v1/llm-providers/models/litellm-id" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "internal-key")
	if err := c.DeleteModel(context.Background(), "litellm-id"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestClient_GetDefaultModel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/internal/v1/llm-providers/default" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Write([]byte(`{"default_model":"gemini-flash"}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "internal-key")
	got, err := c.GetDefaultModel(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "gemini-flash" {
		t.Fatalf("expected gemini-flash, got %q", got)
	}
}

func TestClient_SetDefaultModel(t *testing.T) {
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/internal/v1/llm-providers/default" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "internal-key")
	if err := c.SetDefaultModel(context.Background(), "deepseek-chat"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotBody != `{"model_name":"deepseek-chat"}` {
		t.Fatalf("unexpected request body: %s", gotBody)
	}
}

func TestClient_ErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		w.Write([]byte("upstream error"))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "internal-key")
	if _, err := c.Discover(context.Background(), DiscoverRequest{ProviderType: "openai", APIKey: "k"}); err == nil {
		t.Fatal("expected an error for a non-2xx response")
	}
}
