import { useEffect, useRef, type CSSProperties, type RefObject } from "react";
import { removeGreen } from "./green-key";

/** Stands for the programme behind a scene that is drawn over it. */
export const programmeBackdrop: CSSProperties = {
  background: "repeating-conic-gradient(#3a404a 0% 25%, #2b3038 0% 50%) 0 0 / 5% 8.888%",
};

/** A scene's video, with its green areas transparent when `keyGreen` is set. */
export function SceneVideoView({
  videoRef,
  src,
  fit,
  keyGreen = false,
  keyed,
  muted,
  className = "",
  label,
}: {
  videoRef: RefObject<HTMLVideoElement | null>;
  src: string;
  fit: "cover" | "contain";
  keyGreen?: boolean;
  /** Receives the canvas that shows the video without its green. */
  keyed?: RefObject<HTMLCanvasElement | null>;
  muted?: boolean;
  className?: string;
  label?: string;
}) {
  const own = useRef<HTMLCanvasElement>(null);
  const canvas = keyed ?? own;
  useEffect(() => {
    const video = videoRef.current,
      surface = canvas.current,
      ctx = surface?.getContext("2d", { willReadFrequently: true });
    if (!keyGreen || !video || !surface || !ctx) return;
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
      removeGreen(picture.data);
      ctx.putImageData(picture, 0, 0);
      drawn = video.currentTime;
    };
    draw();
    return () => cancelAnimationFrame(frame);
  }, [keyGreen, src, videoRef, canvas]);
  const place = `absolute inset-0 h-full w-full ${className}`;
  return (
    <>
      <video
        ref={videoRef}
        src={src}
        muted={muted}
        playsInline
        className={keyGreen ? `${place} invisible` : place}
        style={{ objectFit: fit }}
        aria-label={label}
      />
      {keyGreen ? <canvas ref={canvas} className={place} style={{ objectFit: fit }} /> : null}
    </>
  );
}
