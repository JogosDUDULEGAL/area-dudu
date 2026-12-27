package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"tierlist/palavriadu"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

var palavriaRooms = map[string]*palavriadu.Room{}
var palavriaRoomsMu sync.RWMutex
var palavriaConns = map[string]*websocket.Conn{}
var palavriaConnsMu sync.RWMutex
var palavriaBroadcastMu sync.Mutex

func createPalavriaRoom() *palavriadu.Room {
	palavriaRoomsMu.Lock()
	defer palavriaRoomsMu.Unlock()
	for {
		c := generateCode()
		if palavriaRooms[c] == nil {
			r := palavriadu.NewRoom(c)
			palavriaRooms[c] = r
			return r
		}
	}
}
func getPalavriaRoom(c string) *palavriadu.Room {
	palavriaRoomsMu.RLock()
	defer palavriaRoomsMu.RUnlock()
	return palavriaRooms[c]
}
func broadcastPalavria(r *palavriadu.Room) {
	palavriaBroadcastMu.Lock()
	defer palavriaBroadcastMu.Unlock()
	palavriaConnsMu.RLock()
	defer palavriaConnsMu.RUnlock()
	for _, id := range r.PlayerIDs() {
		if c := palavriaConns[id]; c != nil {
			if v := r.ViewForPlayer(id); v != nil {
				_ = writeJSON(c, v)
			}
		}
	}
}
func palavriaError(c *websocket.Conn, e string) { _ = writeJSON(c, map[string]string{"error": e}) }

func handlePalavriaWebSocket(w http.ResponseWriter, req *http.Request) {
	c, err := upgrader.Upgrade(w, req, nil)
	if err != nil {
		return
	}
	c.SetReadLimit(8192)
	var room *palavriadu.Room
	var playerID string
	defer func() {
		_ = c.Close()
		if playerID != "" {
			palavriaConnsMu.Lock()
			current := palavriaConns[playerID] == c
			if current {
				delete(palavriaConns, playerID)
				room.Disconnect(playerID)
			}
			palavriaConnsMu.Unlock()
			if current {
				broadcastPalavria(room)
			}
		}
	}()
	for {
		_, raw, err := c.ReadMessage()
		if err != nil {
			return
		}
		var msg WSMessage
		if json.Unmarshal(raw, &msg) != nil {
			continue
		}
		if playerID != "" {
			palavriaConnsMu.RLock()
			current := palavriaConns[playerID] == c
			palavriaConnsMu.RUnlock()
			if !current {
				return
			}
		}
		switch msg.Type {
		case "join":
			if playerID != "" {
				continue
			}
			var j JoinMsg
			_ = json.Unmarshal(msg.Data, &j)
			j.Name = strings.TrimSpace(j.Name)
			j.Code = strings.ToUpper(strings.TrimSpace(j.Code))
			var old *websocket.Conn
			if j.Token != "" {
				room = getPalavriaRoom(j.Code)
				if room == nil {
					palavriaError(c, "sessao_expirada")
					return
				}
				playerID, j.Name = room.Resume(j.Token)
				if playerID == "" {
					palavriaError(c, "sessao_expirada")
					return
				}
			} else {
				if j.Name == "" || len([]rune(j.Name)) > 20 {
					palavriaError(c, "nome_invalido")
					continue
				}
				if j.Code == "" {
					room = createPalavriaRoom()
				} else {
					room = getPalavriaRoom(j.Code)
					if room == nil {
						palavriaError(c, "sala_nao_encontrada")
						continue
					}
				}
				playerID = uuid.NewString()
				if _, reason := room.AddPlayer(playerID, j.Name, j.Code == ""); reason != "" {
					palavriaError(c, reason)
					playerID = ""
					room = nil
					continue
				}
				j.Token = uuid.NewString()
				room.SetSession(playerID, j.Token)
			}
			palavriaConnsMu.Lock()
			old = palavriaConns[playerID]
			palavriaConns[playerID] = c
			palavriaConnsMu.Unlock()
			if old != nil && old != c {
				_ = writeJSON(old, map[string]string{"type": "sessionReplaced"})
				_ = old.Close()
			}
			_ = writeJSON(c, map[string]any{"type": "joined", "code": room.Code, "token": j.Token, "name": j.Name, "host": room.IsHost(playerID)})
			broadcastPalavria(room)
		case "setTheme":
			var d struct {
				Theme string `json:"theme"`
			}
			if room != nil && json.Unmarshal(msg.Data, &d) == nil && room.SetTheme(playerID, d.Theme) {
				broadcastPalavria(room)
			}
		case "start":
			if room != nil && room.Start(playerID) {
				broadcastPalavria(room)
			}
		case "ready":
			if room != nil && room.Ready(playerID) {
				broadcastPalavria(room)
			}
		case "answer":
			var d struct {
				Text string `json:"text"`
			}
			if room != nil && json.Unmarshal(msg.Data, &d) == nil && room.SubmitAnswer(playerID, d.Text) {
				broadcastPalavria(room)
			}
		case "answerDraft":
			var d struct {
				Text string `json:"text"`
			}
			if room != nil && json.Unmarshal(msg.Data, &d) == nil {
				room.SaveDraft(playerID, d.Text)
			}
		case "editAnswer":
			if room != nil && room.EditAnswer(playerID) {
				broadcastPalavria(room)
			}
		case "vote":
			var d struct {
				OptionID string `json:"optionId"`
			}
			if room != nil && json.Unmarshal(msg.Data, &d) == nil && room.Vote(playerID, d.OptionID) {
				broadcastPalavria(room)
			}
		case "exactVote":
			var d struct {
				PlayerID  string   `json:"playerId"`
				PlayerIDs []string `json:"playerIds"`
			}
			if room != nil && json.Unmarshal(msg.Data, &d) == nil {
				if d.PlayerID != "" && d.PlayerID != "none" {
					d.PlayerIDs = []string{d.PlayerID}
				}
				if room.ExactVotes(playerID, d.PlayerIDs) {
					broadcastPalavria(room)
				}
			}
		case "revealAnswer":
			if room != nil && room.RevealAnswer(playerID) {
				broadcastPalavria(room)
			}
		case "leave":
			if room != nil {
				room.Leave(playerID)
				broadcastPalavria(room)
			}
			return
		case "kick":
			var d struct {
				PlayerID string `json:"playerId"`
			}
			if room != nil && json.Unmarshal(msg.Data, &d) == nil && room.Kick(playerID, d.PlayerID) {
				palavriaConnsMu.RLock()
				k := palavriaConns[d.PlayerID]
				palavriaConnsMu.RUnlock()
				if k != nil {
					palavriaError(k, "removido")
					_ = k.Close()
				}
				broadcastPalavria(room)
			}
		}
	}
}
func runPalavriaExpiryTicker() {
	t := time.NewTicker(250 * time.Millisecond)
	defer t.Stop()
	for now := range t.C {
		palavriaRoomsMu.RLock()
		rs := make([]*palavriadu.Room, 0, len(palavriaRooms))
		for _, r := range palavriaRooms {
			rs = append(rs, r)
		}
		palavriaRoomsMu.RUnlock()
		for _, r := range rs {
			if r.AdvanceExpired(now) {
				broadcastPalavria(r)
			}
		}
	}
}
