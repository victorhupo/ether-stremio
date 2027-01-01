import { act, fireEvent, render, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { layerVideos } from "../layer-videos";
import { clipArtwork, clipSlot, type Layer, type SceneBindings } from "../scene-renderer";
import type { Style, StyleScene } from "../studio-model";
import { loadImageSize } from "./image-box";
import { InsertBar } from "./InsertBar";
import { Inspector } from "./Inspector";
import { ProgrammeClipPanel } from "./ProgrammeClipPanel";

vi.mock("../../library/LibraryPicker", () => ({ LibraryPicker: () => null }));
vi.mock("../../../../lib/api", async (original) => ({
  ...(await original<object>()),
  apiFetch: vi.fn(async () => []),
  apiBlob: vi.fn(async () => {
    throw new Error("No files here");
  }),
}));

const clip: Layer = {
  ...{ id: "c", type: "video", name: "Clip of the next programme", src: "{next.clip}" },
  ...{ x: 480, y: 270, w: 960, h: 540, fit: "cover" },
};
const scene = (role: string, ...layers: Layer[]) =>
  ({
    ...{ id: "s", role, name: "Next", enabled: true, weight: 1, sounds: [] },
    document: { v: 1, moment: role, duration: 8, poster: 1, layers },
  }) as unknown as StyleScene;
const bindings = (slots: Record<string, string> = {}): SceneBindings => ({ tokens: {}, slots });

it("inserts a clip of a programme in a full-screen scene", () => {
  const onChange = vi.fn<(scene: StyleScene) => void>();
  const bar = (role: string) => (
    <InsertBar scene={scene(role)} onChange={onChange} onSelect={() => {}} />
  );
  const { unmount } = render(bar("upnext"));
  fireEvent.click(screen.getByRole("button", { name: "Live data" }));
  expect(screen.getByText("Clip of the current programme")).toBeInTheDocument();
  expect(screen.getByText("Clip of the later programme")).toBeInTheDocument();
  fireEvent.click(screen.getByText("Clip of the next programme"));
  const { id: _id, ...wanted } = clip;
  const added = onChange.mock.calls[0]![0].document.layers[0]!;
  expect(added).toMatchObject(wanted);
  expect(added.fill).toBeUndefined();
  unmount();
  render(bar("lowerthird"));
  fireEvent.click(screen.getByRole("button", { name: "Live data" }));
  expect(screen.getByText("Later poster")).toBeInTheDocument();
  expect(screen.queryByText("Clip of the next programme")).toBeNull();
});

it("draws the chosen picture in the clip's place", async () => {
  const both = bindings({ "next.poster": "/poster", "next.backdrop": "/backdrop" });
  const drawn = (layer: Layer, b: SceneBindings) => {
    const { type, src, fit } = clipArtwork(layer, b);
    return [type, src, fit];
  };
  const backdropFirst: Layer = { ...clip, video: { reserve: "backdrop" } };
  expect(drawn(clip, both)).toEqual(["image", "{next.poster}", "contain"]);
  expect(drawn(backdropFirst, both)).toEqual(["image", "{next.backdrop}", "cover"]);
  expect(drawn(clip, bindings({ "next.backdrop": "/b" }))[1]).toBe("{next.backdrop}");
  expect(drawn(backdropFirst, bindings({ "next.poster": "/p" }))[1]).toBe("{next.poster}");
  const film: Layer = { ...clip, src: "a".repeat(64) };
  expect(clipArtwork(film, both)).toBe(film);
  expect([clipSlot(clip), clipSlot(film)]).toEqual(["next", undefined]);

  const { document: doc } = scene("upnext", clip, { ...film, id: "film" });
  expect(layerVideos(doc).map((v) => v.layer.id)).toEqual(["film"]);
  expect(await loadImageSize(doc, clip, both)).toEqual({});
});

it("has the clip's programme, picture and length in its settings", async () => {
  const current = scene("upnext", { ...clip, start: 1, end: 6.5 });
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
      selected={["c"]}
      onChange={onChange}
      bindings={bindings()}
    />,
  );
  await act(async () => {});
  const changed = () => onChange.mock.lastCall![0].scenes[0]!.document.layers[0]!;
  expect(screen.getByText("Clip length: 6 s")).toBeInTheDocument();
  expect(screen.queryByText("Choose another video")).toBeNull();
  fireEvent.change(screen.getByLabelText("Programme"), { target: { value: "later" } });
  expect(changed()).toMatchObject({ src: "{later.clip}", name: "Clip of the later programme" });
  fireEvent.change(screen.getByLabelText("Without a clip, show"), {
    target: { value: "backdrop" },
  });
  expect(changed()).toMatchObject({ src: "{next.clip}", video: { reserve: "backdrop" } });
});

it("keeps the owner's name, and cuts no more than 30 seconds", () => {
  const onChange = vi.fn<(patch: Partial<Layer>) => void>();
  render(
    <ProgrammeClipPanel layer={{ ...clip, name: "Mine" }} duration={60} onChange={onChange} />,
  );
  expect(screen.getByText("Clip length: 30 s")).toBeInTheDocument();
  fireEvent.change(screen.getByLabelText("Programme"), { target: { value: "now" } });
  expect(onChange).toHaveBeenCalledWith({ src: "{now.clip}" });
});
