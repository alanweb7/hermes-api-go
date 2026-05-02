package cmdexec

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

type Client struct {
	Shell string
}

func New(shell string) *Client {
	s := strings.TrimSpace(shell)
	if s == "" {
		if runtime.GOOS == "windows" {
			s = "powershell"
		} else {
			s = "sh"
		}
	}
	return &Client{Shell: s}
}

func (c *Client) RunCommand(ctx context.Context, _ string, command string) (string, error) {
	var cmd *exec.Cmd
	if strings.EqualFold(c.Shell, "powershell") {
		cmd = exec.CommandContext(ctx, c.Shell, "-NoProfile", "-Command", command)
	} else {
		cmd = exec.CommandContext(ctx, c.Shell, "-lc", command)
	}
	out, err := cmd.CombinedOutput()
	text := strings.TrimSpace(string(out))
	if err != nil {
		return "", fmt.Errorf("local command failed: %w; output=%s", err, text)
	}
	return text, nil
}
