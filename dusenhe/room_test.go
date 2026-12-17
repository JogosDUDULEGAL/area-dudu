package dusenhe

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"os"
	"strings"
	"testing"
	"time"
)

func testRoom(t *testing.T) *Room {
	t.Helper()
	r := NewRoom("DRAW")
	for _, id := range []string{"a", "b", "c"} {
		if e := r.Join(id, id, "token-"+id); e != nil {
			t.Fatal(e)
		}
	}
	return r
}
func beginDrawing(t *testing.T, r *Room) {
	t.Helper()
	if e := r.Start("a"); e != nil {
		t.Fatal(e)
	}
	for _, p := range r.Players {
		if e := r.Ready(p.ID, true); e != nil {
			t.Fatal(e)
		}
	}
	if r.Phase != "drawing" {
		t.Fatal(r.Phase)
	}
}
func TestCategoriesSwapAndPrivateView(t *testing.T) {
	r := testRoom(t)
	if r.SetCategories("b", []string{"Animes"}) == nil {
		t.Fatal("non-host changed categories")
	}
	if e := r.SetCategories("a", []string{"Disney", "Pixar"}); e != nil {
		t.Fatal(e)
	}
	beginDrawing(t, r)
	if r.Character.Categories[0] != "Disney" && r.Character.Categories[0] != "Pixar" {
		t.Fatal("wrong category")
	}
	first := r.Character.ID
	if e := r.Swap("a"); e != nil {
		t.Fatal(e)
	}
	if r.Character.ID != first {
		t.Fatal("one vote is not a majority")
	}
	if e := r.Swap("b"); e != nil {
		t.Fatal(e)
	}
	if r.Character.ID == first {
		t.Fatal("character repeated")
	}
	r.Player("a").Draft = "SECRET-ART"
	v := r.View("b")
	data, _ := json.Marshal(v)
	s := string(data)
	for _, secret := range []string{"SECRET-ART", "references/", "imageSource", "token-a"} {
		if strings.Contains(s, secret) {
			t.Fatal("leaked", secret)
		}
	}
	if v.Reference != nil || v.Artwork != nil || len(v.Scores) != 0 {
		t.Fatal("premature reveal")
	}
	if r.View("a").Draft != "SECRET-ART" {
		t.Fatal("own draft missing")
	}
}
func TestThreeRoundsRatingsAndFinalMeans(t *testing.T) {
	r := testRoom(t)
	beginDrawing(t, r)
	seen := map[string]bool{}
	for round := 1; round <= 3; round++ {
		if r.Round != round {
			t.Fatal("round", r.Round)
		}
		if seen[r.Character.ID] {
			t.Fatal("repeated character")
		}
		seen[r.Character.ID] = true
		r.Player("a").Draft = "art-a"
		for _, p := range r.Players {
			if e := r.Ready(p.ID, true); e != nil {
				t.Fatal(e)
			}
		}
		if r.Phase != "reveal" {
			t.Fatal(r.Phase)
		}
		if r.View("a").Reference == nil {
			t.Fatal("no reference")
		}
		r.Tick(time.Now().Add(6 * time.Second))
		for r.Phase == "rating" {
			a := r.current()
			version, index := r.Version, r.ArtIndex
			if r.Rate(a.Author, version, index, 5) == nil {
				t.Fatal("author voted")
			}
			for _, p := range r.Players {
				if p.ID == a.Author {
					continue
				}
				stars := 1
				if a.Author == "a" {
					stars = 5
				}
				if e := r.Rate(p.ID, version, index, stars); e != nil {
					t.Fatal(e)
				}
			}
		}
		if round < 3 && len(r.View("a").Scores) != 0 {
			t.Fatal("score shown early")
		}
	}
	v := r.View("a")
	if v.Phase != "finished" || len(v.Scores) != 3 {
		t.Fatal(v.Phase)
	}
	if v.Scores[0].ID != "a" || v.Scores[0].Average != 5 || v.Scores[1].Average != 1 {
		t.Fatal(v.Scores)
	}
	if len(v.Scores[0].Rounds) != 3 {
		t.Fatal("missing round scores")
	}
}
func TestDraftVersionsAndTimeout(t *testing.T) {
	r := testRoom(t)
	beginDrawing(t, r)
	var b bytes.Buffer
	_ = png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 1000, 1100)))
	data := "data:image/png;base64," + base64.StdEncoding.EncodeToString(b.Bytes())
	if e := r.Draft("a", r.Version, 2, data); e != nil {
		t.Fatal(e)
	}
	if e := r.Draft("a", r.Version, 1, "bad"); e != nil {
		t.Fatal("stale draft should be ignored")
	}
	if r.Player("a").Draft != data {
		t.Fatal("draft lost")
	}
	if r.Draft("b", r.Version, 1, "bad") == nil {
		t.Fatal("invalid image accepted")
	}
	if !r.Tick(r.Deadline.Add(time.Millisecond)) || r.Phase != "reveal" {
		t.Fatal("timeout did not reveal")
	}
	found := false
	for _, a := range r.Artworks[0] {
		if a.Author == "a" {
			found = a.Image == data
		}
	}
	if !found {
		t.Fatal("unfinished draft not preserved on timeout")
	}
}
func TestLeaveUnblocksVoting(t *testing.T) {
	r := testRoom(t)
	beginDrawing(t, r)
	for _, p := range r.Players {
		_ = r.Ready(p.ID, true)
	}
	r.Tick(time.Now().Add(6 * time.Second))
	a := r.current()
	version, index := r.Version, r.ArtIndex
	waiting := ""
	for _, p := range r.Players {
		if p.ID != a.Author {
			if waiting == "" {
				waiting = p.ID
			} else {
				_ = r.Rate(p.ID, version, index, 1)
			}
		}
	}
	r.Remove(waiting)
	if r.Phase == "rating" && r.ArtIndex == index {
		t.Fatal("departed player blocks votes")
	}
	r.Remove(r.Host)
	if r.Phase != "lobby" || r.Host == "" {
		t.Fatal("host handover / insufficient players")
	}
}
func TestCatalogReferencesAndCoverage(t *testing.T) {
	counts := map[string]int{}
	ids := map[string]bool{}
	for _, c := range Catalog {
		if ids[c.ID] {
			t.Fatal("duplicate id")
		}
		ids[c.ID] = true
		for _, cat := range c.Categories {
			counts[cat]++
		}
		if c.Name == "" || !strings.HasPrefix(c.Source, "https://en.wikipedia.org/") {
			t.Fatal("missing attribution")
		}
		path := ".." + c.Image
		b, e := os.ReadFile(path)
		if e != nil || len(b) < 100 {
			t.Fatal("missing image", path, e)
		}
	}
	for _, cat := range Categories[1:] {
		if counts[cat] < 3 {
			t.Fatal("not enough characters", cat, counts[cat])
		}
	}
}

