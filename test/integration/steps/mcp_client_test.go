package steps

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"
)

const (
	mcpResponseTimeout = 60 * time.Second
	mcpStopTimeout     = 30 * time.Second
)

type mcpSession struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	lines  chan string
	stdout *strings.Builder
	stderr *bytes.Buffer
	nextID int
}

type mcpMessage struct {
	ID json.RawMessage `json:"id"`
}

func startMcpSession(cmd *exec.Cmd) (*mcpSession, error) {
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	session := &mcpSession{cmd: cmd, stdin: stdin, lines: make(chan string), stdout: &strings.Builder{}, stderr: &bytes.Buffer{}}
	cmd.Stderr = session.stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	go session.readLines(stdout)
	return session, nil
}

func (m *mcpSession) readLines(stdout io.Reader) {
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 0, 1024*1024), 64*1024*1024)
	for scanner.Scan() {
		m.lines <- scanner.Text()
	}
	close(m.lines)
}

func (m *mcpSession) request(method string, params any) (string, error) {
	m.nextID++
	id := m.nextID
	if err := m.send(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params}); err != nil {
		return "", err
	}
	timeout := time.After(mcpResponseTimeout)
	for {
		select {
		case line, open := <-m.lines:
			if !open {
				return "", fmt.Errorf("the MCP server closed stdout before answering %q\nstderr:\n%s", method, m.stderr.String())
			}
			m.stdout.WriteString(line + "\n")
			var message mcpMessage
			if json.Unmarshal([]byte(line), &message) == nil && string(message.ID) == fmt.Sprint(id) {
				return line, nil
			}
		case <-timeout:
			return "", fmt.Errorf("no MCP response to %q within %s", method, mcpResponseTimeout)
		}
	}
}

func (m *mcpSession) notify(method string) error {
	return m.send(map[string]any{"jsonrpc": "2.0", "method": method})
}

func (m *mcpSession) send(message map[string]any) error {
	encoded, err := json.Marshal(message)
	if err != nil {
		return err
	}
	_, err = m.stdin.Write(append(encoded, '\n'))
	return err
}

func (m *mcpSession) stop() (*commandResult, error) {
	_ = m.stdin.Close()
	for line := range m.drain() {
		m.stdout.WriteString(line + "\n")
	}
	done := make(chan error, 1)
	go func() { done <- m.cmd.Wait() }()
	var err error
	select {
	case err = <-done:
	case <-time.After(mcpStopTimeout):
		_ = m.cmd.Process.Kill()
		return nil, fmt.Errorf("the MCP server did not exit within %s after stdin closed", mcpStopTimeout)
	}
	exitCode := 0
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			return nil, err
		}
		exitCode = exitErr.ExitCode()
	}
	return &commandResult{exitCode: exitCode, stdout: m.stdout.String(), stderr: m.stderr.String()}, nil
}

func (m *mcpSession) drain() <-chan string {
	drained := make(chan string)
	go func() {
		defer close(drained)
		timeout := time.After(mcpStopTimeout)
		for {
			select {
			case line, open := <-m.lines:
				if !open {
					return
				}
				drained <- line
			case <-timeout:
				return
			}
		}
	}()
	return drained
}
