import { afterEach, expect, it, vi } from "vitest";
import { loadSceneAssets, type Scene } from "./scene-renderer";

afterEach(() => vi.unstubAllGlobals());

const digest = "ab".repeat(32);

// The page and the worker that draws scenes both prepare them with loadSceneAssets.
it("loads an uploaded font before a scene is drawn, once", async () => {
  const names: string[] = [];
  const added = vi.fn();
  vi.stubGlobal(
    "FontFace",
    class {
      constructor(name: string) {
        names.push(name);
      }
      load() {
        return Promise.resolve(this);
      }
    },
  );
  Object.defineProperty(document, "fonts", { configurable: true, value: { add: added } });
  const request = vi.fn((_url: string) => Promise.resolve(new Response(new ArrayBuffer(8))));
  vi.stubGlobal("fetch", request);
  const scene: Scene = {
    v: 1,
    moment: "ident",
    duration: 8,
    poster: 0,
    layers: [
      {
        id: "group",
        type: "group",
        layers: [
          { id: "a", type: "text", text: "now", font: "{type.display}" },
          { id: "b", type: "text", text: "now", font: digest },
          { id: "c", type: "text", text: "now", font: "inter" },
        ],
      },
    ],
  };
  const bindings = { tokens: { "type.display": digest }, slots: {} };
  await loadSceneAssets(scene, bindings);
  await loadSceneAssets(scene, bindings);
  expect(names).toEqual([`onair-${digest}`]);
  expect(added).toHaveBeenCalledTimes(1);
  expect(request).toHaveBeenCalledTimes(1);
  expect(String(request.mock.calls[0]![0])).toContain(`/ether/api/onair/assets/${digest}`);
});
