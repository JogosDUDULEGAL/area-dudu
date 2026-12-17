package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"tierlist/escaladu"
	"time"
)

type escalaTemplate struct {
	ID        string                `json:"id"`
	Name      string                `json:"name"`
	Cards     []escaladu.Footballer `json:"cards"`
	CreatedAt time.Time             `json:"createdAt"`
}

var templateMu sync.Mutex

func templatePath() string {
	dir := os.Getenv("ESCALADU_DATA_DIR")
	if dir == "" {
		dir = "data"
	}
	return filepath.Join(dir, "escaladu-custom.json")
}
func readTemplates() ([]escalaTemplate, error) {
	data, err := os.ReadFile(templatePath())
	if os.IsNotExist(err) {
		return []escalaTemplate{}, nil
	}
	if err != nil {
		return nil, err
	}
	var rows []escalaTemplate
	err = json.Unmarshal(data, &rows)
	return rows, err
}
func templateCards(id string) ([]escaladu.Footballer, bool) {
	templateMu.Lock()
	defer templateMu.Unlock()
	rows, err := readTemplates()
	if err != nil {
		return nil, false
	}
	for _, t := range rows {
		if t.ID == id {
			return append([]escaladu.Footballer(nil), t.Cards...), true
		}
	}
	return nil, false
}
func writeTemplates(rows []escalaTemplate) error {
	path := templatePath()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.Marshal(rows)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), "custom-*.tmp")
	if err != nil {
		return err
	}
	temp := f.Name()
	defer os.Remove(temp)
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(temp, path)
}
func handleEscalaTemplates(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	templateMu.Lock()
	defer templateMu.Unlock()
	rows, err := readTemplates()
	if err != nil {
		http.Error(w, "Não foi possível ler o catálogo", 500)
		return
	}
	if req.Method == "GET" {
		q := strings.ToLower(strings.TrimSpace(req.URL.Query().Get("q")))
		list := []map[string]any{}
		for i := len(rows) - 1; i >= 0; i-- {
			t := rows[i]
			if q != "" && !strings.Contains(strings.ToLower(t.Name), q) {
				continue
			}
			previews := []escaladu.Footballer{}
			for j, c := range t.Cards {
				if j >= 3 {
					break
				}
				previews = append(previews, c)
			}
			list = append(list, map[string]any{"id": t.ID, "name": t.Name, "count": len(t.Cards), "maxPlayers": min(30, len(t.Cards)/7), "previews": previews})
		}
		json.NewEncoder(w).Encode(list)
		return
	}
	if req.Method != "POST" {
		w.WriteHeader(405)
		return
	}
	if !upgrader.CheckOrigin(req) {
		http.Error(w, "Origem inválida", 403)
		return
	}
	var draft escalaTemplate
	req.Body = http.MaxBytesReader(w, req.Body, 25<<20)
	if json.NewDecoder(req.Body).Decode(&draft) != nil {
		http.Error(w, "Dados inválidos ou arquivo muito grande", 400)
		return
	}
	draft.Name = strings.TrimSpace(draft.Name)
	if len([]rune(draft.Name)) < 2 || len([]rune(draft.Name)) > 60 || len(draft.Cards) < 14 || len(draft.Cards) > 300 {
		http.Error(w, "Use um nome de 2–60 caracteres e 14–300 cartas", 400)
		return
	}
	draft.ID = uuid.NewString()
	draft.CreatedAt = time.Now()
	positions := map[string][]string{"GOL": {"GOL"}, "DEF": {"DEF"}, "MC": {"MC"}, "ATA": {"ATA"}, "DEF/MC": {"DEF", "MC"}, "MC/ATA": {"MC", "ATA"}}
	for i := range draft.Cards {
		c := &draft.Cards[i]
		c.Name = strings.TrimSpace(c.Name)
		slots, ok := positions[c.Position]
		if !ok || len([]rune(c.Name)) < 1 || len([]rune(c.Name)) > 40 || c.Overall < 1 || c.Overall > 99 {
			http.Error(w, "Cada carta precisa de nome, posição e overall entre 1 e 99", 400)
			return
		}
		if c.Photo != "" {
			parts := strings.SplitN(c.Photo, ",", 2)
			if len(parts) != 2 || (parts[0] != "data:image/jpeg;base64" && parts[0] != "data:image/png;base64" && parts[0] != "data:image/webp;base64") {
				http.Error(w, "Formato de imagem inválido", 400)
				return
			}
			data, e := base64.StdEncoding.DecodeString(parts[1])
			if e != nil || len(data) > 96*1024 {
				http.Error(w, "Foto deve ter até 96 KB", 400)
				return
			}
		}
		c.ID = fmt.Sprintf("%s-%d", draft.ID, i)
		c.Slots = slots
		c.Club = draft.Name
	}
	probe := escaladu.NewRoom("CHECK")
	probe.Catalog = draft.Cards
	for i := 0; i < 2; i++ {
		id := fmt.Sprint(i)
		probe.AddPlayer(id, id, i == 0)
		probe.Choose(id, "1-1-2", escaladu.Representatives[i].ID)
	}
	if !probe.Start("0", time.Now()) {
		http.Error(w, "Inclua posições suficientes para dois times: 2 goleiros, 2 defensores, 2 meias e 4 atacantes (híbridos podem preencher vagas compatíveis)", 400)
		return
	}
	rows = append(rows, draft)
	if err = writeTemplates(rows); err != nil {
		http.Error(w, "Não foi possível salvar o catálogo em disco", 500)
		return
	}
	w.WriteHeader(201)
	json.NewEncoder(w).Encode(map[string]string{"id": draft.ID, "name": draft.Name})
}
