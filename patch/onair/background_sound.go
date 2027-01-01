package onair

import (
	"context"
	"os/exec"

	"github.com/braedonsaunders/ether/internal/onair/encode"
)

// backgroundSound is the sound of the video behind a scene, when the scene
// asks for it and the file has any. It follows the same seconds as the picture.
func (s *Service) backgroundSound(ctx context.Context, sc StyleScene, path string) []encode.SoundInput {
	v := sc.Video
	if v == nil || !v.Sound || sc.Role == "standby" || s.o.FFmpeg == nil {
		return nil
	}
	if !s.hasSound(ctx, path) {
		return nil
	}
	return []encode.SoundInput{{Path: path, Start: v.Start, Volume: 1, FadeOut: 0.3}}
}

// hasSound reports whether the file has an audio stream. The mix fails on one
// without, and the scene with it.
func (s *Service) hasSound(ctx context.Context, path string) bool {
	return exec.CommandContext(ctx, s.o.FFmpeg(), "-nostdin", "-loglevel", "error", "-i", path, "-map", "0:a:0", "-t", "0.1", "-f", "null", "-").Run() == nil
}
