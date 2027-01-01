import { expect, it } from "vitest";
import type { Layer, SceneBindings } from "../scene-renderer";
import { imageSize, newImageBox, toFilledImage, toWholeImage } from "./image-box";

const bindings = {
  tokens: {},
  slots: {},
  assets: { logo: { width: 300, height: 300 } },
} as unknown as SceneBindings;
const logo: Layer = { id: "a", type: "image", src: "logo", x: 760, y: 440, w: 400, h: 200 };

it("shows the whole image around the part that was visible", () => {
  const size = imageSize(logo, bindings, 0)!;
  expect(size).toEqual({ w: 300, h: 300 });
  const whole = toWholeImage(logo, size, bindings, 0);
  expect(whole.patch).toMatchObject({ x: 760, y: 340, w: 400, h: 400, fit: "contain" });
  expect(whole.corner).toEqual({ x: 0, y: -100 });
  const again = toWholeImage({ ...logo, ...whole.patch }, size, bindings, 0);
  expect(again.patch).toMatchObject({ x: 760, y: 340, w: 400, h: 400 });
});

it("removes the distortion of a stretched image", () => {
  const stretched = { ...logo, scaleX: 2, scaleY: 1 };
  const whole = toWholeImage(stretched, { w: 300, h: 300 }, bindings, 0);
  expect(whole.patch).toMatchObject({ x: 760, y: 140, w: 800, h: 800, scaleX: 1, scaleY: 1 });
  expect(toFilledImage(stretched, bindings, 0)).toMatchObject({ w: 800, h: 200, scaleX: 1 });
});

it("waits for an image that has not loaded", () => {
  expect(imageSize({ ...logo, src: "other" }, bindings, 0)).toBeUndefined();
});

it("inserts an image whole and in the middle", () => {
  expect(newImageBox({ w: 1600, h: 400 })).toMatchObject({ x: 560, y: 440, w: 800, h: 200 });
  expect(newImageBox({ w: 200, h: 100 })).toMatchObject({ w: 200, h: 100, fit: "contain" });
});
