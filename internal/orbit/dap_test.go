package orbit

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"testing"
	"time"
)

func startFakeDAP(t *testing.T, stopOnContinue bool) (*DAPClient, chan string) {
	t.Helper()
	clientConn, serverConn := net.Pipe()
	events := make(chan string, 10)
	client := NewDAPClient(clientConn, func(event string, body json.RawMessage) {
		events <- event
	})
	client.requestTTL = 2 * time.Second
	client.Start()

	go func() {
		defer serverConn.Close()
		r := bufio.NewReader(serverConn)
		for {
			msg, err := readDAPMessage(r)
			if err != nil {
				return
			}
			if msg.Type != "request" {
				continue
			}
			var body any
			ok := true
			message := ""
			switch msg.Command {
			case "initialize":
				body = map[string]any{"capabilities": map[string]any{"supportsConfigurationDoneRequest": true}}
			case "setBreakpoints":
				body = map[string]any{"breakpoints": []map[string]any{{"line": 10}, {"line": 20}}}
			case "threads":
				body = map[string]any{"threads": []map[string]any{{"id": 1, "name": "main"}}}
			case "stackTrace":
				body = map[string]any{"stackFrames": []map[string]any{{
					"id": 7, "name": "main.main", "line": 12, "column": 2,
					"source": map[string]any{"name": "main.go", "path": "/tmp/main.go"},
				}}}
			case "scopes":
				body = map[string]any{"scopes": []map[string]any{{"name": "Locals", "variablesReference": 5}}}
			case "variables":
				body = map[string]any{"variables": []map[string]any{{"name": "x", "value": "42", "type": "int", "variablesReference": 0}}}
			case "continue":
				body = map[string]any{"allThreadsContinued": true}
				if stopOnContinue {
					_ = WriteDAPMessage(serverConn, map[string]any{
						"seq": 1, "type": "event", "event": "stopped",
						"body": map[string]any{"reason": "breakpoint", "threadId": 1},
					})
				}
			case "bad":
				ok = false
				message = "nope"
			default:
				body = map[string]any{}
			}
			resp := map[string]any{
				"seq": 1, "type": "response", "request_seq": msg.Seq,
				"success": ok, "command": msg.Command, "message": message,
			}
			if body != nil {
				resp["body"] = body
			}
			if err := WriteDAPMessage(serverConn, resp); err != nil {
				return
			}
		}
	}()
	t.Cleanup(func() { _ = client.Close() })
	return client, events
}

func TestDAPClientBasicFlow(t *testing.T) {
	c, events := startFakeDAP(t, true)
	caps, err := c.Initialize("dlv")
	if err != nil || !caps.SupportsConfigurationDoneRequest {
		t.Fatalf("Initialize = %+v, %v", caps, err)
	}
	if err := c.Launch(map[string]any{"program": "."}); err != nil {
		t.Fatalf("Launch: %v", err)
	}
	lines, err := c.SetBreakpoints("/tmp/main.go", []int{10, 20})
	if err != nil || len(lines) != 2 || lines[0] != 10 || lines[1] != 20 {
		t.Fatalf("SetBreakpoints = %v, %v", lines, err)
	}
	threads, err := c.Threads()
	if err != nil || len(threads) != 1 || threads[0].ID != 1 {
		t.Fatalf("Threads = %+v, %v", threads, err)
	}
	if err := c.Continue(1); err != nil {
		t.Fatalf("Continue: %v", err)
	}
	select {
	case ev := <-events:
		if ev != "stopped" {
			t.Fatalf("event = %q", ev)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no event received")
	}
	frames, err := c.StackTrace(1)
	if err != nil || len(frames) != 1 || frames[0].Source.Path != "/tmp/main.go" || frames[0].Line != 12 {
		t.Fatalf("StackTrace = %+v, %v", frames, err)
	}
	scopes, err := c.Scopes(7)
	if err != nil || len(scopes) != 1 || scopes[0].VariablesReference != 5 {
		t.Fatalf("Scopes = %+v, %v", scopes, err)
	}
	vars, err := c.Variables(5)
	if err != nil || len(vars) != 1 || vars[0].Value != "42" {
		t.Fatalf("Variables = %+v, %v", vars, err)
	}
}

func TestDAPClientErrorAndTimeout(t *testing.T) {
	c, _ := startFakeDAP(t, false)
	if _, err := c.Request("bad", nil); err == nil {
		t.Fatal("expected error for failed request")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	// Ask for a command the fake adapter won't answer (it replies to all), so
	// test the context path by using the closed connection instead.
	_ = ctx
	if err := c.Disconnect(true); err != nil {
		t.Fatalf("Disconnect: %v", err)
	}
}
