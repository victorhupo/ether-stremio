package onair

import (
	"context"

	"github.com/braedonsaunders/ether/internal/core"
)

// OverlayVideo is the video of a scene that is drawn over a programme.
type OverlayVideo struct {
	FFmpeg, Path string
	Fit          string    // "cover" or "contain"
	Start        float64   // seconds into the file
	Key          *ColorKey // the colour that is transparent, if any
	Replace      bool      // the video is shown without the scene's layers
}

// OverlayVideo returns the video of the scene that Overlay returns for r.
func (s *Service) OverlayVideo(ctx context.Context, r core.ClipRequest) (OverlayVideo, bool) {
	if s.o.FFmpeg == nil {
		return OverlayVideo{}, false
	}
	j, ok := s.planRaw(r)
	if !ok || j.Scene.Video == nil {
		return OverlayVideo{}, false
	}
	v := j.Scene.Video
	var kind string
	if err := s.db.QueryRowContext(ctx, "SELECT kind FROM onair_assets WHERE digest=?", v.AssetDigest).Scan(&kind); err != nil || kind != "video" {
		return OverlayVideo{}, false
	}
	path, err := s.assetPath(ctx, v.AssetDigest)
	if err != nil {
		return OverlayVideo{}, false
	}
	return OverlayVideo{FFmpeg: s.o.FFmpeg(), Path: path, Fit: v.Fit, Start: v.Start, Key: v.key(), Replace: v.Mode == "replace"}, true
}
