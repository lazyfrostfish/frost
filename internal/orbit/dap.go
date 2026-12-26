package orbit

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ---- Debug Adapter Protocol client ----
//
// DAPClient speaks the Debug Adapter Protocol: JSON messages framed with a
// Content-Length header over any stream (TCP socket, stdio pipe, net.Pipe in
// tests). It routes responses to the pending request and forwards events to
// OnEvent.

type dapMessage struct {
	Seq        int             `json:"seq"`
	Type       string          `json:"type"`
	RequestSeq int             `json:"request_seq,omitempty"`
	Success    bool            `json:"success,omitempty"`
	Command    string          `json:"command,omitempty"`
	Message    string          `json:"message,omitempty"`
	Event      string          `json:"event,omitempty"`
	Body       json.RawMessage `json:"body,omitempty"`
}

type DAPClient struct {
	conn       io.ReadWriteCloser
	r          *bufio.Reader
	mu         sync.Mutex
	seq        int
	pending    map[int]chan dapMessage
	onEvent    func(event string, body json.RawMessage)
	closed     chan struct{}
	closeOnce  sync.Once
	readErr    error
	requestTTL time.Duration
}

// NewDAPClient wraps conn. Call Start before Request. onEvent may be nil.
func NewDAPClient(conn io.ReadWriteCloser, onEvent func(event string, body json.RawMessage)) *DAPClient {
	return &DAPClient{
		conn: conn, r: bufio.NewReader(conn), pending: map[int]chan dapMessage{},
		onEvent: onEvent, closed: make(chan struct{}), requestTTL: 30 * time.Second,
	}
}

// Start begins reading messages in the background.
func (c *DAPClient) Start() { go c.readLoop() }

func (c *DAPClient) readLoop() {
	defer c.failAll(io.EOF)
	for {
		msg, err := readDAPMessage(c.r)
		if err != nil {
			c.mu.Lock()
			c.readErr = err
			c.mu.Unlock()
			c.failAll(err)
			c.closeOnce.Do(func() { close(c.closed) })
			_ = c.conn.Close()
			return
		}
		switch msg.Type {
		case "response":
			c.mu.Lock()
			ch := c.pending[msg.RequestSeq]
			delete(c.pending, msg.RequestSeq)
			c.mu.Unlock()
			if ch != nil {
				ch <- msg
			}
		case "event":
			if c.onEvent != nil {
				c.onEvent(msg.Event, msg.Body)
			}
		case "request":
			// Adapter-to-client reverse requests (runInTerminal, startDebugging):
			// reply with an error so the adapter does not wait forever.
			_ = c.writeRaw(map[string]any{
				"seq": c.nextSeq(), "type": "response", "request_seq": msg.Seq,
				"success": false, "command": msg.Command, "message": "unsupported by Orbit",
			})
		}
	}
}

func (c *DAPClient) failAll(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for seq, ch := range c.pending {
		delete(c.pending, seq)
		close(ch)
	}
}

func (c *DAPClient) nextSeq() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.seq++
	return c.seq
}

func (c *DAPClient) writeRaw(v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	_, err = fmt.Fprintf(c.conn, "Content-Length: %d\r\n\r\n", len(data))
	if err != nil {
		return err
	}
	_, err = c.conn.Write(data)
	return err
}

// Request sends a command and waits for its response body.
func (c *DAPClient) Request(command string, args any) (json.RawMessage, error) {
	ctx, cancel := context.WithTimeout(context.Background(), c.requestTTL)
	defer cancel()
	return c.RequestCtx(ctx, command, args)
}

