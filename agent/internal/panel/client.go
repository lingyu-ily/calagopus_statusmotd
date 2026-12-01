package panel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/ily-gfs/statusmotd-agent/internal/config"
	"github.com/ily-gfs/statusmotd-agent/internal/model"
)

type Client struct {
	endpoint, authorization, etag string
	http                          *http.Client
	snapshot                      *model.Snapshot
	lastSuccess                   time.Time
}

func New(cfg config.Config) *Client {
	return &Client{endpoint: cfg.Wings.Remote + "/api/remote/extensions/ily.gfs.statusmotd/snapshot", authorization: "Bearer " + cfg.Wings.TokenID + "." + cfg.Wings.Token, http: &http.Client{Timeout: 10 * time.Second}}
}

func (c *Client) Refresh(ctx context.Context) (*model.Snapshot, bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.endpoint, nil)
	if err != nil {
		return c.snapshot, false, err
	}
	req.Header.Set("Authorization", c.authorization)
	req.Header.Set("Accept", "application/json")
	if c.etag != "" {
		req.Header.Set("If-None-Match", c.etag)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return c.snapshot, false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotModified {
		c.lastSuccess = time.Now()
		return c.snapshot, false, nil
	}
	if resp.StatusCode != http.StatusOK {
		return c.snapshot, false, fmt.Errorf("snapshot HTTP %d", resp.StatusCode)
	}
	var snapshot model.Snapshot
	if err := json.NewDecoder(resp.Body).Decode(&snapshot); err != nil {
		return c.snapshot, false, fmt.Errorf("decode snapshot: %w", err)
	}
	if snapshot.Version != 1 {
		return c.snapshot, false, errors.New("unsupported snapshot version")
	}
	snapshot.ReceivedAt = time.Now()
	c.snapshot = &snapshot
	c.lastSuccess = snapshot.ReceivedAt
	c.etag = resp.Header.Get("ETag")
	return c.snapshot, true, nil
}

func (c *Client) Fresh(maxAge time.Duration) bool {
	return c.snapshot != nil && time.Since(c.lastSuccess) <= maxAge
}
