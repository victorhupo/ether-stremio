import { expect, it, vi } from "vitest";
import { placed } from "./scene-backdrop";
import { blends, renderScene, type Layer, type Scene } from "./scene-renderer";

it("knows which layers mix with what is behind them", () => {
  const text: Layer = { id: "a", type: "text", text: "A" };
  const mixed: Layer = { ...text, blend: "multiply" };
  expect(blends([text, { ...text, blend: "normal" }])).toBe(false);
  expect(blends([text, mixed])).toBe(true);
  expect(blends([{ ...mixed, hidden: true }])).toBe(false);
  expect(blends([{ id: "g", type: "group", layers: [mixed] }])).toBe(true);
});

it("places a video as the channel does", () => {
  expect(placed(1920, 1080, "cover")).toEqual([0, 0, 960, 540]);
  expect(placed(1000, 1000, "contain")).toEqual([210, 0, 540, 540]);
  expect(placed(1000, 1000, "cover")).toEqual([0, -210, 960, 960]);
});

it("draws what is behind the scene first and keeps mixing while a group fades", () => {
  const surface = () => {
    const calls: [string, unknown][] = [];
    const ctx = new Proxy({ canvas: { width: 320, height: 180 } } as Record<string, unknown>, {
      get: (target, key: string) =>
        key in target
          ? target[key]
          : (...args: unknown[]) => {
              calls.push([key, args[0]]);
              return key === "getTransform" ? {} : undefined;
            },
      set: (target, key: string, value) => {
        calls.push([key, value]);
        target[key] = value;
        return true;
      },
    });
    return { ctx, calls };
  };
  const scratch: ReturnType<typeof surface>[] = [];
  const create = document.createElement.bind(document);
  vi.spyOn(document, "createElement").mockImplementation(((name: string) =>
    name === "canvas"
      ? {
          getContext: () => {
            const made = surface();
            scratch.push(made);
            return made.ctx;
          },
        }
      : create(name)) as typeof document.createElement);
  vi.stubGlobal(
    "Path2D",
    class {
      rect() {}
    },
  );
  const scene: Scene = {
    v: 1,
    moment: "lowerthird",
    duration: 8,
    poster: 4,
    layers: [
      {
        id: "g",
        type: "group",
        opacity: 0.5,
        layers: [{ id: "r", type: "rect", w: 100, h: 100, fill: "#ffffff", blend: "overlay" }],
      },
    ],
  };
  const backdrop = { width: 960, height: 540 } as ImageBitmap;
  const main = surface();
  renderScene(
    main.ctx as unknown as CanvasRenderingContext2D,
    scene,
    { tokens: {}, slots: {}, backdrop },
    4,
  );
  const drawn = main.calls.filter(([name]) => name === "drawImage");
  expect(drawn[0]![1]).toBe(backdrop);
  // Only the rectangle has a surface of its own; it is mixed with the backdrop.
  expect(scratch).toHaveLength(1);
  expect(drawn).toHaveLength(2);
  const modes = main.calls.filter(([name]) => name === "globalCompositeOperation");
  expect(modes.at(-1)![1]).toBe("overlay");
  expect(main.calls.filter(([name]) => name === "globalAlpha").at(-1)![1]).toBe(0.5);
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});
