package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/alanweb7/hermes-api-go/internal/callback"
	"github.com/alanweb7/hermes-api-go/internal/cmdexec"
	"github.com/alanweb7/hermes-api-go/internal/config"
	"github.com/alanweb7/hermes-api-go/internal/hermescli"
	"github.com/alanweb7/hermes-api-go/internal/hermesws"
	"github.com/alanweb7/hermes-api-go/internal/httpapi"
	"github.com/alanweb7/hermes-api-go/internal/service"
	"github.com/alanweb7/hermes-api-go/internal/sshexec"
	"github.com/alanweb7/hermes-api-go/internal/store"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load(".env")
	cfg := config.Load()
	log.Printf("runner mode=%s hermes ws target=%s user=%s", cfg.RunnerMode, cfg.HermesWSURL, cfg.HermesUsername)

	st := store.NewMemoryStore()
	sender := callback.NewSender(cfg.CallbackTimeout, cfg.CallbackRetries, cfg.CallbackRetryBackoff, cfg.CallbackHMACSecret)
	var runner service.HermesRunner
	if strings.EqualFold(cfg.RunnerMode, "hermes_cli_local") || strings.EqualFold(cfg.RunnerMode, "hermes_cli") {
		localExec := cmdexec.New(cfg.LocalShell)
		runner = hermescli.New(localExec, cfg.HermesCLIBin, cfg.HermesCLIVenvActivate, cfg.HermesCLIExecPrefix)
	} else if strings.EqualFold(cfg.RunnerMode, "hermes_cli_ssh") {
		baseExec := sshexec.New(cfg.SSHHost, cfg.SSHPort, cfg.SSHUser, cfg.SSHPassword, cfg.SSHContainer, cfg.SSHTimeout)
		runner = hermescli.New(baseExec, cfg.HermesCLIBin, cfg.HermesCLIVenvActivate, "")
	} else if strings.EqualFold(cfg.RunnerMode, "ssh_exec") {
		runner = sshexec.New(cfg.SSHHost, cfg.SSHPort, cfg.SSHUser, cfg.SSHPassword, cfg.SSHContainer, cfg.SSHTimeout)
	} else {
		runner = hermesws.New(cfg.HermesWSURL, cfg.HermesWSOrigin, cfg.HermesWSMode, cfg.HermesUsername, cfg.HermesPassword)
	}
	svc := service.NewResponseService(st, sender, runner, cfg.WorkerCount, cfg.DefaultCallbackURL, cfg.RequestTimeout)

	api := &httpapi.API{Store: st, Service: svc, APIKey: cfg.APIKey}
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           api.Router(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("hermes-api-go listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	svc.Shutdown()
}
