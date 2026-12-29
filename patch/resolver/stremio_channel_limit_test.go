package resolver

import (
	"testing"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
)

// The owner prefers dual audio. Every copy has the same picture and sound format,
// so only that rule, the channel's limit and the pack tell them apart.
// livetv.TestStremioFirstCopyLimit checks that a channel uses stremioChannelKbps.
func TestStremioChannelOpensTheOwnersLanguage(t *testing.T) {
	title := episodeTitle()
	title.Runtime, title.Language = 23*time.Minute, "en"
	english := rel("english", "Boundary.Bay.S01E03.1080p.DSNP.WEB-DL.AAC2.0.H.264-POWER", 300)
	dual := rel("dual", "Boundary.Bay.S01E03.1080p.DSNP.WEB-DL.AAC2.0.H.264.DUAL-JUNi", 2048)
	pack := rel("pack", "Boundary.Bay.S01.1080p.DSNP.WEB-DL.AAC2.0.H.264.DUAL-JUNi", 40<<10)
	fromPack := core.TargetReleaseID("pack", core.ReleaseTarget{Season: 1, Episode: 3})
	rules := []core.ReleaseRule{{ID: "dual", Name: "Dual", Action: "prefer", Conditions: []core.ReleaseCondition{{Field: "name", Operator: "contains", Value: "DUAL"}}}}
	for _, tc := range []struct {
		name     string
		releases []core.Release
		kbps     int
		want     string
	}{
		{"library", []core.Release{english, pack}, 0, fromPack},
		{"dual above the old limit", []core.Release{english, dual}, 10000, "english"},
		{"dual", []core.Release{english, dual}, stremioChannelKbps, "dual"},
		{"season pack", []core.Release{english, pack}, stremioChannelKbps, fromPack},
		{"dual before the same pack", []core.Release{pack, english, dual}, stremioChannelKbps, "dual"},
		{"after a copy that stalled", []core.Release{english, pack}, 3000, "english"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := serviceWithRules(t, &torrentIndexer{fakeIndexer: &fakeIndexer{releases: tc.releases}}, fakeHealth{}, rules)
			res, err := svc.Resolve(t.Context(), core.ResolveRequest{
				Title: title, User: &core.User{ID: 1, IsOwner: true, AudioLanguages: []string{"pt-BR"}},
				Client: core.ClientCaps{MaxHeight: 720, VideoCodecs: []string{"h264"}, AudioCodecs: []string{"aac"}, BroadcastBitrateKbps: tc.kbps, MaxBitrateKbps: tc.kbps},
			})
			if err != nil {
				t.Fatalf("%v %+v", err, svc.Traces())
			}
			if res.Release.ID != tc.want {
				t.Fatalf("opened %s, want %s", res.Release.ID, tc.want)
			}
		})
	}
}

// The switch that stops video conversion for movies and shows doesn't apply to
// the file a channel reads, for the server or for its owner.
func TestStremioChannelIgnoresConversionSwitch(t *testing.T) {
	cfg := testCfg()
	cfg.Transcode.VideoTranscoding = "off"
	svc := New(&fakeIndexer{}, fakeHealth{}, nil, cfg, Options{})
	defer svc.Close()
	for kbps, want := range map[int]bool{0: true, 3000: false, stremioChannelKbps: false} {
		if off, _ := svc.transcodeSettingsFor(core.ClientCaps{BroadcastBitrateKbps: kbps, NoVideoTranscode: true}); off != want {
			t.Errorf("%d kbps: conversion off = %v", kbps, off)
		}
		if off, _ := svc.transcodeSettingsFor(core.ClientCaps{BroadcastBitrateKbps: kbps}); off != want {
			t.Errorf("%d kbps, server switch: conversion off = %v", kbps, off)
		}
	}
}
