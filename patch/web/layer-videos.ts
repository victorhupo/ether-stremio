import { useEffect, useMemo, useRef, useState } from "react";
import { apiBlob } from "../../../lib/api";
import { DEFAULT_KEY_COLOR, DEFAULT_KEY_STRENGTH, colorKey, syncVideo } from "./color-key";
import { clipSlot, movieKey, type Layer, type Scene, type SceneBindings } from "./scene-renderer";

/** A layer that shows a video, and the seconds of the scene that it is shown. */
export type LayerVideo = { layer: Layer; digest: string; from: number; to: number };

/** The scene's visible layers with a Library video, also the ones in groups. */
export function layerVideos(doc: Scene): LayerVideo[] {
  const found: LayerVideo[] = [];
  const visit = (layers: Layer[], start: number, end: number) => {
    for (const layer of layers) {
      const from = Math.max(start, layer.start ?? 0),
        to = layer.end ? Math.min(end, layer.end) : end;
      if (layer.hidden || to <= from) continue;
      if (layer.type === "video" && typeof layer.src === "string" && !clipSlot(layer))
        found.push({ layer, digest: layer.src, from, to });
      visit(layer.layers ?? [], from, to);
    }
  };
  visit(doc.layers, 0, doc.duration);
  return found;
}

/** The second of its video that a layer shows when the scene is at `time`. */
const moment = ({ layer, from, to }: LayerVideo, time: number) =>
  Math.max(0, Math.min(to, time) - from) + (layer.video?.offset ?? 0);

/** The colour that a layer's video is without, if any. */
const keyOf = ({ video }: Layer) =>
  video?.keyGreen
    ? {
        color: video.keyColor ?? DEFAULT_KEY_COLOR,
        strength: video.keyStrength ?? DEFAULT_KEY_STRENGTH,
      }
    : undefined;

const address = (digest: string) => `/ether/api/onair/assets/${encodeURIComponent(digest)}`;
const canDraw = () => typeof document !== "undefined" && typeof OffscreenCanvas !== "undefined";

/** What a video shows now, as its layer wants it. */
function pictureOf(video: HTMLVideoElement, layer: Layer): ImageBitmap | undefined {
  const { videoWidth, videoHeight } = video;
  if (!videoWidth || !videoHeight) return;
  const scale = Math.min(1, 960 / Math.max(videoWidth, videoHeight));
  const width = Math.max(1, Math.round(videoWidth * scale)),
    height = Math.max(1, Math.round(videoHeight * scale));
  const canvas = new OffscreenCanvas(width, height);
  const key = keyOf(layer);
  const ctx = canvas.getContext("2d", { willReadFrequently: !!key });
  if (!ctx) return;
  ctx.drawImage(video, 0, 0, width, height);
  if (key) {
    const picture = ctx.getImageData(0, 0, width, height);
    colorKey(key)(picture.data);
    ctx.putImageData(picture, 0, 0);
  }
  return canvas.transferToImageBitmap();
}

type Film = { digest: string; video: HTMLVideoElement; drawn: string; close(): void };

function openFilm(digest: string, onReady: () => void): Film {
  const video = document.createElement("video");
  video.muted = true;
  video.playsInline = true;
  video.preload = "auto";
  video.onloadedmetadata = onReady;
  const abort = new AbortController();
  let url = "";
  void apiBlob(address(digest), abort.signal)
    .then((blob) => {
      if (abort.signal.aborted) return;
      url = URL.createObjectURL(blob);
      video.src = url;
    })
    .catch(() => {});
  return {
    digest,
    video,
    drawn: "",
    close() {
      abort.abort();
      video.onloadedmetadata = null;
      video.pause();
      video.removeAttribute("src");
      video.load();
      if (url) URL.revokeObjectURL(url);
    },
  };
}

/**
 * Plays the scene's video layers along with the scene, and adds to `bindings`
 * what each one shows.
 */
