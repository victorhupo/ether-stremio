package newznab

import (
	"context"
	"net/url"
	"os"
	"regexp"
	"slices"
	"sync"
	"time"

	"github.com/braedonsaunders/ether/internal/core"
)

// This file is an addition to Ether made by the ether-stremio build and is
// not part of the official project.

// SeasonPacksEnv set to "1" adds season packs to every episode search.
// Otherwise only a complete list has them.
const SeasonPacksEnv = "ETHER_SEASON_PACKS"

// seasonPackWait bounds how long an episode's answer waits for the packs.
var seasonPackWait = 5 * time.Second

// reSeasonQuery is a keyword query for a whole season ("Show S01").
var reSeasonQuery = regexp.MustCompile(`(?i) S\d{2,}$`)

// seasonPacks is a search for a season's packs that runs beside an episode
// query. Ether asks for packs only when the episode query finds nothing, so
// a dub that exists only as a pack would be missed whenever a loose episode
// exists. Playback can start with the first releases that arrive, so the
// episode's releases are held until the packs are there to compete.
type seasonPacks struct {
	done chan struct{}
	rows []core.Release // written before done closes

	mu       sync.Mutex
	emit     func([]core.Release)
	held     []core.Release
	released bool
}

// startSeasonPacks starts the search. The returned context holds arriving
// releases until join or release is called. ask runs one query; its answer
// is shared by the season's episodes through the query cache.
func (c *Client) startSeasonPacks(ctx context.Context, req core.SearchRequest, fallbacks []url.Values, ask func(context.Context, url.Values) ([]core.Release, error)) (context.Context, *seasonPacks) {
	if !core.CompleteDetailSearch(ctx) && os.Getenv(SeasonPacksEnv) != "1" ||
		c.Config().IsTorrent() || req.Type != core.TypeEpisode || req.Daily || req.Season <= 0 || req.Episode <= 0 {
		return ctx, nil
	}
	// The keyword query returns few loose episodes. The ID query is only
	// asked when that finds no pack.
	var queries []url.Values
	for _, wanted := range []func(url.Values) bool{
		func(v url.Values) bool { return reSeasonQuery.MatchString(v.Get("q")) },
		func(v url.Values) bool { return v.Get("q") == "" && v.Get("season") != "" && v.Get("ep") == "" },
	} {
		if at := slices.IndexFunc(fallbacks, wanted); at >= 0 {
			queries = append(queries, fallbacks[at])
		}
	}
	if len(queries) == 0 {
		return ctx, nil
	}
	p := &seasonPacks{done: make(chan struct{})}
	quiet := context.WithValue(ctx, searchArrivalKey{}, nil)
	if emit, ok := ctx.Value(searchArrivalKey{}).(func([]core.Release)); ok {
		p.emit = emit
		ctx = context.WithValue(ctx, searchArrivalKey{}, p.arrive)
	}
	go func() {
		defer close(p.done)
		for _, query := range queries {
			found, err := ask(quiet, query)
			if err != nil {
				return
			}
			for _, r := range found {
				if r.Info.FullSeason {
					p.rows = append(p.rows, r)
				}
			}
			if len(p.rows) > 0 {
				return
			}
		}
	}()
	return ctx, p
}

func (p *seasonPacks) arrive(rows []core.Release) {
	p.mu.Lock()
	if !p.released {
		p.held = append(p.held, rows...)
		p.mu.Unlock()
		return
	}
	p.mu.Unlock()
	p.emit(rows)
}

// release passes on what was held. Later arrivals are no longer held.
func (p *seasonPacks) release() {
	if p == nil || p.emit == nil {
		return
	}
	p.mu.Lock()
	held := p.held
	p.held, p.released = nil, true
	p.mu.Unlock()
	if len(held) > 0 {
		p.emit(held)
	}
}

// join adds the packs to the episode's releases. Without any, Ether's own
// fallback queries follow, which include the packs.
func (p *seasonPacks) join(ctx context.Context, rows []core.Release) []core.Release {
	if p == nil {
		return rows
	}
	defer p.release()
	if len(rows) == 0 {
		return rows
	}
	timer := time.NewTimer(seasonPackWait)
	defer timer.Stop()
	select {
	case <-p.done:
	case <-timer.C:
		return rows
	case <-ctx.Done():
		return rows
	}
	var added []core.Release
	for _, r := range p.rows {
		if !slices.ContainsFunc(rows, func(have core.Release) bool { return have.ID == r.ID }) {
			added = append(added, r)
		}
	}
	if len(added) > 0 && p.emit != nil {
		p.arrive(added)
	}
	return append(rows, added...)
}
