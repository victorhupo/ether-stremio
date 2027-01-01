import {
  clipSlot,
  evaluate,
  loadSceneAssets,
  movieKey,
  type Layer,
  type Scene,
  type SceneBindings,
} from "../scene-renderer";
import { libraryVideoSize } from "../layer-videos";
import { change, reader, shift } from "./text-block";
import { isAnimated } from "./keyframes";

export type ImageSize = { w: number; h: number };

/** Whether a layer shows a picture with its own proportions. */
export const isImage = (l: Layer) => ["image", "art", "logo", "video"].includes(l.type);

/** The size of the image or video a layer shows, once it has loaded. */
export function imageSize(l: Layer, b: SceneBindings, t: number): ImageSize | undefined {
  const src = l.type === "video" ? movieKey(l.id) : String(evaluate(l.src, b, t) ?? "");
  const image =
    b.assets && Object.hasOwn(b.assets, src)
      ? (b.assets[src] as unknown as { width: number; height: number })
      : undefined;
  return image && image.width > 0 && image.height > 0
    ? { w: image.width, h: image.height }
    : undefined;
}

function scales(l: Layer, b: SceneBindings, t: number) {
  const n = reader(b, t);
  const x = n(l.scaleX, 1),
    y = n(l.scaleY, 1);
  const still = !isAnimated(l.scaleX) && !isAnimated(l.scaleY) && x > 0 && y > 0;
  return { x: still ? x : 1, y: still ? y : 1, reset: still ? { scaleX: 1, scaleY: 1 } : {} };
}

/**
 * Gives an image a box with its own proportions, so that nothing is cut off. It
 * keeps the size it is shown at and its centre. `corner` is the new top left
 * corner, in the layer's coordinates before the change.
 */
export function toWholeImage(l: Layer, size: ImageSize, b: SceneBindings, t: number) {
  const n = reader(b, t);
  const scale = scales(l, b, t);
  const w = n(l.w, 1920),
    h = n(l.h, 1080);
  const shown = (l.fit === "contain" ? Math.min : Math.max)(
    (w * scale.x) / size.w,
    (h * scale.y) / size.h,
  );
  const width = size.w * shown,
    height = size.h * shown;
  const corner = { x: (w - width / scale.x) / 2, y: (h - height / scale.y) / 2 };
  const patch: Partial<Layer> = {
    ...shift(l, corner.x, corner.y, b, t),
    fit: "contain",
    w: change(l.w, w, (v) => (v * width) / w),
    h: change(l.h, h, (v) => (v * height) / h),
    ...scale.reset,
  };
  return { patch, corner, w: width / scale.x, h: height / scale.y };
}

/** The box of an image that fills it, without stretching the image. */
export function toFilledImage(l: Layer, b: SceneBindings, t: number): Partial<Layer> {
  const n = reader(b, t);
  const scale = scales(l, b, t);
  return {
    w: change(l.w, n(l.w, 1920), (v) => v * scale.x),
    h: change(l.h, n(l.h, 1080), (v) => v * scale.y),
    ...scale.reset,
  };
}

/** Where a new image goes: whole, in the middle of the scene. */
export function newImageBox(size: ImageSize) {
  const scale = Math.min(1, 800 / size.w, 600 / size.h);
  const w = Math.max(8, Math.round(size.w * scale)),
    h = Math.max(8, Math.round(size.h * scale));
  return { fit: "contain", x: (1920 - w) / 2, y: (1080 - h) / 2, w, h };
}

/** Where a new video goes: whole, as large as the scene allows. */
export function newVideoBox(size: ImageSize) {
  const scale = Math.min(1920 / size.w, 1080 / size.h);
  const w = Math.max(8, Math.round(size.w * scale)),
    h = Math.max(8, Math.round(size.h * scale));
  return { fit: "contain", x: (1920 - w) / 2, y: (1080 - h) / 2, w, h };
}

/** Loads what `imageSize` has to know about a layer. */
export async function loadImageSize(
  doc: Scene,
  l: Layer,
  b: SceneBindings,
): Promise<SceneBindings["assets"]> {
  if (l.type !== "video") return (await loadSceneAssets({ ...doc, layers: [l] }, b)).assets;
  if (clipSlot(l)) return {};
  const { w, h } = await libraryVideoSize(String(l.src ?? ""));
  return { [movieKey(l.id)]: { width: w, height: h } as unknown as CanvasImageSource };
}

/** Reads the size of a Library image the server has no size for. */
export async function libraryImageSize(digest: string): Promise<ImageSize> {
  const layer: Layer = { id: "image", type: "image", src: digest };
  const loaded = await loadSceneAssets(
    { v: 1, moment: "ident", duration: 8, poster: 0, layers: [layer] },
    { tokens: {}, slots: {} },
  ).catch(() => undefined);
  return (loaded && imageSize(layer, loaded, 0)) ?? { w: 400, h: 400 };
}
