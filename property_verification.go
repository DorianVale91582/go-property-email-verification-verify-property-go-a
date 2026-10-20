package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
	"time"
)

type MaintenanceRequest struct{ ID, Unit, Summary string }
type TenantDocument struct{ Name, Kind string }
type InspectionReminder struct {
	Unit string
	Due  time.Time
}

type signup struct{ Email, Token string }

type SignupStore struct {
	mu    sync.Mutex
	users map[string]signup
}

func NewSignupStore() *SignupStore { return &SignupStore{users: map[string]signup{}} }
func (s *SignupStore) Create(email string) (signup, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[email]; ok {
		return signup{}, errors.New("email already registered")
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return signup{}, err
	}
	u := signup{Email: email, Token: hex.EncodeToString(b)}
	s.users[email] = u
	return u, nil
}

type Mailer interface {
	Send(context.Context, string, string, string, string) (string, error)
}

type InfraiMailer struct {
	key, base string
	client    *http.Client
}

func NewInfraiMailer(key string, client *http.Client) *InfraiMailer {
	return &InfraiMailer{key: key, base: "https://api.infrai.cc", client: client}
}

type envelope struct {
	OK   bool `json:"ok"`
	Data struct {
		MessageID string `json:"message_id"`
	} `json:"data"`
	Error json.RawMessage `json:"error"`
}

// The domain call represented here is infrai.email.send.
func (m *InfraiMailer) Send(ctx context.Context, to, subject, html, idem string) (string, error) {
	body, _ := json.Marshal(map[string]string{"to": to, "subject": subject, "html": html})
	for attempt := 0; attempt < 3; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.base+"/v1/email/send", bytes.NewReader(body))
		if err != nil {
			return "", err
		}
		req.Header.Set("Authorization", "Bearer "+m.key)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", idem)
		res, err := m.client.Do(req)
		if err != nil {
			return "", err
		}
		data, readErr := io.ReadAll(res.Body)
		res.Body.Close()
		if readErr != nil {
			return "", readErr
		}
		var env envelope
		if err := json.Unmarshal(data, &env); err != nil {
			return "", fmt.Errorf("decode response: %w", err)
		}
		if res.StatusCode == http.StatusTooManyRequests {
			wait := time.Duration(1<<attempt) * time.Second
			if v, e := strconv.Atoi(res.Header.Get("Retry-After")); e == nil {
				wait = time.Duration(v) * time.Second
			}
			time.Sleep(wait)
			continue
		}
		if !env.OK {
			if res.StatusCode >= 500 {
				return "", fmt.Errorf("email service: %s", string(env.Error))
			}
			return "", fmt.Errorf("email rejected: %s", string(env.Error))
		}
		return env.Data.MessageID, nil
	}
	return "", errors.New("email request retry budget exhausted")
}

type SignupHandler struct {
	store     *SignupStore
	mailer    Mailer
	publicURL string
}

func NewSignupHandler(s *SignupStore, m Mailer, publicURL string) http.Handler {
	h := &SignupHandler{s, m, publicURL}
	mux := http.NewServeMux()
	mux.HandleFunc("/signup", h.signup)
	return mux
}
func (h *SignupHandler) signup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	var in struct {
		Email string `json:"email"`
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil || in.Email == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "email is required"})
		return
	}
	u, err := h.store.Create(in.Email)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	link := h.publicURL + "/verify?token=" + u.Token
	id, err := h.mailer.Send(r.Context(), u.Email, "Verify your property portal email", "<p>Open <a href=\""+link+"\">this link</a> to verify your account.</p>", u.Token)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"message_id": id, "status": "verification email queued"})
}
