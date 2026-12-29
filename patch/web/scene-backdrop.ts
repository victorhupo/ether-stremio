import { useEffect, useMemo, useState, type RefObject } from "react";
import { blends, type Layer, type SceneBindings } from "./scene-renderer";

const WIDTH = 960,
  HEIGHT = 540;

/** Draws a picture as CSS object-fit does. */
export function placed(
  width: number,
  height: number,
  fit: "cover" | "contain",
): [number, number, number, number] {
  const scale = (fit === "contain" ? Math.min : Math.max)(WIDTH / width, HEIGHT / height);
  const w = width * scale,
    h = height * scale;
  return [(WIDTH - w) / 2, (HEIGHT - h) / 2, w, h];
}

/** The squares of `programmeBackdrop`. */
function checker(ctx: OffscreenCanvasRenderingContext2D) {
  const size = WIDTH / 40;
  for (let y = 0; y * size < HEIGHT; y++)
    for (let x = 0; x * size < WIDTH; x++) {
      ctx.fillStyle = (x + y) % 2 ? "#3a404a" : "#2b3038";
      ctx.fillRect(x * size, y * size, size, size);
    }
}

/**
 * Adds to `bindings` a picture of what is behind a scene, when one of its
 * layers mixes with it. The scene is drawn on a canvas of its own, where such
 * a layer would find nothing to mix with.
 */
export function useSceneBackdrop(
  bindings: SceneBindings,
  p: {
    layers: Layer[];
    active: boolean;
    /** The video as it is shown: the element itself, or the canvas without its green. */
    source?: RefObject<HTMLVideoElement | HTMLCanvasElement | null>;
    video: RefObject<HTMLVideoElement | null>;
    fit: "cover" | "contain";
    /** "checker", "black" or the address of the programme's picture. */
    behind: string;
  },
): SceneBindings {
  const [backdrop, setBackdrop] = useState<ImageBitmap>();
  const mixes = useMemo(() => blends(p.layers), [p.layers]);
  const on = p.active && mixes && typeof OffscreenCanvas !== "undefined";
  const { source, video, fit, behind } = p;
  useEffect(() => {
    if (!on) {
      setBackdrop(undefined);
      return;
    }
    const canvas = new OffscreenCanvas(WIDTH, HEIGHT);
    const ctx = canvas.getContext("2d", { willReadFrequently: true });
    if (!ctx) return;
    let frame = 0,
      drawn = -1,
      // The green is removed in a frame of its own, so look once more after a change.
      again = 2,
      picture: HTMLImageElement | undefined;
    if (behind !== "checker" && behind !== "black") {
      const image = new Image();
      image.onload = () => {
        picture = image;
        again = 2;
      };
      image.src = behind;
    }
    const draw = () => {
      frame = requestAnimationFrame(draw);
      const from = source?.current,
        v = video.current;
      const ready = !!from && !!v && v.readyState >= 2 && !v.seeking;
      const at = ready ? v.currentTime : -1;
      // While the video looks for another moment, the last picture stays.
      if (from && !ready && drawn >= 0) return;
      if (at !== drawn) again = 2;
      if (!again) return;
      again--;
      drawn = at;
      if (behind === "checker") checker(ctx);
      else {
        ctx.fillStyle = "#000";
        ctx.fillRect(0, 0, WIDTH, HEIGHT);
      }
      if (picture)
        ctx.drawImage(picture, ...placed(picture.naturalWidth, picture.naturalHeight, "cover"));
      const width = v?.videoWidth ?? 0,
        height = v?.videoHeight ?? 0;
      if (ready && width && height) ctx.drawImage(from, ...placed(width, height, fit));
      setBackdrop(canvas.transferToImageBitmap());
    };
    draw();
    return () => cancelAnimationFrame(frame);
  }, [on, source, video, fit, behind]);
  return useMemo(
    () => (on && backdrop ? { ...bindings, backdrop } : bindings),
    [on, backdrop, bindings],
  );
}
