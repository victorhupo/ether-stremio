package livetv

import "github.com/braedonsaunders/ether/internal/core"

// withSeriesName lists an episode the way guides do, and as episodeItem does for a
// lineup: the series is the programme's title and the episode's name stands beside
// it. t is the item's title in the library. Channels saved before keep only the
// episode's name, so their schedule gets the series here too.
func withSeriesName(it Item, t core.Title) Item {
	if t.Type != core.TypeEpisode || t.ShowTitle == "" || it.Slate != "" {
		return it
	}
	it.Title, it.ShowTitle = t.ShowTitle, t.ShowTitle
	if it.EpisodeTitle == "" {
		it.EpisodeTitle = t.Title
	}
	if it.Season == 0 && it.Episode == 0 {
		it.Season, it.Episode = t.Season, t.Episode
	}
	return it
}
