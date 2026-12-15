package process

import (
	"fmt"
	"io"
	"os/exec"
	"sync"
)

// Manager tracks running QEMU processes by VM ID.
type Manager struct {
	mu     sync.Mutex
	cmds   map[int]*exec.Cmd
	OnExit func(id int, err error)
}

// New creates a process manager.
func New() *Manager {
	return &Manager{cmds: make(map[int]*exec.Cmd)}
}

// Start launches an executable with structured arguments. Process
// stderr is written to stderrWriter when provided (stdout is discarded),
// so QEMU startup failures are captured instead of lost.
func (m *Manager) Start(id int, executable string, args []string, stderrWriter io.Writer) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.cmds[id]; ok {
		return fmt.Errorf("VM %d is already running", id)
	}
	cmd := exec.Command(executable, args...)
	cmd.Stdout = io.Discard
	if stderrWriter != nil {
		cmd.Stderr = stderrWriter
	} else {
		cmd.Stderr = io.Discard
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start VM %d: %w", id, err)
	}
	m.cmds[id] = cmd
	go func() {
		err := cmd.Wait()
		m.mu.Lock()
		delete(m.cmds, id)
		m.mu.Unlock()
		if m.OnExit != nil {
			m.OnExit(id, err)
		}
	}()
	return nil
}

// Stop terminates the process for id.
func (m *Manager) Stop(id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cmd, ok := m.cmds[id]
	if !ok {
		return fmt.Errorf("VM %d is not running", id)
	}
	err := cmd.Process.Kill()
	delete(m.cmds, id)
	return err
}

// Running reports whether id has a live process.
func (m *Manager) Running(id int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.cmds[id]
	return ok
}

// StopAll terminates every tracked process.
func (m *Manager) StopAll() error {
	m.mu.Lock()
	cmds := make(map[int]*exec.Cmd, len(m.cmds))
	for id, cmd := range m.cmds {
		cmds[id] = cmd
	}
	m.cmds = make(map[int]*exec.Cmd)
	m.mu.Unlock()

	var firstErr error
	for _, cmd := range cmds {
		if err := cmd.Process.Kill(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}
