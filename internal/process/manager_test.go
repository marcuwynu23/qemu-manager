//go:build windows

package process

import "testing"

func TestManagerStartStop(t *testing.T) {
	m := New()
	args := []string{"-n", "30", "127.0.0.1"}
	if err := m.Start(100, "ping", args, nil); err != nil {
		t.Fatalf("Start: %v", err)
	}
	defer m.Stop(100)
	if !m.Running(100) {
		t.Fatal("Running = false after Start")
	}
	if err := m.Start(100, "ping", args, nil); err == nil {
		t.Fatal("second Start returned nil error")
	}
	if err := m.Stop(100); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if m.Running(100) {
		t.Fatal("Running = true after Stop")
	}
	if err := m.Stop(100); err == nil {
		t.Fatal("Stop of a stopped VM returned nil error")
	}
}

func TestManagerStopAll(t *testing.T) {
	m := New()
	for _, id := range []int{100, 101} {
		if err := m.Start(id, "ping", []string{"-n", "30", "127.0.0.1"}, nil); err != nil {
			t.Fatalf("Start %d: %v", id, err)
		}
	}
	if err := m.StopAll(); err != nil {
		t.Fatalf("StopAll: %v", err)
	}
	for _, id := range []int{100, 101} {
		if m.Running(id) {
			t.Fatalf("VM %d still running after StopAll", id)
		}
	}
}

func TestManagerStopAllWhenEmpty(t *testing.T) {
	if err := New().StopAll(); err != nil {
		t.Fatalf("StopAll on empty manager: %v", err)
	}
}
