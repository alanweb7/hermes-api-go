package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port                  string
	APIKey                string
	DefaultCallbackURL    string
	CallbackTimeout       time.Duration
	CallbackRetries       int
	CallbackRetryBackoff  time.Duration
	CallbackHMACSecret    string
	HermesWSURL           string
	HermesWSOrigin        string
	HermesWSMode          string
	HermesUsername        string
	HermesPassword        string
	RunnerMode            string
	SSHHost               string
	SSHPort               string
	SSHUser               string
	SSHPassword           string
	SSHContainer          string
	SSHTimeout            time.Duration
	HermesCLIBin          string
	HermesCLIVenvActivate string
	HermesCLIExecPrefix   string
	LocalShell            string
	WorkerCount           int
	RequestTimeout        time.Duration
}

func Load() Config {
	return Config{
		Port:                  getenv("PORT", "8080"),
		APIKey:                strings.TrimSpace(os.Getenv("API_KEY")),
		DefaultCallbackURL:    strings.TrimSpace(os.Getenv("DEFAULT_CALLBACK_URL")),
		CallbackTimeout:       time.Duration(getint("CALLBACK_TIMEOUT_MS", 8000)) * time.Millisecond,
		CallbackRetries:       getint("CALLBACK_RETRIES", 5),
		CallbackRetryBackoff:  time.Duration(getint("CALLBACK_RETRY_BACKOFF_MS", 500)) * time.Millisecond,
		CallbackHMACSecret:    strings.TrimSpace(os.Getenv("CALLBACK_HMAC_SECRET")),
		HermesWSURL:           strings.TrimSpace(getenv("HERMES_WS_URL", "ws://127.0.0.1:32771/ws")),
		HermesWSOrigin:        strings.TrimSpace(os.Getenv("HERMES_WS_ORIGIN")),
		HermesWSMode:          strings.TrimSpace(getenv("HERMES_WS_MODE", "hermes")),
		HermesUsername:        strings.TrimSpace(getenv("HERMES_WS_USER", "")),
		HermesPassword:        strings.TrimSpace(getenv("HERMES_WS_PASS", "")),
		RunnerMode:            strings.TrimSpace(getenv("RUNNER_MODE", "hermes_cli_local")),
		SSHHost:               strings.TrimSpace(os.Getenv("SSH_HOST")),
		SSHPort:               strings.TrimSpace(getenv("SSH_PORT", "22")),
		SSHUser:               strings.TrimSpace(os.Getenv("SSH_USER")),
		SSHPassword:           os.Getenv("SSH_PASSWORD"),
		SSHContainer:          strings.TrimSpace(os.Getenv("SSH_CONTAINER")),
		SSHTimeout:            time.Duration(getint("SSH_TIMEOUT_MS", 10000)) * time.Millisecond,
		HermesCLIBin:          strings.TrimSpace(getenv("HERMES_CLI_BIN", "/opt/hermes/hermes")),
		HermesCLIVenvActivate: strings.TrimSpace(getenv("HERMES_CLI_VENV_ACTIVATE", "/opt/hermes/.venv/bin/activate")),
		HermesCLIExecPrefix:   strings.TrimSpace(os.Getenv("HERMES_CLI_EXEC_PREFIX")),
		LocalShell:            strings.TrimSpace(getenv("LOCAL_SHELL", "sh")),
		WorkerCount:           getint("WORKER_COUNT", 4),
		RequestTimeout:        time.Duration(getint("REQUEST_TIMEOUT_MS", 120000)) * time.Millisecond,
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getint(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}
