import {
  evaluate,
  type layerGeometry,
  type Layer,
  type SceneBindings,
  type Value,
} from "../scene-renderer";
import { FIRST_LINE, textHeight } from "../text-box";
import { isAnimated } from "./keyframes";

type Measured = NonNullable<ReturnType<typeof layerGeometry>[number]["text"]>;

export const reader =
  (b: SceneBindings, t: number) =>
  (v: Value | undefined, fallback: number): number => {
    const n = Number(evaluate(v, b, t) ?? fallback);
    return Number.isFinite(n) ? n : fallback;
  };

/** Changes a number, or each number of its animation. */
export function change(
  value: Value | undefined,
  current: number,
  by: (n: number) => number,
): Value {
  if (isAnimated(value) && value.keys.every((key) => typeof key[1] === "number"))
    return {
      ...value,
      keys: value.keys.map(([time, v, ease]): [number, Value, string?] =>
        ease === undefined ? [time, by(Number(v))] : [time, by(Number(v)), ease],
      ),
    };
  return by(current);
}

/** Moves a layer by a distance measured in its own, unscaled coordinates. */
export function shift(
  l: Layer,
  dx: number,
  dy: number,
  b: SceneBindings,
  t: number,
): Partial<Layer> {
  const n = reader(b, t);
  const scale = n(l.scale, 1),
    turn = n(l.rotate, 0),
    x = dx * scale * n(l.scaleX, 1),
    y = dy * scale * n(l.scaleY, 1);
  return {
    x: change(l.x, n(l.x, 0), (v) => v + x * Math.cos(turn) - y * Math.sin(turn)),
    y: change(l.y, n(l.y, 0), (v) => v + x * Math.sin(turn) + y * Math.cos(turn)),
  };
}

export function isTextBlock(l: Layer, b: SceneBindings, t: number) {
  const n = reader(b, t);
  return l.type === "text" && l.fit === "box" && n(l.w, 0) > 0 && n(l.h, 0) > 0;
}

/** Turns a text into a box around what it shows now, without stretched letters. */
export function toTextBlock(
  l: Layer,
  text: Measured,
  b: SceneBindings,
  t: number,
  width = 0,
): Partial<Layer> {
  const n = reader(b, t);
  const sx = n(l.scaleX, 1),
    sy = n(l.scaleY, 1);
  const still = !isAnimated(l.scaleX) && !isAnimated(l.scaleY) && sx > 0 && sy > 0;
  const wide = still ? sx : 1,
    tall = still ? sy : 1;
  return {
    ...shift(l, 0, -FIRST_LINE * text.size, b, t),
    fit: "box",
    w: Math.max(text.w, width, text.size) * wide,
    h: textHeight(text.lines.length, text.size) * tall,
    maxWidth: undefined,
    // A text that breaks into lines still may; the others stay on one.
    maxLines: text.lines.length > 1 ? text.lines.length : undefined,
    size: change(l.size, n(l.size, 60), (v) => v * tall),
    ...(l.track === undefined ? {} : { track: change(l.track, n(l.track, 0), (v) => v * tall) }),
    ...(still ? { scaleX: 1, scaleY: 1 } : {}),
  };
}

/** Turns a box into one of the other kinds of text, with its first line where it is. */
export function fromTextBlock(
  l: Layer,
  fit: string,
  text: Measured,
  b: SceneBindings,
  t: number,
): Partial<Layer> {
  return {
    ...shift(l, 0, text.base, b, t),
    fit,
    maxWidth: reader(b, t)(l.w, 0) || undefined,
    w: undefined,
    h: undefined,
    valign: undefined,
  };
}

/** Aligns the text inside its box, which stays where it is. */
export function alignTextBlock(
  l: Layer,
  align: CanvasTextAlign,
  b: SceneBindings,
  t: number,
): Partial<Layer> {
  const w = reader(b, t)(l.w, 0);
  const edge = (a?: string) => (a === "center" ? w / 2 : a === "right" ? w : 0);
  return { ...shift(l, edge(align) - edge(l.align), 0, b, t), align };
}
