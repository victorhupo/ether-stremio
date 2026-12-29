package resolver

import (
	"testing"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
)

// A channel compares the language of the copies an episode really has: a dual
// copy of 2 GiB and a season pack compete with a smaller one in English.
// limit is livetv.firstCopyKbps, which livetv.TestStremioFirstCopyLimit checks.
func TestStremioChannelOpensTheViewersLanguage(t *testing.T) {
	const limit = 30000
	title := episodeTitle()
	title.Runtime, title.Language = 23*time.Minute, "en"
	english := rel("english", "Boundary.Bay.S01E03.1080p.DSNP.WEB-DL.DDP5.1.H.264-POWER", 1024)
	dual := rel("dual", "Boundary.Bay.S01E03.1080p.DSNP.WEB-DL.AAC2.0.H.264.DUAL-JUNi", 2048)
	pack := rel("pack", "Boundary.Bay.S01.1080p.DSNP.WEB-DL.AAC2.0.H.264.DUAL-JUNi", 40<<10)
	fromPack := core.TargetReleaseID("pack", core.ReleaseTarget{Season: 1, Episode: 3})
	for _, tc := range []struct {
		name     string
		releases []core.Release
		kbps     int
		want     string
	}{
		{"dual above the old limit", []core.Release{english, dual}, 10000, "english"},
		{"dual", []core.Release{english, dual}, limit, "dual"},
		{"season pack", []core.Release{english, pack}, limit, fromPack},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := testCfg()
			cfg.Quality.Default = "4K"
			svc := New(&torrentIndexer{fakeIndexer: &fakeIndexer{releases: tc.releases}}, fakeHealth{}, nil, cfg, Options{})
			defer svc.Close()
			res, err := svc.Resolve(t.Context(), core.ResolveRequest{
				Title: title, User: &core.User{ID: 1, IsOwner: true, AudioLanguages: []string{"pt-BR"}},
				Client: core.ClientCaps{MaxHeight: 720, VideoCodecs: []string{"h264"}, AudioCodecs: []string{"aac"}, BroadcastBitrateKbps: tc.kbps, MaxBitrateKbps: tc.kbps},
			})
			if err != nil {
				t.Fatalf("%v %+v", err, svc.Traces())
			}
			if res.Release.ID != tc.want {
				t.Fatalf("opened %s, want %s: %+v", res.Release.ID, tc.want, svc.Traces())
			}
		})
	}
}