export function useLayerVideos(
  bindings: SceneBindings,
  p: { document?: Scene; time: number; playing: boolean; muted: boolean },
): SceneBindings {
  const [pictures, setPictures] = useState<Record<string, ImageBitmap>>({});
  const [ready, setReady] = useState(0);
  const films = useRef(new Map<string, Film>());
  const videos = useMemo(
    () => (p.document && canDraw() ? layerVideos(p.document) : []),
    [p.document],
  );
  const latest = useRef(videos);
  latest.current = videos;
  const { time, playing, muted } = p;
  useEffect(() => {
    const open = films.current;
    for (const [id, film] of [...open]) {
      if (videos.some((v) => v.layer.id === id && v.digest === film.digest)) continue;
      film.close();
      open.delete(id);
      setPictures(({ [movieKey(id)]: _gone, ...others }) => others);
    }
    for (const v of videos) {
      const { layer, digest, from, to } = v;
      let film = open.get(layer.id);
      if (!film) {
        film = openFilm(digest, () => setReady((n) => n + 1));
        open.set(layer.id, film);
      }
      const shown = time >= from && time < to;
      film.video.muted = muted || !shown || !layer.video?.sound;
      if (film.video.readyState > 0) syncVideo(film.video, moment(v, time), playing && shown);
    }
  }, [videos, time, playing, muted, ready]);
  useEffect(() => {
    const open = films.current;
    return () => {
      for (const film of open.values()) film.close();
      open.clear();
    };
  }, []);
  const on = videos.length > 0;
  useEffect(() => {
    if (!on) return;
    let frame = 0;
    const draw = () => {
      frame = requestAnimationFrame(draw);
      const next: Record<string, ImageBitmap> = {};
      for (const { layer } of latest.current) {
        const film = films.current.get(layer.id);
        if (!film || film.video.readyState < 2 || film.video.seeking) continue;
        const look = JSON.stringify([film.video.currentTime, keyOf(layer)]);
        if (look === film.drawn) continue;
        const picture = pictureOf(film.video, layer);
        if (!picture) continue;
        film.drawn = look;
        next[movieKey(layer.id)] = picture;
      }
      if (Object.keys(next).length) setPictures((old) => ({ ...old, ...next }));
    };
    draw();
    return () => cancelAnimationFrame(frame);
  }, [on]);
  return useMemo(
    () => (on ? { ...bindings, assets: { ...bindings.assets, ...pictures } } : bindings),
    [on, bindings, pictures],
  );
}

/** Waits for a video, but not for ever. */
function event(video: HTMLVideoElement, name: string) {
  return new Promise<void>((resolve, reject) => {
    const timer = setTimeout(() => reject(new Error("The video takes too long")), 15000);
    const end = (done: () => void) => () => {
      clearTimeout(timer);
      done();
    };
    video.addEventListener(name, end(resolve), { once: true });
    video.addEventListener("error", end(() => reject(new Error("Video decode failed"))), {
      once: true,
    });
  });
}

/** Opens a Library video for a moment. */
async function withVideo<T>(digest: string, use: (video: HTMLVideoElement) => Promise<T>) {
  const url = URL.createObjectURL(await apiBlob(address(digest)));
  const video = document.createElement("video");
  video.muted = true;
  video.preload = "auto";
  try {
    const loaded = event(video, "loadeddata");
    video.src = url;
    await loaded;
    return await use(video);
  } finally {
    video.removeAttribute("src");
    video.load();
    URL.revokeObjectURL(url);
  }
}

const sizes = new Map<string, { w: number; h: number }>();

/** The size of a Library video, or of the whole screen when it can't be read. */
export async function libraryVideoSize(digest: string): Promise<{ w: number; h: number }> {
  const known = sizes.get(digest);
  if (known) return known;
  const size = await withVideo(digest, async (v) => ({ w: v.videoWidth, h: v.videoHeight })).catch(
    () => undefined,
  );
  if (!size?.w || !size.h) return { w: 1920, h: 1080 };
  sizes.set(digest, size);
  return size;
}

const stills = new Map<string, ImageBitmap>();
let queue: Promise<unknown> = Promise.resolve();

/**
 * Shows a scene with a still picture of each of its videos, for a small
 * preview. Calls `show` at once, and again when the pictures are there.
 */
export function showVideoStills(
  doc: Scene,
  bindings: SceneBindings,
  wanted: () => boolean,
  show: (bindings: SceneBindings) => void,
) {
  const videos = canDraw() ? layerVideos(doc) : [];
  const key = (v: LayerVideo) =>
    JSON.stringify([v.digest, moment(v, doc.poster), keyOf(v.layer)]);
  const withStills = () => {
    const assets = { ...bindings.assets };
    for (const v of videos) {
      const still = stills.get(key(v));
      if (still) assets[movieKey(v.layer.id)] = still;
    }
    return { ...bindings, assets };
  };
  show(videos.length ? withStills() : bindings);
  const missing = videos.filter((v) => !stills.has(key(v)));
  if (!missing.length) return;
  // One at a time, and none for a scene that has changed meanwhile.
  queue = queue.then(async () => {
    for (const v of missing) {
      if (!wanted()) return;
      if (stills.has(key(v))) continue;
      const still = await withVideo(v.digest, async (video) => {
        const sought = event(video, "seeked");
        video.currentTime = Math.max(
          0.001,
          Math.min(moment(v, doc.poster), (video.duration || 0) - 0.05),
        );
        await sought;
        return pictureOf(video, v.layer);
      }).catch(() => undefined);
      if (!still) continue;
      if (stills.size >= 32) stills.delete(stills.keys().next().value!);
      stills.set(key(v), still);
    }
    if (wanted()) show(withStills());
  });
}
