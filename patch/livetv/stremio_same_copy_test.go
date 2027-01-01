package livetv

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/transcode"
)

// dubbedPlayback knows the real tracks of its files a while after opening them.
type dubbedPlayback struct {
	programmeSourcePlayback
	opened   time.Time
	measured time.Duration
}

func (p *dubbedPlayback) PrepareChannel(ctx context.Context, u *core.User, k core.RatingKey, c core.ClientCaps, g string) (*core.PlaySession, error) {
	ps, err := p.programmeSourcePlayback.PrepareChannel(ctx, u, k, c, g)
	p.opened = time.Now()
	ps.Resolution = &core.Resolution{Release: core.Release{ID: fmt.Sprint("copy", len(c.BroadcastExclude))}}
	ps.Info.Estimated = true
	ps.Info.Streams = []core.StreamInfo{{Type: "video"}, {Type: "audio"}}
	return ps, err
}

func (p *dubbedPlayback) Session(string) (*core.PlaySession, bool) {
	info := core.MediaInfo{Duration: time.Hour, Estimated: time.Since(p.opened) < p.measured}
	info.Streams = []core.StreamInfo{{Type: "video"}, {Type: "audio", Language: "eng"}, {Type: "audio", Language: "por"}}
	return &core.PlaySession{Info: info}, true
}

// A title that hiccups on air goes on with the same copy, in the same language.
// Only a copy that keeps stopping gives way to another.
func TestStremioStalledCopyIsOpenedAgain(t *testing.T) {
	stall := errors.New("decoder stalled")
	synctest.Test(t, func(t *testing.T) {
		f := smallBroadcastFormat()
		pb := &dubbedPlayback{measured: time.Second, programmeSourcePlayback: programmeSourcePlayback{ready: map[core.RatingKey]string{}}}
		s := testService(t, Options{Playback: pb, AudioTrack: func(_ context.Context, _ *core.User, _ core.RatingKey, info core.MediaInfo, _ string) int {
			return slices.IndexFunc(info.Streams, func(st core.StreamInfo) bool { return st.Language == "por" })
		}})
		c := testChannel()
		if _, err := s.SaveChannel(t.Context(), c); err != nil {
			t.Fatal(err)
		}
		var audio []int
		runner := &broadcastFakeRunner{decoder: func(_ context.Context, r transcode.DecoderRequest) (transcode.Decoder, error) {
			audio = append(audio, r.AudioIndex)
			return &programmeSourceDecoder{broadcastFakeDecoder: &broadcastFakeDecoder{format: f, closed: make(chan struct{}), value: 90}, life: t.Context()}, nil
		}}
		p := &scheduleBroadcastPlanner{s: s, channel: c, user: core.User{ID: 1, IsOwner: true}, format: f, runner: runner}
		plan := p.programme(Programme{ID: "on", ChannelID: c.ID, Start: time.Now(), End: time.Now().Add(time.Hour), Item: c.Items[0]})
		// watch plays the title for a while, and gives the copies it did without.
		watch := func(length time.Duration, err error) int {
			t.Helper()
			d, release, openErr := plan.open(t.Context())
			if openErr != nil {
				t.Fatal(openErr)
			}
			if last := audio[len(audio)-1]; last != 1 {
				t.Errorf("audio track %d is on, want the dubbed one", last)
			}
			time.Sleep(length)
			d.Close()
			release()
			time.Sleep(time.Until(plan.failed(err)))
			return len(pb.caps[len(pb.caps)-1].BroadcastExclude)
		}
		// The lower third has just left when the line hiccups.
		for i, step := range []struct {
			length  time.Duration
			err     error
			without int
		}{
			{9 * time.Second, stall, 0},
			// The same copy again, which stops three more times.
			{9 * time.Second, stall, 0},
			{time.Second, stall, 0},
			{time.Minute, stall, 0},
			{time.Minute, stall, 0},
			// Another copy, which breaks off much later, and then keeps stopping.
			{11 * time.Minute, io.EOF, 1},
			{11 * time.Minute, io.EOF, 1},
			{time.Second, stall, 1},
			{time.Second, stall, 1},
			{time.Second, stall, 1},
			{time.Second, stall, 1},
			// Copies that never played well are not tried again.
			{time.Second, stall, 2},
			{time.Second, stall, 3},
		} {
			if without := watch(step.length, step.err); without != step.without {
				t.Errorf("opening %d: %d copies are left out, want %d", i+1, without, step.without)
			}
		}
	})
}
