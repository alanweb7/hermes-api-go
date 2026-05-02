package hermescli

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync"
)

var sessionRe = regexp.MustCompile(`(?m)^session_id:\s*([A-Za-z0-9_\-]+)\s*$`)

type Client struct {
	exec         Executor
	hermesBin    string
	venvActivate string
	execPrefix   string

	mu            sync.Mutex
	remoteByLocal map[string]string
}

type Executor interface {
	RunCommand(ctx context.Context, sessionID string, command string) (string, error)
}

func New(exec Executor, hermesBin, venvActivate, execPrefix string) *Client {
	if strings.TrimSpace(hermesBin) == "" {
		hermesBin = "/opt/hermes/hermes"
	}
	if strings.TrimSpace(venvActivate) == "" {
		venvActivate = "/opt/hermes/.venv/bin/activate"
	}
	return &Client{
		exec:          exec,
		hermesBin:     strings.TrimSpace(hermesBin),
		venvActivate:  strings.TrimSpace(venvActivate),
		execPrefix:    strings.TrimSpace(execPrefix),
		remoteByLocal: make(map[string]string),
	}
}

func (c *Client) RunCommand(ctx context.Context, sessionID string, command string) (string, error) {
	q := strings.TrimSpace(command)
	if strings.HasPrefix(strings.ToLower(q), "chat:") {
		q = strings.TrimSpace(q[len("chat:"):])
	}
	if q == "" {
		return "", fmt.Errorf("empty chat message")
	}

	c.mu.Lock()
	remoteSession := c.remoteByLocal[sessionID]
	c.mu.Unlock()

	cmd := c.buildCommand(q, remoteSession)
	out, err := c.exec.RunCommand(ctx, sessionID, cmd)
	if err != nil {
		return "", err
	}

	if m := sessionRe.FindStringSubmatch(out); len(m) == 2 {
		c.mu.Lock()
		c.remoteByLocal[sessionID] = m[1]
		c.mu.Unlock()
	}
	return cleanOutput(out), nil
}

func (c *Client) buildCommand(query, remoteSession string) string {
	resumePart := ""
	if strings.TrimSpace(remoteSession) != "" {
		resumePart = " --resume " + shellQuote(strings.TrimSpace(remoteSession))
	}

	return fmt.Sprintf(
		"%szsh -lc 'source %s && %s chat -Q -q %s%s'",
		prefixWithSpace(c.execPrefix),
		shellQuote(c.venvActivate),
		shellQuote(c.hermesBin),
		shellQuote(query),
		resumePart,
	)
}

func prefixWithSpace(prefix string) string {
	p := strings.TrimSpace(prefix)
	if p == "" {
		return ""
	}
	return p + " "
}

func cleanOutput(out string) string {
	lines := strings.Split(strings.ReplaceAll(out, "\r", ""), "\n")
	keep := make([]string, 0, len(lines))
	for _, ln := range lines {
		trim := strings.TrimSpace(ln)
		if trim == "" {
			continue
		}
		if strings.HasPrefix(strings.ToLower(trim), "session_id:") {
			continue
		}
		keep = append(keep, trim)
	}
	return strings.TrimSpace(strings.Join(keep, "\n"))
}

func shellQuote(s string) string {
	if s == "" {
		return "''"
	}
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}
