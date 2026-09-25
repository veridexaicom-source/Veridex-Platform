// Package llmproviders calls rag-orchestrator's internal
// /internal/v1/llm-providers/* API (data-plane namespace) on behalf of the
// admin LLM-provider-management API. rag-orchestrator, not auth-service,
// holds the LiteLLM master key and talks to LiteLLM/the real providers --
// this client only forwards the admin's request and never sees or stores
// the LiteLLM master key itself.
package llmproviders

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type Client struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

func NewClient(baseURL, apiKey string) *Client {
	return &Client{baseURL: baseURL, apiKey: apiKey, http: &http.Client{Timeout: 10 * time.Second}}
}

type DiscoveredModel struct {
	ID string `json:"id"`
}

type DiscoverRequest struct {
	ProviderType string `json:"provider_type"`
	APIKey       string `json:"api_key"`
	APIBase      string `json:"api_base,omitempty"`
}

func (c *Client) Discover(ctx context.Context, req DiscoverRequest) ([]DiscoveredModel, error) {
	var parsed struct {
		Models []DiscoveredModel `json:"models"`
	}
	if err := c.doJSON(ctx, http.MethodPost, "/internal/v1/llm-providers/discover", req, &parsed); err != nil {
		return nil, err
	}
	return parsed.Models, nil
}

type AddModelRequest struct {
	ProviderType string `json:"provider_type"`
	APIKey       string `json:"api_key"`
	APIBase      string `json:"api_base,omitempty"`
	ModelID      string `json:"model_id"`
	DisplayName  string `json:"display_name"`
}

type AddedModel struct {
	ModelID   string `json:"model_id"`
	ModelName string `json:"model_name"`
}

func (c *Client) AddModel(ctx context.Context, req AddModelRequest) (*AddedModel, error) {
	var parsed AddedModel
	if err := c.doJSON(ctx, http.MethodPost, "/internal/v1/llm-providers/models", req, &parsed); err != nil {
		return nil, err
	}
	return &parsed, nil
}

func (c *Client) GetDefaultModel(ctx context.Context) (string, error) {
	var parsed struct {
		DefaultModel string `json:"default_model"`
	}
	if err := c.doJSON(ctx, http.MethodGet, "/internal/v1/llm-providers/default", nil, &parsed); err != nil {
		return "", err
	}
	return parsed.DefaultModel, nil
}

func (c *Client) SetDefaultModel(ctx context.Context, modelName string) error {
	return c.doJSON(ctx, http.MethodPut, "/internal/v1/llm-providers/default", map[string]string{"model_name": modelName}, nil)
}

func (c *Client) DeleteModel(ctx context.Context, litellmModelID string) error {
	endpoint, err := url.JoinPath(c.baseURL, "/internal/v1/llm-providers/models", litellmModelID)
	if err != nil {
		return fmt.Errorf("build delete model URL: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return fmt.Errorf("build delete model request: %w", err)
	}
	httpReq.Header.Set("X-Internal-API-Key", c.apiKey)

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return fmt.Errorf("call rag-orchestrator internal API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("rag-orchestrator internal API returned status %d: %s", resp.StatusCode, b)
	}
	return nil
}

func (c *Client) doJSON(ctx context.Context, method, path string, body any, out any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bytes.NewReader(b))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-Internal-API-Key", c.apiKey)

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return fmt.Errorf("call rag-orchestrator internal API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("rag-orchestrator internal API returned status %d: %s", resp.StatusCode, respBody)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
