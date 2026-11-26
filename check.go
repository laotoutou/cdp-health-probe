package cdphealth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"time"

	"github.com/gorilla/websocket"
)

// Report records the phases that completed before Check returned.
type Report struct {
	Upgrade time.Duration
	Browser time.Duration
	Tab     time.Duration
	Product string
}

// Error identifies a failed phase without exposing the CDP endpoint.
// Status and Code are set when an HTTP or CDP error response is available.
type Error struct {
	Phase  string
	Status int
	Code   int
	reason string
	cause  error
}

func (e *Error) Error() string {
	switch {
	case e.Status != 0:
		return fmt.Sprintf("%s: %s (HTTP %d)", e.Phase, e.reason, e.Status)
	case e.Code != 0:
		return fmt.Sprintf("%s: %s (CDP %d)", e.Phase, e.reason, e.Code)
	default:
		return fmt.Sprintf("%s: %s", e.Phase, e.reason)
	}
}

func (e *Error) Unwrap() error { return e.cause }

// Check makes a WebSocket connection to endpoint, reads Chromium's version
// and evaluates a constant in a temporary about:blank tab. It takes at most
// 15 seconds, or less if ctx has an earlier deadline. A failed check returns
// the report for completed phases and a redacted error.
func Check(ctx context.Context, endpoint string) (Report, error) {
	var report Report
	u, err := url.Parse(endpoint)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Fragment != "" || (u.Scheme != "ws" && u.Scheme != "wss") {
		return report, &Error{Phase: "endpoint", reason: "expected a browser-level ws or wss URL"}
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	start := time.Now()
	conn, resp, err := websocket.DefaultDialer.DialContext(ctx, endpoint, nil)
	if err != nil {
		failure := &Error{Phase: "upgrade", reason: "WebSocket handshake failed", cause: ctx.Err()}
		if resp != nil {
			failure.Status = resp.StatusCode
			resp.Body.Close()
		}
		return report, failure
	}
	defer conn.Close()
	report.Upgrade = time.Since(start)

	deadline, _ := ctx.Deadline()
	conn.SetReadDeadline(deadline)
	conn.SetWriteDeadline(deadline)
	conn.SetReadLimit(2 << 20)
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	c := client{conn: conn, ctx: ctx}

	start = time.Now()
	var version struct {
		Product string `json:"product"`
	}
	if err := c.call("browser", "Browser.getVersion", "", nil, &version); err != nil {
		return report, err
	}
	if version.Product == "" {
		return report, &Error{Phase: "browser", reason: "missing browser version"}
	}
	report.Browser, report.Product = time.Since(start), version.Product

	start = time.Now()
	if err := c.checkTab(); err != nil {
		return report, err
	}
	report.Tab = time.Since(start)
	return report, nil
}

type client struct {
	conn *websocket.Conn
	ctx  context.Context
	id   int
}

func (c *client) checkTab() error {
	var browserContext struct {
		ID string `json:"browserContextId"`
	}
	if err := c.call("tab", "Target.createBrowserContext", "", map[string]bool{"disposeOnDetach": true}, &browserContext); err != nil {
		return err
	}
	if browserContext.ID == "" {
		return &Error{Phase: "tab", reason: "missing isolated context ID"}
	}
	var tab struct {
		ID string `json:"targetId"`
	}
	if err := c.call("tab", "Target.createTarget", "", map[string]string{"url": "about:blank", "browserContextId": browserContext.ID}, &tab); err != nil {
		return err
	}
	if tab.ID == "" {
		return &Error{Phase: "tab", reason: "missing disposable tab ID"}
	}
	var session struct {
		ID string `json:"sessionId"`
	}
	if err := c.call("tab", "Target.attachToTarget", "", map[string]any{"targetId": tab.ID, "flatten": true}, &session); err != nil {
		return err
	}
	if session.ID == "" {
		return &Error{Phase: "tab", reason: "missing disposable tab session"}
	}
	var evaluation struct {
		Result struct {
			Value int `json:"value"`
		} `json:"result"`
		Exception json.RawMessage `json:"exceptionDetails"`
	}
	if err := c.call("tab", "Runtime.evaluate", session.ID, map[string]any{"expression": "1 + 1", "returnByValue": true}, &evaluation); err != nil {
		return err
	}
	if len(evaluation.Exception) > 0 || evaluation.Result.Value != 2 {
		return &Error{Phase: "tab", reason: "unexpected evaluation result"}
	}
	return nil
}

func (c *client) call(phase, method, session string, params, result any) error {
	c.id++
	req := struct {
		ID      int    `json:"id"`
		Method  string `json:"method"`
		Session string `json:"sessionId,omitempty"`
		Params  any    `json:"params,omitempty"`
	}{c.id, method, session, params}
	if err := c.conn.WriteJSON(req); err != nil {
		return &Error{Phase: phase, reason: method + " request failed", cause: c.ctx.Err()}
	}
	for {
		var resp struct {
			ID     int             `json:"id"`
			Result json.RawMessage `json:"result"`
			Error  *struct {
				Code int `json:"code"`
			} `json:"error"`
		}
		if err := c.conn.ReadJSON(&resp); err != nil {
			return &Error{Phase: phase, reason: method + " response unavailable", cause: c.ctx.Err()}
		}
		if resp.ID != req.ID {
			continue
		}
		if resp.Error != nil {
			return &Error{Phase: phase, reason: method + " rejected", Code: resp.Error.Code}
		}
		if err := json.Unmarshal(resp.Result, result); err != nil {
			return &Error{Phase: phase, reason: method + " returned an invalid result"}
		}
		return nil
	}
}
