package gno

import (
	"context"
	"encoding/json"
	"fmt"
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
	var out StatusResponse
	err := c.get(ctx, "status", "/status", nil, &out)
	if err == nil && out.Error != nil {
		err = fmt.Errorf("rpc status error %d: %s %s", out.Error.Code, out.Error.Message, out.Error.Data)
	}
	return &out, err
}

func (c *RPCClient) NetInfo(ctx context.Context) (*NetInfoResponse, error) {
	var out NetInfoResponse
	err := c.get(ctx, "net_info", "/net_info", nil, &out)
	if err == nil && out.Error != nil {
		err = fmt.Errorf("rpc net_info error %d: %s %s", out.Error.Code, out.Error.Message, out.Error.Data)
	}
	return &out, err
}

func (c *RPCClient) Validators(ctx context.Context) (*ValidatorsResponse, error) {
	var out ValidatorsResponse
	err := c.get(ctx, "validators", "/validators", nil, &out)
	if err == nil && out.Error != nil {
		err = fmt.Errorf("rpc validators error %d: %s %s", out.Error.Code, out.Error.Message, out.Error.Data)
	}
	return &out, err
}

func (c *RPCClient) Block(ctx context.Context) (*BlockResponse, error) {
	var out BlockResponse
	err := c.get(ctx, "block", "/block", nil, &out)
	if err == nil && out.Error != nil {
		err = fmt.Errorf("rpc block error %d: %s %s", out.Error.Code, out.Error.Message, out.Error.Data)
	}
	return &out, err
}

func (c *RPCClient) Commit(ctx context.Context) (*CommitResponse, error) {
	var out CommitResponse
	err := c.get(ctx, "commit", "/commit", nil, &out)
	if err == nil && out.Error != nil {
		err = fmt.Errorf("rpc commit error %d: %s %s", out.Error.Code, out.Error.Message, out.Error.Data)
	}
	return &out, err
}

func (c *RPCClient) BlockResults(ctx context.Context, height int64) (*BlockResultsResponse, error) {
	var out BlockResultsResponse
	params := url.Values{"height": []string{fmt.Sprintf("%d", height)}}
	err := c.get(ctx, "block_results", "/block_results", params, &out)
	if err == nil && out.Error != nil {
		err = fmt.Errorf("rpc block_results error %d: %s %s", out.Error.Code, out.Error.Message, out.Error.Data)
	}
	return &out, err
}

func (c *RPCClient) get(ctx context.Context, endpointType string, path string, params url.Values, out interface{}) error {
	endpoint := c.baseURL + path
	if len(params) > 0 {
		endpoint += "?" + params.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		c.metrics.RecordRequest(endpointType, 0, err)
		return err
	}

	start := time.Now()
	resp, err := c.http.Do(req)
	duration := time.Since(start)
	if err != nil {
		c.metrics.RecordRequest(endpointType, duration, err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		err = fmt.Errorf("GET %s returned status %d", endpoint, resp.StatusCode)
		c.metrics.RecordRequest(endpointType, duration, err)
		return err
	}

	if err = json.NewDecoder(resp.Body).Decode(out); err != nil {
		c.metrics.RecordRequest(endpointType, duration, err)
		return err
	}

	c.metrics.RecordRequest(endpointType, duration, nil)
	return nil
}
