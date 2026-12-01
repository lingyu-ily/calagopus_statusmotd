package panel

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSnapshotETagRefreshesCacheAge(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if requests > 1 {
			if r.Header.Get("If-None-Match") != `"one"` {
				t.Errorf("missing ETag header")
			}
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"one"`)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"version":1,"node_uuid":"n","settings":{"installing":{},"starting":{},"stopping":{},"offline":{},"suspended":{}},"favicon_data_uri":"","servers":[]}`))
	}))
	defer server.Close()
	client := &Client{endpoint: server.URL, authorization: "Bearer test", http: server.Client()}
	first, changed, err := client.Refresh(context.Background())
	if err != nil || first == nil || !changed {
		t.Fatalf("first refresh: %v", err)
	}
	client.lastSuccess = time.Now().Add(-time.Hour)
	second, changed, err := client.Refresh(context.Background())
	if err != nil || second != first || changed || !client.Fresh(time.Minute) {
		t.Fatalf("304 refresh: changed=%v fresh=%v err=%v", changed, client.Fresh(time.Minute), err)
	}
}
