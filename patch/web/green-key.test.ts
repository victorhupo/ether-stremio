import { describe, expect, it, vi } from "vitest";
import { removeGreen, syncVideo } from "./green-key";

// The same pictures as in internal/livetv/stremio_animated_overlay_test.go,
// where the colours are premultiplied.
describe("removeGreen", () => {
  it.each([
    ["screen", [0, 177, 64, 255], 0],
    ["pure green", [0, 255, 0, 255], 0],
    ["white", [255, 255, 255, 255], 255],
    ["black noise", [0, 12, 2, 255], 255],
    ["yellow", [255, 255, 0, 255], 255],
    ["cyan", [0, 200, 220, 255], 255],
    ["edge of white", [160, 255, 160, 255], 165],
  ])("%s", (_name, pixel, alpha) => {
    const pixels = new Uint8ClampedArray(pixel);
    removeGreen(pixels);
    expect(pixels[3]).toBe(alpha);
    if (alpha === 255) expect([...pixels]).toEqual(pixel);
    if (alpha === 165) expect([...pixels]).toEqual([160, 188, 160, 165]);
  });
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
