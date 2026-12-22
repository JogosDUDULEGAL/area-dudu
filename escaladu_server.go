package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"tierlist/escaladu"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

var escalaRooms = map[string]*escaladu.Room{}
var escalaRoomsMu sync.RWMutex
var escalaConns = map[string]*websocket.Conn{}
var escalaConnsMu sync.RWMutex
var escalaBroadcastMu sync.Mutex

func createEscalaRoom() *escaladu.Room {
	escalaRoomsMu.Lock()
	defer escalaRoomsMu.Unlock()
	for {
		code := generateCode()
		if escalaRooms[code] == nil {
			room := escaladu.NewRoom(code)
			escalaRooms[code] = room
			return room
		}
	}
}
func getEscalaRoom(code string) *escaladu.Room {
	escalaRoomsMu.RLock()
	defer escalaRoomsMu.RUnlock()
	return escalaRooms[code]
}
func broadcastEscala(room *escaladu.Room) {
	escalaBroadcastMu.Lock()
	defer escalaBroadcastMu.Unlock()
	escalaConnsMu.RLock()
	defer escalaConnsMu.RUnlock()
	for _, id := range room.PlayerIDs() {
		if conn := escalaConns[id]; conn != nil {
			if view := room.ViewForPlayer(id); view != nil {
				_ = writeJSON(conn, view)
			}
		}
	}
}
func escalaError(conn *websocket.Conn, code string) {
	_ = writeJSON(conn, map[string]string{"error": code})
}

