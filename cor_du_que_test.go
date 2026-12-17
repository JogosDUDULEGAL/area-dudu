package main

import (
	"encoding/json"
	"github.com/gorilla/websocket"
	"strings"
	"testing"
)

func corData(v any) json.RawMessage { b, _ := json.Marshal(v); return b }
func corTestRoom() *corRoom {
	return &corRoom{Code: "TEST", Host: "a", Phase: "lobby", Target: -1, Conns: map[string]*websocket.Conn{}, Players: []*corPlayer{{ID: "a", Name: "A"}, {ID: "b", Name: "B"}, {ID: "c", Name: "C"}}}
}
func TestCorFlowAndSecrets(t *testing.T) {
	r := corTestRoom()
	_ = r.view("a")
	if r.action("b", "start", nil) == nil {
		t.Fatal("non-host started")
	}
	if e := r.action("a", "start", nil); e != nil {
		t.Fatal(e)
	}
	for _, p := range r.Players {
		_ = r.action(p.ID, "ready", nil)
	}
	for round := 1; round <= 6; round++ {
		if r.Phase != "choose" {
			t.Fatal(r.Phase)
		}
		giver := r.giver()
		target := r.Options[0]
		_ = r.action(giver, "choose", corData(map[string]int{"Cell": target}))
		other := "a"
		if giver == other {
			other = "b"
		}
		v := r.view(other)
		if v["target"] != -1 || v["options"] != nil {
			t.Fatal("leaked secret")
		}
		if r.action(giver, "clue", corData(map[string]string{"Text": "azul"})) == nil {
			t.Fatal("color clue allowed")
		}
		for pass := 1; pass <= 2; pass++ {
			if e := r.action(giver, "clue", corData(map[string]string{"Text": strings.Repeat("x", round) + strings.Repeat("y", pass)})); e != nil {
				t.Fatal(e)
			}
			order := append([]string(nil), r.Order...)
			if pass == 2 && order[0] == other && r.Players[0].ID == giver {
				t.Fatal("order not reversed")
			}
			for r.Phase == "guess" {
				id := r.Order[r.Turn]
				n := target
				for {
					used := false
					for _, g := range r.Guesses {
						if g.Cell == n {
							used = true
						}
					}
					if !used {
						break
					}
					n = (n + 1) % 480
				}
				if e := r.action(id, "guess", corData(map[string]int{"Cell": n})); e != nil {
					t.Fatal(e)
				}
			}
		}
		if r.Phase != "result" || r.view(other)["target"] != target {
			t.Fatal("missing reveal")
		}
		_ = r.action("a", "next", nil)
	}
	if r.Phase != "finished" {
		t.Fatal(r.Phase)
	}
}
func TestCorScoring(t *testing.T) {
	for _, v := range []struct{ cell, want int }{{155, 3}, {124, 2}, {93, 1}, {62, 0}, {179, 0}} {
		if n := corPoints(155, v.cell); n != v.want {
			t.Fatal(v, n)
		}
	}
	r := corTestRoom()
	r.Round = 1
	r.Target = 155
	r.Guesses = []corGuess{{Player: "b", Cell: 155}, {Player: "b", Cell: 124}, {Player: "c", Cell: 93}}
	r.score()
	if r.Delta["b"] != 5 || r.Delta["c"] != 1 || r.Delta["a"] != 4 {
		t.Fatal(r.Delta)
	}
}
