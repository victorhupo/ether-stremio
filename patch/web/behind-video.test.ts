import { expect, it } from "vitest";
import { sceneChroma, splitBehindVideo } from "./behind-video";
import type { Layer, Scene } from "./scene-renderer";

const scene = (...layers: Layer[]): Scene => ({
  ...{ v: 1, moment: "ident", duration: 8, poster: 4 },
  layers,
});
const full: Layer = { id: "bg", type: "rect", x: 0, y: 0, w: 1920, h: 1080 };
const title: Layer = { id: "title", type: "text", text: "Zack" };
const ids = (doc: Scene) =>
  (doc.layers[0]?.type === "group" ? doc.layers[0].layers! : doc.layers).map((l) => l.id);

// The same cases are in stremio_over_video_test.go: the editor and the channel must agree.
it.each<[string, Layer[], number]>([
  ["nothing fills the screen", [title, full], 0],
  ["a background", [full, title], 1],
  ["a picture over a background", [full, { id: "art", type: "art" }, title], 2],
  ["a hidden layer between", [{ ...title, id: "off", hidden: true }, full, title], 2],
  ["a slow zoom", [{ ...full, scale: { keys: [[0, 1], [8, 1.2]] } }, title], 1],
  ["a picture that slides in", [{ ...full, x: { keys: [[0, 1920], [1, 0]] } }, title], 0],
  ["a small picture", [{ ...full, w: 900 }, title], 0],
  ["a turned picture", [{ ...full, rotate: 0.2 }, title], 0],
  ["a layer that mixes with the video", [{ ...full, blend: "multiply" }, title], 0],
  ["a group that fades everything", [{ id: "all", type: "group", layers: [full, title] }], 1],
])("%s", (_name, layers, count) => {
  const { behind, front } = splitBehindVideo(scene(...layers));
  const all = ids(scene(...layers));
  expect(ids(behind)).toEqual(all.slice(0, count));
  expect(ids(front)).toEqual(all.slice(count));
});

it("removes a colour only where something shows through", () => {
  const video = { assetDigest: "a", mode: "background", fit: "cover", start: 0 } as const;
  expect(sceneChroma(video, true)).toBeUndefined();
  expect(sceneChroma({ ...video, keyGreen: true }, false)).toEqual({
    color: "#00ff00",
    strength: 50,
  });
  const keyed = { ...video, keyGreen: true, keyColor: "#0047bb", keyStrength: 70 };
  expect(sceneChroma(keyed, false)).toEqual({ color: "#0047bb", strength: 70 });
  expect(sceneChroma({ ...keyed, mode: "replace" }, false)).toBeUndefined();
  expect(sceneChroma({ ...keyed, mode: "replace" }, true)).toBeDefined();
});
