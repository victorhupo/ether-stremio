import { describe, expect, it, vi } from "vitest";
import { colorKey, sampleColor, syncVideo } from "./color-key";

// The same cases are in internal/onair/stremio_color_key_test.go.
describe("colorKey", () => {
  it.each<[string, string, number, number[], number[]]>([
    ["a green screen", "#00ff00", 50, [0, 177, 64], [0, 64, 64, 0]],
    ["pure green", "#00ff00", 50, [0, 255, 0], [0, 0, 0, 0]],
    ["white", "#00ff00", 50, [255, 255, 255], [255, 255, 255, 255]],
    ["black with noise", "#00ff00", 50, [0, 12, 2], [0, 12, 2, 255]],
    ["yellow", "#00ff00", 50, [255, 255, 0], [255, 255, 0, 255]],
    ["cyan", "#00ff00", 50, [0, 200, 220], [0, 200, 220, 255]],
    ["the edge of white", "#00ff00", 50, [160, 255, 160], [160, 188, 160, 165]],
    ["a blue screen", "#0047bb", 50, [0, 71, 187], [32, 32, 32, 0]],
    ["white before blue", "#0047bb", 50, [255, 255, 255], [255, 255, 255, 255]],
    ["skin before blue", "#0047bb", 50, [220, 170, 140], [220, 170, 140, 255]],
    ["the edge of skin before blue", "#0047bb", 50, [110, 120, 164], [110, 120, 164, 255]],
    ["a magenta screen", "#ff00ff", 50, [250, 8, 240], [96, 86, 86, 0]],
    ["red before magenta", "#ff00ff", 50, [220, 20, 30], [220, 20, 30, 255]],
    ["a pale green, weakly", "#78b478", 1, [120, 180, 120], [120, 120, 120, 0]],
    ["another green, weakly", "#00b140", 1, [30, 160, 60], [42, 101, 46, 180]],
    ["another green, strongly", "#00b140", 100, [30, 160, 60], [50, 58, 36, 0]],
    ["shadow on green", "#00b140", 50, [20, 60, 30], [27, 29, 23, 120]],
    ["shadow on green, strongly", "#00b140", 100, [20, 60, 30], [27, 29, 23, 24]],
    ["a white screen", "#ffffff", 50, [250, 249, 252], [250, 249, 252, 0]],
    ["gray before white", "#ffffff", 50, [128, 128, 128], [128, 128, 128, 255]],
    ["a light gray before white", "#ffffff", 50, [220, 221, 219], [220, 221, 219, 128]],
    ["a light gray before white, strongly", "#ffffff", 100, [220, 221, 219], [220, 221, 219, 0]],
    ["a black screen", "#000000", 50, [6, 4, 8], [6, 4, 8, 0]],
    ["red before black", "#000000", 50, [200, 30, 30], [200, 30, 30, 255]],
  ])("%s", (_name, color, strength, pixel, want) => {
    const pixels = new Uint8ClampedArray([...pixel, 255]);
    colorKey({ color, strength })(pixels);
    expect([...pixels]).toEqual(want);
  });
});

it("takes the colour around the point that was clicked", () => {
  const data = new Uint8ClampedArray(4 * 4 * 4).fill(255);
  for (let i = 0; i < 16; i++) data.set(i % 4 < 3 ? [0, 177, 64] : [255, 0, 0], 4 * i);
  const picture = { data, width: 4, height: 4 };
  expect(sampleColor(picture, 0, 0)).toBe("#00b140");
  expect(sampleColor(picture, 1, 2)).toBe("#00b140");
  expect(sampleColor(picture, 3, 3)).toBe("#805920");
});

function fakeVideo(state: Partial<HTMLVideoElement>) {
  return {
    duration: 3,
    currentTime: 0,
    paused: false,
    seeking: false,
    play: vi.fn(() => Promise.resolve()),
    pause: vi.fn(),
    ...state,
  } as unknown as HTMLVideoElement;
}

describe("syncVideo", () => {
  it("lets a running video play instead of seeking all the time", () => {
    const video = fakeVideo({ currentTime: 0.8 });
    syncVideo(video, 1, true);
    expect(video.currentTime).toBe(0.8);
    expect(video.play).toHaveBeenCalled();
  });
  it("stays on the last picture after a short video", () => {
    const video = fakeVideo({ currentTime: 3 });
    syncVideo(video, 6, true);
    expect(video.currentTime).toBe(3);
    expect(video.play).not.toHaveBeenCalled();
    expect(video.pause).toHaveBeenCalled();
  });
  it("follows the timeline while stopped", () => {
    const video = fakeVideo({ currentTime: 0, paused: true, seeking: true });
    syncVideo(video, 1.5, false);
    expect(video.currentTime).toBe(1.5);
  });
});
