package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type escalaAccount struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}
type escalaLogin struct {
	Account escalaAccount
	Until   time.Time
}
type escalaGoogleFlow struct {
	Nonce, Verifier string
	Until           time.Time
}

var accountMu sync.Mutex
var accountSessions = map[string]escalaLogin{}
var googleFlows = map[string]escalaGoogleFlow{}

func accountPath() string {
	return filepath.Join(filepath.Dir(templatePath()), "escaladu-accounts.json")
}
func readAccounts() ([]escalaAccount, error) {
	b, e := os.ReadFile(accountPath())
	if os.IsNotExist(e) {
		return []escalaAccount{}, nil
	}
	if e != nil {
		return nil, e
	}
	var a []escalaAccount
	e = json.Unmarshal(b, &a)
	return a, e
}
func saveAccounts(a []escalaAccount) error {
	p := accountPath()
	if e := os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		return e
	}
	b, e := json.Marshal(a)
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(p), "accounts-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(b); e != nil {
		f.Close()
		return e
	}
	if e = f.Chmod(0600); e != nil {
		f.Close()
		return e
	}
	if e = f.Sync(); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(f.Name(), p)
}
func currentEscalaAccount(req *http.Request) *escalaAccount {
	c, e := req.Cookie("escala_account")
	if e != nil {
		return nil
	}
	accountMu.Lock()
	defer accountMu.Unlock()
	s, ok := accountSessions[c.Value]
	if !ok || time.Now().After(s.Until) {
		delete(accountSessions, c.Value)
		return nil
	}
	a := s.Account
	return &a
}
func googleConfigured() bool {
	return os.Getenv("GOOGLE_CLIENT_ID") != "" && os.Getenv("GOOGLE_CLIENT_SECRET") != "" && os.Getenv("GOOGLE_REDIRECT_URI") != ""
}
func googleConfig() oauth2.Config {
	return oauth2.Config{ClientID: os.Getenv("GOOGLE_CLIENT_ID"), ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"), RedirectURL: os.Getenv("GOOGLE_REDIRECT_URI"), Scopes: []string{oidc.ScopeOpenID, "email"}, Endpoint: oauth2.Endpoint{AuthURL: "https://accounts.google.com/o/oauth2/v2/auth", TokenURL: "https://oauth2.googleapis.com/token"}}
}
func randomAccountToken() (string, error) {
	var raw [32]byte
	_, e := rand.Read(raw[:])
	return hex.EncodeToString(raw[:]), e
}
func accountSecure(r *http.Request) bool {
	return r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
}
func handleEscalaAccount(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	if r.Method == "GET" {
		a := currentEscalaAccount(r)
		v := map[string]any{"signedIn": a != nil, "googleConfigured": googleConfigured()}
		if a != nil {
			v["email"] = a.Email
		}
		json.NewEncoder(w).Encode(v)
		return
	}
	if r.Method != "POST" {
		w.WriteHeader(405)
		return
	}
	if !upgrader.CheckOrigin(r) {
		http.Error(w, "Origem inválida", 403)
		return
	}
	var d struct{ Action string }
	r.Body = http.MaxBytesReader(w, r.Body, 1024)
	if json.NewDecoder(r.Body).Decode(&d) != nil || d.Action != "logout" {
		http.Error(w, "Use o Login Google para entrar", 400)
		return
	}
	if c, e := r.Cookie("escala_account"); e == nil {
		accountMu.Lock()
		delete(accountSessions, c.Value)
		accountMu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: "escala_account", Path: "/", HttpOnly: true, Secure: accountSecure(r), SameSite: http.SameSiteLaxMode, MaxAge: -1})
	json.NewEncoder(w).Encode(map[string]bool{"signedIn": false})
}
func handleEscalaGoogleStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		w.WriteHeader(405)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	if !googleConfigured() {
		http.Error(w, "Login Google indisponível no momento", 503)
		return
	}
	state, e := randomAccountToken()
	if e != nil {
		http.Error(w, "Não foi possível iniciar o login", 500)
		return
	}
	nonce, e := randomAccountToken()
	if e != nil {
		http.Error(w, "Não foi possível iniciar o login", 500)
		return
	}
	verifier := oauth2.GenerateVerifier()
	accountMu.Lock()
	for k, f := range googleFlows {
		if time.Now().After(f.Until) {
			delete(googleFlows, k)
		}
	}
	if len(googleFlows) > 5000 {
		accountMu.Unlock()
		http.Error(w, "Tente novamente em alguns minutos", 429)
		return
	}
	googleFlows[state] = escalaGoogleFlow{Nonce: nonce, Verifier: verifier, Until: time.Now().Add(10 * time.Minute)}
	accountMu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: "escala_google_state", Value: state, Path: "/escaladu/auth", HttpOnly: true, Secure: accountSecure(r), SameSite: http.SameSiteLaxMode, MaxAge: 600})
	config := googleConfig()
	http.Redirect(w, r, config.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier)), http.StatusFound)
}
func handleEscalaGoogleCallback(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if r.Method != "GET" {
		w.WriteHeader(405)
		return
	}
	cookie, e := r.Cookie("escala_google_state")
	state := r.URL.Query().Get("state")
	if e != nil || state == "" || subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(state)) != 1 {
		http.Error(w, "Sessão de login inválida. Tente novamente", 400)
		return
	}
	accountMu.Lock()
	flow, ok := googleFlows[state]
	delete(googleFlows, state)
	accountMu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: "escala_google_state", Path: "/escaladu/auth", HttpOnly: true, Secure: accountSecure(r), SameSite: http.SameSiteLaxMode, MaxAge: -1})
	if !ok || time.Now().After(flow.Until) || !googleConfigured() || r.URL.Query().Get("error") != "" {
		http.Redirect(w, r, "/escaladu?catalogs=1&login=cancelled", http.StatusSeeOther)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	config := googleConfig()
	token, e := config.Exchange(ctx, r.URL.Query().Get("code"), oauth2.VerifierOption(flow.Verifier))
	if e != nil {
		http.Error(w, "Não foi possível confirmar o login com o Google", 401)
		return
	}
	raw, ok := token.Extra("id_token").(string)
	if !ok {
		http.Error(w, "Identidade Google ausente", 401)
		return
	}
	provider, e := oidc.NewProvider(ctx, "https://accounts.google.com")
	if e != nil {
		http.Error(w, "Google indisponível. Tente novamente", 502)
		return
	}
	id, e := provider.Verifier(&oidc.Config{ClientID: config.ClientID}).Verify(ctx, raw)
	if e != nil {
		http.Error(w, "Identidade Google inválida", 401)
		return
	}
	var claims struct {
		Email    string `json:"email"`
		Verified bool   `json:"email_verified"`
		Nonce    string `json:"nonce"`
	}
	if id.Claims(&claims) != nil || !claims.Verified || claims.Email == "" || claims.Nonce != flow.Nonce || id.Subject == "" {
		http.Error(w, "Não foi possível verificar esta conta Google", 401)
		return
	}
	a := escalaAccount{ID: "google:" + id.Subject, Email: claims.Email}
	session, e := randomAccountToken()
	if e != nil {
		http.Error(w, "Não foi possível abrir a sessão", 500)
		return
	}
	accountMu.Lock()
	accounts, e := readAccounts()
	if e == nil {
		found := false
		for i := range accounts {
			if accounts[i].ID == a.ID {
				accounts[i] = a
				found = true
			}
		}
		if !found {
			accounts = append(accounts, a)
		}
		e = saveAccounts(accounts)
	}
	if e == nil {
		for k, s := range accountSessions {
			if time.Now().After(s.Until) {
				delete(accountSessions, k)
			}
		}
		accountSessions[session] = escalaLogin{Account: a, Until: time.Now().Add(7 * 24 * time.Hour)}
	}
	accountMu.Unlock()
	if e != nil {
		http.Error(w, "Não foi possível salvar sua conta", 500)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "escala_account", Value: session, Path: "/", HttpOnly: true, Secure: accountSecure(r), SameSite: http.SameSiteLaxMode, MaxAge: 7 * 24 * 3600})
	http.Redirect(w, r, "/escaladu?catalogs=1", http.StatusSeeOther)
}
