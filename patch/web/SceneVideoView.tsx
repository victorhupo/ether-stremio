import { useEffect, useRef, useState, type CSSProperties, type RefObject } from "react";
import { colorKey, type Chroma } from "./color-key";
import {
  loadSceneAssets,
  releaseRenderer,
  renderDocument,
  type Scene,
  type SceneBindings,
} from "./scene-renderer";
import type { SceneVideo } from "./studio-model";

/** Whether the channel plays the video's sound too. */
export const airsSound = (video?: SceneVideo) => video?.mode === "replace" || !!video?.sound;

/** Stands for the programme behind a scene that is drawn over it. */
export const programmeBackdrop: CSSProperties = {
  background: "repeating-conic-gradient(#3a404a 0% 25%, #2b3038 0% 50%) 0 0 / 5% 8.888%",
};

/** The layers that show through the transparent colour of a scene's video. */
export function LayersBehindVideo({
  canvas,
  scene,
  bindings,
  time,
}: {
  canvas: RefObject<HTMLCanvasElement | null>;
  scene: Scene;
  bindings: SceneBindings;
  time: number;
}) {
  const [loaded, setLoaded] = useState(bindings);
  useEffect(() => {
    let live = true;
    void loadSceneAssets(scene, bindings)
      .then((b) => {
        if (live) setLoaded(b);
      })
      .catch(() => {});
    return () => {
      live = false;
    };
  }, [scene, bindings]);
  useEffect(() => {
    const ctx = canvas.current?.getContext("2d");
    if (ctx) renderDocument(ctx, scene, loaded, time);
  }, [canvas, scene, loaded, time]);
  useEffect(() => {
    const ctx = canvas.current?.getContext("2d");
    return () => {
      if (ctx) releaseRenderer(ctx);
    };
  }, [canvas]);
  return (
    <canvas
      ref={canvas}
      width={960}
      height={540}
      aria-hidden
      className="absolute inset-0 h-full w-full"
    />
  );
}

/** A scene's video, with the colour in `chroma` transparent. */
export function SceneVideoView({
  videoRef,
  src,
  fit,
  chroma,
  keyed,
  muted,
  className = "",
  label,
}: {
  videoRef: RefObject<HTMLVideoElement | null>;
  src: string;
  fit: "cover" | "contain";
  chroma?: Chroma;
  /** Receives the canvas that shows the video without that colour. */
  keyed?: RefObject<HTMLCanvasElement | null>;
  muted?: boolean;
  className?: string;
  label?: string;
}) {
  const own = useRef<HTMLCanvasElement>(null);
  const canvas = keyed ?? own;
  const color = chroma?.color,
    strength = chroma?.strength;
  useEffect(() => {
    const video = videoRef.current,
      surface = canvas.current,
      ctx = surface?.getContext("2d", { willReadFrequently: true });
    if (color === undefined || strength === undefined || !video || !surface || !ctx) return;
    const remove = colorKey({ color, strength });
    let frame = 0,
      drawn = -1;
    const draw = () => {
      frame = requestAnimationFrame(draw);
      if (video.readyState < 2 || video.seeking || video.currentTime === drawn) return;
      const scale = Math.min(1, 960 / video.videoWidth);
      const width = Math.max(1, Math.round(video.videoWidth * scale)),
        height = Math.max(1, Math.round(video.videoHeight * scale));
      if (surface.width !== width) surface.width = width;
      if (surface.height !== height) surface.height = height;
      ctx.clearRect(0, 0, width, height);
      ctx.drawImage(video, 0, 0, width, height);
      const picture = ctx.getImageData(0, 0, width, height);
      remove(picture.data);
      ctx.putImageData(picture, 0, 0);
      drawn = video.currentTime;
    };
    draw();
    return () => cancelAnimationFrame(frame);
  }, [color, strength, src, videoRef, canvas]);
  const place = `absolute inset-0 h-full w-full ${className}`;
  return (
    <>
      <video
        ref={videoRef}
        src={src}
        muted={muted}
        playsInline
        className={chroma ? `${place} invisible` : place}
        style={{ objectFit: fit }}
        aria-label={label}
      />
      {chroma ? <canvas ref={canvas} className={place} style={{ objectFit: fit }} /> : null}
    </>
  );
}
