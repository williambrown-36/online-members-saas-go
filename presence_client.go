package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"
)

type envelope struct {
	OK    bool            `json:"ok"`
	Data  json.RawMessage `json:"data"`
	Error *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

type presenceResponse struct {
	Members    []map[string]any `json:"members"`
	NextCursor *string          `json:"next_cursor"`
}
type PresenceClient struct {
	base, key string
	http      *http.Client
}

func NewPresenceClient() *PresenceClient {
	return &PresenceClient{base: "https://api.infrai.cc", key: os.Getenv("INFRAI_API_KEY"), http: &http.Client{Timeout: 10 * time.Second}}
}

func (c *PresenceClient) call(method, path string, body any, out any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	for attempt := 0; attempt < 3; attempt++ {
		req, err := http.NewRequest(method, c.base+path, bytes.NewReader(b))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+c.key)
		req.Header.Set("Content-Type", "application/json")
		res, err := c.http.Do(req)
		if err != nil {
			return err
		}
		raw, readErr := io.ReadAll(res.Body)
		res.Body.Close()
		if readErr != nil {
			return readErr
		}
		var env envelope
		if err := json.Unmarshal(raw, &env); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
		if res.StatusCode == http.StatusTooManyRequests {
			wait := time.Duration(1<<attempt) * time.Second
			if v, e := strconv.Atoi(res.Header.Get("Retry-After")); e == nil {
				wait = time.Duration(v) * time.Second
			}
			time.Sleep(wait)
			continue
		}
		if !env.OK {
			if env.Error == nil {
				return fmt.Errorf("infrai request rejected")
			}
			return fmt.Errorf("%s: %s", env.Error.Code, env.Error.Message)
		}
		if res.StatusCode >= 500 {
			return fmt.Errorf("upstream status %d", res.StatusCode)
		}
		if out != nil {
			return json.Unmarshal(env.Data, out)
		}
		return nil
	}
	return fmt.Errorf("rate limit retries exhausted")
}

func (c *PresenceClient) CreateChannel(channel string) error {
	return c.call("POST", "/v1/realtime/channel/create", map[string]any{"channel": channel, "type": "presence", "vendor": "pusher"}, nil)
}
func (c *PresenceClient) Publish(channel, event, account string, data any) error {
	return c.call("POST", "/v1/realtime/publish", map[string]any{"channel": channel, "event": event, "data": data, "account_id": account}, nil)
}
func (c *PresenceClient) Presence(channel string) ([]map[string]any, error) {
	var v presenceResponse
	err := c.call("GET", "/v1/realtime/presence/get/"+channel, map[string]any{}, &v)
	return v.Members, err
}

// The capability used by this example is infrai.realtime.presence.get.
