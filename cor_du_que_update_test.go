package main

import (
	"fmt"
	"github.com/gorilla/websocket"
	"testing"
)

func TestCorSimultaneousAndProfiles(t *testing.T) {
	r := corTestRoom()
	r.Used = map[string]bool{}
	r.Round = 1
	r.Target = 155
	r.Phase = "clue"
	r.Pass = 1
	if e := r.action("a", "clue", corData(map[string]string{"Text": "Morango"})); e != nil {
		t.Fatal(e)
	}
	if e := r.action("c", "guess", corData(map[string]int{"Cell": 155})); e != nil {
		t.Fatal("último jogador não pôde responder primeiro", e)
	}
	if r.action("c", "guess", corData(map[string]int{"Cell": 156})) == nil {
		t.Fatal("votou duas vezes")
	}
	if r.view("a")["confirmedCount"] != 1 {
		t.Fatal("contagem")
	}
	if e := r.action("b", "guess", corData(map[string]int{"Cell": 155})); e != nil {
		t.Fatal("palpites simultâneos iguais rejeitados", e)
	}
	if r.Phase != "clue" || r.Pass != 2 {
		t.Fatal("não avançou para segunda dica")
	}
	r.action("a", "clue", corData(map[string]string{"Text": "Doce fresco"}))
	if r.action("b", "guess", corData(map[string]int{"Cell": 155})) == nil {
		t.Fatal("repetiu a própria cor")
	}
	r.action("b", "guess", corData(map[string]int{"Cell": 156}))
	r.action("c", "guess", corData(map[string]int{"Cell": 156}))
	if r.Phase != "result" {
		t.Fatal("não revelou")
	}
	r.Phase = "lobby"
	if r.action("b", "number", corData(map[string]string{"Number": "1.5"})) == nil {
		t.Fatal("número inválido")
	}
	if r.action("b", "number", corData(map[string]string{"Number": "99"})) != nil {
		t.Fatal("99 rejeitado")
	}
}
func TestCorFifteenLimitOnlyAtStart(t *testing.T) {
	r := &corRoom{Phase: "lobby", Host: "0", Conns: map[string]*websocket.Conn{}}
	colors := map[string]bool{}
	for i := 0; i < 16; i++ {
		p := &corPlayer{ID: fmt.Sprint(i), Name: fmt.Sprint(i)}
		r.assignProfile(p)
		if i < 15 && colors[p.Color] {
			t.Fatal("cor repetida nos primeiros quinze")
		}
		colors[p.Color] = true
		r.Players = append(r.Players, p)
	}
	if r.action("0", "start", nil) == nil {
		t.Fatal("iniciou com dezesseis")
	}
	r.Players = r.Players[:15]
	if e := r.action("0", "start", nil); e != nil {
		t.Fatal(e)
	}
	if r.Total != 15 {
		t.Fatal("rodadas", r.Total)
	}
}
