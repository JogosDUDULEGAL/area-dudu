package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func TestGoogleLoginStateAndUnavailable(t *testing.T) {
	t.Setenv("GOOGLE_CLIENT_ID", "")
	w := httptest.NewRecorder()
	handleEscalaGoogleStart(w, httptest.NewRequest("GET", "/escaladu/auth/google", nil))
	if w.Code != 503 {
		t.Fatal("login sem configuração deveria ficar indisponível")
	}
	t.Setenv("GOOGLE_CLIENT_ID", "test.apps.googleusercontent.com")
	t.Setenv("GOOGLE_CLIENT_SECRET", "test-secret")
	t.Setenv("GOOGLE_REDIRECT_URI", "https://example.com/escaladu/auth/callback")
	w = httptest.NewRecorder()
	handleEscalaGoogleStart(w, httptest.NewRequest("GET", "/escaladu/auth/google", nil))
	if w.Code != 302 {
		t.Fatal(w.Code)
	}
	u, _ := url.Parse(w.Header().Get("Location"))
	if u.Host != "accounts.google.com" || u.Query().Get("code_challenge") == "" || u.Query().Get("nonce") == "" || u.Query().Get("scope") != "openid email" {
		t.Fatal("parâmetros de login ausentes")
	}
	r := httptest.NewRequest("GET", "/escaladu/auth/callback?state=wrong&code=anything", nil)
	r.AddCookie(w.Result().Cookies()[0])
	fail := httptest.NewRecorder()
	handleEscalaGoogleCallback(fail, r)
	if fail.Code != 400 {
		t.Fatal("estado inválido aceito")
	}
	state := u.Query().Get("state")
	accountMu.Lock()
	googleFlows[state] = escalaGoogleFlow{Until: time.Now().Add(-time.Second)}
	accountMu.Unlock()
	r = httptest.NewRequest("GET", "/escaladu/auth/callback?state="+state, nil)
	r.AddCookie(&http.Cookie{Name: "escala_google_state", Value: state})
	fail = httptest.NewRecorder()
	handleEscalaGoogleCallback(fail, r)
	if fail.Code != 303 {
		t.Fatal("fluxo expirado não tratado")
	}
	accountMu.Lock()
	_, exists := googleFlows[state]
	accountMu.Unlock()
	if exists {
		t.Fatal("estado não consumido")
	}
}
