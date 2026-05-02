package service

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/alanweb7/hermes-api-go/internal/callback"
	"github.com/alanweb7/hermes-api-go/internal/model"
	"github.com/alanweb7/hermes-api-go/internal/store"
)

type HermesRunner interface {
	RunCommand(ctx context.Context, sessionID string, command string) (string, error)
}

type ResponseService struct {
	Store           *store.MemoryStore
	Sender          *callback.Sender
	Runner          HermesRunner
	DefaultCallback string
	RequestTimeout  time.Duration

	queue chan model.QueueItem
	wg    sync.WaitGroup
}

func NewResponseService(st *store.MemoryStore, sender *callback.Sender, runner HermesRunner, workerCount int, defaultCallback string, requestTimeout time.Duration) *ResponseService {
	s := &ResponseService{
		Store:           st,
		Sender:          sender,
		Runner:          runner,
		DefaultCallback: defaultCallback,
		RequestTimeout:  requestTimeout,
		queue:           make(chan model.QueueItem, 1024),
	}
	if workerCount < 1 {
		workerCount = 1
	}
	for i := 0; i < workerCount; i++ {
		s.wg.Add(1)
		go s.worker()
	}
	return s
}

func (s *ResponseService) Enqueue(item model.QueueItem) {
	s.queue <- item
}

func (s *ResponseService) Shutdown() {
	close(s.queue)
	s.wg.Wait()
}

func (s *ResponseService) worker() {
	defer s.wg.Done()
	for item := range s.queue {
		r, err := s.Store.GetResponse(item.ResponseID)
		if err != nil {
			continue
		}
		s.updateStatus(r.ID, model.StatusStarted, "", "")
		s.emit(r.CallbackURL, "response.started", r, map[string]any{"response_id": r.ID, "session_id": r.SessionID})

		ctx, cancel := context.WithTimeout(context.Background(), s.RequestTimeout)
		out, runErr := s.Runner.RunCommand(ctx, r.SessionID, r.Input)
		cancel()

		if runErr != nil {
			s.updateStatus(r.ID, model.StatusFailed, "", runErr.Error())
			s.emit(r.CallbackURL, "response.failed", r, map[string]any{"response_id": r.ID, "session_id": r.SessionID, "error": runErr.Error()})
			continue
		}

		trimmed := strings.TrimSpace(out)
		s.updateStatus(r.ID, model.StatusCompleted, trimmed, "")
		s.emit(r.CallbackURL, "response.delta", r, map[string]any{"response_id": r.ID, "session_id": r.SessionID, "delta": trimmed})
		s.emit(r.CallbackURL, "response.completed", r, map[string]any{"response_id": r.ID, "session_id": r.SessionID, "output_text": trimmed})
	}
}

func (s *ResponseService) updateStatus(id string, st model.ResponseStatus, out, errMsg string) {
	_ = s.Store.UpdateResponse(id, func(r *model.Response) {
		r.Status = st
		if out != "" {
			r.OutputText = out
		}
		if errMsg != "" {
			r.Error = errMsg
		}
	})
}

func (s *ResponseService) emit(url string, typ string, r model.Response, data map[string]any) {
	ev := model.CallbackEvent{
		ID:      fmt.Sprintf("evt_%d", time.Now().UnixNano()),
		Type:    typ,
		Created: time.Now().Unix(),
		Data:    data,
	}
	_ = s.Sender.Send(url, ev)
}

func (s *ResponseService) EmitQueued(r model.Response) {
	s.emit(r.CallbackURL, "response.queued", r, map[string]any{
		"response_id": r.ID,
		"session_id":  r.SessionID,
		"status":      string(r.Status),
	})
}

func ResolveCallback(payloadURL, envURL string) string {
	if strings.TrimSpace(payloadURL) != "" {
		return strings.TrimSpace(payloadURL)
	}
	return strings.TrimSpace(envURL)
}
