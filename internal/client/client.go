package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
}

type Monitor struct {
	ID                  int64  `json:"id"`
	FriendlyName        string `json:"friendlyName"`
	TargetURL           string `json:"targetUrl"`
	MonitorType         string `json:"monitorType"`
	IntervalSec         int64  `json:"intervalSec"`
	TimeoutMs           int64  `json:"timeoutMs"`
	HTTPMethod          string `json:"httpMethod"`
	ExpectedStatusCodes string `json:"expectedStatusCodes"`
	CheckSSLErrors      bool   `json:"checkSslErrors"`
	Status              string `json:"status"`
}

type CreateMonitorRequest struct {
	FriendlyName        string `json:"friendlyName"`
	TargetURL           string `json:"targetUrl"`
	MonitorType         string `json:"monitorType"`
	IntervalSec         int64  `json:"intervalSec"`
	TimeoutMs           int64  `json:"timeoutMs,omitempty"`
	HTTPMethod          string `json:"httpMethod,omitempty"`
	ExpectedStatusCodes string `json:"expectedStatusCodes,omitempty"`
	CheckSSLErrors      *bool  `json:"checkSslErrors,omitempty"`
}

type UpdateMonitorRequest struct {
	FriendlyName        *string `json:"friendlyName,omitempty"`
	TargetURL           *string `json:"targetUrl,omitempty"`
	IntervalSec         *int64  `json:"intervalSec,omitempty"`
	TimeoutMs           *int64  `json:"timeoutMs,omitempty"`
	HTTPMethod          *string `json:"httpMethod,omitempty"`
	ExpectedStatusCodes *string `json:"expectedStatusCodes,omitempty"`
	CheckSSLErrors      *bool   `json:"checkSslErrors,omitempty"`
}

func New(baseURL, apiKey string) *Client {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = "https://alertondown.com"
	}
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		APIKey:  strings.TrimSpace(apiKey),
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) do(ctx context.Context, method, path string, reqBody any, out any) (int, error) {
	var bodyReader io.Reader
	if reqBody != nil {
		b, err := json.Marshal(reqBody)
		if err != nil {
			return 0, err
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, bodyReader)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "terraform-provider-alertondown/1.0.0")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, err
	}

	if resp.StatusCode >= 400 {
		var apiErr struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(raw, &apiErr)
		if apiErr.Error != "" {
			return resp.StatusCode, fmt.Errorf("alertondown API %s %s (%d): %s", method, path, resp.StatusCode, apiErr.Error)
		}
		return resp.StatusCode, fmt.Errorf("alertondown API %s %s (%d): %s", method, path, resp.StatusCode, string(raw))
	}

	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return resp.StatusCode, err
		}
	}
	return resp.StatusCode, nil
}

func (c *Client) ListMonitors(ctx context.Context) ([]Monitor, error) {
	var resp struct {
		Monitors []Monitor `json:"monitors"`
	}
	if _, err := c.do(ctx, http.MethodGet, "/api/v1/monitors", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Monitors, nil
}

func (c *Client) GetMonitor(ctx context.Context, id int64) (*Monitor, bool, error) {
	var resp struct {
		Monitor Monitor `json:"monitor"`
	}
	status, err := c.do(ctx, http.MethodGet, fmt.Sprintf("/api/v1/monitors/%d", id), nil, &resp)
	if status == http.StatusNotFound {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return &resp.Monitor, true, nil
}

func (c *Client) CreateMonitor(ctx context.Context, req CreateMonitorRequest) (int64, error) {
	var resp struct {
		ID        int64 `json:"id"`
		MonitorID int64 `json:"monitorId"`
		Monitor   *struct {
			ID int64 `json:"id"`
		} `json:"monitor"`
	}
	if _, err := c.do(ctx, http.MethodPost, "/api/v1/monitors", req, &resp); err != nil {
		return 0, err
	}
	if resp.ID > 0 {
		return resp.ID, nil
	}
	if resp.MonitorID > 0 {
		return resp.MonitorID, nil
	}
	if resp.Monitor != nil && resp.Monitor.ID > 0 {
		return resp.Monitor.ID, nil
	}
	return 0, fmt.Errorf("alertondown API did not return a monitor ID")
}

func (c *Client) UpdateMonitor(ctx context.Context, id int64, req UpdateMonitorRequest) error {
	_, err := c.do(ctx, http.MethodPatch, fmt.Sprintf("/api/v1/monitors/%d", id), req, nil)
	return err
}

func (c *Client) DeleteMonitor(ctx context.Context, id int64) error {
	status, err := c.do(ctx, http.MethodDelete, fmt.Sprintf("/api/v1/monitors/%d", id), nil, nil)
	if status == http.StatusNotFound {
		return nil
	}
	return err
}
