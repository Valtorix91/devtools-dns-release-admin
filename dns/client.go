package dns

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	baseURL string
	key     string
	http    *http.Client
	sleep   func(time.Duration)
}

type Envelope struct {
	OK       bool            `json:"ok"`
	Data     json.RawMessage `json:"data"`
	Error    json.RawMessage `json:"error"`
	Metadata json.RawMessage `json:"metadata"`
}

type APIError struct {
	Code       string
	Detail     json.RawMessage
	StatusCode int
}

func (e *APIError) Error() string { return fmt.Sprintf("infrai %s (HTTP %d)", e.Code, e.StatusCode) }

func NewClient(httpClient *http.Client) (*Client, error) {
	key := os.Getenv("INFRAI_API_KEY")
	if key == "" {
		return nil, errors.New("INFRAI_API_KEY is required")
	}
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &Client{baseURL: "https://api.infrai.cc", key: key, http: httpClient, sleep: time.Sleep}, nil
}

type Domain struct {
	Domain string `json:"domain"`
}

type Record struct {
	ZoneID     string `json:"zone_id"`
	RecordType string `json:"record_type"`
	Name       string `json:"name"`
	Content    string `json:"content"`
	TTL        int    `json:"ttl,omitempty"`
	Priority   int    `json:"priority,omitempty"`
	Proxied    bool   `json:"proxied,omitempty"`
	RecordID   string `json:"record_id,omitempty"`
	Metadata   any    `json:"metadata,omitempty"`
}

func (c *Client) DomainGet(ctx context.Context, domain string) (json.RawMessage, error) {
	var out json.RawMessage
	query := url.Values{"domain": {domain}}
	err := c.do(ctx, http.MethodGet, "/v1/dns/domain/get?"+query.Encode(), nil, &out)
	return out, err
}

func (c *Client) RecordUpsert(ctx context.Context, record Record) (json.RawMessage, error) {
	// dns.record.upsert is the idempotent release write.
	var out json.RawMessage
	err := c.do(ctx, http.MethodPut, "/v1/dns/record/upsert", record, &out)
	return out, err
}

func (c *Client) RecordList(ctx context.Context, zoneID string) (json.RawMessage, error) {
	var out json.RawMessage
	query := url.Values{"zone_id": {zoneID}}
	err := c.do(ctx, http.MethodGet, "/v1/dns/record/list?"+query.Encode(), nil, &out)
	return out, err
}

func (c *Client) do(ctx context.Context, method, path string, body any, data *json.RawMessage) error {
	var payload []byte
	var err error
	if body != nil {
		payload, err = json.Marshal(body)
		if err != nil {
			return err
		}
	}
	for attempt := 0; attempt < 4; attempt++ {
		req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, strings.NewReader(string(payload)))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+c.key)
		req.Header.Set("Accept", "application/json")
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := c.http.Do(req)
		if err != nil {
			return err
		}
		bytes, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return readErr
		}
		var env Envelope
		if err := json.Unmarshal(bytes, &env); err != nil {
			return fmt.Errorf("decode envelope: %w", err)
		}
		if !env.OK {
			var detail struct {
				Code string `json:"code"`
			}
			_ = json.Unmarshal(env.Error, &detail)
			return &APIError{Code: detail.Code, Detail: env.Error, StatusCode: resp.StatusCode}
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			delay := time.Duration(1<<attempt) * 100 * time.Millisecond
			if value := resp.Header.Get("Retry-After"); value != "" {
				if seconds, parseErr := strconv.Atoi(value); parseErr == nil {
					delay = time.Duration(seconds) * time.Second
				}
			}
			c.sleep(delay)
			continue
		}
		if resp.StatusCode >= 500 {
			return fmt.Errorf("remote service returned HTTP %d", resp.StatusCode)
		}
		if data != nil {
			*data = env.Data
		}
		return nil
	}
	return errors.New("rate limit retry budget exhausted")
}
