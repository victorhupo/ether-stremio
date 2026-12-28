package streamlist

import (
	"testing"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/frontend"
	"github.com/braedonsaunders/ether/internal/releaseparse"
)

func text(t *testing.T, name string, size int64, age time.Duration) (string, string) {
	t.Helper()
	out := stream(frontend.ReleaseVariant{Release: core.Release{
		ID: "a", Name: name, Size: size, PubDate: time.Now().Add(-age), Info: releaseparse.Parse(name),
	}}, "Ether", "u")
	return out["name"].(string), out["description"].(string)
}

func TestFormatFollowsTheOwnersTemplate(t *testing.T) {
	for _, tc := range []struct {
		release, name, description string
		size                       int64
		age                        time.Duration
	}{
		{
			"Movie.Title.2023.2160p.BluRay.HEVC.DV.TrueHD.Atmos.7.1.iTA.ENG-GROUP", "2160p 🇬🇧🇮🇹\nEther",
			"BluRay · DV · 62.5 GB · 10d\nAtmos TrueHD 7.1 · GROUP\nMovie.Title.2023.2160p.BluRay.HEVC.DV.TrueHD.Atmos.7.1.iTA.ENG-G…",
			62_500_000_000, 241 * time.Hour,
		},
		{
			"Movie.Title.2023.1080p.WEB-DL.DUAL.PT-BR.DDP5.1.H.264-GRP", "1080p Dual Audio🇧🇷\nEther",
			"WEB-DL · 4.12 GB · 5h\nDD+ 5.1 · GRP\nMovie.Title.2023.1080p.WEB-DL.DUAL.PT-BR.DDP5.1.H.264-GRP",
			4_123_000_000, 5*time.Hour + time.Minute,
		},
	} {
		name, description := text(t, tc.release, tc.size, tc.age)
		if name != tc.name || description != tc.description {
			t.Errorf("%s:\n got %q\n     %q\nwant %q\n     %q", tc.release, name, description, tc.name, tc.description)
		}
	}
}

func TestTags(t *testing.T) {
	for _, tc := range []struct{ text, quality, visual, audio string }{
		{".2160p.UHD.BluRay.REMUX.HDR10Plus.DTS-HD.MA.5.1-X", "BluRay REMUX", "HDR10+", "DTS-HD MA"},
		{".2160p.UHD.BluRay.HDR10.DTS-X.7.1.x265-X", "BluRay", "HDR10", "DTS:X"},
		{".2160p.WEB.HDR.DoVi.DDPA5.1.H265-X", "WEB-DL", "HDR DV", "Atmos DD+"},
		{".1080p.WEB.HDR.10bit.EAC3.x265-X", "WEB-DL", "10bit HDR", "DD+"},
		{".1080p.WEBRip.AAC2.0.x264-X", "WEBRip", "", "AAC"},
		{".1080p.WEB-DLRip.E-AC-3.x264-X", "HDRip", "", "DD+"},
		{".1080p.BluRay.DTS.x264-X", "BluRay", "", "DTS"},
		{".1080p.BluRay.DTS-HD.AC3.x264-X", "BluRay", "", "DD DTS-HD"},
		{".480p.DVDRip.AC3.XviD-X", "DVDRip", "", "DD"},
		{".DVD.REMUX.DD2.0-X", "DVD REMUX", "", "DD"},
		{".720p.HDTV.FLAC2.0.x264-X", "HDTV", "", "FLAC"},
		{".1080p.HDTS.x264-X", "TS", "", ""},
	} {
		quality, visual, audio := qualityName(core.ReleaseInfo{}, tc.text), matching(visualTags, tc.text), matching(audioTags, tc.text)
		if quality != tc.quality || visual != tc.visual || audio != tc.audio {
			t.Errorf("%s: got %q %q %q", tc.text, quality, visual, audio)
		}
	}
	if got := matching(visualTags, withoutTitle("Ai.Love.3D.2020.1080p", "ai love 3d")); got != "" {
		t.Errorf("title words read as tags: %q", got)
	}
}

func TestLanguagesDoNotRepeat(t *testing.T) {
	info := core.ReleaseInfo{Languages: []string{"portuguese-brazil", "portuguese", "multi", "french-france", "spanish-latino", "english"}}
	if got := languages(info, ".MULTi.1080p"); got != "🌎🇬🇧🇧🇷🇫🇷💃🏻" {
		t.Errorf("got %s", got)
	}
}

func TestMissingDetailsLeaveNoSeparators(t *testing.T) {
	out := stream(frontend.ReleaseVariant{Release: core.Release{ID: "a", Name: "Movie"}}, "Ether", "u")
	if out["name"] != "Ether" || out["description"] != "Movie" {
		t.Errorf("got %q %q", out["name"], out["description"])
	}
	for size, want := range map[int64]string{0: "", 999: "999 B", 1_000_000: "1 MB", 1_234_567_890: "1.23 GB"} {
		if got := sizeText(size); got != want {
			t.Errorf("size %d: %q", size, got)
		}
	}
}
