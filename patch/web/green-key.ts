/**
 * Makes the green areas of straight RGBA pixels transparent, in place. The
 * channel uses the same numbers (internal/livetv/green_key.go).
 */
export function removeGreen(pixels: Uint8ClampedArray) {
  for (let i = 0; i + 3 < pixels.length; i += 4) {
    const r = pixels[i]!,
      g = pixels[i + 1]!,
      b = pixels[i + 2]!;
    const excess = g - Math.max(r, b);
    if (excess <= 16) continue;
    const key = Math.min(
      Math.trunc(((excess - 16) * 255) / 32),
      (Math.trunc((excess * 255) / g) - 77) * 5,
      255,
    );
    if (key <= 0) continue;
    pixels[i + 1] = g - Math.trunc((excess * Math.min(255, 2 * key)) / 255);
    const alpha = Math.trunc((pixels[i + 3]! * (255 - key)) / 255);
    pixels[i + 3] = alpha < 12 ? 0 : alpha;
  }
}

/**
 * Keeps a scene's video at `at` seconds. A video shorter than its scene stays
 * on its last picture, as it does on air.
 */
export function syncVideo(video: HTMLVideoElement, at: number, playing: boolean) {
  const end = Number.isFinite(video.duration) ? video.duration : Infinity;
  if (at >= end) {
    video.pause();
    if (video.currentTime < end - 0.1) video.currentTime = Math.max(0, end - 0.05);
    return;
  }
  const running = playing && !video.paused;
  // Seeking again before a running video has caught up would never let it play.
  if (!(running && video.seeking) && Math.abs(video.currentTime - at) > (running ? 0.4 : 0.05))
    video.currentTime = at;
  if (playing) void video.play().catch(() => {});
  else video.pause();
}
