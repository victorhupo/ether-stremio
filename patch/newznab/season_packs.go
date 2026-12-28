package newznab

import (
	"context"
	"net/url"
	"regexp"
	"slices"

	"github.com/braedonsaunders/ether/internal/core"
)

// This file is an addition to Ether made by the ether-stremio build and is
// not part of the official project.

// reSeasonQuery is a keyword query for a whole season ("Show S01").
var reSeasonQuery = regexp.MustCompile(`(?i) S\d{2,}$`)

// withSeasonPacks adds the season's packs to an episode's answer. Ether asks
// for packs only when the episode query finds nothing, so a list of every
// release would lack them whenever a single episode exists. It asks the
// keyword query, which returns few loose episodes, and the ID query only
// when that finds no pack: at most two requests, and only for a complete list.
func (c *Client) withSeasonPacks(ctx context.Context, req core.SearchRequest, fallbacks []url.Values, rows []core.Release, ask func(url.Values) ([]core.Release, error)) []core.Release {
	if !core.CompleteDetailSearch(ctx) || c.Config().IsTorrent() || req.Type != core.TypeEpisode || req.Daily || req.Season <= 0 || req.Episode <= 0 {
		return rows
	}
	byName := func(v url.Values) bool { return reSeasonQuery.MatchString(v.Get("q")) }
	byID := func(v url.Values) bool { return v.Get("q") == "" && v.Get("season") != "" && v.Get("ep") == "" }
	for _, wanted := range []func(url.Values) bool{byName, byID} {
		at := slices.IndexFunc(fallbacks, wanted)
		if at < 0 {
			continue
		}
		found, err := ask(fallbacks[at])
		if err != nil {
			return rows
		}
		packs := false
		for _, r := range found {
			if !r.Info.FullSeason {
				continue
			}
			packs = true
			if !slices.ContainsFunc(rows, func(have core.Release) bool { return have.ID == r.ID }) {
				rows = append(rows, r)
			}
		}
		if packs {
			return rows
		}
	}
	return rows
}
