package gno

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"gnomonitor/base"
)

type RPCClient struct {
	baseURL string
	http    *http.Client
	metrics *base.BaseChecker
}

func NewRPCClient(baseURL string, metrics *base.BaseChecker) *RPCClient {
	return &RPCClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		http: &http.Client{
			Timeout: 10 * time.Second,
		},
		metrics: metrics,
	}
}

func (c *RPCClient) Status(ctx context.Context) (*StatusResponse, error) {
	out, duration, err := c.status(ctx)
	c.metrics.RecordRequest("status", duration, err)
	return out, err
}

func (c *RPCClient) status(ctx context.Context) (*StatusResponse, time.Duration, error) {
	var out StatusResponse
	duration, err := c.getRaw(ctx, "status", "/status", nil, &out)
	return &out, duration, err
}

func (c *RPCClient) NetInfo(ctx context.Context) (*NetInfoResponse, error) {
	var out NetInfoResponse
	err := c.get(ctx, "net_info", "/net_info", nil, &out)
	return &out, err
}

func (c *RPCClient) Validators(ctx context.Context) (*ValidatorsResponse, error) {
	return c.ValidatorsAtHeight(ctx, 0)
}

func (c *RPCClient) ValidatorsAtHeight(ctx context.Context, height int64) (*ValidatorsResponse, error) {
	var out ValidatorsResponse
	var params url.Values
	if height > 0 {
		params = url.Values{"height": []string{fmt.Sprintf("%d", height)}}
	}
	err := c.get(ctx, "validators", "/validators", params, &out)
	return &out, err
}

func (c *RPCClient) Block(ctx context.Context) (*BlockResponse, error) {
	var out BlockResponse
	err := c.get(ctx, "block", "/block", nil, &out)
	return &out, err
}

func (c *RPCClient) Commit(ctx context.Context) (*CommitResponse, error) {
	return c.CommitAtHeight(ctx, 0)
}

func (c *RPCClient) CommitAtHeight(ctx context.Context, height int64) (*CommitResponse, error) {
	var out CommitResponse
	var params url.Values
	if height > 0 {
		params = url.Values{"height": []string{fmt.Sprintf("%d", height)}}
	}
	err := c.get(ctx, "commit", "/commit", params, &out)
	return &out, err
}

func (c *RPCClient) BlockResults(ctx context.Context, height int64) (*BlockResultsResponse, error) {
	var out BlockResultsResponse
	params := url.Values{"height": []string{fmt.Sprintf("%d", height)}}
	err := c.get(ctx, "block_results", "/block_results", params, &out)
	return &out, err
}

func (c *RPCClient) get(ctx context.Context, endpointType string, path string, params url.Values, out interface{}) error {
	duration, err := c.getRaw(ctx, endpointType, path, params, out)
	c.metrics.RecordRequest(endpointType, duration, err)
	return err
}

func (c *RPCClient) getRaw(ctx context.Context, endpointType string, path string, params url.Values, out interface{}) (time.Duration, error) {
	endpoint := c.baseURL + path
	if len(params) > 0 {
		endpoint += "?" + params.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, err
	}

	start := time.Now()
	resp, err := c.http.Do(req)
	duration := time.Since(start)
	if err != nil {
		return duration, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		err = fmt.Errorf("GET %s returned status %d", endpoint, resp.StatusCode)
		return duration, err
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return duration, err
	}

	var envelope struct {
		Error *rpcError `json:"error"`
	}
	if err = json.Unmarshal(body, &envelope); err != nil {
		return duration, err
	}
	if envelope.Error != nil {
		err = fmt.Errorf("rpc %s error %d: %s %s", endpointType, envelope.Error.Code, envelope.Error.Message, envelope.Error.Data)
		return duration, err
	}

	if err = json.Unmarshal(body, out); err != nil {
		return duration, err
	}

	return duration, nil
}
