package streamlist

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
	"github.com/braedonsaunders/ether/internal/frontend"
	"github.com/braedonsaunders/ether/internal/frontend/frontendtest"
)

// The alias keeps the embedded field from hiding the Editions method.
type baseEditions = frontend.Editions

type fakeEditions struct {
	baseEditions
	mu       sync.Mutex
	reads    int
	searches int
	stored   []frontend.ReleaseVariant
	search   func() []frontend.ReleaseVariant
}

func (f *fakeEditions) ReleaseChoices(ctx context.Context, req frontend.ResolveRequest, live bool) ([]frontend.ReleaseVariant, error) {
	if req.Title == nil || req.Title.Key != core.MovieKey(42) {
		return nil, errors.New("wrong title")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if !live {
		f.reads++
		return f.stored, nil
	}
	f.searches++
	if f.search == nil {
		return nil, errors.New("unexpected search")
	}
	f.mu.Unlock()
	list := f.search()
	f.mu.Lock()
	f.stored = list
	return list, ctx.Err()
}
func (*fakeEditions) CheckReleaseChoice(context.Context, frontend.ResolveRequest, core.Release, core.MediaInfo) error {
	return nil
}
func (*fakeEditions) LookupReleaseChoice(context.Context, core.RatingKey, string) (core.Release, bool) {
	return core.Release{}, false
}
func (f *fakeEditions) counts() (int, int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.reads, f.searches
}

// forget makes the next opening behave as after searchPause.
func forget() {
	flightsMu.Lock()
	defer flightsMu.Unlock()
	clear(flights)
}

type fakeHandles struct {
	frontend.VersionHandles
	remembered map[string]string
}

func (f *fakeHandles) IssueProjectedVersions(_ context.Context, scope frontend.VersionScope, item core.RatingKey, ids []string) (map[string]string, error) {
	if scope.Protocol != "stremio" || item != core.MovieKey(42) || len(ids) > 128 {
		return nil, errors.New("wrong scope")
	}
	out := map[string]string{}
	for _, id := range ids {
		out[id] = "handle-" + id
	}
	return out, nil
}
func (f *fakeHandles) RememberVersionOffer(_ frontend.VersionScope, handle string, v core.ReleaseVariant) {
	f.remembered[handle] = v.Release.ID
}

type fakeLazy struct{ plans []frontend.PlanRequest }

func (f *fakeLazy) Issue(_ context.Context, credential string, plan frontend.PlanRequest) (string, error) {
	if credential != "grant" {
		return "", errors.New("wrong credential")
	}
	f.plans = append(f.plans, plan)
	return "/sessions/lazy/" + plan.Version + "/file", nil
}
func (*fakeLazy) ServeHTTP(http.ResponseWriter, *http.Request) {}

func release(id, name string, height int) frontend.ReleaseVariant {
	return frontend.ReleaseVariant{ID: id, Label: "label " + id, MenuKnown: true, Availability: frontend.VersionFetch,
		Release: core.Release{ID: id, Name: name, Size: 1 << 30, Info: core.ReleaseInfo{Height: height}}}
}

func run(t *testing.T, ed *fakeEditions) ([]any, *fakeLazy, *fakeHandles) {
	t.Helper()
	handles, lazy := &fakeHandles{remembered: map[string]string{}}, &fakeLazy{}
	host := &frontend.Host{Editions: ed, VersionHandles: handles, LazyStreams: lazy,
		Experience: frontendtest.Experience{ItemFunc: func(_ context.Context, req frontend.ItemRequest) (frontend.ItemDetail, error) {
			return frontend.ItemDetail{Title: core.Title{Key: req.Key, Type: core.TypeMovie}}, nil
		}}}
	plan := frontend.PlanRequest{Viewer: &frontend.Viewer{ID: 7}, Device: frontend.Device{ID: "tv"}, Protocol: "stremio", Item: core.MovieKey(42)}
	out := Streams(context.Background(), host, "grant", plan, false, func(path string) (string, bool) { return "https://x" + path, true })
	return out, lazy, handles
}

func names(streams []any) string {
	var out []string
	for _, s := range streams {
		first, _, _ := strings.Cut(s.(map[string]any)["description"].(string), "\n")
		out = append(out, first)
	}
	return strings.Join(out, ",")
}

func TestListsEveryReleaseInTheOwnersOrder(t *testing.T) {
	t.Setenv(OrderEnv, `\bDUAL\b ;; \bMULTI\b`)
	t.Setenv(HideEnv, `\bCAM\b`)
	list := []frontend.ReleaseVariant{
		release("a", "Film.2160p.ENG", 2160), release("b", "Film.1080p.MULTI", 1080), release("c", "Film.CAM.DUAL", 480),
		release("d", "Film.480p.DUAL", 480), release("e", "Film.480p.DUAL", 480), {ID: "auto", Auto: true, Release: core.Release{ID: "auto"}},
	}
	gone := release("g", "Film.720p.DUAL", 720)
	gone.Availability = frontend.VersionUnavailable
	list = append(list, gone)
	for _, id := range []string{"1", "2", "3", "4", "5", "6"} {
		list = append(list, release(id, "Film.1080p."+id, 1080))
	}
	out, lazy, handles := run(t, &fakeEditions{stored: list})
	want := "Film.480p.DUAL,Film.1080p.MULTI,Film.2160p.ENG,Film.1080p.1,Film.1080p.2,Film.1080p.3,Film.1080p.4,Film.1080p.5,Film.1080p.6"
	if got := names(out); got != want {
		t.Fatalf("order:\n got %s\nwant %s", got, want)
	}
	for i, plan := range lazy.plans {
		if !plan.Intent.ExactVersion || !plan.Intent.AllowVersionFallback || handles.remembered[plan.Version] == "" {
			t.Fatalf("stream %d does not open its own release: %+v", i, plan.Intent)
		}
	}
	first := out[0].(map[string]any)
	if first["url"] != "https://x/sessions/lazy/handle-d/file" || first["name"] != "Ether\n480p" {
		t.Fatalf("first stream: %+v", first)
	}
}

func TestLimitAndSwitchOff(t *testing.T) {
	list := []frontend.ReleaseVariant{release("a", "A", 1080), release("b", "B", 720), release("c", "C", 720)}
	t.Setenv(OrderEnv, "([")
	t.Setenv(MaxEnv, "2")
	if out, _, _ := run(t, &fakeEditions{stored: list}); names(out) != "A,B" {
		t.Fatalf("limit: %s", names(out))
	}
	t.Setenv(MaxEnv, "0")
	ed := &fakeEditions{stored: list}
	if out, _, _ := run(t, ed); len(out) != 0 || ed.reads != 0 {
		t.Fatalf("switched off, listed %d after %d reads", len(out), ed.reads)
	}
}

func TestSearchesATitleNobodySearched(t *testing.T) {
	forget()
	ed := &fakeEditions{search: func() []frontend.ReleaseVariant {
		return []frontend.ReleaseVariant{release("a", "A", 1080), release("b", "B", 720)}
	}}
	for range 2 {
		if out, _, _ := run(t, ed); names(out) != "A,B" {
			t.Fatalf("listed %q", names(out))
		}
	}
	if _, searches := ed.counts(); searches != 1 {
		t.Fatalf("%d searches, want 1", searches)
	}
}

func TestATitleWithoutReleasesIsNotSearchedOnEveryOpening(t *testing.T) {
	forget()
	ed := &fakeEditions{search: func() []frontend.ReleaseVariant { return nil }}
	for range 3 {
		if out, _, _ := run(t, ed); len(out) != 0 {
			t.Fatalf("listed %q", names(out))
		}
	}
	if _, searches := ed.counts(); searches != 1 {
		t.Fatalf("%d searches, want 1", searches)
	}
}

func TestASlowSearchFinishesForTheNextOpening(t *testing.T) {
	forget()
	empty := waitEmpty
	waitEmpty = 20 * time.Millisecond
	defer func() { waitEmpty = empty }()
	slow := make(chan struct{})
	ed := &fakeEditions{search: func() []frontend.ReleaseVariant {
		<-slow
		return []frontend.ReleaseVariant{release("a", "A", 1080)}
	}}
	if out, _, _ := run(t, ed); len(out) != 0 {
		t.Fatalf("listed %q before the search ended", names(out))
	}
	close(slow)
	flightsMu.Lock()
	f := flights[flightKey{core.MovieKey(42), 7}]
	flightsMu.Unlock()
	<-f.done
	if out, _, _ := run(t, ed); names(out) != "A" {
		t.Fatalf("second opening listed %q", names(out))
	}
	if _, searches := ed.counts(); searches != 1 {
		t.Fatalf("%d searches, want 1", searches)
	}
}

func TestIndexerNameHasNoInternalID(t *testing.T) {
	v := release("a", "A", 1080)
	v.Release.Indexer = "Prowlarr / example.org [c3308938f529:4]"
	if text := stream(v, "u")["description"].(string); !strings.HasSuffix(text, "Prowlarr / example.org") {
		t.Fatalf("description: %q", text)
	}
}
