package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"tierlist/escaladu"
	"time"
)

func TestCustomCatalogPersistenceAndValidation(t *testing.T) {
	t.Setenv("ESCALADU_DATA_DIR", t.TempDir())
	rows := []escaladu.Footballer{}
	roles := []string{"GOL", "DEF", "MC", "ATA", "ATA", "DEF", "ATA"}
	for i := 0; i < 14; i++ {
		rows = append(rows, escaladu.Footballer{Name: fmt.Sprintf("Pessoa %d", i), Position: roles[i%7], Overall: 80 + i%10})
	}
	payload, _ := json.Marshal(escalaTemplate{Name: "Universo teste", Cards: rows})
	req := httptest.NewRequest("POST", "/escaladu/templates", bytes.NewReader(payload))
	accountMu.Lock()
	accountSessions["test-catalog-owner"] = escalaLogin{Account: escalaAccount{ID: "owner-test"}, Until: time.Now().Add(time.Hour)}
	accountMu.Unlock()
	req.AddCookie(&http.Cookie{Name: "escala_account", Value: "test-catalog-owner"})
	w := httptest.NewRecorder()
	handleEscalaTemplates(w, req)
	if w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	var result map[string]string
	json.Unmarshal(w.Body.Bytes(), &result)
	cards, ok := templateCards(result["id"])
	if !ok || len(cards) != 14 {
		t.Fatal("persistência")
	}
	a, b := escaladu.NewRoom("AAAA"), escaladu.NewRoom("BBBB")
	a.Catalog = cards
	b.Catalog = append([]escaladu.Footballer(nil), cards...)
	a.AddPlayer("a", "a", true)
	if len(b.PlayerIDs()) != 0 {
		t.Fatal("salas compartilharam estado")
	}
	get := httptest.NewRecorder()
	handleEscalaTemplates(get, httptest.NewRequest("GET", "/escaladu/templates?q=universo", nil))
	if get.Code != 200 || !bytes.Contains(get.Body.Bytes(), []byte("Universo teste")) {
		t.Fatal("pesquisa")
	}
	bad, _ := json.Marshal(escalaTemplate{Name: "Inválido", Cards: rows[:10]})
	w = httptest.NewRecorder()
	badReq := httptest.NewRequest("POST", "/escaladu/templates", bytes.NewReader(bad))
	badReq.AddCookie(&http.Cookie{Name: "escala_account", Value: "test-catalog-owner"})
	handleEscalaTemplates(w, badReq)
	if w.Code != 400 {
		t.Fatal("aceitou menos de 14 cartas")
	}
	edit := escalaTemplate{ID: result["id"], Name: "Universo atualizado", Cards: rows}
	body, _ := json.Marshal(edit)
	denied := httptest.NewRecorder()
	handleEscalaTemplates(denied, httptest.NewRequest("PUT", "/escaladu/templates", bytes.NewReader(body)))
	if denied.Code != 401 {
		t.Fatal("edição sem login")
	}
	accountMu.Lock()
	accountSessions["other-owner"] = escalaLogin{Account: escalaAccount{ID: "other"}, Until: time.Now().Add(time.Hour)}
	accountMu.Unlock()
	other := httptest.NewRequest("PUT", "/escaladu/templates", bytes.NewReader(body))
	other.AddCookie(&http.Cookie{Name: "escala_account", Value: "other-owner"})
	denied = httptest.NewRecorder()
	handleEscalaTemplates(denied, other)
	if denied.Code != 403 {
		t.Fatal("outro criador editou catálogo")
	}
	update := httptest.NewRequest("PUT", "/escaladu/templates", bytes.NewReader(body))
	update.AddCookie(&http.Cookie{Name: "escala_account", Value: "test-catalog-owner"})
	success := httptest.NewRecorder()
	handleEscalaTemplates(success, update)
	if success.Code != 201 {
		t.Fatal(success.Code, success.Body.String())
	}
	stored, _ := readTemplates()
	if stored[0].Name != "Universo atualizado" || stored[0].ID != result["id"] {
		t.Fatal("edição não persistiu")
	}
}
