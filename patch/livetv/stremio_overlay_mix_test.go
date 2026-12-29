package livetv

import (
	"fmt"
	"image"
	"log/slog"
	"testing"
	"time"

	"github.com/braedonsaunders/ether/internal/onair/raster"
	"github.com/braedonsaunders/ether/internal/onair/scene"
	"github.com/braedonsaunders/ether/internal/transcode"
)

func mixingOverlay(t *testing.T, layers string) *animatedOverlay {
	t.Helper()
	doc, err := scene.Decode([]byte(fmt.Sprintf(`{"v":1,"moment":"lowerthird","duration":8,"poster":4,"slots":[],"layers":[%s],"post":[]}`, layers)))
	if err != nil {
		t.Fatal(err)
	}
	return &animatedOverlay{logger: slog.Default(), doc: doc, span: 8 * time.Second, format: transcode.RawFormat{Width: 320, Height: 180, FPSNum: 30, FPSDen: 1, PixelFormat: "yuv420p"}}
}

// Layers with a blend mode change the programme as if they were drawn over it,
// also while their group fades.
func TestStremioLowerThirdMixesWithTheProgramme(t *testing.T) {
	m := mixingOverlay(t, `{"id":"all","type":"group","opacity":{"keys":[[0,0],[2,1],[8,1]]},"layers":[
		{"id":"multiply","type":"rect","x":120,"y":120,"w":240,"h":240,"fill":"#ff8000","blend":"multiply"},
		{"id":"screen","type":"rect","x":480,"y":120,"w":240,"h":240,"fill":"#204060","blend":"screen"},
		{"id":"overlay","type":"rect","x":840,"y":120,"w":240,"h":240,"fill":"#c04020","blend":"overlay"},
		{"id":"plain","type":"rect","x":1200,"y":120,"w":240,"h":240,"fill":"#ffffff@0.5"}]}`)
	reel, err := m.make(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !reel.mixes() {
		t.Fatal("the lower third does not mix")
	}
	f := m.format
	pixels := f.Width * f.Height
	clamp := func(v int) int { return max(0, min(255, v)) }
	layers := raster.NewSequence(m.doc, m.bindings, f.Width, f.Height)
	for _, programme := range [][3]byte{{60, 128, 128}, {120, 110, 150}, {150, 140, 118}, {200, 128, 128}} {
		for _, at := range []float64{1, 4} {
			frame := make([]byte, pixels*3/2)
			want := image.NewRGBA(image.Rect(0, 0, f.Width, f.Height))
			light, u, v := 298*(int(programme[0])-16)+128, int(programme[1])-128, int(programme[2])-128
			for i := range pixels {
				frame[i] = programme[0]
				want.Pix[4*i] = byte(clamp((light + 459*v) >> 8))
				want.Pix[4*i+1] = byte(clamp((light - 55*u - 136*v) >> 8))
				want.Pix[4*i+2] = byte(clamp((light + 541*u) >> 8))
				want.Pix[4*i+3] = 255
			}
			for i := range pixels / 4 {
				frame[pixels+i], frame[pixels+pixels/4+i] = programme[1], programme[2]
			}
			layers.FrameOver(at, want)
			reel.pictures[int(at*reel.fps)].blend(frame, f, 255)
			for name, x := range map[string]int{"multiply": 40, "screen": 100, "overlay": 160, "plain": 220, "programme": 280} {
				const y = 40
				c := want.RGBAAt(x, y)
				r, g, b := int(c.R), int(c.G), int(c.B)
				wanted := [3]int{16 + (47*r+157*g+16*b+128)/256, 128 + (-26*r-87*g+112*b+128)/256, 128 + (112*r-102*g-10*b+128)/256}
				chroma := pixels + y/2*f.Width/2 + x/2
				got := [3]int{int(frame[y*f.Width+x]), int(frame[chroma]), int(frame[chroma+pixels/4])}
				for i := range 3 {
					if d := got[i] - wanted[i]; d < -4 || d > 4 {
						t.Errorf("%s over %v at %v s: %v, want %v", name, programme, at, got, wanted)
						break
					}
				}
				if name == "programme" && got != [3]int{int(programme[0]), int(programme[1]), int(programme[2])} {
					t.Errorf("the programme changed outside the lower third: %v", got)
				}
			}
		}
	}
}

// A lower third without movement is still made into a picture when it mixes,
// and one that covers the programme plays without mixing.
func TestStremioLowerThirdMixesWhenItCan(t *testing.T) {
	still := mixingOverlay(t, `{"id":"title","type":"rect","x":120,"y":120,"w":240,"h":240,"fill":"#ff8000","blend":"multiply"}`)
	reel, err := still.make(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if reel.moves() || !reel.mixes() || !reel.pictures[0].visible() {
		t.Error("a still lower third does not mix")
	}
	cover := mixingOverlay(t, `{"id":"all","type":"rect","x":0,"y":0,"w":1920,"h":1080,"fill":"#ff8000","blend":"multiply","opacity":{"keys":[[0,0],[1,1]]}}`)
	if reel, err = cover.make(t.Context()); err != nil {
		t.Fatal(err)
	}
	if reel.mixes() || !reel.moves() {
		t.Error("a lower third over the whole programme mixes with it")
	}
}
