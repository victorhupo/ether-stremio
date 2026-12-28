package newznab

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/braedonsaunders/ether/internal/config"
	"github.com/braedonsaunders/ether/internal/core"
)

func TestCompleteListIncludesSeasonPacks(t *testing.T) {
	feed := func(names ...string) string {
		var items strings.Builder
		for _, name := range names {
			link := "http://example.invalid/get/" + name + ".nzb"
			fmt.Fprintf(&items, `<item><title>%s</title><guid>%s</guid><link>%s</link><enclosure url="%s" length="5000000000" type="application/x-nzb"/></item>`, name, name, link, link)
		}
		return `<?xml version="1.0" encoding="UTF-8"?><rss version="2.0"><channel>` + items.String() + `</channel></rss>`
	}
	const (
		episode = "Sample.Show.S01E02.1080p.WEB-DL-GRP"
		other   = "Sample.Show.S01E03.1080p.WEB-DL-GRP"
		pack    = "Sample.Show.S01.DUAL.1080p.WEB-DL-GRP"
	)
	for _, tc := range []struct {
		name         string
		purpose      string
		complete     bool
		env          string
		byName, byID []string
		want         string
		hits         int32
	}{
		{"keyword query", core.IndexerPurposeDetail, true, "", []string{other, pack}, nil, episode + "," + pack, 2},
		{"id query", core.IndexerPurposeDetail, true, "", []string{other}, []string{episode, other, pack}, episode + "," + pack, 3},
		{"no pack", core.IndexerPurposeDetail, true, "", nil, []string{episode, other}, episode, 3},
		{"every search", core.IndexerPurposeDetail, false, "1", []string{pack}, nil, episode + "," + pack, 2},
		{"play", core.IndexerPurposePlayback, false, "1", []string{pack}, nil, episode + "," + pack, 2},
		{"only packs", core.IndexerPurposeDetail, false, "1", []string{pack}, nil, pack, 2},
		{"nothing", core.IndexerPurposeDetail, false, "1", nil, nil, "", 3},
		{"other searches", core.IndexerPurposeDetail, false, "", []string{pack}, []string{pack}, episode, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(SeasonPacksEnv, tc.env)
			var hits atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				if q.Get("t") == "caps" {
					fmt.Fprint(w, `<?xml version="1.0" encoding="UTF-8"?><caps><searching><search available="yes" supportedParams="q"/><tv-search available="yes" supportedParams="q,tvdbid,season,ep"/></searching></caps>`)
					return
				}
				hits.Add(1)
				switch {
				case q.Get("tvdbid") == "111" && q.Get("ep") == "2":
					if strings.Contains(tc.want, episode) {
						fmt.Fprint(w, feed(episode))
					} else {
						fmt.Fprint(w, feed())
					}
				case q.Get("tvdbid") == "111" && q.Get("season") == "1" && q.Get("ep") == "":
					fmt.Fprint(w, feed(tc.byID...))
				case q.Get("q") == "Sample Show S01":
					fmt.Fprint(w, feed(tc.byName...))
				default:
					t.Errorf("unexpected query %s", r.URL.RawQuery)
					fmt.Fprint(w, feed())
				}
			}))
			defer srv.Close()
			cl := New(config.Indexer{ID: "idx", Name: "idx", URL: srv.URL, Protocol: "usenet", Enabled: true}, nil, Options{})
			ctx := core.WithIndexerPurpose(context.Background(), tc.purpose)
			if tc.complete {
				ctx = core.WithCompleteDetailSearch(ctx)
			}
			// The second search reuses the first answer.
			for range 2 {
				rows, err := cl.Search(ctx, core.SearchRequest{Type: core.TypeEpisode, IDs: core.IDs{TVDB: 111}, Title: "Sample Show", Season: 1, Episode: 2})
				if err != nil {
					t.Fatal(err)
				}
				var names []string
				for _, r := range rows {
					names = append(names, r.Name)
				}
				if got := strings.Join(names, ","); got != tc.want {
					t.Fatalf("got %s, want %s", got, tc.want)
				}
			}
			if hits.Load() != tc.hits {
				t.Fatalf("%d requests, want %d", hits.Load(), tc.hits)
			}
		})
	}
}

// Playback starts with the first releases that arrive, so a loose episode
// must not arrive before a pack, and must not wait for a slow one forever.
func TestLooseEpisodesArriveWithTheSeasonPacks(t *testing.T) {
	t.Setenv(SeasonPacksEnv, "1")
	wait := seasonPackPlayWait
	defer func() { seasonPackPlayWait = wait }()
	loose := core.Release{ID: "loose"}
	pack := core.Release{ID: "pack", Info: core.ReleaseInfo{FullSeason: true}}
	cl := New(config.Indexer{ID: "idx", Name: "idx", URL: "http://example.invalid", Protocol: "usenet", Enabled: true}, nil, Options{})
	req := core.SearchRequest{Type: core.TypeEpisode, Title: "Sample Show", Season: 1, Episode: 2}
	for _, slow := range []bool{false, true} {
		seasonPackPlayWait = 10 * time.Second
		if slow {
			seasonPackPlayWait = 20 * time.Millisecond
		}
		var arrived []string
		ctx := context.WithValue(core.WithIndexerPurpose(t.Context(), core.IndexerPurposePlayback), searchArrivalKey{}, func(rows []core.Release) {
			for _, r := range rows {
				arrived = append(arrived, r.ID)
			}
		})
		answer := make(chan struct{})
		ctx, packs := cl.startSeasonPacks(ctx, req, false, []url.Values{{"q": {"Sample Show S01"}}}, func(context.Context, url.Values) ([]core.Release, error) {
			<-answer
			return []core.Release{pack}, nil
		})
		ctx.Value(searchArrivalKey{}).(func([]core.Release))([]core.Release{loose})
		if len(arrived) != 0 {
			t.Fatalf("slow %v: %v arrived before the packs", slow, arrived)
		}
		if !slow {
			close(answer)
		}
		want := 2
		if slow {
			want = 1
		}
		if rows := packs.join(ctx, []core.Release{loose}); len(rows) != want || len(arrived) != want {
			t.Fatalf("slow %v: joined %d, arrived %v", slow, len(rows), arrived)
		}
		if slow {
			close(answer)
		}
		<-packs.done
	}
}
