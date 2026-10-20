package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeMailer struct{ to, html string }

func (f *fakeMailer) Send(_ context.Context, to, _, html, _ string) (string, error) {
	f.to, f.html = to, html
	return "msg-test-1", nil
}

func TestSignupSendsVerificationLink(t *testing.T) {
	f := &fakeMailer{}
	h := NewSignupHandler(NewSignupStore(), f, "https://portal.test")
	r := httptest.NewRequest(http.MethodPost, "/signup", strings.NewReader(`{"email":"tenant@example.com"}`))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusAccepted || f.to != "tenant@example.com" || !strings.Contains(f.html, "/verify?token=") {
		t.Fatalf("status=%d to=%q html=%q", w.Code, f.to, f.html)
	}
	var out map[string]string
	if err := json.NewDecoder(w.Body).Decode(&out); err != nil || out["message_id"] != "msg-test-1" {
		t.Fatalf("response=%v err=%v", out, err)
	}
}
