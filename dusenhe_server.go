package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"tierlist/dusenhe"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

var dusenheRooms = map[string]*dusenhe.Room{}
var dusenheRoomsMu sync.Mutex
var dusenheConns = map[string]*websocket.Conn{}
var dusenheConnsMu sync.Mutex

func getDusenhe(code string) *dusenhe.Room {
	dusenheRoomsMu.Lock()
	defer dusenheRoomsMu.Unlock()
	return dusenheRooms[code]
}

// Call with the room locked, so phase transitions and their personalized views remain ordered.
func broadcastDusenhe(r *dusenhe.Room) {
	dusenheConnsMu.Lock()
	defer dusenheConnsMu.Unlock()
	for _, p := range r.Players {
		if c := dusenheConns[p.ID]; c != nil {
			_ = writeJSON(c, r.View(p.ID))
		}
	}
}
func handleDusenheWebSocket(w http.ResponseWriter, req *http.Request) {
	c, e := upgrader.Upgrade(w, req, nil)
	if e != nil {
		return
	}
	c.SetReadLimit(1000000)
	_ = c.SetReadDeadline(time.Now().Add(70 * time.Second))
	var r *dusenhe.Room
	id := ""
	defer func() {
		_ = c.Close()
		if id == "" || r == nil {
			return
		}
		dusenheConnsMu.Lock()
		current := dusenheConns[id] == c
		if current {
			delete(dusenheConns, id)
		}
		dusenheConnsMu.Unlock()
		if current {
			r.Mu.Lock()
			if p := r.Player(id); p != nil {
				p.Connected = false
				p.DisconnectedAt = time.Now()
				broadcastDusenhe(r)
			}
			r.Mu.Unlock()
		}
	}()
	for {
		var msg WSMessage
		if c.ReadJSON(&msg) != nil {
			return
		}
		_ = c.SetReadDeadline(time.Now().Add(70 * time.Second))
		if msg.Type == "ping" {
			_ = writeJSON(c, map[string]string{"type": "pong"})
			continue
		}
		if msg.Type == "join" {
			if id != "" {
				continue
			}
			var d struct {
				Name, Code, Token string
				Create            bool
			}
			if json.Unmarshal(msg.Data, &d) != nil {
				continue
			}
			d.Code = strings.ToUpper(strings.TrimSpace(d.Code))
			if d.Create && d.Token == "" {
				dusenheRoomsMu.Lock()
				code := generateCode()
				for dusenheRooms[code] != nil {
					code = generateCode()
				}
				r = dusenhe.NewRoom(code)
				dusenheRooms[code] = r
				dusenheRoomsMu.Unlock()
			} else {
				r = getDusenhe(d.Code)
			}
			if r == nil {
				_ = writeJSON(c, map[string]string{"error": "Sala não encontrada"})
				continue
			}
			r.Mu.Lock()
			token := d.Token
			var err error
			if token != "" {
				for _, p := range r.Players {
					if p.Token == token {
						id = p.ID
						d.Name = p.Name
						p.Connected = true
						p.DisconnectedAt = time.Time{}
						break
					}
				}
				if id == "" {
					_ = writeJSON(c, map[string]string{"error": "Sua sessão expirou. Entre novamente"})
					r.Mu.Unlock()
					return
				}
			} else {
				id = uuid.NewString()
				token = uuid.NewString()
				err = r.Join(id, d.Name, token)
			}
			if err != nil {
				id = ""
				_ = writeJSON(c, map[string]string{"error": err.Error()})
				r.Mu.Unlock()
				continue
			}
			dusenheConnsMu.Lock()
			old := dusenheConns[id]
			dusenheConns[id] = c
			dusenheConnsMu.Unlock()
			if old != nil && old != c {
				_ = writeJSON(old, map[string]string{"type": "sessionReplaced"})
				_ = old.Close()
			}
			_ = writeJSON(c, map[string]any{"type": "joined", "code": r.Code, "token": token, "id": id})
			broadcastDusenhe(r)
			r.Mu.Unlock()
			continue
		}
		if r == nil || id == "" {
			continue
		}
		r.Mu.Lock()
		if r.Player(id) == nil {
			r.Mu.Unlock()
			return
		}
		dusenheConnsMu.Lock()
		current := dusenheConns[id] == c
		dusenheConnsMu.Unlock()
		if !current {
			r.Mu.Unlock()
			return
		}
		r.LastActivity = time.Now()
		var err error
		broadcast := true
		switch msg.Type {
		case "categories":
			var cats []string
			if json.Unmarshal(msg.Data, &cats) == nil {
				err = r.SetCategories(id, cats)
			}
		case "start":
			err = r.Start(id)
		case "ready":
			var d struct{ Ready bool }
			_ = json.Unmarshal(msg.Data, &d)
			err = r.Ready(id, d.Ready)
		case "swap":
			err = r.Swap(id)
		case "draft":
			var d struct {
				Version, Revision int
				Image             string
			}
			if json.Unmarshal(msg.Data, &d) == nil {
				err = r.Draft(id, d.Version, d.Revision, d.Image)
			}
			broadcast = false
		case "rate":
			var d struct{ Version, Index, Stars int }
			if json.Unmarshal(msg.Data, &d) == nil {
				err = r.Rate(id, d.Version, d.Index, d.Stars)
			}
		case "kick":
			var target string
			_ = json.Unmarshal(msg.Data, &target)
			if id == r.Host && target != id && r.Phase == "lobby" {
				r.Remove(target)
				dusenheConnsMu.Lock()
				victim := dusenheConns[target]
				delete(dusenheConns, target)
				dusenheConnsMu.Unlock()
				if victim != nil {
					_ = writeJSON(victim, map[string]string{"type": "removed"})
					_ = victim.Close()
				}
			}
		case "leave":
			r.Remove(id)
			_ = writeJSON(c, map[string]string{"type": "left"})
			broadcastDusenhe(r)
			r.Mu.Unlock()
			return
		case "again":
			if id == r.Host && r.Phase == "finished" {
				r.Phase = "lobby"
				r.Round = 0
				r.Artworks = nil
				r.Used = map[string]bool{}
				for _, p := range r.Players {
					p.Ready = false
					p.Swap = false
					p.Draft = ""
				}
			}
		default:
			broadcast = false
		}
		if err != nil {
			_ = writeJSON(c, map[string]string{"error": err.Error()})
		}
		if broadcast {
			broadcastDusenhe(r)
		}
		r.Mu.Unlock()
	}
}
func runDusenheTicker() {
	t := time.NewTicker(250 * time.Millisecond)
	defer t.Stop()
	for now := range t.C {
		dusenheRoomsMu.Lock()
		rooms := make([]*dusenhe.Room, 0, len(dusenheRooms))
		for _, r := range dusenheRooms {
			rooms = append(rooms, r)
		}
		dusenheRoomsMu.Unlock()
		for _, r := range rooms {
			r.Mu.Lock()
			changed := r.Tick(now)
			for _, p := range append([]*dusenhe.Player(nil), r.Players...) {
				if !p.Connected && !p.DisconnectedAt.IsZero() && now.Sub(p.DisconnectedAt) > 90*time.Second {
					r.Remove(p.ID)
					changed = true
				}
			}
			if changed {
				broadcastDusenhe(r)
			}
			empty := (len(r.Players) == 0 && now.Sub(r.LastActivity) > time.Minute) || now.Sub(r.LastActivity) > 6*time.Hour
			r.Mu.Unlock()
			if empty {
				dusenheRoomsMu.Lock()
				if dusenheRooms[r.Code] == r {
					delete(dusenheRooms, r.Code)
				}
				dusenheRoomsMu.Unlock()
			}
		}
	}
}
