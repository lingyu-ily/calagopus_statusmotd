package controller

import (
	"context"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/ily-gfs/statusmotd-agent/internal/firewall"
	"github.com/ily-gfs/statusmotd-agent/internal/minecraft"
	"github.com/ily-gfs/statusmotd-agent/internal/model"
	"github.com/ily-gfs/statusmotd-agent/internal/panel"
	containerruntime "github.com/ily-gfs/statusmotd-agent/internal/runtime"
)

type Controller struct {
	panel               *panel.Client
	docker              *containerruntime.Docker
	firewall            *firewall.Manager
	maxAge, poll, probe time.Duration
	healthy             atomic.Bool
}

func New(panelClient *panel.Client, docker *containerruntime.Docker, manager *firewall.Manager, maxAge, poll, probe time.Duration) *Controller {
	return &Controller{panel: panelClient, docker: docker, firewall: manager, maxAge: maxAge, poll: poll, probe: probe}
}
func (c *Controller) Healthy() bool { return c.healthy.Load() }

func choose(server model.Server, runtime model.RuntimeState, settings model.Settings, probe time.Duration) (model.StatusSettings, bool) {
	pick := func(status model.StatusSettings) (model.StatusSettings, bool) { return status, status.Enabled }
	switch server.PanelState {
	case "suspended":
		return pick(settings.Suspended)
	case "installing":
		return pick(settings.Installing)
	case "offline":
		return pick(settings.Offline)
	}
	if runtime.Stopping {
		return pick(settings.Stopping)
	}
	if !runtime.Running {
		return pick(settings.Offline)
	}
	for _, target := range runtime.Targets {
		if minecraft.Probe(target, probe) {
			return model.StatusSettings{}, false
		}
	}
	return pick(settings.Starting)
}

func (c *Controller) reconcile(ctx context.Context, snapshot *model.Snapshot) error {
	runtimes, err := c.docker.Snapshot(ctx)
	if err != nil {
		c.firewall.Disable(context.Background())
		c.healthy.Store(false)
		return err
	}
	endpoints := []firewall.Endpoint{}
	for _, server := range snapshot.Servers {
		status, intercept := choose(server, runtimes[server.UUID], snapshot.Settings, c.probe)
		if !intercept {
			continue
		}
		for _, allocation := range server.Allocations {
			endpoints = append(endpoints, firewall.Endpoint{IP: allocation.IP, Port: allocation.Port, Status: status, Favicon: snapshot.FaviconDataURI})
		}
	}
	if err := c.firewall.Reconcile(ctx, endpoints); err != nil {
		c.firewall.Disable(context.Background())
		c.healthy.Store(false)
		return err
	}
	c.healthy.Store(true)
	return nil
}

func (c *Controller) Run(ctx context.Context) error {
	ticker := time.NewTicker(c.poll)
	defer ticker.Stop()
	events := c.docker.Events(ctx)
	for {
		snapshot, _, err := c.panel.Refresh(ctx)
		if err != nil {
			slog.Warn("snapshot refresh failed", "error", err)
		}
		if !c.panel.Fresh(c.maxAge) {
			c.firewall.Disable(context.Background())
			c.healthy.Store(false)
		} else if snapshot != nil {
			if err := c.reconcile(ctx, snapshot); err != nil {
				slog.Error("reconcile failed; fail-open active", "error", err)
			}
		}
		select {
		case <-ctx.Done():
			c.firewall.Disable(context.Background())
			return nil
		case <-ticker.C:
		case _, ok := <-events:
			if !ok {
				events = nil
			} else {
				slog.Debug("Docker event received")
			}
		}
	}
}

func ParseDurations(maxAge, poll, probe string) (time.Duration, time.Duration, time.Duration, error) {
	a, err := time.ParseDuration(maxAge)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("snapshot max age: %w", err)
	}
	p, err := time.ParseDuration(poll)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("poll interval: %w", err)
	}
	r, err := time.ParseDuration(probe)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("probe interval: %w", err)
	}
	return a, p, r, nil
}