func (c *DAPClient) RequestCtx(ctx context.Context, command string, args any) (json.RawMessage, error) {
	c.mu.Lock()
	c.seq++
	seq := c.seq
	ch := make(chan dapMessage, 1)
	c.pending[seq] = ch
	c.mu.Unlock()

	req := map[string]any{"seq": seq, "type": "request", "command": command}
	if args != nil {
		req["arguments"] = args
	}
	if err := c.writeRaw(req); err != nil {
		c.mu.Lock()
		delete(c.pending, seq)
		c.mu.Unlock()
		return nil, err
	}
	select {
	case msg, ok := <-ch:
		if !ok {
			c.mu.Lock()
			err := c.readErr
			c.mu.Unlock()
			if err != nil {
				return nil, fmt.Errorf("dap 连接已关闭: %w", err)
			}
			return nil, fmt.Errorf("dap 连接已关闭")
		}
		if !msg.Success {
			msgText := strings.TrimSpace(msg.Message)
			if msgText == "" {
				msgText = "请求失败"
			}
			return msg.Body, fmt.Errorf("dap %s: %s", command, msgText)
		}
		return msg.Body, nil
	case <-ctx.Done():
		c.mu.Lock()
		delete(c.pending, seq)
		c.mu.Unlock()
		return nil, fmt.Errorf("dap %s 超时: %w", command, ctx.Err())
	case <-c.closed:
		return nil, fmt.Errorf("dap 连接已关闭")
	}
}

// Close closes the underlying stream.
func (c *DAPClient) Close() error {
	c.closeOnce.Do(func() { close(c.closed) })
	return c.conn.Close()
}

func readDAPMessage(r *bufio.Reader) (dapMessage, error) {
	var msg dapMessage
	length := -1
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return msg, err
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		if k, v, ok := strings.Cut(line, ":"); ok && strings.EqualFold(strings.TrimSpace(k), "Content-Length") {
			n, err := strconv.Atoi(strings.TrimSpace(v))
			if err != nil || n < 0 || n > 64<<20 {
				return msg, fmt.Errorf("invalid Content-Length: %q", v)
			}
			length = n
		}
	}
	if length < 0 {
		return msg, fmt.Errorf("missing Content-Length header")
	}
	data := make([]byte, length)
	if _, err := io.ReadFull(r, data); err != nil {
		return msg, err
	}
	if err := json.Unmarshal(data, &msg); err != nil {
		return msg, fmt.Errorf("decode dap message: %w", err)
	}
	return msg, nil
}

