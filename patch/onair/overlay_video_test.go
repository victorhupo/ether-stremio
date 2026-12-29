package onair

import (
	"encoding/json"
	"testing"
)

// The switch in the editor survives saving, and a style without it is stored as before.
func TestStremioGreenKeyIsSaved(t *testing.T) {
	var v SceneVideo
	if err := json.Unmarshal([]byte(`{"assetDigest":"a","mode":"background","fit":"cover","start":0,"keyGreen":true}`), &v); err != nil || !v.KeyGreen {
		t.Fatalf("the switch was lost: %+v %v", v, err)
	}
	document := map[string]any{"v": 1, "moment": "lowerthird", "duration": 8.0, "poster": 4.0, "layers": []any{map[string]any{"id": "a", "type": "rect", "x": 0.0, "y": 0.0, "w": 10.0, "h": 10.0, "fill": "#ffffff"}}}
	scene := map[string]any{"id": "lt", "role": "lowerthird", "name": "Card", "enabled": true, "weight": 1, "sounds": []any{}, "document": document, "video": map[string]any{"assetDigest": "a", "mode": "background", "fit": "cover", "start": 0.0, "keyGreen": true}}
	raw, err := json.Marshal(scene)
	if err != nil {
		t.Fatal(err)
	}
	var sc StyleScene
	if err := json.Unmarshal(raw, &sc); err != nil || sc.Video == nil || !sc.Video.KeyGreen {
		t.Fatalf("the scene lost the switch: %+v %v", sc.Video, err)
	}
	if raw, _ := json.Marshal(SceneVideo{AssetDigest: "a"}); string(raw) != `{"assetDigest":"a","mode":"","fit":"","start":0}` {
		t.Fatalf("stored as %s", raw)
	}
}
