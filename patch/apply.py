"""Aplica as mudanças da pasta patch sobre o código oficial do Ether.

Uso: python patch/apply.py <pasta do código do Ether>

Cada trecho precisa aparecer exatamente uma vez. Se o autor mudar um deles,
o script para e nenhuma imagem nova é gerada.
"""
import pathlib
import shutil
import sys

HERE = pathlib.Path(__file__).resolve().parent
STREAM = "internal/frontends/stremio/stream.go"
MANIFEST = "internal/frontends/stremio/frontend.go"
SEARCH = "internal/newznab/client.go"
CHANNELS = "internal/livetv/library_picture.go"
BANDWIDTH = "internal/resolver/bandwidth.go"
RESOLVER = "internal/resolver/resolver.go"
PREFLIGHT = "internal/playback/swap_preflight.go"
ITEMS = "internal/livetv/service.go"
SCHEDULE = "internal/livetv/guide_snapshot.go"
ONAIR = "internal/livetv/onair.go"
GRAPHICS = "internal/livetv/graphics_requests.go"
PREVIEW = "internal/livetv/handler.go"
START = "internal/livetv/broadcast_start.go"
WARM = "internal/app/livetv.go"
JELLYFIN = "internal/frontends/mediabrowser/livetv.go"
GRID = "web/src/pages/livetv/GuideGrid.tsx"
DRAWER = "web/src/pages/livetv/onair/scene-renderer.ts"
TEXT = "internal/onair/raster/text.go"
OVERLAY = "internal/livetv/broadcast_overlay.go"
PLAN = "internal/livetv/broadcast_plan.go"
STYLES = "internal/onair/model.go"
STUDIO = "web/src/pages/livetv/onair/studio-model.ts"
STAGE = "web/src/pages/livetv/onair/Stage.tsx"
DESIGN = "web/src/pages/livetv/onair/LookDrawer.tsx"
REELS = "web/src/pages/livetv/onair/ReelDrawer.tsx"
CANVAS = "web/src/pages/livetv/onair/editor/Canvas.tsx"
PICKER = "web/src/pages/livetv/onair/editor/VideoPicker.tsx"
SEQUENCE = "web/src/pages/livetv/onair/editor/SequencePreview.tsx"
REMIX = "web/src/pages/livetv/onair/editor/RemixPanel.tsx"
STRIP = "web/src/pages/livetv/onair/editor/SceneStrip.tsx"
SOUNDS = "web/src/pages/livetv/onair/editor/SoundLane.tsx"
TIMELINE = "web/src/pages/livetv/onair/editor/Timeline.tsx"
INSPECTOR = "web/src/pages/livetv/onair/editor/Inspector.tsx"
INSERT = "web/src/pages/livetv/onair/editor/InsertBar.tsx"
LAYERS = "web/src/components/studio/StudioLayers.tsx"
PORTUGUESE = "web/src/i18n/locales/pt-BR.json"
EDITS = [
    (CHANNELS, "\tfirstCopySoftwareKbps = 10000\n\tfirstCopyHardwareKbps = 20000\n", "\tfirstCopySoftwareKbps = 30000\n\tfirstCopyHardwareKbps = 30000\n"),
    # An episode on an own channel is listed as its series, with its own name beside it.
    (ITEMS, "\treturn Item{Key: t.Key, Title: t.Title, DurationMS: ", "\treturn withSeriesName(Item{Key: t.Key, Title: t.Title, DurationMS: "),
    (ITEMS, "Season: t.Season, Episode: t.Episode, ReleasedMS: released}\n", "Season: t.Season, Episode: t.Episode, ReleasedMS: released}, t)\n"),
    (
        SCHEDULE,
        "\t\t\t\tp := ps[i]\n\t\t\t\tif p.Item.EnforcementRating == \"\" && facts[p.Item.Key] != nil {\n",
        "\t\t\t\tif t := facts[ps[i].Item.Key]; t != nil {\n"
        "\t\t\t\t\tps[i].Item = withSeriesName(ps[i].Item, *t)\n"
        "\t\t\t\t}\n"
        "\t\t\t\tp := ps[i]\n\t\t\t\tif p.Item.EnforcementRating == \"\" && facts[p.Item.Key] != nil {\n",
    ),
    # These plan straight from the saved lineup: "up next", graphics made ahead, and the panel's preview.
    (
        ONAIR,
        "\t\tupcoming = Schedule(c, p.Start, p.End.Add(24*time.Hour))\n",
        "\t\tupcoming = s.withSeriesNames(s.serviceContext(), Schedule(c, p.Start, p.End.Add(24*time.Hour)))\n",
    ),
    (
        GRAPHICS,
        "\t\t\tsnapshot := Schedule(c, now, now.Add(podHorizon+24*time.Hour))\n",
        "\t\t\tsnapshot := s.withSeriesNames(ctx, Schedule(c, now, now.Add(podHorizon+24*time.Hour)))\n",
    ),
    (
        PREVIEW,
        "\t\tps, err := s.scheduleWithStrips(r.Context(), s.graphicsChannel(c), from, until)\n\t\townerResult(w, ps, err)\n",
        "\t\tps, err := s.scheduleWithStrips(r.Context(), s.graphicsChannel(c), from, until)\n\t\townerResult(w, s.withSeriesNames(r.Context(), ps), err)\n",
    ),
    # The first try's limit also holds for the next ones and for what is prepared ahead.
    # With the original 3000 kbps a second try lost the dubbed copy and the season pack.
    (
        START,
        "\t\t\t_, sourceKbps := baselineFull(l.picture.hardware)\n",
        "\t\t\tsourceKbps := firstCopyKbps(l.picture.hardware)\n",
    ),
    (
        WARM,
        "MaxBitrateKbps: 6000, BroadcastBitrateKbps: 6000, ",
        "MaxBitrateKbps: 30000, BroadcastBitrateKbps: 30000, ",
    ),
    (
        JELLYFIN,
        '\tif channel.ID != "" {\n\t\titem["ChannelName"] = channel.Name\n',
        '\tif p.EpisodeTitle != "" && p.EpisodeTitle != p.Title {\n\t\titem["EpisodeTitle"] = p.EpisodeTitle\n\t}\n'
        '\tif channel.ID != "" {\n\t\titem["ChannelName"] = channel.Name\n',
    ),
    (
        GRID,
        "                                        episode: p.item.episode,\n"
        "                                      })}\n"
        "                                    </span>\n",
        "                                        episode: p.item.episode,\n"
        "                                      })}\n"
        "                                      {p.item.episodeTitle && p.item.episodeTitle !== p.item.title\n"
        "                                        ? ` · ${p.item.episodeTitle}`\n"
        "                                        : null}\n"
        "                                    </span>\n",
    ),
    # A channel always converts its picture, so the switch for movies and shows
    # doesn't refuse the file it reads. BroadcastBitrateKbps is set only for channels.
    (
        PREFLIGHT,
        "\treturn caps.NoVideoTranscode || m.videoTranscodingOff()\n",
        "\treturn caps.BroadcastBitrateKbps <= 0 && (caps.NoVideoTranscode || m.videoTranscodingOff())\n",
    ),
    (
        PREFLIGHT,
        "\treturn s.noVideoTranscodeActive() || m.videoTranscodingOff()\n",
        "\treturn s.caps.BroadcastBitrateKbps <= 0 && (s.noVideoTranscodeActive() || m.videoTranscodingOff())\n",
    ),
    (
        RESOLVER,
        "\treturn videoOff || caps.NoVideoTranscode || (unavailable != nil && unavailable()), remoteCap\n",
        "\treturn caps.BroadcastBitrateKbps <= 0 && (videoOff || caps.NoVideoTranscode || (unavailable != nil && unavailable())), remoteCap\n",
    ),
    (
        BANDWIDTH,
        "\tif caps.MaxBitrateKbps <= 0 || r.Size <= 0 || title == nil || title.Runtime <= 0 {\n",
        "\t// A pack's listing doesn't have the episode's size. On a channel's first try it\n"
        "\t// competes with the copies that fit; playback then checks the episode's own file.\n"
        "\tif r.Info.FullSeason && caps.BroadcastBitrateKbps >= stremioChannelKbps && caps.MaxBitrateKbps > 0 {\n"
        "\t\treturn 1\n"
        "\t}\n"
        "\tif caps.MaxBitrateKbps <= 0 || r.Size <= 0 || title == nil || title.Runtime <= 0 {\n",
    ),
    (
        BANDWIDTH,
        "// Bandwidth fit precedes remembered availability and soft quality preferences.\n",
        "// stremioChannelKbps is livetv.firstCopyKbps, the source limit of a channel's first try.\n"
        "const stremioChannelKbps = 30000\n\n"
        "// Bandwidth fit precedes remembered availability and soft quality preferences.\n",
    ),
    (
        STREAM,
        '\t"github.com/braedonsaunders/ether/internal/frontend/kit/mediasafety"\n',
        '\t"github.com/braedonsaunders/ether/internal/frontend/kit/mediasafety"\n'
        '\t"github.com/braedonsaunders/ether/internal/frontend/kit/streamlist"\n',
    ),
    (
        STREAM,
        '\twriteJSON(w, map[string]any{"streams": []any{stream}})\n',
        '\tstreams := append([]any{stream}, streamlist.Streams(ctx, &i.host, credential, plan, web, func(path string) (string, bool) {\n'
        '\t\treturn frontend.LazyStreamURL(*base, strings.TrimSuffix(base.Path, "/image/"), path)\n'
        '\t})...)\n'
        '\twriteJSON(w, map[string]any{"streams": streams})\n',
    ),
    (
        MANIFEST,
        '\t"github.com/braedonsaunders/ether/internal/frontend/kit/reqmemo"\n',
        '\t"github.com/braedonsaunders/ether/internal/frontend/kit/livechannels"\n'
        '\t"github.com/braedonsaunders/ether/internal/frontend/kit/reqmemo"\n',
    ),
    (
        MANIFEST,
        '\t"github.com/braedonsaunders/ether/internal/frontend/kit/route"\n',
        '\t"github.com/braedonsaunders/ether/internal/frontend/kit/route"\n'
        '\t"github.com/braedonsaunders/ether/internal/frontend/kit/streamlist"\n',
    ),
    (
        MANIFEST,
        '"name": catalog.name, "extra"',
        '"name": streamlist.CatalogName(&i.host, catalog.id, catalog.name), "extra"',
    ),
    (
        MANIFEST,
        '"version": "1.0.0", "name": "Ether",\n',
        '"version": "1.0.0", "name": streamlist.ServerName(&i.host),\n',
    ),
    (
        STREAM,
        'map[string]any{"name": "Ether", "url": streamURL}',
        'map[string]any{"name": streamlist.ServerName(&i.host), "url": streamURL}',
    ),
    *[
        (
            MANIFEST,
            f'http.HandlerFunc(i.{name}))',
            f'livechannels.Handler(&i.host, i.imageBase, deviceFor, streamClient, i.observeClient, i.{name}))',
        )
        for name in ("catalog", "meta", "stream")
    ],
    (
        MANIFEST,
        '\tcatalogs = append(catalogs, collections...)\n',
        '\tcatalogs = append(append(catalogs, collections...), livechannels.Catalogs(&i.host, r, viewer)...)\n',
    ),
    (
        SEARCH,
        '\tconfirmCatMode := func() {\n',
        '\tsearchCtx, packs := c.startSeasonPacks(searchCtx, req, speculative, attempts[min(primaryCount, len(attempts)):], func(ctx context.Context, query url.Values) ([]core.Release, error) {\n'
        '\t\treturn c.doSearch(ctx, query, id, media)\n'
        '\t})\n'
        '\tdefer packs.release()\n'
        '\tconfirmCatMode := func() {\n',
    ),
    (
        SEARCH,
        '\tif len(results) > 0 {\n\t\tconfirmCatMode()\n\t\tif firstErr == nil {\n\t\t\tc.cachePut(ctx, key, results)\n',
        '\tresults = packs.join(ctx, results)\n'
        '\tif len(results) > 0 {\n\t\tconfirmCatMode()\n\t\tif firstErr == nil {\n\t\t\tc.cachePut(ctx, key, results)\n',
    ),
    # The lower third plays its animations and its video over the programme.
    (OVERLAY, "\tbug, lower              *videoOverlay\n", "\tbug, lower              *videoOverlay\n\tmotion                  *animatedOverlay\n"),
    (
        OVERLAY,
        "\t\t\tout.lower = overlay\n",
        "\t\t\tout.lower = overlay\n"
        "\t\t\tout.motion = p.animateOverlay(ctx, source, request, doc, bindings, programme)\n",
    ),
    (
        OVERLAY,
        "\tlowerAge := age\n\thalf := end.Sub(start) / 2\n\tif age >= half {\n\t\tlowerAge = age - half\n\t}\n"
        "\to.lower.blend(video, f, overlayFade(lowerAge, 8*time.Second))\n",
        "\tlowerAge := age\n\thalf := end.Sub(start) / 2\n\tnext := half - age\n"
        "\tif age < 0 {\n\t\tnext = -age\n\t}\n"
        "\tif age >= half {\n\t\tlowerAge, next = age-half, -1\n\t}\n"
        "\tif !o.motion.blend(video, f, lowerAge, next) {\n"
        "\t\to.lower.blend(video, f, overlayFade(lowerAge, overlayStillSpan))\n\t}\n",
    ),
    (PLAN, "\toverlayBug   *videoOverlay\n", "\toverlayBug   *videoOverlay\n\t// overlayMoves holds the lower thirds that may have pictures in memory.\n\toverlayMoves []*animatedOverlay\n"),
    (STYLES, '\tCrossfade   bool    `json:"crossfade,omitempty"`\n', '\tCrossfade   bool    `json:"crossfade,omitempty"`\n\tKeyGreen    bool    `json:"keyGreen,omitempty"` // green areas are transparent over a programme\n'),
    (STUDIO, "  start: number;\n  crossfade?: boolean;\n", "  start: number;\n  crossfade?: boolean;\n  /** Green areas are transparent; for scenes drawn over the programme. */\n  keyGreen?: boolean;\n"),
    # The editor paints the scene's video behind its layers, as on air.
    (
        CANVAS,
        '<canvas ref={canvas} width={960} height={540} className="h-full w-full" />',
        '<canvas ref={canvas} width={960} height={540} className="relative h-full w-full" />',
    ),
    (
        STAGE,
        'import { Canvas, type CanvasProps } from "./editor/Canvas";\n',
        'import { Canvas, type CanvasProps } from "./editor/Canvas";\n'
        'import { syncVideo } from "./green-key";\n'
        'import { programmeBackdrop, SceneVideoView } from "./SceneVideoView";\n',
    ),
    (
        STAGE,
        "  p: CanvasProps & { sceneVideo?: SceneVideo; playing?: boolean; muted?: boolean },\n",
        "  p: CanvasProps & {\n    sceneVideo?: SceneVideo;\n    playing?: boolean;\n    muted?: boolean;\n"
        "    /** The scene is drawn over the programme: a lower third. */\n    overProgramme?: boolean;\n  },\n",
    ),
    (
        STAGE,
        "    const at = p.time + (p.sceneVideo?.start ?? 0);\n"
        "    if (Math.abs(video.currentTime - at) > 0.15) video.currentTime = at;\n"
        "    if (p.playing) void video.play().catch(() => {});\n"
        "    else video.pause();\n",
        "    syncVideo(video, p.time + (p.sceneVideo?.start ?? 0), !!p.playing);\n",
    ),
    (
        STAGE,
        """        videoUrl ? (
          <video
            ref={videoRef}
            src={videoUrl}
            muted={p.muted}
            playsInline
            className={`absolute inset-0 h-full w-full ${p.sceneVideo?.mode === "replace" ? "z-10" : ""}`}
            style={{ objectFit: p.sceneVideo?.fit ?? "cover" }}
            aria-label={t("Scene video")}
          />
        ) : undefined
""",
        """        videoUrl || p.overProgramme ? (
          <>
            {p.overProgramme ? (
              <div aria-hidden className="absolute inset-0" style={programmeBackdrop} />
            ) : null}
            {videoUrl ? (
              <SceneVideoView
                videoRef={videoRef}
                src={videoUrl}
                fit={p.sceneVideo?.fit ?? "cover"}
                keyGreen={p.overProgramme && p.sceneVideo?.keyGreen}
                // On air only a video that replaces its scene is heard.
                muted={p.muted || p.overProgramme || p.sceneVideo?.mode !== "replace"}
                className={p.sceneVideo?.mode === "replace" ? "z-10" : ""}
                label={t("Scene video")}
              />
            ) : null}
          </>
        ) : undefined
""",
    ),
    (DESIGN, "                    sceneVideo={scene.video}\n", '                    sceneVideo={scene.video}\n                    overProgramme={scene.role === "lowerthird"}\n'),
    (
        PICKER,
        '          <Button onClick={() => onChange({ ...scene, video: undefined })}>\n',
        """          {scene.role === "lowerthird" ? (
            <div className="space-y-1">
              <label>
                {t("Remove the green background")}
                <Switch
                  checked={!!video.keyGreen}
                  onChange={(e) => patch({ keyGreen: e.target.checked || undefined })}
                />
              </label>
              <p className="text-xs text-fg-muted">
                {t("The green areas become transparent and the programme shows through.")}
              </p>
            </div>
          ) : (
            <p className="text-xs text-fg-muted">
              {t(
                "To remove a green background and show the video over the programme, use it in a lower third scene.",
              )}
            </p>
          )}
          <Button onClick={() => onChange({ ...scene, video: undefined })}>
""",
    ),
    (
        PORTUGUESE,
        '{\n  "m_',
        '{\n'
        '  "m_0325c6e084e3bd": "Remover o fundo verde",\n'
        '  "m_092b0a9364a00d": "As partes verdes ficam transparentes e o programa aparece por trás.",\n'
        '  "m_0684f56fe19209": "Para remover o fundo verde e mostrar o vídeo por cima do programa, use-o em uma cena Tarja inferior.",\n'
        '  "m_',
    ),
    (REMIX, "  playing = false,\n  time,\n}: {\n", "  playing = false,\n  time,\n  transparent = false,\n}: {\n"),
    (REMIX, "  playing?: boolean;\n  time?: number;\n}) {\n", "  playing?: boolean;\n  time?: number;\n  /** Lets what is behind the scene show through. */\n  transparent?: boolean;\n}) {\n"),
    (REMIX, '      className="aspect-video w-full rounded-lg bg-black"\n', '      className={`aspect-video w-full rounded-lg ${transparent ? "relative" : "bg-black"}`}\n'),
    # "Play the sequence" shows a scene's video behind it, and the lower third over the programme.
    (SEQUENCE, 'import { usePreviewAudio } from "./preview-audio";\n', 'import { usePreviewAudio } from "./preview-audio";\nimport { syncVideo } from "../green-key";\nimport { SceneVideoView } from "../SceneVideoView";\n'),
    (SEQUENCE, '      { label: t("Programme"), programme: true },\n', '      { label: t("Programme"), programme: true, overlay: scene("lowerthird") },\n'),
    (SEQUENCE, "            : 6,\n", '            : "overlay" in c && c.overlay\n              ? (style.roles[c.overlay.role]?.duration ?? 8)\n              : 6,\n'),
    (SEQUENCE, "  const video = useRef<HTMLVideoElement>(null);\n", '  const overlay = chapter && "overlay" in chapter ? chapter.overlay : undefined;\n  const shown = chapter?.scene ?? overlay;\n  const video = useRef<HTMLVideoElement>(null);\n'),
    (SEQUENCE, "    ? (chapter?.scene?.video?.assetDigest ??\n", "    ? (shown?.video?.assetDigest ??\n"),
    (
        SEQUENCE,
        "    const target = local + (chapter?.scene?.video?.start ?? 0);\n"
        "    if (Math.abs(v.currentTime - target) > 0.25) v.currentTime = target;\n"
        "    if (open && playing) void v.play().catch(() => {});\n"
        "    else v.pause();\n",
        "    syncVideo(v, local + (shown?.video?.start ?? 0), open && playing);\n",
    ),
    (
        SEQUENCE,
        """
  return (
    <>
      {open ? (
""",
        """
  const picture = shown ? (
    <div
      className="relative aspect-video"
      style={{ width: "min(100%, calc((100dvh - 17rem) * 16 / 9))" }}
    >
      {shown.video && videoSource ? (
        <SceneVideoView
          videoRef={video}
          src={videoSource}
          fit={shown.video.fit}
          keyGreen={!!overlay && shown.video.keyGreen}
          // On air only a video that replaces its scene is heard.
          muted={muted || !!overlay || shown.video.mode !== "replace"}
        />
      ) : null}
      {shown.video?.mode !== "replace" ? (
        <StyleThumbnail
          style={style}
          scene={shown}
          bindings={bindings}
          time={Math.min(local, shown.document.duration)}
          transparent
        />
      ) : null}
    </div>
  ) : null;

  return (
    <>
      {open ? (
""",
    ),
    (
        SEQUENCE,
        """              <>
                {chapter.scene.video && videoSource ? (
                  <video
                    ref={video}
                    src={videoSource}
                    muted={muted}
                    playsInline
                    className="absolute inset-0 h-full w-full object-contain"
                  />
                ) : null}
                {chapter.scene.video?.mode !== "replace" ? (
                  <div className="relative w-full">
                    <StyleThumbnail
                      style={style}
                      scene={chapter.scene}
                      bindings={bindings}
                      time={local}
                    />
                  </div>
                ) : null}
              </>
""",
        "              picture\n",
    ),
    (
        SEQUENCE,
        """                <div className="relative rounded-xl bg-black/70 p-6 backdrop-blur-md">
                  <p className="text-sm">{t("Programme preview")}</p>
                  <p className="text-3xl">{bindings.next?.title}</p>
                </div>
""",
        """                {picture ? (
                  <div className="absolute inset-0 flex items-center justify-center">{picture}</div>
                ) : (
                  <div className="relative rounded-xl bg-black/70 p-6 backdrop-blur-md">
                    <p className="text-sm">{t("Programme preview")}</p>
                    <p className="text-3xl">{bindings.next?.title}</p>
                  </div>
                )}
""",
    ),
    # Scenes are drawn in a worker that only knew the fonts that come with Ether,
    # so text in an uploaded font was shown in Noto Sans.
    (
        DRAWER,
        """const customFonts = new Map<string, Promise<void>>();
""",
        """const customFonts = new Map<string, Promise<void>>();
/** Loads an uploaded font where it is needed: in the page or in the drawing worker. */
function loadCustomFont(id: string): Promise<void> {
  let pending = customFonts.get(id);
  if (!pending) {
    pending = (async () => {
      if (typeof FontFace === "undefined") return;
      const url = `/ether/api/onair/assets/${id}`;
      const response = await fetch(url, { headers: resourceHeaders(url) });
      if (!response.ok) throw new Error("Font unavailable");
      const face = new FontFace(`onair-${id}`, await response.arrayBuffer());
      await face.load();
      const fonts =
        typeof document !== "undefined"
          ? document.fonts
          : (globalThis as unknown as { fonts: FontFaceSet }).fonts;
      fonts.add(face);
      // Plates drawn before now have the spare font.
      staticFrames.clear();
    })().catch(() => {
      // Not on every frame, but do try again.
      setTimeout(() => customFonts.delete(id), 5000);
    });
    customFonts.set(id, pending);
  }
  return pending;
}
""",
    ),
    (
        DRAWER,
        """      .map((id) => {
        if (!customFonts.has(id))
          customFonts.set(
            id,
            (async () => {
              const url = `/ether/api/onair/assets/${id}`;
              const response = await fetch(url, { headers: resourceHeaders(url) });
              if (!response.ok) throw new Error("Font unavailable");
              const face = new FontFace(`onair-${id}`, await response.arrayBuffer());
              await face.load();
              document.fonts.add(face);
            })(),
          );
        return customFonts.get(id);
      }),
""",
        "      .map(loadCustomFont),\n",
    ),
    (
        DRAWER,
        """  const visit = (ls: Layer[]) => {
    for (const l of ls) {
      collect(l.src, l.tintBlend === "silhouette");
""",
        """  const fonts = new Set<string>();
  const collectFont = (value: Value | undefined) => {
    if (hasKeyframes(value)) for (const [, key] of value.keys) collectFont(key);
    else if (typeof value === "string") {
      const id = normalizeFont(resolve(value, bindings));
      if (assetDigest.test(id)) fonts.add(id);
    }
  };
  const visit = (ls: Layer[]) => {
    for (const l of ls) {
      collect(l.src, l.tintBlend === "silhouette");
      collectFont(l.font);
""",
    ),
    (
        DRAWER,
        "  visit(doc.layers);\n  await Promise.all(\n    [...sources].map(",
        "  visit(doc.layers);\n  await Promise.all([...fonts].map(loadCustomFont));\n  await Promise.all(\n    [...sources].map(",
    ),
    # On air, one letter missing from an uploaded font changed the font of the whole text.
    (TEXT, "\tvar sfntBuffer sfnt.Buffer\n", "\tvar sfntBuffer sfnt.Buffer\n\tvar spare *opentype.Font\n"),
    (
        TEXT,
        "\t\t\tif fallback != nil {\n\t\t\t\tparsed = fallback\n\t\t\t}\n",
        "\t\t\tif r.b.Fonts[id] != nil {\n\t\t\t\tspare = fallback\n\t\t\t} else if fallback != nil {\n\t\t\t\tparsed = fallback\n\t\t\t}\n",
    ),
    (TEXT, "face, e := opentype.NewFace(parsed, ", "face, e := newFace(parsed, spare, "),
    (TEXT, "face, _ = opentype.NewFace(parsed, ", "face, _ = newFace(parsed, spare, "),
    # Three fonts of this list do not come with Ether; these do.
    (INSPECTOR, '                ["bebasneue", t("Bebas Neue")],\n', '                ["inter", "Inter"],\n                ["archivoblack", "Archivo Black"],\n                ["fredoka", "Fredoka"],\n'),
    (INSPECTOR, '                ["pressstart2p", t("Press Start 2P")],\n                ["rajdhani", t("Rajdhani")],\n', '                ["spacegrotesk", "Space Grotesk"],\n                ["vt323", "VT323"],\n'),
    # Menus of the design area stay inside the window.
    (DESIGN, "  Input,\n  Popover,\n  confirmDialog,\n", "  Input,\n  confirmDialog,\n"),
    (DESIGN, 'import { SubtabNav } from "../../../components/layout";\n', 'import { SubtabNav } from "../../../components/layout";\nimport { Popover } from "../../../components/FitPopover";\n'),
    *[
        (name, f'import {{ {before} }} from "@braedonsaunders/appkit-ui";\n',
         (f'import {{ {after} }} from "@braedonsaunders/appkit-ui";\n' if after else "") + f'import {{ Popover }} from "{where}";\n')
        for name, before, after, where in [
            (REELS, "Badge, Button, Input, Popover, Select, Switch", "Badge, Button, Input, Select, Switch", "../../../components/FitPopover"),
            (REMIX, "Button, Input, Popover, Switch", "Button, Input, Switch", "../../../../components/FitPopover"),
            (STRIP, "Button, Input, Popover, confirmDialog", "Button, Input, confirmDialog", "../../../../components/FitPopover"),
            (SOUNDS, "Button, Input, Popover", "Button, Input", "../../../../components/FitPopover"),
            (TIMELINE, "Button, Input, Select, Popover, confirmDialog", "Button, Input, Select, confirmDialog", "../../../../components/FitPopover"),
            (INSPECTOR, "Button, Input, Select, Textarea, Popover", "Button, Input, Select, Textarea", "../../../../components/FitPopover"),
            (INSERT, "Popover", "", "../../../../components/FitPopover"),
            (LAYERS, "Button, Input, Popover", "Button, Input", "../FitPopover"),
        ]
    ],
]
COPIES = [
    ("onair/overlay_video.go", "internal/onair/overlay_video.go"),
    ("onair/overlay_video_test.go", "internal/onair/overlay_video_test.go"),
    ("livetv/animated_overlay.go", "internal/livetv/animated_overlay.go"),
    ("livetv/green_key.go", "internal/livetv/green_key.go"),
    ("livetv/stremio_animated_overlay_test.go", "internal/livetv/stremio_animated_overlay_test.go"),
    ("raster/font_fallback.go", "internal/onair/raster/font_fallback.go"),
    ("raster/stremio_font_fallback_test.go", "internal/onair/raster/stremio_font_fallback_test.go"),
    ("web/custom-fonts.test.ts", "web/src/pages/livetv/onair/custom-fonts.test.ts"),
    ("web/green-key.ts", "web/src/pages/livetv/onair/green-key.ts"),
    ("web/green-key.test.ts", "web/src/pages/livetv/onair/green-key.test.ts"),
    ("web/SceneVideoView.tsx", "web/src/pages/livetv/onair/SceneVideoView.tsx"),
    ("web/FitPopover.tsx", "web/src/components/FitPopover.tsx"),
    ("web/FitPopover.test.ts", "web/src/components/FitPopover.test.ts"),
    ("livetv/series_name.go", "internal/livetv/series_name.go"),
    ("livetv/series_name_test.go", "internal/livetv/series_name_test.go"),
    ("livetv/stremio_channel_limit_test.go", "internal/livetv/stremio_channel_limit_test.go"),
    ("playback/stremio_channel_convert_test.go", "internal/playback/stremio_channel_convert_test.go"),
    ("resolver/stremio_channel_limit_test.go", "internal/resolver/stremio_channel_limit_test.go"),
    ("app/stremio_live_playback_test.go", "internal/app/stremio_live_playback_test.go"),
    ("livechannels/livechannels.go", "internal/frontend/kit/livechannels/livechannels.go"),
    ("stremio/live_test.go", "internal/frontends/stremio/live_test.go"),
    ("newznab/season_packs.go", "internal/newznab/season_packs.go"),
    ("newznab/season_packs_test.go", "internal/newznab/season_packs_test.go"),
    ("streamlist/streamlist.go", "internal/frontend/kit/streamlist/streamlist.go"),
    ("streamlist/format.go", "internal/frontend/kit/streamlist/format.go"),
    ("streamlist/format_test.go", "internal/frontend/kit/streamlist/format_test.go"),
    ("streamlist/streamlist_test.go", "internal/frontend/kit/streamlist/streamlist_test.go"),
    ("sessions/stremio_release_list_test.go", "internal/sessions/stremio_release_list_test.go"),
]


def main() -> None:
    root = pathlib.Path(sys.argv[1])
    texts = {}
    for name, old, new in EDITS:
        text = texts.get(name) or (root / name).read_bytes().decode("utf-8")
        found = text.count(old)
        if found != 1:
            sys.exit(f"ERRO: o Ether mudou {name}; trecho encontrado {found} vezes:\n{old}")
        texts[name] = text.replace(old, new)
    for source, dest in COPIES:
        if (root / dest).exists():
            sys.exit(f"ERRO: {dest} já existe no código oficial")
    for source, dest in COPIES:
        (root / dest).parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(HERE / source, root / dest)
    for name, text in texts.items():
        (root / name).write_bytes(text.encode("utf-8"))
    print("Mudança aplicada.")


main()
