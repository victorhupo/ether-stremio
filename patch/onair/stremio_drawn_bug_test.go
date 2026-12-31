package onair

import (
	"log/slog"
	"testing"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/onair/scene"
	"github.com/braedonsaunders/ether/internal/store"
)

// A corner logo drawn in the editor airs as drawn. Ether used to replace it
// with the channel's name.
func TestStremioDrawnCornerLogoAirs(t *testing.T) {
	db, err := store.Open(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	svc, err := New(Options{DB: db, Dir: t.TempDir(), Logger: slog.Default()})
	if err != nil {
		t.Fatal(err)
	}
	defer svc.Close()
	look := cloneSeededLook(t, svc, "drawn-logo", "Drawn logo")
	logo := showcaseBugSrc("showcase-80")
	overlay := func(channel string, layers ...scene.Layer) scene.Document {
		t.Helper()
		look.Bug = nil
		look.Scenes = []StyleScene{{ID: "corner", Name: "Corner", Role: "bug", Enabled: true, Weight: 1, Document: scene.Document{
			V: 1, Moment: "bug", Duration: 8, Poster: 3, Layers: layers, Post: []scene.Effect{{Type: "vignette", Amount: .2}},
		}}}
		svc.mu.Lock()
		svc.looks[look.ID] = look
		svc.mu.Unlock()
		doc, bind, ok := svc.Overlay(t.Context(), core.ClipRequest{LookID: look.ID, Moment: "bug", Bind: map[string]string{"channel.name": "teste"}, Art: map[string]string{"channel.logo": channel}})
		if !ok {
			t.Fatal("no corner logo")
		}
		if bind.Tokens["bug.fadeBreaks"] != true {
			t.Error("the fade option was lost")
		}
		if len(doc.Post) != 0 {
			t.Error("the scene's finishing would cover the programme")
		}
		return doc
	}
	plate := scene.Layer{ID: "bg", Type: "rect", W: 1920.0, H: 1080.0, Fill: "#000000"}
	mine := scene.Layer{ID: "image-1", Type: "image", Src: logo, X: 1000.0, Y: 400.0, W: 300.0, H: 200.0}
	if doc := overlay("", plate, mine); len(doc.Layers) != 1 || doc.Layers[0].ID != "image-1" || doc.Layers[0].X != 1000.0 {
		t.Errorf("the drawn logo airs as %+v", doc.Layers)
	}
	name := scene.Layer{ID: "text-1", Type: "text", Text: "{channel.name}", X: 100.0, Y: 100.0}
	if doc := overlay("", name); doc.Layers[0].ID != "text-1" {
		t.Errorf("the drawn name airs as %+v", doc.Layers)
	}
	if doc := overlay(logo, name); doc.Layers[0].ID != "station-bug" || doc.Layers[0].Layers[1].Src != logo {
		t.Errorf("the channel's logo airs as %+v", doc.Layers)
	}
	stock := scene.Layer{ID: "station-bug", Type: "group", Layers: []scene.Layer{{ID: "bug-shadow", Type: "text", Text: "{channel.name}"}, {ID: "Title", Type: "text", Text: "{channel.name}"}}}
	if doc := overlay("", stock); doc.Layers[0].ID != "station-bug" || doc.Layers[0].X == nil {
		t.Errorf("the stock corner logo ignores its settings: %+v", doc.Layers)
	}
}
