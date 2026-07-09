package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type HttpClient struct {
	endpoint   string
	httpClient *http.Client
}

func NewHttpClient(endpoint string, timeout time.Duration) *HttpClient {
	if endpoint == "" {
		endpoint = DefaultEndpoint
	}

	return &HttpClient{
		endpoint: endpoint,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (h *HttpClient) Post(ctx context.Context, path string, request any, response any) error {
	return h.doRequest(ctx, http.MethodPost, path, request, response)
}

func (h *HttpClient) doRequest(ctx context.Context, method string, path string, request any, response any) error {
	var body io.Reader

	if request != nil {
		payload, err := json.Marshal(request)
		if err != nil {
			return fmt.Errorf("marshal request: %w", err)
		}
		body = bytes.NewBuffer(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, h.endpoint+path, body)
	if err != nil {
		return fmt.Errorf("Could not create the request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := h.httpClient.Do(req)
	if err != nil {

		// TODO: handle context timeout and deadline error
		return fmt.Errorf("network error: %w", err)
	}

	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("Could not read the response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("unexpected http response: %w", err)
	}

	if err := json.Unmarshal(respBody, &response); err != nil {
		return fmt.Errorf("invalid json response: %w", err)
	}
	return nil
}
