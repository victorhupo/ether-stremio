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

// These bound how long an episode's answer waits for the packs: when a Play
// waits for it, and otherwise.
var (
	seasonPackPlayWait = 5 * time.Second
	seasonPackWait     = 20 * time.Second
)

// reSeasonQuery is a keyword query for a whole season ("Show S01").
var reSeasonQuery = regexp.MustCompile(`(?i) S\d{2,}$`)

// seasonPacks is a search for a season's packs that goes with an episode
// query. Ether asks for packs only when the episode query finds nothing, so
// a dub that exists only as a pack would be missed whenever a loose episode
// exists. Playback can start with the first releases that arrive, so the
// episode's releases are held until the packs are there to compete.
type seasonPacks struct {
	search func() []core.Release
	start  sync.Once
	wait   time.Duration
	last   bool // no other query follows an empty episode answer
	done   chan struct{}
	rows   []core.Release // written before done closes

	mu       sync.Mutex
	emit     func([]core.Release)
	held     []core.Release
	released bool
}

// startSeasonPacks prepares the search. The returned context holds arriving
// releases until join or release is called. ask runs one query; its answer
// is shared by the season's episodes through the query cache. speculative
// work, such as preparing a channel, ends with the episode query.
func (c *Client) startSeasonPacks(ctx context.Context, req core.SearchRequest, speculative bool, fallbacks []url.Values, ask func(context.Context, url.Values) ([]core.Release, error)) (context.Context, *seasonPacks) {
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
	p := &seasonPacks{done: make(chan struct{}), wait: seasonPackWait, last: speculative}
	quiet := context.WithValue(ctx, searchArrivalKey{}, nil)
	if emit, ok := ctx.Value(searchArrivalKey{}).(func([]core.Release)); ok {
		p.emit = emit
		ctx = context.WithValue(ctx, searchArrivalKey{}, p.arrive)
	}
	p.search = func() []core.Release {
		var packs []core.Release
		for _, query := range queries {
			found, err := ask(quiet, query)
			if err != nil {
				return nil
			}
			for _, r := range found {
				if r.Info.FullSeason {
					packs = append(packs, r)
				}
			}
			if len(packs) > 0 {
				break
			}
		}
		return packs
	}
	if !backgroundFlight(ctx) {
		p.wait = seasonPackPlayWait
		// A background search may have one request at a time per indexer,
		// and Prowlarr and capped indexers pace theirs. There the packs
		// follow the episode query, which must not lose its turn to them.
		if !c.isProwlarr() && c.DailyAPILimit() == 0 {
			p.run()
		}
	}
	return ctx, p
}

func (p *seasonPacks) run() {
	p.start.Do(func() {
		go func() {
			defer close(p.done)
			p.rows = p.search()
		}()
	})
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

// join adds the packs to the episode's releases. Without any, a Play goes on
// to Ether's own fallback queries, which include the packs. Other work has
// no fallbacks: a show that exists only as packs would count as missing.
func (p *seasonPacks) join(ctx context.Context, rows []core.Release) []core.Release {
	if p == nil {
		return rows
	}
	defer p.release()
	if len(rows) == 0 && !p.last {
		return rows
	}
	p.run()
	timer := time.NewTimer(p.wait)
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
