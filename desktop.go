package miosa

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// ─── Screenshot ───────────────────────────────────────────────────────────────

// Screenshot captures the current desktop and returns the raw PNG bytes.
func (c *Computer) Screenshot(ctx context.Context) ([]byte, error) {
	return c.ScreenshotWithOptions(ctx, ScreenshotOptions{})
}

// ScreenshotWithOptions captures the desktop in PNG or fast MIT-SHM JPEG format.
func (c *Computer) ScreenshotWithOptions(ctx context.Context, opts ScreenshotOptions) ([]byte, error) {
	params := map[string]string{}
	if opts.Format != "" {
		params["format"] = string(opts.Format)
	}
	if opts.Quality > 0 {
		params["quality"] = strconv.Itoa(opts.Quality)
	}
	path := fmt.Sprintf("/computers/%s/desktop/screenshot", url.PathEscape(c.ID)) + buildQuery(params)
	data, contentType, err := c.client.getRaw(ctx, path)
	if err != nil {
		return nil, err
	}
	_ = contentType
	return data, nil
}

// ActBatch executes 1-25 desktop CUA actions in one round trip (POST /computers/:id/act/batch).
func (c *Computer) ActBatch(ctx context.Context, actions []ActBatchAction, opts *ActBatchOptions) (*ActBatchResult, error) {
	payload := map[string]any{"actions": actions}
	if opts != nil {
		if opts.DelayMS > 0 {
			payload["delay_ms"] = opts.DelayMS
		}
		if opts.Screenshot {
			payload["screenshot"] = true
		}
		if opts.Format != "" {
			payload["format"] = string(opts.Format)
		}
		if opts.Quality > 0 {
			payload["quality"] = opts.Quality
		}
	}
	var out ActBatchResult
	if err := c.client.postJSON(ctx, fmt.Sprintf("/computers/%s/act/batch", url.PathEscape(c.ID)), payload, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ScreenshotBase64 captures a desktop screenshot and returns it as a base64
// string. Convenience for AI agents that pass screenshots to LLMs.
func (c *Computer) ScreenshotBase64(ctx context.Context) (string, error) {
	bytes, err := c.Screenshot(ctx)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(bytes), nil
}

// ─── Mouse ────────────────────────────────────────────────────────────────────

// Click sends a mouse click at (x, y). Button defaults to left.
func (c *Computer) Click(ctx context.Context, x, y int, button ...MouseButton) error {
	input := ClickInput{X: x, Y: y}
	if len(button) > 0 {
		input.Button = button[0]
	}
	return c.desktopPost(ctx, "click", input)
}

// LeftClick is an explicit left-button click. Alias for Click without a
// button override.
func (c *Computer) LeftClick(ctx context.Context, x, y int) error {
	return c.Click(ctx, x, y, ButtonLeft)
}

// DoubleClick sends a double-click at (x, y).
func (c *Computer) DoubleClick(ctx context.Context, x, y int) error {
	return c.desktopPost(ctx, "double-click", DoubleClickInput{X: x, Y: y})
}

// RightClick is a convenience wrapper around Click with ButtonRight.
func (c *Computer) RightClick(ctx context.Context, x, y int) error {
	return c.Click(ctx, x, y, ButtonRight)
}

// Drag moves the mouse from one position to another while holding the button.
func (c *Computer) Drag(ctx context.Context, fromX, fromY, toX, toY int) error {
	return c.desktopPost(ctx, "drag", DragInput{
		FromX: fromX, FromY: fromY,
		ToX: toX, ToY: toY,
	})
}

// Scroll scrolls in the given direction by the given number of clicks.
// Clicks defaults to 3 when zero.
func (c *Computer) Scroll(ctx context.Context, direction ScrollDirection, clicks ...int) error {
	input := ScrollInput{Direction: direction}
	if len(clicks) > 0 && clicks[0] > 0 {
		input.Clicks = clicks[0]
	}
	return c.desktopPost(ctx, "scroll", input)
}

// ScrollAt scrolls at a specific (x, y) position.
func (c *Computer) ScrollAt(ctx context.Context, x, y int, direction ScrollDirection, clicks int) error {
	input := ScrollInput{
		X:         &x,
		Y:         &y,
		Direction: direction,
		Clicks:    clicks,
	}
	return c.desktopPost(ctx, "scroll", input)
}

// ─── Keyboard ────────────────────────────────────────────────────────────────

// Type sends the given text to the focused element.
// Optional delay sets milliseconds between keystrokes (default: API decides).
func (c *Computer) Type(ctx context.Context, text string, delayMs ...int) error {
	input := TypeInput{Text: text}
	if len(delayMs) > 0 && delayMs[0] > 0 {
		input.Delay = delayMs[0]
	}
	return c.desktopPost(ctx, "type", input)
}

// Key sends a single key or key combination, e.g. "Enter", "ctrl+c".
func (c *Computer) Key(ctx context.Context, key string) error {
	return c.desktopPost(ctx, "key", KeyInput{Key: key})
}

// ─── Desktop state ────────────────────────────────────────────────────────────

// Wait pauses execution on the remote computer for the given duration.
// This is a server-side sleep, not a local one.
func (c *Computer) DesktopWait(ctx context.Context, seconds float64) error {
	return c.desktopPost(ctx, "wait", WaitInput{Seconds: seconds})
}

// Windows returns the list of open windows on the desktop.
func (c *Computer) Windows(ctx context.Context) ([]WindowInfo, error) {
	var raw json.RawMessage
	if err := c.client.getJSON(ctx, fmt.Sprintf("/computers/%s/desktop/windows", c.ID), &raw); err != nil {
		return nil, err
	}
	return decodeWindows(raw)
}

// Cursor returns the current cursor position.
func (c *Computer) Cursor(ctx context.Context) (*CursorInfo, error) {
	var out CursorInfo
	if err := c.client.getJSON(ctx, fmt.Sprintf("/computers/%s/desktop/cursor", c.ID), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// FocusWindow brings the given window to the foreground.
func (c *Computer) FocusWindow(ctx context.Context, windowID string) error {
	return c.desktopPost(ctx, "window/focus", WindowFocusInput{WindowID: windowID})
}

// Launch opens an application by name.
func (c *Computer) Launch(ctx context.Context, appName string) error {
	return c.desktopPost(ctx, "launch", LaunchInput{App: appName, AppName: appName})
}

// ─── Internal helper ─────────────────────────────────────────────────────────

// desktopPost is a convenience wrapper for POST /computers/{id}/desktop/{action}.
func (c *Computer) desktopPost(ctx context.Context, action string, body interface{}) error {
	_, err := c.desktopDo(ctx, action, body)
	return err
}

// desktopDo posts a desktop action and reports how the agent answered.
func (c *Computer) desktopDo(ctx context.Context, action string, body interface{}) (*DesktopActionResult, error) {
	var out DesktopActionResult
	path := fmt.Sprintf("/computers/%s/desktop/%s", url.PathEscape(c.ID), action)
	if err := c.client.postJSON(ctx, path, body, &out); err != nil {
		return nil, err
	}
	if !out.OK() {
		msg := out.Error
		if msg == "" {
			msg = out.Message
		}
		return &out, fmt.Errorf("desktop action %q failed: %s", action, msg)
	}
	return &out, nil
}

// decodeWindows reads the window list in any shape the agent has used:
// {"windows": [...]}, {"data": [...]} or a bare array.
func decodeWindows(raw json.RawMessage) ([]WindowInfo, error) {
	var list []WindowInfo
	if err := json.Unmarshal(raw, &list); err == nil {
		return list, nil
	}
	var wrapped struct {
		Windows []WindowInfo `json:"windows"`
		Data    []WindowInfo `json:"data"`
	}
	if err := json.Unmarshal(raw, &wrapped); err != nil {
		return nil, err
	}
	if wrapped.Windows != nil {
		return wrapped.Windows, nil
	}
	return wrapped.Data, nil
}

// Record captures a short MP4 recording of a SOMA desktop via voxl.
func (c *Computer) Record(ctx context.Context, seconds float64) ([]byte, error) {
	path := fmt.Sprintf("/computers/%s/desktop/record", url.PathEscape(c.ID))
	if seconds > 0 {
		path = fmt.Sprintf("%s?seconds=%g", path, seconds)
	}
	data, _, err := c.client.getRaw(ctx, path)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// DesktopWaitWithOptions waits for a sleep duration or a SOMA voxl damage event.
func (c *Computer) DesktopWaitWithOptions(ctx context.Context, input WaitInput) (*WaitResult, error) {
	var out WaitResult
	path := fmt.Sprintf("/computers/%s/desktop/wait", url.PathEscape(c.ID))
	if err := c.client.postJSON(ctx, path, input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// WindowState fetches screenshot and accessibility tree in a single round trip.
func (c *Computer) WindowState(ctx context.Context) (map[string]any, error) {
	var env struct {
		Data map[string]any `json:"data"`
	}
	path := fmt.Sprintf("/computers/%s/desktop/window-state", url.PathEscape(c.ID))
	if err := c.client.getJSON(ctx, path, &env); err != nil {
		return nil, err
	}
	return env.Data, nil
}
