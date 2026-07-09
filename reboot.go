package main

import (
	"context"
)

type RebootRequest struct {
	Serial string `json: "serial"`
}

type RebootResponse struct {
	Result string `json: "result"`
	Reason string `json: "reason"`
}

type RebootResult struct {
	Serial  string
	Success bool
	Reason  string
}

type RebootClient struct {
	http *HttpClient
}

func NewRebootClient(httpClient *HttpClient) *RebootClient {
	return &RebootClient{
		http: httpClient,
	}
}

func (c *RebootClient) Reboot(ctx context.Context, request RebootRequest) (*RebootResponse, error) {
	var result RebootResponse

	err := c.http.Post(ctx, "/reboot", request, &result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}