func TestExchangesReserveRemainingRounds(t *testing.T) {
	r := testRoom(t)
	_ = r.SetCategories("a", []string{"Pixar"})
	beginDrawing(t, r)
	for attempts := 0; attempts < len(Catalog); attempts++ {
		_ = r.Swap("a")
		_ = r.Swap("b")
	}
	if len(r.availableCharacters()) < 2 {
		t.Fatal("exchanges exhausted the next rounds")
	}
	for _, p := range r.Players {
		_ = r.Ready(p.ID, true)
	}
	r.Tick(time.Now().Add(6 * time.Second))
	for r.Phase == "rating" {
		a := r.current()
		index := r.ArtIndex
		for _, p := range r.Players {
			if p.ID != a.Author {
				_ = r.Rate(p.ID, r.Version, index, 3)
			}
		}
	}
	if r.Round != 2 || r.Phase != "drawing" {
		t.Fatal("second round lost", r.Round, r.Phase)
	}
}

func TestNoArtistCapAndRejectZero(t *testing.T) {
	r := NewRoom("MANY")
	for i := 0; i < 25; i++ {
		id := fmt.Sprint(i)
		if e := r.Join(id, id, id); e != nil {
			t.Fatal(e)
		}
	}
	r.Phase = "rating"
	r.Round = 1
	r.Version = 1
	r.Artworks = [][]*Artwork{{{Author: "0", Ratings: map[string]int{}}}}
	if r.Rate("1", 1, 0, 0) == nil {
		t.Fatal("zero allowed")
	}
}
