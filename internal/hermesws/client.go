package hermesws

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

type Client struct {
	URL      string
	Origin   string
	Mode     string
	Username string
	Password string
}

func New(url, origin, mode, user, pass string) *Client {
	return &Client{URL: url, Origin: origin, Mode: strings.ToLower(strings.TrimSpace(mode)), Username: user, Password: pass}
}

func (c *Client) RunCommand(ctx context.Context, _ string, command string) (string, error) {
	wsURL := c.URL
	useHermesMode := c.Mode == "hermes"
	token := ""
	if useHermesMode {
		token, _ = c.fetchToken(ctx)
		if token != "" {
			if strings.Contains(wsURL, "?") {
				wsURL = wsURL + "&token=" + url.QueryEscape(token)
			} else {
				wsURL = wsURL + "?token=" + url.QueryEscape(token)
			}
		}
	}

	dialer := websocket.Dialer{
		Subprotocols:     []string{"tty"},
		HandshakeTimeout: 10 * time.Second,
		Proxy: func(_ *http.Request) (*url.URL, error) {
			return nil, nil
		},
	}
	headers := http.Header{}
	if c.Username != "" {
		auth := base64.StdEncoding.EncodeToString([]byte(c.Username + ":" + c.Password))
		headers.Set("Authorization", "Basic "+auth)
	}
	if strings.TrimSpace(c.Origin) != "" {
		headers.Set("Origin", strings.TrimSpace(c.Origin))
	}

	conn, _, err := dialer.DialContext(ctx, wsURL, headers)
	if err != nil {
		return "", fmt.Errorf("ws dial failed (%s): %w", wsURL, err)
	}
	defer conn.Close()

	_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if useHermesMode && token != "" {
		authPayload, _ := json.Marshal(map[string]any{
			"AuthToken": token,
			"columns":   120,
			"rows":      35,
		})
		if err := conn.WriteMessage(websocket.BinaryMessage, authPayload); err != nil {
			return "", err
		}
	} else {
		// ttyd puro: resize no canal binário "1".
		resize := append([]byte{'1'}, []byte(`{"columns":120,"rows":35}`)...)
		if err := conn.WriteMessage(websocket.BinaryMessage, resize); err != nil {
			return "", err
		}
	}

	isChat := strings.HasPrefix(strings.ToLower(strings.TrimSpace(command)), "chat:")
	userInput := strings.TrimSpace(command)
	if isChat {
		userInput = strings.TrimSpace(command[len("chat:"):])
	}
	sentinel := "__HERMES_DONE__"
	cmdRaw := fmt.Sprintf("%s; echo '%s:'$?\r", command, sentinel)
	if isChat {
		cmdRaw = userInput + "\r"
	}
	if useHermesMode && token != "" {
		// wait for initial tty frames after AuthToken handshake
		_ = conn.SetReadDeadline(time.Now().Add(1500 * time.Millisecond))
		for i := 0; i < 4; i++ {
			if _, _, err := conn.ReadMessage(); err != nil {
				break
			}
		}
		input := append([]byte{'0'}, []byte(cmdRaw)...)
		if err := conn.WriteMessage(websocket.BinaryMessage, input); err != nil {
			return "", err
		}
	} else {
		input := append([]byte{'0'}, []byte(cmdRaw)...)
		if err := conn.WriteMessage(websocket.BinaryMessage, input); err != nil {
			return "", err
		}
	}

	var out strings.Builder
	deadline := time.Now().Add(45 * time.Second)
	timeoutStreak := 0
	breakReason := ""
	frameCount := 0
	textCount := 0
	binCount := 0
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		default:
		}

		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		msgType, msg, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
				breakReason = "socket closed normal"
				break
			}
			var netErr net.Error
			if errors.As(err, &netErr) && netErr.Timeout() {
				timeoutStreak++
				if isChat && timeoutStreak >= 3 {
					breakReason = "chat idle timeout"
					break
				}
				if timeoutStreak >= 20 {
					breakReason = "read timeout streak reached"
					break
				}
				continue
			}
			breakReason = "read error: " + err.Error()
			break
		}
		timeoutStreak = 0
		frameCount++
		if msgType == websocket.TextMessage {
			textCount++
		}
		if msgType == websocket.BinaryMessage {
			binCount++
		}

		text := decodeTTYPayload(msgType, msg)
		if text == "" {
			continue
		}
		out.WriteString(text)
		if !isChat && strings.Contains(text, sentinel+":") {
			breakReason = "sentinel found"
			break
		}
	}

	result := cleanTTY(out.String(), command, sentinel)
	if isChat {
		result = cleanChatTTY(out.String(), userInput)
	}
	if result == "" {
		if breakReason == "" {
			breakReason = "loop ended without explicit reason"
		}
		return "", fmt.Errorf("no output received from hermes (%s, frames=%d, text=%d, bin=%d)", breakReason, frameCount, textCount, binCount)
	}
	return result, nil
}

func (c *Client) fetchToken(ctx context.Context) (string, error) {
	u, err := url.Parse(c.URL)
	if err != nil {
		return "", err
	}
	scheme := "http"
	if u.Scheme == "wss" {
		scheme = "https"
	}
	tokenURL := (&url.URL{
		Scheme: scheme,
		Host:   u.Host,
		Path:   "/token",
	}).String()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, tokenURL, nil)
	if err != nil {
		return "", err
	}
	if c.Username != "" {
		req.SetBasicAuth(c.Username, c.Password)
	}
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return "", fmt.Errorf("token endpoint status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	var tr struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(body, &tr); err != nil {
		return "", err
	}
	if strings.TrimSpace(tr.Token) == "" {
		return "", fmt.Errorf("empty token from /token")
	}
	return strings.TrimSpace(tr.Token), nil
}

func decodeTTYPayload(msgType int, msg []byte) string {
	if len(msg) == 0 {
		return ""
	}

	if msgType == websocket.BinaryMessage {
		if len(msg) < 2 {
			return ""
		}
		ch := msg[0]
		payload := msg[1:]
		if ch == 0 {
			return string(payload)
		}
		return ""
	}

	if msgType == websocket.TextMessage {
		t := string(msg)
		if len(t) > 1 && (t[0] == '0' || t[0] == '1' || t[0] == '2') {
			return t[1:]
		}
		return t
	}

	return ""
}

func cleanTTY(raw, command, sentinel string) string {
	raw = strings.ReplaceAll(raw, "\r", "")
	lines := strings.Split(raw, "\n")
	clean := make([]string, 0, len(lines))
	for _, ln := range lines {
		ln = strings.TrimSpace(ln)
		if ln == "" {
			continue
		}
		if strings.Contains(ln, sentinel+":") {
			break
		}
		if ln == command {
			continue
		}
		if strings.Contains(ln, "hermes.sh") || strings.Contains(ln, "titleFixed") {
			continue
		}
		clean = append(clean, ln)
	}
	return strings.TrimSpace(strings.Join(clean, "\n"))
}

func cleanChatTTY(raw, prompt string) string {
	raw = strings.ReplaceAll(raw, "\r", "")
	lines := strings.Split(raw, "\n")
	clean := make([]string, 0, len(lines))
	for _, ln := range lines {
		ln = strings.TrimSpace(ln)
		if ln == "" {
			continue
		}
		if strings.EqualFold(ln, strings.TrimSpace(prompt)) {
			continue
		}
		if strings.Contains(ln, "titleFixed") || strings.Contains(strings.ToLower(ln), "connected") {
			continue
		}
		clean = append(clean, ln)
	}
	return strings.TrimSpace(strings.Join(clean, "\n"))
}
