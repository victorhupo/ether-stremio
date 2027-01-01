package onair

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// openingRefs adds the videos that open a block to a channel's assets, so that one
// in use can't be deleted and a new version reaches the block.
const openingRefs = `(SELECT channel_id,digest FROM livetv_channel_assets UNION
	SELECT c.id,json_extract(b.value,'$.opening.digest') FROM livetv_channels c,json_each(c.data,'$.blocks') b
	WHERE instr(c.data,'"opening":{')>0 AND json_extract(b.value,'$.opening.digest') IS NOT NULL)`

// VideoLength is how long a video of the Library lasts.
func (s *Service) VideoLength(ctx context.Context, digest string) (time.Duration, error) {
	a, err := s.libraryAssetRow(ctx, digest)
	if err != nil || a.Kind != "video" {
		return 0, ErrNotFound
	}
	if a.DurationMS <= 0 { // stored before the Library kept lengths
		path, err := s.assetPath(ctx, digest)
		if err != nil {
			return 0, err
		}
		if a = s.recordFacts(ctx, a, nil, path); a.DurationMS <= 0 {
			return 0, fmt.Errorf("the video's length is unknown")
		}
	}
	return time.Duration(a.DurationMS) * time.Millisecond, nil
}

// replaceBlockOpenings puts a video's new version in the blocks that it opens.
func replaceBlockOpenings(raw json.RawMessage, old, new string, facts *assetFacts) (json.RawMessage, error) {
	var blocks []map[string]json.RawMessage
	if err := json.Unmarshal(raw, &blocks); err != nil {
		return nil, err
	}
	changed := false
	for _, block := range blocks {
		var opening struct {
			Digest     string `json:"digest"`
			DurationMS int64  `json:"durationMs,omitempty"`
		}
		if len(block["opening"]) == 0 || json.Unmarshal(block["opening"], &opening) != nil || opening.Digest != old {
			continue
		}
		opening.Digest = new
		if facts != nil && facts.durationMS > 0 {
			opening.DurationMS = facts.durationMS
		}
		block["opening"], _ = json.Marshal(opening)
		changed = true
	}
	if !changed {
		return raw, nil
	}
	return json.Marshal(blocks)
}