func handleEscalaWebSocket(w http.ResponseWriter, req *http.Request) {
	conn, err := upgrader.Upgrade(w, req, nil)
	if err != nil {
		return
	}
	conn.SetReadLimit(8192)
	var room *escaladu.Room
	var playerID string
	defer func() {
		_ = conn.Close()
		if playerID != "" {
			escalaConnsMu.Lock()
			current := escalaConns[playerID] == conn
			if current {
				delete(escalaConns, playerID)
				if room != nil {
					room.Disconnect(playerID)
				}
			}
			escalaConnsMu.Unlock()
			if current && room != nil {
				broadcastEscala(room)
			}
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
		switch msg.Type {
		case "join":
			if playerID != "" {
				continue
			}
			var join JoinMsg
			_ = json.Unmarshal(msg.Data, &join)
			join.Name = strings.TrimSpace(join.Name)
			join.Code = strings.ToUpper(strings.TrimSpace(join.Code))
			var old *websocket.Conn
			if join.Token != "" {
				room = getEscalaRoom(join.Code)
				if room == nil {
					escalaError(conn, "sessao_expirada")
					return
				}
				playerID, join.Name = room.Resume(join.Token)
				if playerID == "" {
					escalaError(conn, "sessao_expirada")
					return
				}
			}
			if join.Token == "" {
				if join.Name == "" || len([]rune(join.Name)) > 20 {
					escalaError(conn, "nome_invalido")
					continue
				}
				if join.Code == "" {
					var customCards []escaladu.Footballer
					if join.TemplateID != "" {
						var ok bool
						customCards, ok = templateCards(join.TemplateID)
						if !ok {
							escalaError(conn, "catalogo_nao_encontrado")
							continue
						}
					}
					room = createEscalaRoom()
					room.HideOveralls = join.HideOveralls
					room.Catalog = customCards
					room.TemplateID = join.TemplateID
				} else {
					room = getEscalaRoom(join.Code)
					if room == nil {
						escalaError(conn, "sala_nao_encontrada")
						continue
					}
				}
				playerID = uuid.NewString()
				if _, reason := room.AddPlayer(playerID, join.Name, join.Code == ""); reason != "" {
					escalaError(conn, reason)
					playerID = ""
					room = nil
					continue
				}
				join.Token = uuid.NewString()
				room.SetSession(playerID, join.Token)
			}
			escalaConnsMu.Lock()
			old = escalaConns[playerID]
			escalaConns[playerID] = conn
			escalaConnsMu.Unlock()
			if old != nil && old != conn {
				_ = old.Close()
			}
			_ = writeJSON(conn, map[string]any{"type": "joined", "code": room.Code, "token": join.Token, "name": join.Name})
			broadcastEscala(room)
		case "overallVisibility":
			var d struct {
				Hidden bool `json:"hidden"`
			}
			if room != nil && json.Unmarshal(msg.Data, &d) == nil && room.SetOverallVisibility(playerID, d.Hidden) {
				broadcastEscala(room)
			}
		case "choose":
			// Team setup is handled below.
			var d struct {
				FormationID      string `json:"formationId"`
				RepresentativeID string `json:"representativeId"`
			}
			if room != nil && json.Unmarshal(msg.Data, &d) == nil && room.Choose(playerID, d.FormationID, d.RepresentativeID) {
				broadcastEscala(room)
			} else {
				escalaError(conn, "clube_indisponivel")
			}
		case "start":
			if room != nil {
				room.Start(playerID, time.Now())
				broadcastEscala(room)
			}
		case "competition":
			var d struct {
				LeagueLimit int `json:"leagueLimit"`
				CupSize     int `json:"cupSize"`
			}
			if room != nil && json.Unmarshal(msg.Data, &d) == nil && room.Competition(playerID, d.LeagueLimit, d.CupSize) {
				broadcastEscala(room)
			}
		case "restart":
			if room != nil && room.Restart(playerID) {
				broadcastEscala(room)
			}
		case "penaltyChoice":
			var d struct {
				FixtureID string `json:"fixtureId"`
				PenaltyID string `json:"penaltyId"`
				Corner    int    `json:"corner"`
			}
			if room != nil && json.Unmarshal(msg.Data, &d) == nil && room.PenaltyChoice(playerID, d.FixtureID, d.PenaltyID, d.Corner) {
				broadcastEscala(room)
			}
		case "bid":
			var d struct {
				Increment int `json:"increment"`
			}
			if room != nil && json.Unmarshal(msg.Data, &d) == nil && room.Bid(playerID, d.Increment) {
				broadcastEscala(room)
			}
		case "readyMatch":
			if room != nil && room.ReadyMatch(playerID, time.Now()) {
				broadcastEscala(room)
			}
		case "place":
			var d struct {
				CardID string `json:"cardId"`
				Target int    `json:"target"`
			}
			if room != nil && json.Unmarshal(msg.Data, &d) == nil && room.Place(playerID, d.CardID, d.Target) {
				broadcastEscala(room)
			} else {
				escalaError(conn, "posicao_invalida")
			}
		case "tactics":
			var d struct {
				Tactics escaladu.Tactics `json:"tactics"`
				Confirm bool             `json:"confirm"`
			}
			if room != nil && json.Unmarshal(msg.Data, &d) == nil && room.SetTactics(playerID, d.Tactics, d.Confirm) {
				broadcastEscala(room)
			} else {
				escalaError(conn, "tatica_invalida")
			}
		case "liveTactic":
			var d struct {
				Kind  string `json:"kind"`
				Value int    `json:"value"`
			}
			if room != nil && json.Unmarshal(msg.Data, &d) == nil && room.LiveTactic(playerID, d.Kind, d.Value) {
				broadcastEscala(room)
			} else {
				escalaError(conn, "aguarde_tatica")
			}
		case "pass":
			if room != nil && room.Pass(playerID, time.Now()) {
				broadcastEscala(room)
			}
		case "nextRound":
			if room != nil && room.NextRound(playerID) {
				broadcastEscala(room)
			}
		case "kick":
			var d struct {
				PlayerID string `json:"playerId"`
			}
			if room != nil && json.Unmarshal(msg.Data, &d) == nil && room.Kick(playerID, d.PlayerID) {
				escalaConnsMu.RLock()
				kicked := escalaConns[d.PlayerID]
				escalaConnsMu.RUnlock()
				if kicked != nil {
					escalaError(kicked, "removido")
					_ = kicked.Close()
				}
				broadcastEscala(room)
			}
		case "leave":
			if room != nil {
				room.Leave(playerID)
				broadcastEscala(room)
			}
			return
		}
	}
}

func runEscalaExpiryTicker() {
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for now := range ticker.C {
		escalaRoomsMu.RLock()
		rooms := make([]*escaladu.Room, 0, len(escalaRooms))
		for _, room := range escalaRooms {
			rooms = append(rooms, room)
		}
		escalaRoomsMu.RUnlock()
		for _, room := range rooms {
			if room.AdvanceExpired(now) {
				broadcastEscala(room)
			}
		}
	}
}
