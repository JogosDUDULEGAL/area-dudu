package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"
	"tierlist/escaladu"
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
	handleEscalaTemplates(w, httptest.NewRequest("POST", "/escaladu/templates", bytes.NewReader(bad)))
	if w.Code != 400 {
		t.Fatal("aceitou menos de 14 cartas")
	}
}
