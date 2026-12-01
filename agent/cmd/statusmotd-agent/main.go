package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ily-gfs/statusmotd-agent/internal/config"
	"github.com/ily-gfs/statusmotd-agent/internal/controller"
	"github.com/ily-gfs/statusmotd-agent/internal/firewall"
	"github.com/ily-gfs/statusmotd-agent/internal/panel"
	containerruntime "github.com/ily-gfs/statusmotd-agent/internal/runtime"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "cleanup":
			firewall.New().Disable(context.Background())
			return
		case "healthcheck":
			if err := healthcheck(); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			return
		}
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	cfg, err := config.Load()
	if err != nil {
		fatal(err)
	}
	maxAge, poll, probe, err := controller.ParseDurations(cfg.SnapshotMaxAge, cfg.PollInterval, cfg.ProbeInterval)
	if err != nil {
		fatal(err)
	}
	stopGrace, err := time.ParseDuration(cfg.StopGrace)
	if err != nil {
		fatal(fmt.Errorf("stop grace: %w", err))
	}
	docker, err := containerruntime.New(stopGrace)
	if err != nil {
		fatal(err)
	}
	defer docker.Close()
	manager := firewall.New()
	service := controller.New(panel.New(cfg), docker, manager, maxAge, poll, probe)
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	server := &http.Server{Addr: cfg.HealthAddress, Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if !service.Healthy() {
			http.Error(w, "not ready", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}), ReadHeaderTimeout: 2 * time.Second}
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("health server failed", "error", err)
			cancel()
		}
	}()
	slog.Info("Status MOTD agent started", "node_uuid", cfg.Wings.UUID, "panel", cfg.Wings.Remote)
	if err := service.Run(ctx); err != nil {
		manager.Disable(context.Background())
		fatal(err)
	}
	shutdown, stop := context.WithTimeout(context.Background(), 3*time.Second)
	defer stop()
	_ = server.Shutdown(shutdown)
}

func healthcheck() error {
	client := http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://127.0.0.1:9088/")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("health status %d", resp.StatusCode)
	}
	return nil
}
func fatal(err error) { slog.Error("fatal", "error", err); os.Exit(1) }
