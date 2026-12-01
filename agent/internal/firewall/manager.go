package firewall

import (
	"context"
	"fmt"
	"net"
	"os/exec"
	"sort"
	"strings"
	"sync"

	"github.com/ily-gfs/statusmotd-agent/internal/minecraft"
	"github.com/ily-gfs/statusmotd-agent/internal/model"
)

const Chain = "ILYGFS_STATUSMOTD"

type Endpoint struct {
	IP      string
	Port    uint16
	Status  model.StatusSettings
	Favicon string
}
type Runner interface {
	Run(context.Context, ...string) error
}
type execRunner struct{}

func (execRunner) Run(ctx context.Context, args ...string) error {
	output, err := exec.CommandContext(ctx, "iptables", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("iptables %s: %w (%s)", strings.Join(args, " "), err, strings.TrimSpace(string(output)))
	}
	return nil
}

type Manager struct {
	runner    Runner
	mu        sync.Mutex
	listeners []net.Listener
	signature string
}

func New() *Manager                   { return &Manager{runner: execRunner{}} }
func NewWithRunner(r Runner) *Manager { return &Manager{runner: r} }

func signature(endpoints []Endpoint) string {
	parts := make([]string, 0, len(endpoints))
	for _, endpoint := range endpoints {
		parts = append(parts, fmt.Sprintf("%s:%d:%t:%s:%s:%s:%s", endpoint.IP, endpoint.Port, endpoint.Status.Enabled, endpoint.Status.MOTD, endpoint.Status.DisplayedVersion, endpoint.Status.ConnectionMessage, endpoint.Favicon))
	}
	sort.Strings(parts)
	return strings.Join(parts, "|")
}

func (m *Manager) Reconcile(ctx context.Context, endpoints []Endpoint) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	desired := signature(endpoints)
	if desired == m.signature {
		return nil
	}
	m.disableLocked(ctx)
	if len(endpoints) == 0 {
		m.signature = desired
		return nil
	}
	_ = m.runner.Run(ctx, "-t", "nat", "-N", Chain)
	for _, parent := range []string{"PREROUTING", "OUTPUT"} {
		if m.runner.Run(ctx, "-t", "nat", "-C", parent, "-j", Chain) != nil {
			if err := m.runner.Run(ctx, "-t", "nat", "-I", parent, "1", "-j", Chain); err != nil {
				m.disableLocked(ctx)
				return err
			}
		}
	}
	for _, endpoint := range endpoints {
		listener, err := minecraft.Listen("0.0.0.0:0", endpoint.Status, endpoint.Favicon)
		if err != nil {
			m.disableLocked(ctx)
			return err
		}
		m.listeners = append(m.listeners, listener)
		proxyPort := listener.Addr().(*net.TCPAddr).Port
		args := []string{"-t", "nat", "-A", Chain, "-p", "tcp"}
		if parsed := net.ParseIP(endpoint.IP); parsed != nil && parsed.To4() != nil && endpoint.IP != "0.0.0.0" {
			args = append(args, "-d", endpoint.IP)
		}
		args = append(args, "--dport", fmt.Sprint(endpoint.Port), "-j", "REDIRECT", "--to-ports", fmt.Sprint(proxyPort))
		if err := m.runner.Run(ctx, args...); err != nil {
			m.disableLocked(ctx)
			return err
		}
	}
	m.signature = desired
	return nil
}

func (m *Manager) Disable(ctx context.Context) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.disableLocked(ctx)
	m.signature = ""
}
func (m *Manager) disableLocked(ctx context.Context) {
	for _, listener := range m.listeners {
		_ = listener.Close()
	}
	m.listeners = nil
	for _, parent := range []string{"PREROUTING", "OUTPUT"} {
		for m.runner.Run(ctx, "-t", "nat", "-D", parent, "-j", Chain) == nil {
		}
	}
	_ = m.runner.Run(ctx, "-t", "nat", "-F", Chain)
	_ = m.runner.Run(ctx, "-t", "nat", "-X", Chain)
}
