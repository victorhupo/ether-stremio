package livetv

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
)

// BlockOpening is the Library video that airs, with its own sound, when a block
// starts. Blocks without one start with their first title.
type BlockOpening struct {
	Digest     string `json:"digest"`
	DurationMS int64  `json:"durationMs,omitempty"`
}

const openingSlate = "opening"

// videoLibrary knows how long the owner's videos last.
type videoLibrary interface {
	VideoLength(ctx context.Context, digest string) (time.Duration, error)
}

// measureOpenings fills in the length of newly chosen openings. Scheduling reads
// it from the channel, and does no work of its own.
func (s *Service) measureOpenings(ctx context.Context, c *Channel) error {
	if !slices.ContainsFunc(c.Blocks, func(b Block) bool { return b.Opening != nil }) {
		return nil
	}
	c.Blocks = slices.Clone(c.Blocks)
	for i := range c.Blocks {
		b := &c.Blocks[i]
		if b.Opening == nil {
			continue
		}
		opening := *b.Opening
		b.Opening = nil
		if opening.Digest == "" {
			continue
		}
		if len(opening.Digest) != 64 || strings.Trim(opening.Digest, "0123456789abcdef") != "" {
			return fmt.Errorf("invalid block opening")
		}
		if opening.DurationMS <= 0 {
			library, ok := s.o.Graphics.(videoLibrary)
			if !ok {
				return fmt.Errorf("the video library is unavailable")
			}
			length, err := library.VideoLength(ctx, opening.Digest)
			if err != nil {
				return fmt.Errorf("choose a video of the Library for the block opening: %w", err)
			}
			opening.DurationMS = length.Milliseconds()
		}
		if opening.DurationMS >= int64(b.End-b.Start)*time.Minute.Milliseconds() {
			return fmt.Errorf("the block opening must be shorter than its block")
		}
		b.Opening = &opening
	}
	return nil
}

// prepareOpenings makes the files of a saved channel's openings, long before they
// air. The ones that are ready need no work.
func (s *Service) prepareOpenings(c Channel) {
	if s.o.Graphics == nil || !c.Enabled {
		return
	}
	for _, b := range c.Blocks {
		if b.Opening != nil {
			s.o.Graphics.Ensure(s.serviceContext(), openingRequest(c.ID, *b.Opening))
		}
	}
}

// openingRequest has nothing of the channel's style, so that a change of style
// doesn't make the same video again.
func openingRequest(channelID string, opening BlockOpening) core.ClipRequest {
	return core.ClipRequest{
		Moment:        openingSlate,
		ChannelID:     channelID,
		AssetDigest:   opening.Digest,
		AssetDuration: time.Duration(opening.DurationMS) * time.Millisecond,
		Bind:          map[string]string{},
		Art:           map[string]string{},
	}
}

func (c Channel) openingRequest(p Programme) core.ClipRequest {
	for _, b := range c.Blocks {
		if b.ID == p.BlockID && b.Opening != nil {
			return openingRequest(c.ID, *b.Opening)
		}
	}
	return openingRequest(c.ID, BlockOpening{})
}

func (c Channel) hasOpenings() bool {
	return c.clipDuration != nil && slices.ContainsFunc(c.Blocks, func(b Block) bool { return b.Opening != nil })
}

// blockOpening is what airs as a block comes on, for the first time in its day: a
// block goes on without it after a pinned slot.
func (c Channel) blockOpening(b calendarBlock, opened map[int]bool) Item {
	first := !opened[b.slot]
	opened[b.slot] = true
	if !first || b.Opening == nil || c.clipDuration == nil {
		return Item{}
	}
	return Item{Slate: openingSlate, Title: orText(b.Name, "Opening"), DurationMS: b.Opening.DurationMS}
}

// openBlock airs the opening and says when the first title starts. The block's
// end stays where it is.
func (c *Channel) openBlock(out *[]Programme, anchor, end, from, until time.Time) time.Time {
	length := time.Duration(c.programmingOpening.DurationMS) * time.Millisecond
	first := anchor.Add(length)
	if length <= 0 || !first.Before(end) {
		c.programmingOpening = Item{}
		return anchor
	}
	appendProgramme(out, *c, c.programmingOpening, anchor, first, from, until)
	return first
}

// openedBlock keeps the titles of a block in their places after its opening.
type openedBlock struct {
	length time.Duration
	first  time.Time // the first title's start, when the opening took part of its place
	align  time.Duration
	loc    *time.Location
}

func (c Channel) openedBlock(anchor time.Time, align time.Duration, loc *time.Location) openedBlock {
	o := openedBlock{length: time.Duration(c.programmingOpening.DurationMS) * time.Millisecond, align: align, loc: loc}
	if o.length > 0 && align > 0 {
		if start := anchor.Add(-o.length); snapForward(start, align, loc).Equal(start) {
			o.first = anchor
		}
	}
	return o
}

// finish takes the opening's time from a title that would otherwise pass the next
// start on the clock, or the end of a block that only airs what fits.
func (o openedBlock) finish(cursor, finish, end time.Time, fits bool) time.Time {
	if o.length <= 0 {
		return finish
	}
	if cursor.Equal(o.first) {
		finish = minTime(finish, snapForward(finish.Add(-o.length), o.align, o.loc))
	}
	if fits && finish.After(end) && !finish.After(end.Add(o.length)) {
		finish = end
	}
	return finish
}

// withoutOpenings is the guide's view: an opening is no entry of its own, and its
// time belongs to what was on before, as with the other graphics.
func withoutOpenings(ps []Programme, c Channel) []Programme {
	if !c.hasOpenings() {
		return ps
	}
	out := make([]Programme, 0, len(ps))
	for _, p := range ps {
		if p.Item.Key != 0 || p.Item.Slate != openingSlate {
			out = append(out, p)
			continue
		}
		if n := len(out) - 1; n >= 0 && out[n].End.Equal(p.Start) {
			out[n].End = p.End
			if out[n].Item.Key == 0 {
				out[n].Item.DurationMS = out[n].End.Sub(out[n].Start).Milliseconds()
			}
		}
	}
	return out
}
