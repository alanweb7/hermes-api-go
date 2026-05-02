package sshexec

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

type Client struct {
	Host      string
	Port      string
	User      string
	Password  string
	Container string
	Timeout   time.Duration
}

func New(host, port, user, password, container string, timeout time.Duration) *Client {
	return &Client{
		Host:      strings.TrimSpace(host),
		Port:      strings.TrimSpace(port),
		User:      strings.TrimSpace(user),
		Password:  password,
		Container: strings.TrimSpace(container),
		Timeout:   timeout,
	}
}

func (c *Client) RunCommand(ctx context.Context, _ string, command string) (string, error) {
	if c.Host == "" || c.User == "" || c.Password == "" || c.Container == "" {
		return "", fmt.Errorf("ssh_exec runner requires SSH_HOST, SSH_USER, SSH_PASSWORD, SSH_CONTAINER")
	}

	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	port := c.Port
	if port == "" {
		port = "22"
	}

	cfg := &ssh.ClientConfig{
		User:            c.User,
		Auth:            []ssh.AuthMethod{ssh.Password(c.Password)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         timeout,
	}

	addr := c.Host + ":" + port
	client, err := ssh.Dial("tcp", addr, cfg)
	if err != nil {
		return "", fmt.Errorf("ssh dial failed: %w", err)
	}
	defer client.Close()

	session, err := client.NewSession()
	if err != nil {
		return "", fmt.Errorf("ssh session failed: %w", err)
	}
	defer session.Close()

	escapedCmd := shellQuote(command)
	remote := fmt.Sprintf("docker exec %s sh -lc %s", shellQuote(c.Container), escapedCmd)

	done := make(chan struct {
		out []byte
		err error
	}, 1)

	go func() {
		out, runErr := session.CombinedOutput(remote)
		done <- struct {
			out []byte
			err error
		}{out: out, err: runErr}
	}()

	select {
	case <-ctx.Done():
		_ = session.Signal(ssh.SIGKILL)
		return "", ctx.Err()
	case res := <-done:
		text := strings.TrimSpace(string(res.out))
		if res.err == nil {
			return text, nil
		}
		if ee, ok := res.err.(*ssh.ExitError); ok {
			return "", fmt.Errorf("remote command failed (code=%d): %s", ee.ExitStatus(), text)
		}
		if res.err == io.EOF {
			return text, nil
		}
		return "", fmt.Errorf("remote command failed: %w; output=%s", res.err, text)
	}
}

func shellQuote(s string) string {
	if s == "" {
		return "''"
	}
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}
