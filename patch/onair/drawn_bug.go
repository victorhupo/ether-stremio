package onair

import (
	"sync"

	"github.com/braedonsaunders/ether/internal/onair/families"
	"github.com/braedonsaunders/ether/internal/onair/scene"
)

// stockBugLayers has the layer IDs of the corner logos that come with Ether.
var stockBugLayers = sync.OnceValue(func() map[string]bool {
	ids := map[string]bool{"station-bug": true, "station-logo": true, "bug-shadow": true, "Title": true}
	var walk func([]scene.Layer)
	walk = func(layers []scene.Layer) {
		for _, l := range layers {
			ids[l.ID] = true
			walk(l.Layers)
		}
	}
	for id := range families.Names() {
		if doc, err := families.Get(id, "bug"); err == nil {
			walk(doc.Layers)
		}
	}
	return ids
})

// drawnBug reports whether the owner drew this corner logo, so that it airs as
// it is in the editor. A scene with only shapes and the channel's name still
// gives way to a logo set for the style or the channel.
func drawnBug(layers []scene.Layer, logo bool) bool {
	art, own := false, false
	var walk func([]scene.Layer)
	walk = func(layers []scene.Layer) {
		for _, l := range layers {
			if l.Hidden {
				continue
			}
			switch l.Type {
			case "group":
				walk(l.Layers)
				continue
			case "image", "art", "logo":
				art = art || (l.ID != "station-logo" && l.ID != "bug-shadow")
			case "text":
				art = art || l.Text != "{channel.name}"
			}
			own = own || !stockBugLayers()[l.ID]
		}
	}
	walk(layers)
	return art || (own && !logo)
}
