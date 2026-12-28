package newznab

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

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
		complete     bool
		byName, byID []string
		want         string
		hits         int32
	}{
		{"keyword query", true, []string{other, pack}, nil, episode + "," + pack, 2},
		{"id query", true, []string{other}, []string{episode, other, pack}, episode + "," + pack, 3},
		{"no pack", true, nil, []string{episode, other}, episode, 3},
		{"other searches", false, []string{pack}, []string{pack}, episode, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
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
					fmt.Fprint(w, feed(episode))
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
			ctx := core.WithIndexerPurpose(context.Background(), core.IndexerPurposeDetail)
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