// WriteDAPMessage encodes and writes one framed message to w.
func WriteDAPMessage(w io.Writer, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Content-Length: %d\r\n\r\n", len(data)); err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

// ReadDAPMessage reads one framed message from r (exported for tests/adapters).
func ReadDAPMessage(r io.Reader) (map[string]json.RawMessage, error) {
	msg, err := readDAPMessage(bufio.NewReader(r))
	if err != nil {
		return nil, err
	}
	raw, _ := json.Marshal(msg)
	var out map[string]json.RawMessage
	_ = json.Unmarshal(raw, &out)
	return out, nil
}

// ---- typed DAP helpers ----

type DAPCapabilities struct {
	SupportsConfigurationDoneRequest bool `json:"supportsConfigurationDoneRequest"`
	SupportsFunctionBreakpoints      bool `json:"supportsFunctionBreakpoints"`
	SupportsEvaluateForHovers        bool `json:"supportsEvaluateForHovers"`
}

type DAPThread struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type DAPSource struct {
	Name string `json:"name,omitempty"`
	Path string `json:"path,omitempty"`
}

type DAPStackFrame struct {
	ID     int       `json:"id"`
	Name   string    `json:"name"`
	Source DAPSource `json:"source,omitempty"`
	Line   int       `json:"line"`
	Column int       `json:"column"`
}

type DAPScope struct {
	Name               string `json:"name"`
	VariablesReference int    `json:"variablesReference"`
	Expensive          bool   `json:"expensive"`
}

type DAPVariable struct {
	Name               string `json:"name"`
	Value              string `json:"value"`
	Type               string `json:"type,omitempty"`
	VariablesReference int    `json:"variablesReference"`
}

func decodeDAPBody[T any](raw json.RawMessage, err error) (T, error) {
	var out T
	if err != nil {
		return out, err
	}
	if len(raw) > 0 {
		if e := json.Unmarshal(raw, &out); e != nil {
			return out, e
		}
	}
	return out, nil
}

func (c *DAPClient) Initialize(adapterID string) (DAPCapabilities, error) {
	args := map[string]any{
		"clientID": "orbit", "clientName": "Orbit", "adapterID": adapterID,
		"linesStartAt1": true, "columnsStartAt1": true, "pathFormat": "path",
	}
	var res struct {
		Capabilities DAPCapabilities `json:"capabilities"`
	}
	raw, err := c.Request("initialize", args)
	raw = rawBody(raw)
	if err != nil {
		return res.Capabilities, err
	}
	_ = json.Unmarshal(raw, &res)
	return res.Capabilities, nil
}

// rawBody strips the outer response shape used by some adapters.
func rawBody(raw json.RawMessage) json.RawMessage { return raw }

func (c *DAPClient) Launch(args map[string]any) error {
	_, err := c.Request("launch", args)
	return err
}

func (c *DAPClient) SetBreakpoints(file string, lines []int) ([]int, error) {
	bps := make([]map[string]any, 0, len(lines))
	for _, ln := range lines {
		bps = append(bps, map[string]any{"line": ln})
	}
	raw, err := c.Request("setBreakpoints", map[string]any{
		"source":      map[string]any{"path": file},
		"breakpoints": bps,
		"lines":       lines,
	})
	if err != nil {
		return nil, err
	}
	var res struct {
		Breakpoints []struct {
			Line int `json:"line"`
		} `json:"breakpoints"`
	}
	_ = json.Unmarshal(raw, &res)
	out := make([]int, 0, len(res.Breakpoints))
	for _, bp := range res.Breakpoints {
		if bp.Line > 0 {
			out = append(out, bp.Line)
		}
	}
	return out, nil
}

func (c *DAPClient) ConfigurationDone() error {
	_, err := c.Request("configurationDone", nil)
	return err
}

func (c *DAPClient) Continue(threadID int) error {
	_, err := c.Request("continue", map[string]any{"threadId": threadID})
	return err
}

func (c *DAPClient) Next(threadID int) error {
	_, err := c.Request("next", map[string]any{"threadId": threadID})
	return err
}

func (c *DAPClient) StepIn(threadID int) error {
	_, err := c.Request("stepIn", map[string]any{"threadId": threadID})
	return err
}

func (c *DAPClient) StepOut(threadID int) error {
	_, err := c.Request("stepOut", map[string]any{"threadId": threadID})
	return err
}

func (c *DAPClient) Pause(threadID int) error {
	_, err := c.Request("pause", map[string]any{"threadId": threadID})
	return err
}

func (c *DAPClient) Disconnect(terminate bool) error {
	_, err := c.Request("disconnect", map[string]any{"terminateDebuggee": terminate})
	return err
}

func (c *DAPClient) Threads() ([]DAPThread, error) {
	var res struct {
		Threads []DAPThread `json:"threads"`
	}
	raw, err := c.Request("threads", nil)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(raw, &res)
	return res.Threads, nil
}

func (c *DAPClient) StackTrace(threadID int) ([]DAPStackFrame, error) {
	var res struct {
		StackFrames []DAPStackFrame `json:"stackFrames"`
	}
	raw, err := c.Request("stackTrace", map[string]any{"threadId": threadID, "startFrame": 0, "levels": 20})
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(raw, &res)
	return res.StackFrames, nil
}

func (c *DAPClient) Scopes(frameID int) ([]DAPScope, error) {
	var res struct {
		Scopes []DAPScope `json:"scopes"`
	}
	raw, err := c.Request("scopes", map[string]any{"frameId": frameID})
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(raw, &res)
	return res.Scopes, nil
}

func (c *DAPClient) Variables(reference int) ([]DAPVariable, error) {
	var res struct {
		Variables []DAPVariable `json:"variables"`
	}
	raw, err := c.Request("variables", map[string]any{"variablesReference": reference})
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(raw, &res)
	return res.Variables, nil
}
