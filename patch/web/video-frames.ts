import { useEffect, useState } from "react";
import { apiBlob } from "../../../../lib/api";
import { studio } from "../studio-model";

const COUNT = 6;

/** A few pictures of a Library video, and its length in seconds once known. */
export function useVideoFrames(digest: string | undefined) {
  const [frames, setFrames] = useState<string[]>([]);
  const [duration, setDuration] = useState<number>();
  useEffect(() => {
    setFrames([]);
    setDuration(undefined);
    if (!digest) return;
    let cancelled = false,
      url = "";
    const media = document.createElement("video");
    media.muted = true;
    media.preload = "auto";
    void apiBlob(studio.media(digest))
      .then(async (blob) => {
        if (cancelled) return;
        url = URL.createObjectURL(blob);
        media.src = url;
        await new Promise<void>((resolve, reject) => {
          media.onloadedmetadata = () => resolve();
          media.onerror = () => reject(new Error("Video decode failed"));
        });
        if (Number.isFinite(media.duration)) setDuration(media.duration);
        const canvas = document.createElement("canvas");
        canvas.width = 480;
        canvas.height = 270;
        const ctx = canvas.getContext("2d")!;
        const result: string[] = [];
        for (let i = 0; i < COUNT && !cancelled; i++) {
          media.currentTime = Math.max(0.001, ((media.duration - 0.05) * i) / COUNT);
          await new Promise<void>((resolve) => {
            media.onseeked = () => resolve();
          });
          if (cancelled) return;
          ctx.drawImage(media, 0, 0, 480, 270);
          // PNG, so that the eyedropper finds the colour the video has.
          result.push(canvas.toDataURL());
        }
        if (!cancelled) setFrames(result);
      })
      .catch(() => {
        if (!cancelled) setFrames([]);
      });
    return () => {
      cancelled = true;
      media.pause();
      media.removeAttribute("src");
      media.load();
      if (url) URL.revokeObjectURL(url);
    };
  }, [digest]);
  return { frames, duration };
}
