package livetv

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
)

const (
	// A copy that played this long and then stopped works: its line hiccupped.
	samePlayed = 5 * time.Second
	// One that stops again within this time gives way to another copy.
	sameAgainAfter = 5 * time.Minute
	// So long a file's real audio tracks are waited for, once it has a picture.
	audioFactsWait = 1500 * time.Millisecond
)

// playsAgain reports whether the copy that stopped is opened once more at the
// same place. Another copy may not have the owner's language. A file that ends
// too early, as far as is known, has nothing more to give.
func (s *programmeSourceState) playsAgain(err error, now time.Time) bool {
	if s.release == "" || s.playingSince.IsZero() || now.Sub(s.playingSince) < samePlayed || now.Sub(s.sameAgain) < sameAgainAfter {
		return false
	}
	if errors.Is(err, io.EOF) && (!s.ranOut.IsZero() || len(s.ended) > 0) {
		return false
	}
	s.sameAgain = now
	return true
}

// measuredAudioTrack is the audio track to air of a file that was opened with
// guessed facts, once the real ones are known. It does not hold up the title
// for long.
func (p *scheduleBroadcastPlanner) measuredAudioTrack(ctx context.Context, playback string, info core.MediaInfo, key core.RatingKey) (int, bool) {
	if !info.Estimated || p.s.o.AudioTrack == nil {
		return 0, false
	}
	ctx, cancel := context.WithTimeout(ctx, audioFactsWait)
	defer cancel()
	look := time.NewTicker(50 * time.Millisecond)
	defer look.Stop()
	for {
		if latest, ok := p.s.o.Playback.Session(playback); ok && !latest.Info.Estimated {
			return p.s.programmeAudioTrack(ctx, &p.user, latest.Info, key), true
		}
		select {
		case <-ctx.Done():
			return 0, false
		case <-look.C:
		}
	}
}

// abandonedLevel puts a title that stopped on air in the ordinary log.
func abandonedLevel(p broadcastPlan, now time.Time) slog.Level {
	if p.mediaKey != 0 && !p.start.After(now) {
		return slog.LevelWarn
	}
	return slog.LevelDebug
}
