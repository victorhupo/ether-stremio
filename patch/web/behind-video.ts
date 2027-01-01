import { DEFAULT_KEY_COLOR, DEFAULT_KEY_STRENGTH, type Chroma } from "./color-key";
import { blends, type Layer, type Scene, type Value } from "./scene-renderer";
import { newLayerId } from "./editor/scene-edit";
import type { SceneVideo, StyleScene } from "./studio-model";

/** The smallest and largest number that a value has over time. */
function extent(v: Value | undefined, fallback: number): [number, number] | undefined {
  if (v === undefined || v === null) return [fallback, fallback];
  if (typeof v === "number") return [v, v];
  if (typeof v !== "object" || !("keys" in v) || !v.keys.length) return undefined;
  const steps = v.keys.map((key) => key[1]);
  if (!steps.every((n) => typeof n === "number")) return undefined;
  return [Math.min(...steps), Math.max(...steps)];
}

/**
 * Whether a layer covers the whole screen all the time it is shown.
 * internal/onair/scene/over_video.go does the same.
 */
function fillsScreen(l: Layer) {
  if (!["rect", "image", "art", "noise"].includes(l.type) || l.clip || blends([l])) return false;
  const slack = 8;
  const turn = extent(l.rotate, 0),
    scale = extent(l.scale, 1);
  if (!turn || turn[0] !== 0 || turn[1] !== 0 || !scale) return false;
  const covers = (at?: Value, size?: Value, own?: Value, whole = 1920) => {
    const from = extent(at, 0),
      long = extent(size, whole),
      stretch = extent(own, 1);
    return (
      !!from &&
      !!long &&
      !!stretch &&
      from[1] <= slack &&
      from[0] + long[0] * scale[0] * stretch[0] >= whole - slack
    );
  };
  return covers(l.x, l.w, l.scaleX) && covers(l.y, l.h, l.scaleY, 1080);
}

/** The scene's layers, inside the group that fades them all if there is one. */
function envelope(doc: Scene) {
  const only = doc.layers.length === 1 ? doc.layers[0]! : undefined;
  return only?.type === "group" &&
    (!only.blend || only.blend === "normal") &&
    !only.blur &&
    !only.glow &&
    !only.clip &&
    (only.repeat ?? 0) <= 1 &&
    !only.reveal &&
    !only.behave?.length
    ? only
    : undefined;
}

/** The scene's layers, and how many at the bottom fill the screen. */
function background(doc: Scene) {
  const group = envelope(doc);
  const layers = group ? (group.layers ?? []) : doc.layers;
  let count = 0;
  for (const [i, layer] of layers.entries()) {
    if (layer.hidden) continue;
    if (!fillsScreen(layer)) break;
    count = i + 1;
  }
  const part = (some: Layer[]): Layer[] => (group ? [{ ...group, layers: some }] : some);
  return { layers, count, part };
}

/**
 * Separates the layers at the bottom of a scene that fill the screen. Where
 * the scene's video is transparent, they show through.
 */
export function splitBehindVideo(doc: Scene): { behind: Scene; front: Scene } {
  const { layers, count, part } = background(doc);
  return {
    behind: { ...doc, layers: part(layers.slice(0, count)), post: undefined },
    front: { ...doc, layers: part(layers.slice(count)) },
  };
}

/** Makes a scene's background video one of its layers, where it was seen. */
export function videoAsLayer(scene: StyleScene, name: string): StyleScene {
  const { video, document: doc } = scene;
  if (!video) return scene;
  const { layers, count, part } = background(doc);
  const { keyGreen, keyColor, keyStrength, sound, start } = video;
  const layer: Layer = {
    id: newLayerId(doc, "video"),
    type: "video",
    name,
    src: video.assetDigest,
    x: 0,
    y: 0,
    w: 1920,
    h: 1080,
    fit: video.fit,
    video: { offset: start || undefined, sound, keyGreen, keyColor, keyStrength },
  };
  return {
    ...scene,
    video: undefined,
    document: { ...doc, layers: part([...layers.slice(0, count), layer, ...layers.slice(count)]) },
  };
}

/**
 * The colour of a scene's video that is transparent on air. A video that
 * replaces its scene has nothing behind it, unless it is over the programme.
 */
export function sceneChroma(
  video: SceneVideo | undefined,
  overProgramme: boolean,
): Chroma | undefined {
  if (!video?.keyGreen || (video.mode === "replace" && !overProgramme)) return undefined;
  return {
    color: video.keyColor ?? DEFAULT_KEY_COLOR,
    strength: video.keyStrength ?? DEFAULT_KEY_STRENGTH,
  };
}
