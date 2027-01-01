export const DEFAULT_KEY_COLOR = "#00ff00";
export const DEFAULT_KEY_STRENGTH = 50;

/** The colour of a scene's video that is transparent, and how much around it goes too. */
export type Chroma = { color: string; strength: number };

const channels = (color: string): [number, number, number] => {
  const value = parseInt(/^#[\da-f]{6}$/i.test(color) ? color.slice(1) : "00ff00", 16);
  return [value >> 16, (value >> 8) & 255, value & 255];
};
const byte = (n: number) => Math.max(0, Math.min(255, n));

/**
 * Makes the chosen colour of straight RGBA pixels transparent, in place. The
 * channel uses the same numbers (internal/onair/color_key.go).
 */
export function colorKey({ color, strength }: Chroma): (pixels: Uint8ClampedArray) => void {
  const [kr, kg, kb] = channels(color);
  const force = Math.max(1, Math.min(100, Math.round(strength) || DEFAULT_KEY_STRENGTH));
  const between = (weak: number, normal: number, strong: number) =>
    force <= 50
      ? weak + Math.trunc(((normal - weak) * force) / 50)
      : normal + Math.trunc(((strong - normal) * (force - 50)) / 50);
  // Turn the hues until the chosen one is green. What it has above the other
  // two colours is then what has to go.
  const across = kb - kr,
    along = kg - (kr + kb) / 2;
  const length = Math.sqrt(along * along + 0.75 * across * across);
  const third = 1 / 3,
    cos = length ? along / length : 0,
    sin = length ? across / (2 * length) : 0;
  const [a, c, e] = (
    length
      ? [third + 2 * third * cos, third - third * cos + sin, third - third * cos - sin]
      : [0, 0, 0]
  ).map((v) => Math.floor(v * 4096 + 0.5)) as [number, number, number];
  const greenOf = (r: number, g: number, b: number) => (a * g + c * b + e * r) >> 12;
  const excessOf = (r: number, g: number, b: number) =>
    greenOf(r, g, b) -
    Math.max((a * b + c * r + e * g) >> 12, (a * r + c * g + e * b) >> 12);
  const shareOf = (excess: number, green: number) =>
    Math.trunc((excess * 255) / Math.max(1, green));
  const own = excessOf(kr, kg, kb),
    share = shareOf(own, greenOf(kr, kg, kb));

  // A white, black or gray: distance counts instead of hue.
  if (Math.max(kr, kg, kb) - Math.min(kr, kg, kb) < 32 || own < 32 || share < 52) {
    const end = between(2, 20, 100) + 32;
    return (pixels) => {
      for (let i = 0; i + 3 < pixels.length; i += 4) {
        const away = Math.max(
          Math.abs(pixels[i]! - kr),
          Math.abs(pixels[i + 1]! - kg),
          Math.abs(pixels[i + 2]! - kb),
        );
        fade(pixels, i, Math.min(Math.trunc(((end - away) * 255) / 32), 255));
      }
    };
  }
  const normal = Math.min(16, Math.trunc((own * 3) / 10));
  const low = between(normal, normal, Math.trunc(normal / 4)),
    ramp = Math.min(32, Math.trunc((own * 4) / 10));
  const usual = Math.max(0, Math.min(77, share - 60));
  const leastShare = between(Math.max(usual, share - 60), usual, Math.min(usual, 10));
  return (pixels) => {
    for (let i = 0; i + 3 < pixels.length; i += 4) {
      const r = pixels[i]!,
        g = pixels[i + 1]!,
        b = pixels[i + 2]!;
      const excess = excessOf(r, g, b);
      if (excess <= low) continue;
      const gone = Math.min(
        Math.trunc(((excess - low) * 255) / ramp),
        (shareOf(excess, greenOf(r, g, b)) - leastShare) * 5,
        255,
      );
      if (gone <= 0) continue;
      const spill = Math.trunc((excess * Math.min(255, 2 * gone)) / 255);
      pixels[i] = byte(r - ((e * spill) >> 12));
      pixels[i + 1] = byte(g - ((a * spill) >> 12));
      pixels[i + 2] = byte(b - ((c * spill) >> 12));
      fade(pixels, i, gone);
    }
  };
}

function fade(pixels: Uint8ClampedArray, i: number, gone: number) {
  if (gone <= 0) return;
  const alpha = Math.trunc((pixels[i + 3]! * (255 - gone)) / 255);
  pixels[i + 3] = alpha < 12 ? 0 : alpha;
}

/** The colour around a point of a picture, without the noise of a single pixel. */
export function sampleColor(
  picture: { data: Uint8ClampedArray; width: number; height: number },
  x: number,
  y: number,
) {
  const sum = [0, 0, 0];
  let count = 0;
  for (let row = Math.max(0, y - 1); row <= Math.min(picture.height - 1, y + 1); row++)
    for (let column = Math.max(0, x - 1); column <= Math.min(picture.width - 1, x + 1); column++) {
      count++;
      for (let c = 0; c < 3; c++) sum[c]! += picture.data[4 * (row * picture.width + column) + c]!;
    }
  return (
    "#" +
    sum
      .map((v) =>
        Math.round(v / Math.max(1, count))
          .toString(16)
          .padStart(2, "0"),
      )
      .join("")
  );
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
