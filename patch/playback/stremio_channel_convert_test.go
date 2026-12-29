package playback

import (
	"errors"
	"testing"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
)

// With video conversion off for movies and shows, a 720p channel still reads a
// 1080p file: the channel converts its picture itself. A viewer's app does not.
func TestStremioChannelReadsTallerFileWithConversionOff(t *testing.T) {
	file := mkv("H264", 100_000, 100*time.Second)
	file.Codec, file.Height, file.BitrateKbps = "h264", 1080, 6000
	for _, viewerOff := range []bool{false, true} {
		for _, kbps := range []int{0, 30000} {
			h := newHarness(t, []*fakeRelease{file}, []string{"H264"}, func(h *harness, _ *Options) {
				if !viewerOff {
					h.cfg.Transcode.VideoTranscoding = "off"
				}
				h.testTranscode = realDecideTranscoder{fakeTranscoder: h.tr, videoOff: !viewerOff}
			})
			caps := core.ClientCaps{
				ClientID: core.ChannelInputClientID("airing", movieKey), MaxHeight: 720, NoVideoTranscode: viewerOff,
				VideoCodecs: []string{"h264"}, AudioCodecs: []string{"aac"}, BroadcastBitrateKbps: kbps, MaxBitrateKbps: kbps,
			}
			ps, err := h.m.PrepareChannel(t.Context(), owner, movieKey, caps, "broadcast-channel")
			if kbps == 0 {
				if !errors.Is(err, core.ErrVideoTranscodingDisabled) {
					t.Fatalf("viewer switch %v: an app's 720p limit gave %v", viewerOff, err)
				}
				continue
			}
			if err != nil || ps.SourceReleaseID() != "H264" {
				t.Fatalf("viewer switch %v: channel gave %+v %v", viewerOff, ps, err)
			}
		}
	}
}
