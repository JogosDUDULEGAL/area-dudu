package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"tierlist/perfil"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

var (
	perfilRooms   = make(map[string]*perfil.Room)
	perfilRoomsMu sync.RWMutex

	perfilConns       = make(map[string]*websocket.Conn)
	perfilConnsMu     sync.RWMutex
	perfilBroadcastMu sync.Mutex
)

func createPerfilRoom() *perfil.Room {
	perfilRoomsMu.Lock()
	defer perfilRoomsMu.Unlock()
	for {
		code := generateCode()
		if _, exists := perfilRooms[code]; !exists {
			room := perfil.NewRoom(code)
			perfilRooms[code] = room
			return room
		}
	}
}

func getPerfilRoom(code string) *perfil.Room {
	perfilRoomsMu.RLock()
	defer perfilRoomsMu.RUnlock()
	return perfilRooms[code]
}

func broadcastPerfilView(room *perfil.Room) {
	perfilBroadcastMu.Lock()
	defer perfilBroadcastMu.Unlock()
	perfilConnsMu.RLock()
	defer perfilConnsMu.RUnlock()
	for _, id := range room.PlayerIDs() {
		conn := perfilConns[id]
		if conn == nil {
			continue
		}
		if view := room.ViewForPlayer(id); view != nil {
			if err := writeJSON(conn, view); err != nil {
				log.Printf("perdufil: erro ao atualizar %s: %v", id, err)
			}
		}
	}
}

func perfilError(conn *websocket.Conn, code string) {
	_ = writeJSON(conn, map[string]string{"error": code})
}

func handlePerfilWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("perdufil: upgrade error: %v", err)
		return
	}
	conn.SetReadLimit(4096)

	var room *perfil.Room
	var playerID string
	defer func() {
		_ = conn.Close()
		if playerID == "" {
			return
		}
		perfilConnsMu.Lock()
		current := perfilConns[playerID] == conn
		if current {
			delete(perfilConns, playerID)
			if room != nil {
				room.Disconnect(playerID)
			}
		}
		perfilConnsMu.Unlock()
		if current && room != nil {
			broadcastPerfilView(room)
		}
	}()

	for {
		_, payload, err := conn.ReadMessage()
		if err != nil {
			return
		}
		var msg WSMessage
		if json.Unmarshal(payload, &msg) != nil {
			continue
		}
		if playerID != "" {
			perfilConnsMu.RLock()
			current := perfilConns[playerID] == conn
			perfilConnsMu.RUnlock()
			if !current {
				return
			}
		}

		switch msg.Type {
		case "join":
			if playerID != "" {
				continue
			}
			var join JoinMsg
			_ = json.Unmarshal(msg.Data, &join)
			join.Name = strings.TrimSpace(join.Name)
			join.Code = strings.ToUpper(strings.TrimSpace(join.Code))

			var previous *websocket.Conn
			if join.Token != "" {
				room = getPerfilRoom(join.Code)
				if room == nil {
					perfilError(conn, "sessao_expirada")
					return
				}
				playerID, join.Name = room.Resume(join.Token)
				if playerID == "" {
					perfilError(conn, "sessao_expirada")
					return
				}
				perfilConnsMu.Lock()
				previous = perfilConns[playerID]
				perfilConns[playerID] = conn
				perfilConnsMu.Unlock()
			} else {
				if join.Name == "" || len([]rune(join.Name)) > 20 {
					perfilError(conn, "nome_invalido")
					continue
				}
				if join.Code == "" {
					room = createPerfilRoom()
				} else {
					room = getPerfilRoom(join.Code)
					if room == nil {
						perfilError(conn, "sala_nao_encontrada")
						continue
					}
				}
				playerID = uuid.New().String()
				if _, reason := room.AddPlayer(playerID, join.Name, join.Code == ""); reason != "" {
					perfilError(conn, reason)
					playerID, room = "", nil
					continue
				}
				join.Token = uuid.New().String()
				room.SetSession(playerID, join.Token)
				perfilConnsMu.Lock()
				perfilConns[playerID] = conn
				perfilConnsMu.Unlock()
			}

			if previous != nil && previous != conn {
				_ = writeJSON(previous, map[string]string{"type": "sessionReplaced"})
				_ = previous.Close()
			}
			_ = writeJSON(conn, map[string]any{
				"type": "joined", "code": room.Code, "token": join.Token,
				"name": join.Name, "host": room.IsHost(playerID),
			})
			broadcastPerfilView(room)

		case "ping":
			_ = writeJSON(conn, map[string]string{"type": "pong"})
		case "updateProfile":
			var profileData struct {
				Color  string `json:"color"`
				Animal string `json:"animal"`
			}
			if room != nil && json.Unmarshal(msg.Data, &profileData) == nil {
				if reason := room.SetProfile(playerID, profileData.Color, profileData.Animal); reason != "" {
					perfilError(conn, reason)
				} else {
					broadcastPerfilView(room)
				}
			}
		case "start":
			if room != nil && room.Start(playerID) {
				broadcastPerfilView(room)
			}
		case "ready":
			if room != nil && room.Ready(playerID) {
				broadcastPerfilView(room)
			}
		case "roll":
			if room != nil && room.RollDie(playerID, time.Now()) {
				broadcastPerfilView(room)
			}
		case "chooseHint":
			var choice struct {
				Number int `json:"number"`
			}
			if room != nil && json.Unmarshal(msg.Data, &choice) == nil && room.SelectHint(playerID, choice.Number) {
				broadcastPerfilView(room)
			}
		case "guess":
			var guess struct {
				Text string `json:"text"`
			}
			if room != nil && json.Unmarshal(msg.Data, &guess) == nil {
				if room.GuessWasUsed(guess.Text) {
					perfilError(conn, "chute_repetido")
				} else if room.SubmitGuess(playerID, guess.Text) {
					broadcastPerfilView(room)
				}
			}
		case "chooseCard":
			var d struct {
				Index int `json:"index"`
			}
			if room != nil && json.Unmarshal(msg.Data, &d) == nil && room.ChooseCard(playerID, d.Index) {
				broadcastPerfilView(room)
			}
		case "pass":
			if room != nil && room.Pass(playerID) {
				broadcastPerfilView(room)
			}
		case "chooseBonusHint":
			var choice struct {
				Number int `json:"number"`
			}
			if room != nil && json.Unmarshal(msg.Data, &choice) == nil && room.SelectBonusHint(playerID, choice.Number) {
				broadcastPerfilView(room)
			}
		case "bonusGuess":
			var guess struct {
				Text string `json:"text"`
			}
			if room != nil && json.Unmarshal(msg.Data, &guess) == nil && room.SubmitBonusGuess(playerID, guess.Text) {
				broadcastPerfilView(room)
			}
		case "bonusPass":
			if room != nil && room.PassBonus(playerID) {
				broadcastPerfilView(room)
			}
		case "continue":
			if room != nil && room.Continue(playerID) {
				broadcastPerfilView(room)
			}
		case "returnLobby":
			if room != nil && room.ReturnToLobby(playerID) {
				broadcastPerfilView(room)
			}
		case "leave":
			if room != nil {
				room.Leave(playerID)
				broadcastPerfilView(room)
			}
			return
		case "kick":
			var target struct {
				PlayerID string `json:"playerID"`
			}
			if room != nil && json.Unmarshal(msg.Data, &target) == nil && room.Kick(playerID, target.PlayerID) {
				perfilConnsMu.RLock()
				kicked := perfilConns[target.PlayerID]
				perfilConnsMu.RUnlock()
				if kicked != nil {
					perfilError(kicked, "removido")
					_ = kicked.Close()
				}
				broadcastPerfilView(room)
			}
		}
	}
}

func runPerfilExpiryTicker() {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for now := range ticker.C {
		perfilRoomsMu.RLock()
		allRooms := make([]*perfil.Room, 0, len(perfilRooms))
		for _, room := range perfilRooms {
			allRooms = append(allRooms, room)
		}
		perfilRoomsMu.RUnlock()
		for _, room := range allRooms {
			if room.AdvanceExpired(now) {
				broadcastPerfilView(room)
			}
		}
	}
}
