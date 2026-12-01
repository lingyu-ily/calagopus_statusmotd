package runtime

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/ily-gfs/statusmotd-agent/internal/model"
)

var uuidPattern = regexp.MustCompile(`(?i)[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

type portBinding struct {
	PublicPort, PrivatePort uint16
	Type                    string
}
type containerSummary struct {
	ID     string
	Names  []string
	Labels map[string]string
	State  string
	Ports  []portBinding
}
type endpoint struct{ IPAddress string }
type inspectResponse struct {
	NetworkSettings *struct{ Networks map[string]*endpoint }
}

type Docker struct {
	http              *http.Client
	mu                sync.Mutex
	previouslyRunning map[string]bool
	stoppedAt         map[string]time.Time
	stopGrace         time.Duration
}

func New(stopGrace time.Duration) (*Docker, error) {
	socket := os.Getenv("STATUSMOTD_DOCKER_SOCKET")
	if socket == "" {
		socket = "/var/run/docker.sock"
	}
	transport := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{Timeout: 3 * time.Second}).DialContext(ctx, "unix", socket)
	}}
	return &Docker{http: &http.Client{Transport: transport, Timeout: 10 * time.Second}, previouslyRunning: map[string]bool{}, stoppedAt: map[string]time.Time{}, stopGrace: stopGrace}, nil
}

func serverUUID(names []string) string {
	for _, name := range names {
		name = strings.TrimPrefix(name, "/")
		if match := uuidPattern.FindString(name); match != "" {
			return strings.ToLower(match)
		}
	}
	return ""
}

func (d *Docker) get(ctx context.Context, path string, output any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://docker"+path, nil)
	if err != nil {
		return err
	}
	resp, err := d.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Docker API %s returned %d", path, resp.StatusCode)
	}
	if output != nil {
		return json.NewDecoder(resp.Body).Decode(output)
	}
	return nil
}

func (d *Docker) Snapshot(ctx context.Context) (map[string]model.RuntimeState, error) {
	if err := d.get(ctx, "/_ping", nil); err != nil {
		return nil, fmt.Errorf("Docker socket unavailable: %w", err)
	}
	var containers []containerSummary
	if err := d.get(ctx, "/containers/json?all=1", &containers); err != nil {
		return nil, err
	}
	now := time.Now()
	result := map[string]model.RuntimeState{}
	currentlyRunning := map[string]bool{}
	for _, item := range containers {
		if item.Labels["ContainerType"] != "server_process" {
			continue
		}
		uuid := serverUUID(item.Names)
		if uuid == "" {
			continue
		}
		state := model.RuntimeState{Running: item.State == "running", Targets: map[uint16]string{}}
		if state.Running {
			currentlyRunning[uuid] = true
			var inspect inspectResponse
			if d.get(ctx, "/containers/"+item.ID+"/json", &inspect) == nil && inspect.NetworkSettings != nil {
				ip := ""
				for _, network := range inspect.NetworkSettings.Networks {
					if network != nil && network.IPAddress != "" {
						ip = network.IPAddress
						break
					}
				}
				if ip != "" {
					for _, port := range item.Ports {
						if port.Type == "tcp" && port.PublicPort > 0 && port.PrivatePort > 0 {
							state.Targets[port.PublicPort] = fmt.Sprintf("%s:%d", ip, port.PrivatePort)
						}
					}
				}
			}
		}
		result[uuid] = state
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for uuid := range d.previouslyRunning {
		if !currentlyRunning[uuid] {
			d.stoppedAt[uuid] = now
		}
	}
	for uuid, stopped := range d.stoppedAt {
		if now.Sub(stopped) <= d.stopGrace {
			state := result[uuid]
			state.Stopping = true
			if state.Targets == nil {
				state.Targets = map[uint16]string{}
			}
			result[uuid] = state
		} else {
			delete(d.stoppedAt, uuid)
		}
	}
	d.previouslyRunning = currentlyRunning
	return result, nil
}

func (d *Docker) Events(ctx context.Context) <-chan struct{} {
	wake := make(chan struct{}, 1)
	go func() {
		defer close(wake)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://docker/events?filters=%7B%22type%22%3A%5B%22container%22%5D%7D", nil)
		if err != nil {
			return
		}
		resp, err := d.http.Do(req)
		if err != nil {
			return
		}
		defer resp.Body.Close()
		decoder := json.NewDecoder(resp.Body)
		for {
			var event map[string]any
			if decoder.Decode(&event) != nil {
				return
			}
			select {
			case wake <- struct{}{}:
			default:
			}
		}
	}()
	return wake
}

func (d *Docker) Close() error { d.http.CloseIdleConnections(); return nil }
