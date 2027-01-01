package livetv

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/transcode"
)

// countedDecoder numbers its pictures, so that a video that starts over is seen.
type countedDecoder struct {
	transcode.Decoder
	number byte
}

func (d *countedDecoder) Next(ctx context.Context) (transcode.RawFrame, error) {
	f, err := d.Decoder.Next(ctx)
	if err == nil {
		f.Video[1] = d.number
		d.number++
	}
	return f, err
}

// A scene whose video is ready airs from its first picture at its own time, also
// between two segments, and only once. One that opens late starts where segments
// meet, behind a card that stands still. A scene that failed keeps its card moving.
func TestStremioSceneStartsOnce(t *testing.T) {
	const programme, scene, card, after = 80, 200, 30, 90
	for name, test := range map[string]struct {
		starts time.Duration // of the scene
		late   time.Duration // its video is ready so long after that
		airs   time.Duration
	}{
		"ready, between segments": {5 * time.Second, -time.Second, 5 * time.Second},
		"ready, at a segment":     {8 * time.Second, -time.Second, 8 * time.Second},
		"late":                    {5 * time.Second, 1500 * time.Millisecond, 8 * time.Second},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				origin := time.Now()
				format := smallBroadcastFormat()
				open := func(value byte, ready time.Duration) func(context.Context) (transcode.Decoder, func(), error) {
					return func(context.Context) (transcode.Decoder, func(), error) {
						fake := &broadcastFakeDecoder{format: format, value: value, closed: make(chan struct{})}
						return &countedDecoder{Decoder: &delayedMomentDecoder{broadcastFakeDecoder: fake, ready: origin.Add(ready)}}, nil, nil
					}
				}
				ends := test.starts + 6*time.Second
				p := momentDeadlinePlanner{
					programme: broadcastPlan{id: "before", end: origin.Add(test.starts), open: open(programme, 0)},
					moment:    broadcastPlan{id: "scene", element: "upnext", interstitial: true, liveMoment: true, start: origin.Add(test.starts), end: origin.Add(ends), open: open(scene, test.starts+test.late)},
					after:     broadcastPlan{id: "after", start: origin.Add(ends), open: open(after, 0)},
					fallback:  broadcastPlan{id: "reconnecting", open: open(10, 0)},
					card:      broadcastPlan{id: "card", open: open(card, 0)},
				}
				runner := &broadcastFakeRunner{}
				b, err := newBroadcast(t.Context(), runner, p, format)
				if err != nil {
					t.Fatal(err)
				}
				defer b.close()
				if _, err := b.addRendition(t.Context(), "main", core.Decision{MaxHeight: 720}); err != nil {
					t.Fatal(err)
				}
				b.start()
				time.Sleep(ends + 2*time.Second)
				synctest.Wait()
				b.close()
				frames := runner.encoders[0].snapshot()
				tick := func(at time.Duration) int { return int(at * 30 / time.Second) }
				if len(frames) < tick(ends)+30 {
					t.Fatalf("output stopped: %d ticks", len(frames))
				}
				for i := tick(test.starts); i < tick(ends); i++ {
					kind, number := frames[i].Video[0], frames[i].Video[1]
					if i < tick(test.airs) {
						if kind != card || number != frames[tick(test.starts)].Video[1] {
							t.Fatalf("tick %d: picture %d of %d before the scene, want a still card", i, number, kind)
						}
						continue
					}
					if want := byte(i - tick(test.airs)); kind != scene || number != want {
						t.Fatalf("tick %d: picture %d of %d, want picture %d of the scene", i, number, kind, want)
					}
				}
				if frames[tick(ends)].Video[0] != after {
					t.Errorf("the scene ends with %d, want what follows it", frames[tick(ends)].Video[0])
				}
			})
		})
	}

	b := &broadcast{}
	if !b.cardMoves(false) {
		t.Error("a card without a picture takes none")
	}
	b.momentCardFrame = transcode.RawFrame{Video: []byte{1}}
	if b.cardMoves(false) || !b.cardMoves(true) {
		t.Error("only the card of a scene that failed moves")
	}
	b.current = &broadcastInput{frames: make(chan transcode.RawFrame, 1)}
	b.current.frames <- transcode.RawFrame{}
	b.current.decoder = &momentStreamDecoder{coldPlate: true}
	if b.sceneStartsNow(broadcastPlan{id: "scene"}) {
		t.Error("a plate starts between segments; its animation would miss them")
	}
	b.current.decoder = &momentStreamDecoder{}
	if !b.sceneStartsNow(broadcastPlan{id: "scene"}) {
		t.Error("a ready video waits")
	}
	if b.mode = "scene"; b.sceneStartsNow(broadcastPlan{id: "scene"}) {
		t.Error("the video takes over from its card between segments")
	}
}
