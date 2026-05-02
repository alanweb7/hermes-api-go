package callback

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/alanweb7/hermes-api-go/internal/model"
)

type Sender struct {
	Client     *http.Client
	Retries    int
	Backoff    time.Duration
	HMACSecret string
}

func NewSender(timeout time.Duration, retries int, backoff time.Duration, hmacSecret string) *Sender {
	return &Sender{
		Client:     &http.Client{Timeout: timeout},
		Retries:    retries,
		Backoff:    backoff,
		HMACSecret: hmacSecret,
	}
}

func (s *Sender) Send(url string, ev model.CallbackEvent) error {
	if url == "" {
		return nil
	}
	body, err := json.Marshal(ev)
	if err != nil {
		return err
	}

	var lastErr error
	for i := 0; i <= s.Retries; i++ {
		req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Hermes-Delivery", ev.ID)
		if s.HMACSecret != "" {
			req.Header.Set("X-Hermes-Signature", signBody(s.HMACSecret, body))
		}

		resp, err := s.Client.Do(req)
		if err == nil && resp != nil && resp.StatusCode >= 200 && resp.StatusCode < 300 {
			if resp.Body != nil {
				_ = resp.Body.Close()
			}
			return nil
		}
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
		if err != nil {
			lastErr = err
		} else {
			lastErr = fmt.Errorf("callback status %d", resp.StatusCode)
		}
		time.Sleep(s.Backoff * time.Duration(i+1))
	}
	return lastErr
}

func signBody(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}
