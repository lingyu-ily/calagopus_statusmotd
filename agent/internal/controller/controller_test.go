package controller

import (
	"testing"
	"time"

	"github.com/ily-gfs/statusmotd-agent/internal/model"
)

func enabled(name string) model.StatusSettings {
	return model.StatusSettings{Enabled: true, DisplayedVersion: name}
}

func TestStatePriority(t *testing.T) {
	settings := model.Settings{Installing: enabled("installing"), Starting: enabled("starting"), Stopping: enabled("stopping"), Offline: enabled("offline"), Suspended: enabled("suspended")}
	status, _ := choose(model.Server{PanelState: "suspended"}, model.RuntimeState{Running: true, Stopping: true}, settings, time.Millisecond)
	if status.DisplayedVersion != "suspended" {
		t.Fatal(status.DisplayedVersion)
	}
	status, _ = choose(model.Server{PanelState: "installing"}, model.RuntimeState{}, settings, time.Millisecond)
	if status.DisplayedVersion != "installing" {
		t.Fatal(status.DisplayedVersion)
	}
	status, _ = choose(model.Server{PanelState: "runtime"}, model.RuntimeState{Stopping: true}, settings, time.Millisecond)
	if status.DisplayedVersion != "stopping" {
		t.Fatal(status.DisplayedVersion)
	}
	status, _ = choose(model.Server{PanelState: "runtime"}, model.RuntimeState{}, settings, time.Millisecond)
	if status.DisplayedVersion != "offline" {
		t.Fatal(status.DisplayedVersion)
	}
}
