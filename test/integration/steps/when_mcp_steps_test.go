package steps

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"github.com/cucumber/godog"
)

const mcpProtocolVersion = "2025-06-18"

func registerWhenMcpSteps(ctx *godog.ScenarioContext, test *testUtils) {
	ctx.Step(`^I start the MCP server$`, test.iStartTheMcpServer)
	ctx.Step(`^I start the MCP server with args "([^"]*)"$`, test.iStartTheMcpServerWithArgs)
	ctx.Step(`^I list the MCP tools$`, test.iListTheMcpTools)
	ctx.Step(`^I call the MCP tool "([^"]*)"$`, test.iCallTheMcpTool)
	ctx.Step(`^I call the MCP tool "([^"]*)" with arguments:$`, test.iCallTheMcpToolWithArguments)
	ctx.Step(`^I stop the MCP server$`, test.iStopTheMcpServer)
}

func (t *testUtils) iStartTheMcpServer() error {
	return t.iStartTheMcpServerWithArgs("")
}

func (t *testUtils) iStartTheMcpServerWithArgs(args string) error {
	if binaryErr != nil {
		return binaryErr
	}
	if t.mcp != nil {
		return fmt.Errorf("an MCP server is already running in this scenario")
	}
	cmd := exec.Command(binaryPath, append([]string{"mcp"}, strings.Fields(t.expand(args))...)...)
	cmd.Dir = t.filesystem.Root()
	cmd.Env = t.environment(true)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	session := &mcpSession{cmd: cmd, stdin: stdin, lines: make(chan string), stdout: &strings.Builder{}, stderr: &bytes.Buffer{}}
	cmd.Stderr = session.stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	go session.readLines(stdout)
	t.mcp = session
	return t.mcpRequest("initialize", map[string]any{
		"protocolVersion": mcpProtocolVersion,
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "initializr-bdd", "version": "1"},
	}, func() error {
		return session.send(map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"})
	})
}

func (t *testUtils) iListTheMcpTools() error {
	return t.mcpRequest("tools/list", map[string]any{}, nil)
}

func (t *testUtils) iCallTheMcpTool(name string) error {
	return t.mcpRequest("tools/call", map[string]any{"name": name}, nil)
}

func (t *testUtils) iCallTheMcpToolWithArguments(name string, arguments *godog.DocString) error {
	var parsed any
	if err := json.Unmarshal([]byte(t.expand(arguments.Content)), &parsed); err != nil {
		return fmt.Errorf("the arguments are not valid JSON: %w", err)
	}
	return t.mcpRequest("tools/call", map[string]any{"name": name, "arguments": parsed}, nil)
}

func (t *testUtils) iStopTheMcpServer() error {
	if t.mcp == nil {
		return fmt.Errorf("no MCP server is running in this scenario")
	}
	result, err := t.mcp.stop()
	t.mcp = nil
	if err != nil {
		return err
	}
	t.result = result
	return nil
}

func (t *testUtils) mcpRequest(method string, params any, after func() error) error {
	if t.mcp == nil {
		return fmt.Errorf("no MCP server is running in this scenario")
	}
	response, err := t.mcp.request(method, params)
	if err != nil {
		return err
	}
	t.response = response
	if after != nil {
		return after()
	}
	return nil
}
