import { act, fireEvent, render, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { videoAsLayer } from "../behind-video";
import type { Layer, SceneBindings } from "../scene-renderer";
import type { LibraryAsset, Style, StyleScene } from "../studio-model";
import { imageSize, newVideoBox, toWholeImage } from "./image-box";
import { InsertBar } from "./InsertBar";
import { Inspector } from "./Inspector";

vi.mock("../../library/LibraryPicker", () => ({
  LibraryPicker: (p: { open: boolean; onPick(asset: Partial<LibraryAsset>): void }) =>
    p.open ? (
      <button
        onClick={() =>
          p.onPick({ digest: "d", name: "Frame", kind: "video", width: 1280, height: 720 })
        }
      >
        Pick it
      </button>
    ) : null,
}));
vi.mock("../../../../lib/api", async (original) => ({
  ...(await original<object>()),
  apiFetch: vi.fn(async () => []),
  apiBlob: vi.fn(async () => {
    throw new Error("No files here");
  }),
}));

const scene = (role: string, layers: Layer[] = [], video?: StyleScene["video"]) =>
  ({
    id: "s",
    role,
    name: "Next",
    enabled: true,
    weight: 1,
    document: { v: 1, moment: role, duration: 8, poster: 1, layers },
    sounds: [],
    video,
  }) as unknown as StyleScene;
const background: Layer = { id: "bg", type: "rect", x: 0, y: 0, w: 1920, h: 1080 };
const title: Layer = { id: "title", type: "text", text: "Zack" };

it("inserts a video as a layer, and behind a lower third", () => {
  const pick = (role: string) => {
    const onChange = vi.fn<(scene: StyleScene) => void>();
    const { unmount } = render(
      <InsertBar scene={scene(role, [background])} onChange={onChange} onSelect={() => {}} />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Video" }));
    fireEvent.click(screen.getByRole("button", { name: "Pick it" }));
    unmount();
    return onChange.mock.calls[0]![0];
  };
  const full = pick("upnext");
  expect(full.video).toBeUndefined();
  expect(full.document.layers[1]).toMatchObject({
    ...{ type: "video", src: "d", name: "Frame", fit: "contain" },
    ...{ x: 0, y: 0, w: 1920, h: 1080 },
  });
  expect(pick("lowerthird")).toMatchObject({ video: { assetDigest: "d" } });
});

it("turns the background video into a layer where it was seen", () => {
  const video: StyleScene["video"] = {
    assetDigest: "d",
    mode: "background",
    fit: "contain",
    start: 2,
    sound: true,
    ...{ keyGreen: true, keyColor: "#0047bb", keyStrength: 70 },
  };
  const next = videoAsLayer(scene("upnext", [background, title], video), "Video");
  expect(next.video).toBeUndefined();
  expect(next.document.layers.map((l) => l.id)).toEqual(["bg", "video-1", "title"]);
  expect(next.document.layers[1]).toMatchObject({
    ...{ type: "video", src: "d", fit: "contain", w: 1920, h: 1080 },
    video: { offset: 2, sound: true, keyGreen: true, keyColor: "#0047bb", keyStrength: 70 },
  });
  const group: Layer = { id: "all", type: "group", layers: [background, title] };
  const inside = videoAsLayer(scene("upnext", [group], video), "Video").document.layers;
  expect(inside[0]!.layers!.map((l) => l.id)).toEqual(["bg", "video-1", "title"]);
});

it("resizes a video with its proportions", () => {
  expect(newVideoBox({ w: 1080, h: 1920 })).toMatchObject({ x: 656, y: 0, w: 608, h: 1080 });
  const layer: Layer = { id: "v", type: "video", src: "d", w: 400, h: 400, fit: "contain" };
  const bindings = {
    ...{ tokens: {}, slots: {} },
    assets: { "video:v": { width: 960, height: 540 } },
  } as unknown as SceneBindings;
  const size = imageSize(layer, bindings, 0)!;
  expect(size).toEqual({ w: 960, h: 540 });
  expect(toWholeImage(layer, size, bindings, 0).patch).toMatchObject({ w: 400, h: 225 });
});

it("has the video's sound and colour in the layer's settings", async () => {
  const layer: Layer = { id: "v", type: "video", src: "d", name: "Frame", w: 400, h: 200 };
  const current = scene("upnext", [background, layer]);
  const style = {
    ...{ id: "x", name: "Style", brand: {}, controls: [] },
    roles: { upnext: { duration: 8 } },
    scenes: [current],
  } as unknown as Style;
  const onChange = vi.fn<(style: Style) => void>();
  render(
    <Inspector
      style={style}
      scene={current}
      selected={["v"]}
      onChange={onChange}
      bindings={{ tokens: {}, slots: {} }}
    />,
  );
  await act(async () => {});
  const changed = () => onChange.mock.lastCall![0].scenes[0]!.document.layers[1]!;
  fireEvent.click(screen.getByRole("switch", { name: "Video sound" }));
  expect(changed()).toMatchObject({ video: { sound: true } });
  fireEvent.click(screen.getByRole("switch", { name: /Remove a background colour/ }));
  expect(changed()).toMatchObject({ video: { keyGreen: true } });
  expect(screen.getByText(/the layers below this one show/)).toBeInTheDocument();
  expect(screen.queryByText("Stroke", { ignore: "option" })).toBeNull();
});
