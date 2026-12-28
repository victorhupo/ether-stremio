package sessions

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/frontend"
	"github.com/braedonsaunders/ether/internal/store"
)

// The Stremio list offers releases the seven-entry version menu leaves out.
// Playing one must open exactly that release, never the automatic pick.
func TestStremioListOpensAReleaseOutsideTheMenu(t *testing.T) {
	ctx := context.Background()
	db := store.OpenTest(t)
	active := func(_ context.Context, id int64) (*core.Viewer, error) { return &core.Viewer{ID: id}, nil }
	bus := NewEventBus(nil, active)
	defer bus.Close()
	playback := &sourceChangedPlayback{
		fakePlayback: &fakePlayback{sessions: map[string]*core.PlaySession{}, limit: 4},
		exactRelease: "outside-menu",
	}
	broker, err := NewBroker(BrokerDeps{SurfacePolicy: testSessionPolicy, DB: db, Events: bus, Playback: playback,
		Transcoder: fakeBrokerTranscoder{}, Progress: &fakeProgress{}, ActiveViewer: active,
		CanPlay:      func(*core.Viewer, bool, time.Time) bool { return true },
		BitrateLimit: func(*core.Viewer) int { return 0 },
		OnTimeline:   func(*core.Viewer, core.RatingKey, time.Duration, time.Duration, string) {},
		Lookup: func(_ context.Context, _ *core.Viewer, _ core.Device, k core.RatingKey) (*core.Title, error) {
			return &core.Title{Key: k}, nil
		},
		Variants: func(context.Context, *core.Viewer, *core.Title, core.ClientCaps) ([]core.ReleaseVariant, error) {
			return []core.ReleaseVariant{{ID: "menu-release", Auto: true}}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer broker.Close(ctx)
	service, err := NewVersionHandles(db, broker, "stremio", testVersionKey)
	if err != nil {
		t.Fatal(err)
	}
	viewer, device, item := &core.Viewer{ID: 1}, core.Device{ID: "tv"}, core.MovieKey(42)
	scope := frontend.VersionScope{Viewer: viewer, Device: device, Protocol: "stremio"}
	issued, err := service.(frontend.ProjectedVersionHandles).IssueProjectedVersions(ctx, scope, item, []string{"outside-menu", "broken"})
	if err != nil {
		t.Fatal(err)
	}
	request := func(release string) frontend.PlanRequest {
		service.(frontend.VersionOfferRecorder).RememberVersionOffer(scope, issued[release], core.ReleaseVariant{
			ID: release, Release: core.Release{ID: release, Info: core.ReleaseInfo{Height: 480}}})
		return frontend.PlanRequest{Viewer: viewer, Device: device, Protocol: "stremio", Item: item, Version: issued[release],
			Intent: frontend.PlayIntent{ExactVersion: true, AllowVersionFallback: true, Options: core.DecideOptions{DirectPlay: true, DirectStream: true}}}
	}
	plan, err := broker.Plan(ctx, request("outside-menu"))
	if err != nil || plan.ReleaseID != "outside-menu" || playback.fallbackCalls != 0 {
		t.Fatalf("picked release: plan=%+v fallback=%d err=%v", plan, playback.fallbackCalls, err)
	}
	if _, err := broker.Plan(ctx, request("broken")); !errors.Is(err, core.ErrVersionUnavailable) || playback.fallbackCalls != 0 {
		t.Fatalf("broken release was replaced: fallback=%d err=%v", playback.fallbackCalls, err)
	}
}
