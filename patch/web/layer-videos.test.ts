import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { layerVideos, useLayerVideos } from "./layer-videos";
import { renderScene, type Layer, type Scene, type SceneBindings } from "./scene-renderer";

const video: Layer = { id: "v", type: "video", src: "a".repeat(64), w: 400, h: 200 };
const scene = (...layers: Layer[]): Scene => ({
  ...{ v: 1, moment: "upnext", duration: 8, poster: 4 },
  layers,
});
const bindings: SceneBindings = { tokens: {}, slots: {} };

let made: HTMLVideoElement[] = [];
let drawing: (() => void)[] = [];

beforeEach(() => {
  made = [];
  drawing = [];
  vi.stubGlobal(
    "fetch",
    vi.fn(async () => ({ ok: true, status: 200, blob: async () => new Blob(["video"]) })),
  );
  vi.stubGlobal("requestAnimationFrame", (draw: () => void) => drawing.push(draw));
  vi.stubGlobal("cancelAnimationFrame", () => {});
  vi.stubGlobal(
    "OffscreenCanvas",
    class {
      width: number;
      height: number;
      constructor(width: number, height: number) {
        this.width = width;
        this.height = height;
      }
      getContext() {
        return {
          drawImage: () => {},
          getImageData: () => ({ data: new Uint8ClampedArray(4) }),
          putImageData: () => {},
        };
      }
      transferToImageBitmap() {
        return { width: this.width, height: this.height };
      }
    },
  );
  URL.createObjectURL = vi.fn(() => "blob:video");
  URL.revokeObjectURL = vi.fn();
  const create = document.createElement.bind(document);
  vi.spyOn(document, "createElement").mockImplementation(((name: string) => {
    const element = create(name);
    if (name === "video") {
      Object.defineProperties(element, {
        readyState: { value: 4 },
        seeking: { value: false },
        currentTime: { value: 0, writable: true },
        duration: { value: 20 },
        videoWidth: { value: 1920 },
        videoHeight: { value: 1080 },
        paused: { value: true },
        play: { value: vi.fn(async () => {}) },
        pause: { value: vi.fn() },
        load: { value: vi.fn() },
      });
      made.push(element as HTMLVideoElement);
    }
    return element;
  }) as typeof document.createElement);
});
afterEach(() => {
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

it("finds the videos a scene shows, and when", () => {
  const found = layerVideos(
    scene(
      { ...video, id: "off", hidden: true },
      { id: "g", type: "group", start: 1, end: 6, layers: [{ ...video, start: 2 }] },
      { ...video, id: "late", start: 9 },
    ),
  );
  expect(found.map(({ layer, from, to }) => [layer.id, from, to])).toEqual([["v", 2, 6]]);
});

it("plays a layer's video while the layer is shown", async () => {
  const layer = { ...video, start: 2, end: 5, video: { offset: 10, sound: true } };
  const view = renderHook((p) => useLayerVideos(bindings, p), {
    initialProps: { document: scene(layer), time: 0, playing: true, muted: false },
  });
  await act(async () => {});
  expect(made).toHaveLength(1);
  const element = made[0]!;
  expect(element.muted).toBe(true);
  expect(element.play).not.toHaveBeenCalled();

  view.rerender({ document: scene(layer), time: 3, playing: true, muted: false });
  expect(element.currentTime).toBe(11);
  expect(element.muted).toBe(false);
  expect(element.play).toHaveBeenCalled();
  act(() => drawing.at(-1)!());
  expect(view.result.current.assets).toMatchObject({ "video:v": { width: 960, height: 540 } });

  view.rerender({ document: scene(layer), time: 3, playing: true, muted: true });
  expect(element.muted).toBe(true);

  // Another video takes its place, and a scene without videos leaves nothing.
  const other = { ...layer, src: "b".repeat(64) };
  view.rerender({ document: scene(other), time: 3, playing: false, muted: false });
  expect(made).toHaveLength(2);
  expect(view.result.current.assets).not.toHaveProperty("video:v");
  view.rerender({ document: scene(), time: 3, playing: false, muted: false });
  expect(view.result.current).toBe(bindings);
});

it("draws the video between the other layers, inside its box", () => {
  const calls: unknown[][] = [];
  const ctx = new Proxy({ canvas: { width: 1920, height: 1080 } } as Record<string, unknown>, {
    get: (target, key: string) =>
      key in target ? target[key] : (...args: unknown[]) => void calls.push([key, ...args]),
    set: () => true,
  });
  const picture = { width: 960, height: 540 };
  const art = { width: 100, height: 100 };
  renderScene(
    ctx as unknown as CanvasRenderingContext2D,
    scene(
      { id: "under", type: "image", src: "art", w: 100, h: 100 },
      { ...video, fit: "contain" },
      { id: "over", type: "image", src: "art", w: 100, h: 100 },
    ),
    {
      ...bindings,
      assets: { art, "video:v": picture } as unknown as SceneBindings["assets"],
    },
    1,
  );
  const drawn = calls.filter(([name]) => name === "drawImage");
  expect(drawn.map((c) => c[1])).toEqual([art, picture, art]);
  const box = [22.22, 0, 355.56, 200];
  expect(drawn[1]!.slice(2)).toEqual(box.map((n) => expect.closeTo(n, 1)));
});
