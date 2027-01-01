package onair

import (
	"encoding/json"
	"testing"
)

// The colour chosen in the editor survives saving, and a style without it is
// stored as before.
func TestStremioColorKeyIsSaved(t *testing.T) {
	video := func(extra string) SceneVideo {
		t.Helper()
		scene := map[string]any{}
		raw := `{"id":"lt","role":"ident","name":"Card","video":{"assetDigest":"a","mode":"background","fit":"cover","start":0` + extra + `}}`
		if err := json.Unmarshal([]byte(raw), &scene); err != nil {
			t.Fatal(err)
		}
		repairKeyFields(scene["video"].(map[string]any))
		stored, err := json.Marshal(scene["video"])
		if err != nil {
			t.Fatal(err)
		}
		var v SceneVideo
		if err := json.Unmarshal(stored, &v); err != nil {
			t.Fatalf("%s: %v", stored, err)
		}
		return v
	}
	for _, c := range []struct {
		extra string
		want  SceneVideo
	}{
		{``, SceneVideo{}},
		{`,"keyGreen":true`, SceneVideo{KeyGreen: true}},
		{`,"keyGreen":true,"keyColor":"#0047BB","keyStrength":70`, SceneVideo{KeyGreen: true, KeyColor: "#0047bb", KeyStrength: 70}},
		{`,"keyGreen":true,"keyColor":"blue","keyStrength":900`, SceneVideo{KeyGreen: true, KeyStrength: 100}},
		{`,"keyGreen":true,"keyColor":7,"keyStrength":-4`, SceneVideo{KeyGreen: true}},
	} {
		c.want.AssetDigest, c.want.Mode, c.want.Fit = "a", "background", "cover"
		if got := video(c.extra); got != c.want || !got.validKey() {
			t.Errorf("%q is stored as %+v", c.extra, got)
		}
	}
	if (SceneVideo{KeyColor: "red"}).validKey() || (SceneVideo{KeyStrength: 101}).validKey() {
		t.Error("a wrong colour or strength is accepted")
	}
	if raw, _ := json.Marshal(SceneVideo{AssetDigest: "a"}); string(raw) != `{"assetDigest":"a","mode":"","fit":"","start":0}` {
		t.Errorf("stored as %s", raw)
	}
}
