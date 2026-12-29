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
	scene := map[string]any{"video": map[string]any{"assetDigest": "a", "mode": "background", "fit": "cover", "start": 0.0, "keyGreen": true}}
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
