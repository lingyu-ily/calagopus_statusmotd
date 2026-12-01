package firewall

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ily-gfs/statusmotd-agent/internal/model"
)

type fakeRunner struct{ calls []string }

func (f *fakeRunner) Run(_ context.Context, args ...string) error {
	call := strings.Join(args, " ")
	f.calls = append(f.calls, call)
	if strings.Contains(call, " -C ") || strings.HasSuffix(call, " -X "+Chain) || strings.Contains(call, " -D ") {
		return errors.New("not found")
	}
	return nil
}

func TestDedicatedChainAndRuleGeneration(t *testing.T) {
	runner := &fakeRunner{}
	manager := NewWithRunner(runner)
	defer manager.Disable(context.Background())
	err := manager.Reconcile(context.Background(), []Endpoint{{IP: "192.0.2.10", Port: 25565, Status: model.StatusSettings{Enabled: true, DisplayedVersion: "Offline"}}})
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(runner.calls, "\n")
	if !strings.Contains(joined, "-A "+Chain+" -p tcp -d 192.0.2.10 --dport 25565 -j REDIRECT") {
		t.Fatalf("missing isolated rule:\n%s", joined)
	}
}
