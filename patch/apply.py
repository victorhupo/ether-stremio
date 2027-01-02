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
RASTER = "internal/onair/raster/raster.go"
MOMENTS = "internal/onair/live_render.go"
ENCODE = "internal/onair/encode/encode.go"
TYPES = "internal/livetv/types.go"
WEEK = "internal/livetv/schedule.go"
ASSETS = "internal/onair/assets.go"
REPLACE = "internal/onair/replace_assets.go"
SHELF = "internal/onair/library.go"
BLOCKS = "web/src/pages/livetv/model.ts"
PROGRAMMING = "web/src/pages/livetv/ProgrammingEditor.tsx"
AIRINGS = "web/src/pages/livetv/schedule-layout.ts"
AIRCSS = "web/src/pages/livetv/schedule-timeline.css"
SCENES = "internal/onair/service.go"
SLOTS = "internal/onair/scene/slots.go"
SPLIT = "internal/onair/scene/split.go"
SAMPLES = "internal/app/onair.go"
MODEL = "web/src/pages/livetv/onair/model.ts"
CREATE = "web/src/pages/livetv/onair/editor/CreateTab.tsx"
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
PANEL = "web/src/pages/livetv/onair/LayersPanel.tsx"
SCENE = "internal/onair/scene/scene.go"
REPAIR = "internal/onair/repair.go"
VALIDATION = "internal/onair/studio_validation.go"
PLAYOUT = "internal/onair/playout.go"
FRAMES = "internal/onair/raster/sequence.go"
REFERENCES = "internal/onair/scene_assets.go"
GUIDE = "internal/onair/generate.go"
ROUTES = "internal/onair/handler.go"
UPLOADS = "internal/admin/http.go"
LIBRARY = "web/src/pages/livetv/library/Library.tsx"
LOOKTAB = "web/src/pages/livetv/onair/LookTab.tsx"
PORTUGUESE = "web/src/i18n/locales/pt-BR.json"
PODS = "internal/livetv/pods.go"
COPIESOF = "internal/livetv/programme_source.go"
CLOCK = "internal/livetv/broadcast.go"
BREAKSOFF = "internal/livetv/programme_source_test.go"
RULES = "web/src/pages/livetv/onair/editor/studio-validation.ts"
MOCK = "web/src/mock/onair.ts"
CORPUS = "internal/onair/testdata/studio-validation.json"
LIMITS = "internal/onair/scene/scene_test.go"
DRAFTS = "internal/onair/service_test.go"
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
    (STYLES, '\tCrossfade   bool    `json:"crossfade,omitempty"`\n', '\tCrossfade   bool    `json:"crossfade,omitempty"`\n\tKeyGreen    bool    `json:"keyGreen,omitempty"`    // a colour of the video is transparent\n\tKeyColor    string  `json:"keyColor,omitempty"`    // "#rrggbb", green when empty\n\tKeyStrength int     `json:"keyStrength,omitempty"` // 1 to 100, 50 when empty\n'),
    (STUDIO, "  start: number;\n  crossfade?: boolean;\n", "  start: number;\n  crossfade?: boolean;\n  /** A colour of the video is transparent. */\n  keyGreen?: boolean;\n  /** That colour, \"#rrggbb\"; green when not set. */\n  keyColor?: string;\n  /** How much around that colour goes too, 1 to 100; 50 when not set. */\n  keyStrength?: number;\n"),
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
        'import { syncVideo } from "./color-key";\n'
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
                muted={p.muted || p.overProgramme || !airsSound(p.sceneVideo)}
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
        """          <ChromaKey role={scene.role} video={video} frames={frames} onChange={patch} />
          <Button onClick={() => onChange({ ...scene, video: undefined })}>
""",
    ),
    (
        PORTUGUESE,
        '{\n  "m_',
        '{\n'
        '  "m_18c800e5f18ed5": "Alegria",\n'
        '  "m_01fdbcbdfc9f0f": "Tristeza",\n'
        '  "m_0a2d5f993c414e": "Raiva",\n'
        '  "m_1a3be6c02436e3": "Medo",\n'
        '  "m_03c7dec080cc54": "Surpresa",\n'
        '  "m_1d9bf39ef8d6f7": "Nojo",\n'
        '  "m_114edd39e0120e": "Admiração",\n'
        '  "m_020221abf7cba5": "Nostalgia",\n'
        '  "m_04c5e8d1969820": "Desprezo",\n'
        '  "m_1522849e6ad5eb": "Desaprovação",\n'
        '  "m_126933431de699": "Remorso",\n'
        '  "m_092ee1c75c589a": "Indignação",\n'
        '  "m_11da35ac23872a": "Desespero",\n'
        '  "m_19bf4154ec7a4b": "Leve",\n'
        '  "m_06a2b91fa6ed71": "próximo programa",\n'
        '  "m_1c04f36fd97913": "canal",\n'
        '  "m_09d62625cce4cf": "Dê um nome de até 80 letras para a voz.",\n'
        '  "m_0db82cb2e40606": "Escreva exatamente o que é dito na gravação.",\n'
        '  "m_0b6c95b8fc7150": "Não foi possível ler o som deste arquivo.",\n'
        '  "m_0c5e8f3a7e62c6": "Use uma gravação de 3 a 30 segundos.",\n'
        '  "m_1e308d142433f0": "A lista de pronúncias está grande demais.",\n'
        '  "m_168119ff9d6e1c": "Escolha uma voz.",\n'
        '  "m_07423440384944": "Escreva o que o narrador diz.",\n'
        '  "m_1bcbaf7f8f9f16": "Um vídeo WebM com transparência não precisa disto.",\n'
        '  "m_1bf08aa6e8e056": "Abertura do bloco",\n'
        '  "m_0984c8b95c5934": "Envie antes um vídeo de até 30 segundos para a Biblioteca.",\n'
        '  "m_1fe3bd8077a68e": "Toca com o som do vídeo quando o bloco começa. O primeiro episódio vem logo depois.",\n'
        '  "m_0adedd2ed66c50": "Vídeo escolhido",\n'
        '  "m_05f7ec978ccd62": "Programa atual: narração",\n'
        '  "m_0450eaebb29d9a": "Próximo programa: narração",\n'
        '  "m_18bb304bcd62ed": "Depois do próximo: narração",\n'
        '  "m_18a75d604880f5": "Narração: frase livre",\n'
        '  "m_1f61a102e1a793": "Duração (segundos)",\n'
        '  "m_1dfc4dbccaaa62": "É o bloco da linha do tempo. Se a fala for maior que ele, ela acelera para caber; se for menor, fica como está.",\n'
        '  "m_021b22ca150918": "{seconds} s de voz em {room} s: fala {rate}x mais rápido.",\n'
        '  "m_0df39ec8ef85bb": "Pode ficar difícil de entender.",\n'
        '  "m_145de312ec7ea2": "Em reprodução é o programa que estava no ar antes desta cena; o próximo começa depois dela; o depois do próximo vem em seguida. Se um nome faltar ou se repetir, a frase dele fica de fora.",\n'
        '  "m_08aed33b262bfb": "Duração da cena em segundos",\n'
        '  "m_1167fc5c212d78": "Programa atual: trecho",\n'
        '  "m_0449bd639eb306": "Próximo programa: trecho",\n'
        '  "m_08952c8de9b7f8": "Depois do próximo: trecho",\n'
        '  "m_00494b80822d85": "Trecho do programa",\n'
        '  "m_0d373c9e5f0841": "Sem trecho, mostrar",\n'
        '  "m_1e110865135114": "Duração do trecho: {seconds} s",\n'
        '  "m_0ff0cc5cfe36f1": "O trecho dura o mesmo que esta camada na linha do tempo, até 30 segundos. Ele não tem som.",\n'
        '  "m_1f69892d3d1bdc": "Aqui aparece a imagem que fica no lugar dele. O servidor prepara o trecho antes de a cena ir ao ar, enquanto alguém assiste ao canal.",\n'
        '  "m_1a857e7366cdee": "Transformar em camada",\n'
        '  "m_13eeccaaa66577": "Como camada, o vídeo pode ser movido, redimensionado e colocado na frente ou atrás de qualquer item da cena.",\n'
        '  "m_004fce6542a476": "Onde essa cor estava, aparecem as camadas que ficam abaixo desta.",\n'
        '  "m_12130529292d43": "Escolher outro vídeo",\n'
        '  "m_1a5de4757f307b": "Na linha do tempo, a duração desta camada é o tempo que o vídeo toca.",\n'
        '  "m_1abd83cbf81529": "O narrador fala só nas cenas de tela cheia, não na tarja inferior nem no logo de canto.",\n'
        '  "m_0ea1c20aba518c": "Esta frase está longa demais.",\n'
        '  "m_11d8d361a7e607": "O serviço de voz não está respondendo.",\n'
        '  "m_1337a05d876bc9": "O modelo de voz ainda está baixando.",\n'
        '  "m_03ef0592336b8e": "A gravação desta voz não foi encontrada.",\n'
        '  "m_11f596f2b0542f": "Não foi possível gerar a voz. Tente de novo.",\n'
        '  "m_0bc1c6d4be8270": "Testar",\n'
        '  "m_184bcb4d9be11c": "Gerando a voz",\n'
        '  "m_0c0952fd4d3c60": "Na fila",\n'
        '  "m_0285fbd96a6212": "Gerando… {percent}%",\n'
        '  "m_05d5f15891ca42": "Cancelar o teste",\n'
        '  "m_15d3cc0cd0c5fc": "Voz gerada",\n'
        '  "m_11ada0e38081b3": "{seconds} s de fala",\n'
        '  "m_13b36388a79207": "Programa atual",\n'
        '  "m_0156e2a30f3be0": "Modo de fala",\n'
        '  "m_00eab5ae0feb1a": "Intensidade",\n'
        '  "m_07e00d0bb95d13": "Crie uma voz primeiro: Biblioteca, Narrador.",\n'
        '  "m_063db69c225753": "Narração",\n'
        '  "m_08d54ff1f516b6": "Som do vídeo",\n'
        '  "m_017d4030e0d64f": "O que o narrador diz",\n'
        '  "m_09cc0458faf589": "Voz",\n'
        '  "m_15d0cb4a55fcc7": "Escolha uma voz",\n'
        '  "m_1107e0268e7b15": "Começa em (segundos)",\n'
        '  "m_001d7677f800ba": "Música durante a fala",\n'
        '  "m_1d18ca41b773be": "O serviço de voz não está pronto. Veja em Biblioteca, Narrador.",\n'
        '  "m_0db879179daf0b": "A mesma frase, dita de outro jeito",\n'
        '  "m_1baa1b4788331a": "Outra versão",\n'
        '  "m_07960ad213f650": "Narrador",\n'
        '  "m_075756f455f87b": "Nova voz",\n'
        '  "m_1a878922729dd4": "Uma voz clonada de uma gravação curta, para anunciar os programas nas cenas de tela cheia. Use em Design, nas configurações da cena.",\n'
        '  "m_0b8a8044bc45e9": "O serviço de voz ainda não está ligado a este servidor.",\n'
        '  "m_176446025d4a33": "Baixando o modelo de voz",\n'
        '  "m_1676a809beff91": "Baixando o modelo de voz… {percent}%",\n'
        '  "m_150a5d9d40d523": "Nenhuma voz ainda.",\n'
        '  "m_1651f9115a7b10": "De 6 a 12 segundos de uma pessoa falando, sem música nem ruído. O narrador copia também o ritmo da gravação.",\n'
        '  "m_0b6c89a77f3559": "O que é dito na gravação",\n'
        '  "m_10dc25230380b2": "Gravação da voz",\n'
        '  "m_07e16005d9c135": "Palavra por palavra. Um texto errado faz a voz tropeçar.",\n'
        '  "m_1f79132ddefdbb": "Use só a sua voz ou a de alguém que autorizou.",\n'
        '  "m_1fadc52ff5ae1d": "Salvar voz",\n'
        '  "m_000484dc666049": "Excluir esta voz?",\n'
        '  "m_064b39bcb9fa97": "As cenas que usam esta voz vão ao ar sem narrador.",\n'
        '  "m_186ef9c6198e5e": "Excluir voz",\n'
        '  "m_04438b491b5bc7": "Frase para testar",\n'
        '  "m_0619cdf6a315a7": "Pronúncia",\n'
        '  "m_05d27f0676e8ea": "Se a voz lê um nome errado, escreva do jeito que se fala.",\n'
        '  "m_15a01931cea3cd": "Como se escreve",\n'
        '  "m_0756844a5f0457": "Como se fala",\n'
        '  "m_1ece5929b23f24": "Remover uma cor de fundo (chroma key)",\n'
        '  "m_1056d2933eb295": "Cor a remover",\n'
        '  "m_11338058136794": "Conta-gotas",\n'
        '  "m_071362005aa5ca": "Clique na imagem, em cima da cor que deve sumir.",\n'
        '  "m_0c59cc1b887fbe": "Onde estava essa cor, aparece o programa.",\n'
        '  "m_033f607c427883": "Onde estava essa cor, aparece o fundo da cena: as camadas de baixo que cobrem a tela toda. As outras continuam na frente do vídeo.",\n'
        '  "m_1f09d0f76460d6": "Para remover uma cor de fundo nesta cena, mude o modo do vídeo para Fundo.",\n'
        '  "m_0b77261ba683bb": "No canal, o logo de canto é uma imagem parada, sem este vídeo.",\n'
        '  "m_0eb91a929956b7": "Imagem {n} do vídeo",\n'
        '  "m_1a93e2b5af20d6": "Quebrar linha",\n'
        '  "m_1c7e7e07a32853": "Bloco de texto",\n'
        '  "m_0083d5d3a24d34": "A cena de logo de canto deste visual tem arte própria e vai ao ar como foi desenhada. Só as opções de sumir nos intervalos e nos créditos valem.",\n'
        '  "m_022711b18a83a1": "Depois do próximo: programa",\n'
        '  "m_125e1941e59610": "Depois do próximo: horário",\n'
        '  "m_1b4ec0df9e0906": "Depois do próximo: pôster",\n'
        '  "m_15255c3ffebc1a": "Depois do próximo: fundo",\n'
        '  "m_',
    ),
    (REMIX, "  playing = false,\n  time,\n}: {\n", "  playing = false,\n  time,\n  transparent = false,\n}: {\n"),
    (REMIX, "  playing?: boolean;\n  time?: number;\n}) {\n", "  playing?: boolean;\n  time?: number;\n  /** Lets what is behind the scene show through. */\n  transparent?: boolean;\n}) {\n"),
    (REMIX, '      className="aspect-video w-full rounded-lg bg-black"\n', '      className={`aspect-video w-full rounded-lg ${transparent ? "relative" : "bg-black"}`}\n'),
    # "Play the sequence" shows a scene's video behind it, and the lower third over the programme.
    (SEQUENCE, 'import { usePreviewAudio } from "./preview-audio";\n', 'import { usePreviewAudio } from "./preview-audio";\nimport { syncVideo } from "../color-key";\nimport { SceneVideoView } from "../SceneVideoView";\n'),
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
          muted={muted || !!overlay || !airsSound(shown.video)}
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
    # Layers with a blend mode mix with what is behind the scene: the programme or the scene's own video.
    # The original mixes them only with other layers, and drops the video of a scene it cannot split.
    (OVERLAY, "\ty, a, u, v, uvA         []byte\n", "\ty, a, u, v, uvA         []byte\n\tmix                     *overlayMix // what mixes with the programme\n"),
    (OVERLAY, "\tw, h := o.rect.Dx(), o.rect.Dy()\n\tfor y := 0; y < h; y++ {\n\t\tsrc := y * w\n", "\to.mix.blend(dst, f, fade)\n\tw, h := o.rect.Dx(), o.rect.Dy()\n\tfor y := 0; y < h; y++ {\n\t\tsrc := y * w\n"),
    (RASTER, "\treturn alpha != 1 || l.Blur > 0 ", "\treturn alpha != 1 && !blendsInside(l) || l.Blur > 0 "),
    (RASTER, "\t\tr.layers(dst, l.Layers, m, alpha, localClip)\n", "\t\tr.layers(dst, l.Layers, m, min(alpha, 1), localClip)\n"),
    (MOMENTS, "rawJob.AssetDigest == \"\" && scene.HasLiveSlots(rawJob.Doc)\n", "rawJob.AssetDigest == \"\" && rawJob.needsSplit()\n"),
    (MOMENTS, "scene.SplitSlotLayers(rawJob.Doc)", "rawJob.split()"),
    (MOMENTS, "\tcompleteLast               []byte\n}\n", "\tcompleteLast               []byte\n\tmixer                      overlayMixer\n}\n"),
    (
        MOMENTS,
        "\t\t\tov := m.overlaySequence.Frame(max(0, t))\n\t\t\tblendPremulRGBAOverI420(ov, video, m.width, m.height)\n",
        "\t\t\tm.drawOverlay(max(0, t), video)\n",
    ),
    (SCENES, "\tif scene.HasLiveSlots(j.Doc) {\n\t\tbaseDoc, _, splittable := scene.SplitSlotLayers(j.Doc)\n", "\tif j.needsSplit() {\n\t\tbaseDoc, _, splittable := j.split()\n"),
    # The same in the editor.
    (DRAWER, "  silhouettes?: Record<string, ImageBitmap>;\n};\n", "  silhouettes?: Record<string, ImageBitmap>;\n  /** What is behind the scene, for layers that mix with it. */\n  backdrop?: ImageBitmap;\n};\n"),
    (
        DRAWER,
        "// Static scene plates (including text) are reused;",
        "/** Whether a visible layer mixes its colours with what is behind the scene. */\n"
        "export const blends = (layers: Layer[]): boolean =>\n"
        "  layers.some(\n"
        "    (l) => !l.hidden && ((!!l.blend && l.blend !== \"normal\") || blends(l.layers ?? [])),\n"
        "  );\n"
        "// Static scene plates (including text) are reused;",
    ),
    (DRAWER, "  function layers(c: Context, ls: Layer[]) {\n", "  function layers(c: Context, ls: Layer[], opacity = 1) {\n"),
    (
        DRAWER,
        "          opacity: alpha,\n        } = resolvedTransform(l, bindings, t);\n",
        "          opacity: own,\n        } = resolvedTransform(l, bindings, t);\n        const alpha = own * opacity;\n",
    ),
    (
        DRAWER,
        "          alpha !== 1 ||\n",
        "          // A group with layers that mix fades layer by layer, so that they keep mixing.\n"
        "          (alpha !== 1 && !(l.type === \"group\" && blends(l.layers ?? []))) ||\n",
    ),
    (DRAWER, "layers(draw, l.layers ?? []);\n", "layers(draw, l.layers ?? [], isolated ? 1 : alpha);\n"),
    (
        DRAWER,
        "  ctx.scale(width / 1920, height / 1080);\n  if (canReusePlate(doc.layers)) {\n",
        "  if (bindings.backdrop) ctx.drawImage(bindings.backdrop, 0, 0, width, height);\n"
        "  // The finishing effects leave alone what no layer covers.\n"
        "  const under =\n"
        "    bindings.backdrop && doc.post?.some((e) => n(e.amount) !== 0)\n"
        "      ? ctx.getImageData(0, 0, width, height).data\n"
        "      : undefined;\n"
        "  ctx.scale(width / 1920, height / 1080);\n"
        "  if (!bindings.backdrop && canReusePlate(doc.layers)) {\n",
    ),
    (
        DRAWER,
        "          a = data[i + 3]! / 255;\n",
        "          a = data[i + 3]! / 255;\n"
        "        if (\n"
        "          under &&\n"
        "          data[i] === under[i] &&\n"
        "          data[i + 1] === under[i + 1] &&\n"
        "          data[i + 2] === under[i + 2]\n"
        "        )\n"
        "          continue;\n",
    ),
    (STAGE, 'import { programmeBackdrop, SceneVideoView } from "./SceneVideoView";\n', 'import { programmeBackdrop, SceneVideoView } from "./SceneVideoView";\nimport { useSceneBackdrop } from "./scene-backdrop";\n'),
    (
        STAGE,
        "  }, [p.document, p.bindings]);\n  return (\n    <Canvas\n      {...p}\n      bindings={bindings}\n",
        "  }, [p.document, p.bindings]);\n"
        "  const keyed = useRef<HTMLCanvasElement>(null);\n"
        "  const chroma = sceneChroma(p.sceneVideo, !!p.overProgramme);\n"
        "  const split = !!chroma && !p.overProgramme;\n"
        "  const parts = useMemo(\n"
        "    () => (split ? splitBehindVideo(p.document) : undefined),\n"
        "    [split, p.document],\n"
        "  );\n"
        "  const under = useRef<HTMLCanvasElement>(null);\n"
        "  const shown = useSceneBackdrop(bindings, {\n"
        "    layers: (parts?.front ?? p.document).layers,\n"
        "    active: (!!videoUrl || !!p.overProgramme) && p.sceneVideo?.mode !== \"replace\",\n"
        "    source: videoUrl ? (chroma ? keyed : videoRef) : undefined,\n"
        "    video: videoRef,\n"
        "    fit: p.sceneVideo?.fit ?? \"cover\",\n"
        "    chroma,\n"
        "    behind: p.overProgramme ? \"checker\" : \"black\",\n"
        "    under: parts && { canvas: under, scene: parts.behind, time: p.time },\n"
        "  });\n"
        "  return (\n    <Canvas\n      {...p}\n      bindings={shown}\n      picture={parts?.front}\n",
    ),
    (STAGE, "                keyGreen={p.overProgramme && p.sceneVideo?.keyGreen}\n", "                chroma={chroma}\n                keyed={keyed}\n"),
    (SEQUENCE, 'import { SceneVideoView } from "../SceneVideoView";\n', 'import { SceneVideoView } from "../SceneVideoView";\nimport { useSceneBackdrop } from "../scene-backdrop";\n'),
    (
        SEQUENCE,
        "  const picture = shown ? (\n",
        "  const keyed = useRef<HTMLCanvasElement>(null);\n"
        "  const chroma = sceneChroma(shown?.video, !!overlay);\n"
        "  const split = !!chroma && !overlay;\n"
        "  const scene = shown?.document;\n"
        "  const parts = useMemo(\n"
        "    () => (split && scene ? splitBehindVideo(scene) : undefined),\n"
        "    [split, scene],\n"
        "  );\n"
        "  const under = useRef<HTMLCanvasElement>(null);\n"
        "  const underBindings = useMemo(() => styleBindings(style, {}, bindings), [style, bindings]);\n"
        "  const sceneTime = Math.min(local, scene?.duration ?? local);\n"
        "  const hasVideo = !!shown?.video && !!videoSource;\n"
        "  const { backdrop } = useSceneBackdrop(noBindings, {\n"
        "    layers: (parts?.front ?? scene)?.layers ?? [],\n"
        "    active: open && (hasVideo || !!overlay) && shown?.video?.mode !== \"replace\",\n"
        "    source: hasVideo ? (chroma ? keyed : video) : undefined,\n"
        "    video,\n"
        "    fit: shown?.video?.fit ?? \"cover\",\n"
        "    chroma,\n"
        "    behind: overlay && programmeSource ? programmeSource : \"black\",\n"
        "    under: parts && { canvas: under, scene: parts.behind, time: sceneTime },\n"
        "  });\n\n"
        "  const picture = shown ? (\n",
    ),
    (SEQUENCE, "export function SequencePreview({\n", "const noBindings: SceneBindings = { tokens: {}, slots: {} };\nexport function SequencePreview({\n"),
    (SEQUENCE, 'import { StyleThumbnail } from "./RemixPanel";\n', 'import type { SceneBindings } from "../scene-renderer";\nimport { StyleThumbnail } from "./RemixPanel";\n'),
    (SEQUENCE, "          keyGreen={!!overlay && shown.video.keyGreen}\n", "          chroma={chroma}\n          keyed={keyed}\n"),
    (SEQUENCE, "          time={Math.min(local, shown.document.duration)}\n          transparent\n", "          time={sceneTime}\n          backdrop={backdrop}\n          transparent\n"),
    (REMIX, "  transparent = false,\n}: {\n", "  transparent = false,\n  backdrop,\n}: {\n"),
    (REMIX, "  /** Lets what is behind the scene show through. */\n  transparent?: boolean;\n", "  /** Lets what is behind the scene show through. */\n  transparent?: boolean;\n  /** What is behind the scene, for layers that mix with it. */\n  backdrop?: ImageBitmap;\n"),
    (REMIX, "    const bindings = loaded ?? (JSON.parse(bindingKey) as SceneBindings);\n", "    const bindings = { ...(loaded ?? (JSON.parse(bindingKey) as SceneBindings)), backdrop };\n"),
    (REMIX, "  }, [loaded, bindingKey, documentKey, playing, hover, time]);\n", "  }, [loaded, bindingKey, documentKey, playing, hover, time, backdrop]);\n"),
    # Two choices of the list are refused when the style is saved; the shorter list lacked one that works.
    (INSPECTOR, '          ["lighten", t("Lighten")],\n          ["difference", t("Difference")],\n', ""),
    (INSPECTOR, '        {choice("blend", t("Compositing"), [\n          ["normal", t("Normal")],\n          ["screen", t("Screen")],\n          ["multiply", t("Multiply")],\n', '        {choice("blend", t("Compositing"), [\n          ["normal", t("Normal")],\n          ["screen", t("Screen")],\n          ["multiply", t("Multiply")],\n          ["overlay", t("Overlay")],\n'),
    # A field has two binding buttons, and each opened the menu of both.
    (INSPECTOR, "  const bind = (key: keyof Layer, label: string, kind: ControlKind) => (\n    <Popover\n      open={binding === key}\n      onOpenChange={(open) => setBinding(open ? key : \"\")}\n", "  const bind = (key: keyof Layer, label: string, kind: ControlKind, place = \"\") => (\n    <Popover\n      open={binding === place + key}\n      onOpenChange={(open) => setBinding(open ? place + key : \"\")}\n"),
    (INSPECTOR, "onClick={() => setBinding(binding === key ? \"\" : key)}\n", "onClick={() => setBinding(binding === place + key ? \"\" : place + key)}\n"),
    (INSPECTOR, "                      ? \"image\"\n                      : \"text\",\n              )}\n", "                      ? \"image\"\n                      : \"text\",\n                \"list:\",\n              )}\n"),
    # Now, next, later: the programme after the next one.
    (
        ONAIR,
        "\t\tat := next.Start.In(zoneOf(c.Timezone)).Format(\"15:04\")\n\t\tif listed == 0 {\n",
        "\t\tat := next.Start.In(zoneOf(c.Timezone)).Format(\"15:04\")\n"
        "\t\tif following++; following == 2 {\n\t\t\tbindLater(r, next, at)\n\t\t}\n"
        "\t\tif following > 1 && p.Item.Slate != \"tonight\" {\n\t\t\tbreak\n\t\t}\n"
        "\t\tif listed == 0 {\n",
    ),
    (ONAIR, "\t\t\tif p.Item.Slate != \"tonight\" {\n\t\t\t\tbreak\n\t\t\t}\n", "\t\t\tif p.Item.Slate != \"tonight\" {\n\t\t\t\tcontinue\n\t\t\t}\n"),
    (ONAIR, "\tlisted := 0\n", "\tlisted, following := 0, 0\n"),
    (ONAIR, "\t\tif listed == 4 {\n\t\t\tbreak\n\t\t}\n\t}\n\treturn r\n", "\t\tif listed == 4 {\n\t\t\tbreak\n\t\t}\n\t}\n\tif following < 2 && len(snapshots) > 0 {\n\t\tif p, ok := s.laterProgramme(c, p); ok {\n\t\t\tbindLater(r, p, p.Start.In(zoneOf(c.Timezone)).Format(\"15:04\"))\n\t\t}\n\t}\n\treturn r\n"),
    (SLOTS, '\t"brand.logo",\n\t"channel.name",\n\t"list[0].meta",\n', '\t"brand.logo",\n\t"channel.name",\n\t"later.logline",\n\t"later.meta",\n\t"later.time",\n\t"later.title",\n\t"list[0].meta",\n'),
    (SLOTS, '\t\t"lineup.heading": true,\n', '\t\t"later.backdrop": true,\n\t\t"later.clip":     true,\n\t\t"later.poster":   true,\n\t\t"lineup.heading": true,\n\t\t"next.clip":      true,\n\t\t"now.backdrop":   true,\n\t\t"now.clip":       true,\n\t\t"now.poster":     true,\n'),
    (SPLIT, '\t\tstrings.HasPrefix(k, "list[") ||\n', '\t\tstrings.HasPrefix(k, "later.") ||\n\t\tstrings.HasPrefix(k, "list[") ||\n'),
    (SAMPLES, '"now": empty(), "next": empty(), ', '"now": empty(), "next": empty(), "later": empty(), '),
    (SAMPLES, '\t\t\tout["next"] = list[0]\n\t\t}\n', '\t\t\tout["next"] = list[0]\n\t\t}\n\t\tif len(list) > 2 {\n\t\t\tout["later"] = list[2]\n\t\t}\n'),
    (MODEL, "  next?: ProgrammeBinding;\n", "  next?: ProgrammeBinding;\n  later?: ProgrammeBinding;\n"),
    (CREATE, '  offair: { message: "Back on air soon" },\n', '  later: { title: "Moonrise Kingdom", time: "23:15", meta: "2012 · 1h 34m" },\n  offair: { message: "Back on air soon" },\n'),
    (
        INSPECTOR,
        '    ["next.backdrop", t("Next backdrop")],\n',
        '    ["next.backdrop", t("Next backdrop")],\n    ["later.title", t("Later programme")],\n    ["later.time", t("Later start time")],\n    ["later.poster", t("Later poster")],\n    ["later.backdrop", t("Later backdrop")],\n',
    ),
    (
        INSERT,
        '    ["next.backdrop", t("Next backdrop"), Image],\n',
        '    ["next.backdrop", t("Next backdrop"), Image],\n    ["later.title", t("Later programme"), Text],\n    ["later.time", t("Later start time"), Clock],\n    ["later.poster", t("Later poster"), Image],\n    ["later.backdrop", t("Later backdrop"), Image],\n',
    ),
    # Text blocks: any text fits the box it was given.
    (SCENE, "\tMaxLines    int        `json:\"maxLines,omitempty\"`\n", "\tMaxLines    int        `json:\"maxLines,omitempty\"`\n\tVAlign      string     `json:\"valign,omitempty\"` // of the text in a box\n"),
    (SCENE, '!one(l.Fit, " shrink wrap clip cover contain")', '!one(l.Fit, " shrink wrap clip cover contain box") || !one(l.VAlign, " top middle bottom")'),
    (REPAIR, '"fit": true, "maxLines": true,', '"fit": true, "valign": true, "maxLines": true,'),
    (REPAIR, '\t\tcleanEnum(lm, "fit", "shrink wrap clip", map', '\t\tcleanEnum(lm, "fit", "shrink wrap clip box", map'),
    (REPAIR, '\tcleanEnum(lm, "fillRule",', '\tcleanEnum(lm, "valign", "top middle bottom", map[string]string{"center": "middle"})\n\tcleanEnum(lm, "fillRule",'),
    (REPAIR, 'if ltype == "text" && strOr(lm["align"], "") == "center" {', 'if ltype == "text" && strOr(lm["fit"], "") != "box" && strOr(lm["align"], "") == "center" {'),
    (
        TEXT,
        "\tfor _, b := range l.Behave {\n\t\tif p := b.Typewriter; p != nil {\n\t\t\tn := int(max(0, math.Floor((r.t-p.Start)/max(.001, p.Step))+1))\n",
        "\tboxW, boxH, typed := 0.0, 0.0, math.MaxInt\n"
        '\tif l.Fit == "box" {\n'
        "\t\tboxW, boxH = r.n(l.W, 0), r.n(l.H, 0)\n"
        "\t}\n"
        "\tboxed := boxW > 0 && boxH > 0 && size > 0\n"
        "\tif boxed {\n"
        "\t\tl.MaxWidth = 0\n"
        "\t}\n"
        "\tfor _, b := range l.Behave {\n\t\tif p := b.Typewriter; p != nil {\n\t\t\tn := int(max(0, math.Floor((r.t-p.Start)/max(.001, p.Step))+1))\n"
        "\t\t\tif boxed {\n"
        "\t\t\t\ttyped = min(typed, n)\n"
        "\t\t\t\tcontinue\n"
        "\t\t\t}\n",
    ),
    (
        TEXT,
        "\tif l.MaxLines > 0 && len(lines) > l.MaxLines {\n",
        "\tbase := 0.0 // of the first line\n"
        "\tif boxed {\n"
        "\t\tratio, fitted := fitTextBox(text, boxW, boxH, size, track, l.MaxLines, func(s string) float64 {\n"
        "\t\t\treturn float64(font.MeasureString(face, s)) / 64 / density\n"
        "\t\t})\n"
        "\t\tif ratio != 1 {\n"
        "\t\t\tsize *= ratio\n"
        "\t\t\ttrack *= ratio\n"
        "\t\t\tface.Close()\n"
        "\t\t\tface, _ = newFace(parsed, spare, &opentype.FaceOptions{Size: size * density, DPI: 72, Hinting: font.HintingNone})\n"
        "\t\t\tif face == nil {\n"
        "\t\t\t\treturn nil\n"
        "\t\t\t}\n"
        "\t\t}\n"
        "\t\tlines = typedLines(fitted, typed)\n"
        "\t\tbase = size * boxFirstLine\n"
        "\t\tswitch space := boxH - boxTextHeight(len(lines), size); l.VAlign {\n"
        '\t\tcase "top":\n'
        '\t\tcase "bottom":\n'
        "\t\t\tbase += space\n"
        "\t\tdefault:\n"
        "\t\t\tbase += space / 2\n"
        "\t\t}\n"
        "\t}\n"
        "\tif !boxed && l.MaxLines > 0 && len(lines) > l.MaxLines {\n",
    ),
    (TEXT, "transformedBounds(m, inv, x0, -size, x1, float64(mask.Rect.Dy())/density-size, limit)", "transformedBounds(m, inv, x0, base-size, x1, float64(mask.Rect.Dy())/density+base-size, limit)"),
    (TEXT, "(p.y+size)*density", "(p.y-base+size)*density"),
    (DRAWER, "  maxLines?: number;\n", "  maxLines?: number;\n  /** Of the text in a box: top, middle or bottom. */\n  valign?: string;\n"),
    (
        DRAWER,
        "  let track = n(l.track);\n  for (const b of l.behave ?? [])\n    if (b.typewriter)\n      value = [...value]\n",
        "  let track = n(l.track);\n"
        '  const boxW = l.fit === "box" ? n(l.w) : 0,\n'
        '    boxH = l.fit === "box" ? n(l.h) : 0;\n'
        "  const boxed = boxW > 0 && boxH > 0 && size > 0;\n"
        "  let typed = Infinity;\n"
        "  for (const b of l.behave ?? [])\n"
        "    if (b.typewriter && boxed)\n"
        "      typed = Math.min(\n"
        "        typed,\n"
        "        Math.max(\n"
        "          0,\n"
        "          Math.floor((t - (b.typewriter.start ?? 0)) / Math.max(0.001, b.typewriter.step ?? 0)) + 1,\n"
        "        ),\n"
        "      );\n"
        "    else if (b.typewriter)\n      value = [...value]\n",
    ),
    (
        DRAWER,
        '  if (l.fit === "shrink" && l.maxWidth && measure(value) > l.maxWidth) {\n',
        "  if (boxed) {\n"
        "    const width = (word: string) => c.measureText(word).width;\n"
        "    const fitted = fitTextBox(value, boxW, boxH, size, track, l.maxLines ?? 0, width);\n"
        "    size *= fitted.ratio;\n"
        "    track *= fitted.ratio;\n"
        "    setFont();\n"
        "    const lines = typedLines(fitted.lines, typed);\n"
        "    const space = boxH - textHeight(lines.length, size);\n"
        "    return {\n"
        "      lines,\n"
        "      widths: lines.map(measure),\n"
        "      size,\n"
        "      track,\n"
        "      font: c.font,\n"
        "      boxed,\n"
        "      /** The first line's baseline. */\n"
        "      base:\n"
        '        size * FIRST_LINE + (l.valign === "top" ? 0 : l.valign === "bottom" ? space : space / 2),\n'
        '      x: l.align === "center" ? -boxW / 2 : l.align === "right" ? -boxW : 0,\n'
        "      y: 0,\n"
        "      w: boxW,\n"
        "      h: boxH,\n"
        "    };\n"
        "  }\n"
        '  if (l.fit === "shrink" && l.maxWidth && measure(value) > l.maxWidth) {\n',
    ),
    (DRAWER, "    font: c.font,\n    x: l.align", "    font: c.font,\n    boxed,\n    base: 0,\n    x: l.align"),
    (DRAWER, "const { lines, widths, size, track, font } = measureText(", "const { lines, widths, size, track, font, boxed, base } = measureText("),
    (DRAWER, '    if (l.maxWidth && l.align !== "center"', '    if (l.maxWidth && !boxed && l.align !== "center"'),
    (DRAWER, "c.fillText(line, x, i * size * 1.15);", "c.fillText(line, x, base + i * size * 1.15);"),
    (DRAWER, "c.fillText(ch, x, i * size * 1.15);", "c.fillText(ch, x, base + i * size * 1.15);"),
    (DRAWER, 'import type { Bindings, Look } from "./model";\n', 'import type { Bindings, Look } from "./model";\nimport { FIRST_LINE, fitTextBox, textHeight, typedLines } from "./text-box";\n'),
    (CANVAS, 'import { layerBounds } from "./scene-bounds";\n', 'import { layerBounds } from "./scene-bounds";\nimport { isTextBlock, toTextBlock } from "./text-block";\nimport { FIRST_LINE } from "../text-box";\n'),
    (CANVAS, "        let anchor = { x: original.anchor.x, y: original.anchor.y };\n", "        let anchor = { x: original.anchor.x, y: original.anchor.y };\n        let block: Layer | undefined;\n"),
    (
        CANVAS,
        "        } else {\n          const side = g.mode.slice(7),\n",
        "        } else {\n"
        "          // The handles change a text's box, and the text adjusts to it.\n"
        '          if (l.type === "text" && original.text) {\n'
        "            block = l;\n"
        "            if (!isTextBlock(l, p.bindings, p.time)) {\n"
        "              block = { ...l, ...toTextBlock(l, original.text, p.bindings, p.time) };\n"
        "              const corner = new DOMMatrix(original.matrix).transformPoint({\n"
        "                x: 0,\n"
        "                y: -FIRST_LINE * original.text.size,\n"
        "              });\n"
        "              anchor = { x: corner.x, y: corner.y };\n"
        "            }\n"
        "          }\n"
        "          const side = g.mode.slice(7),\n",
    ),
    (
        CANVAS,
        '          patch = {\n            ...editValue(l, "scaleX", n("scaleX", 1) * sx, p.time),\n            ...editValue(l, "scaleY", n("scaleY", 1) * sy, p.time),\n          };\n',
        "          const stretch = (key: \"w\" | \"h\", by: number) =>\n"
        "            editValue(\n"
        "              block!,\n"
        "              key,\n"
        "              Math.max(8, Number(evaluate(block![key], p.bindings, p.time)) * by),\n"
        "              p.time,\n"
        "            );\n"
        "          patch = block\n"
        '            ? { ...block, ...stretch("w", sx), ...stretch("h", sy) }\n'
        "            : {\n"
        '                ...editValue(l, "scaleX", n("scaleX", 1) * sx, p.time),\n'
        '                ...editValue(l, "scaleY", n("scaleY", 1) * sy, p.time),\n'
        "              };\n",
    ),
    (
        CANVAS,
        '          ...editValue(l, "x", local.x, p.time),\n          ...editValue(l, "y", local.y, p.time),\n',
        '          ...editValue(block ?? l, "x", local.x, p.time),\n          ...editValue(block ?? l, "y", local.y, p.time),\n',
    ),
    (
        INSERT,
        "      fill: \"{text}\",\n      w: undefined,\n      h: undefined,\n",
        "      fill: \"{text}\",\n      fit: \"box\",\n      x: 560,\n      w: 800,\n      h: 96,\n",
    ),
    (
        INSERT,
        "                  size: 60,\n                  fill: \"{text}\",\n",
        "                  size: 60,\n                  fill: \"{text}\",\n"
        "                  ...(slot.includes(\"poster\") || slot.includes(\"backdrop\")\n"
        "                    ? {}\n"
        "                    : slot.endsWith(\".title\")\n"
        "                      ? { fit: \"box\", x: 560, w: 800, h: 60 }\n"
        "                      : { fit: \"box\", h: 60 }),\n",
    ),
    (INSPECTOR, 'import { layerBounds } from "./scene-bounds";\n', 'import { layerBounds } from "./scene-bounds";\nimport { alignTextBlock, fromTextBlock, toTextBlock } from "./text-block";\n'),
    (
        INSPECTOR,
        '      (key === "w" || key === "h") && ["path", "text", "group"].includes(layer.type)\n',
        '      (key === "w" || key === "h") && !block && ["path", "text", "group"].includes(layer.type)\n',
    ),
    (
        INSPECTOR,
        "  const number = (key: keyof Layer) => {\n",
        "  // A text inside a box keeps the box's size.\n"
        '  const block = layer.type === "text" && layer.fit === "box",\n'
        "    wraps = (layer.maxLines ?? 0) > 1;\n"
        "  const measured = () =>\n"
        "    layerBounds(p.scene.document, bindings, time).find((b) => b.id === layer.id)?.text;\n"
        "  const setFit = (fit: string) => {\n"
        "    const text = measured();\n"
        '    if (layer.type !== "text" || !text || block === (fit === "box")) set("fit", fit);\n'
        '    else if (fit === "box") patch(toTextBlock(layer, text, bindings, time, layer.maxWidth));\n'
        "    else patch(fromTextBlock(layer, fit, text, bindings, time));\n"
        "  };\n"
        "  const number = (key: keyof Layer) => {\n",
    ),
    (
        INSPECTOR,
        '      if (size) {\n        set(key === "w"',
        "      if (size?.text) {\n"
        "        patch({\n"
        "          ...toTextBlock(layer, size.text, bindings, time),\n"
        '          [key]: Math.max(8, v / Math.max(0.01, n("scale", 1))),\n'
        "        });\n"
        "        return;\n"
        "      }\n"
        '      if (size) {\n        set(key === "w"',
    ),
    (INSPECTOR, "  const choice = (key: keyof Layer, label: string, options: [string, string][]) => (\n", "  const choice = (\n    key: keyof Layer,\n    label: string,\n    options: [string, string][],\n    pick = (value: string) => set(key, value),\n  ) => (\n"),
    (INSPECTOR, "        onChange={(e) => set(key, e.target.value)}\n      >\n        {options.map(", "        onChange={(e) => pick(e.target.value)}\n      >\n        {options.map("),
    (
        INSPECTOR,
        '            {(["size", "weight", "track", "maxWidth", "maxLines"] as const).map(number)}\n',
        '            {(["size", "weight", "track", "maxWidth", "maxLines"] as const)\n'
        '              .filter(\n'
        '                (key) =>\n'
        '                  !block ||\n'
        '                  (key !== "size" && key !== "maxWidth" && (key !== "maxLines" || wraps)),\n'
        "              )\n"
        "              .map(number)}\n",
    ),
    (
        INSPECTOR,
        '            {choice("align", t("Align"), [\n              ["left", t("Left")],\n              ["center", t("Centre")],\n              ["right", t("Right")],\n            ])}\n            {choice("fit", t("Fit"), [\n              ["shrink", t("Shrink")],\n              ["wrap", t("Wrap")],\n              ["clip", t("Clip")],\n            ])}\n',
        "            {choice(\n"
        '              "align",\n'
        '              t("Align"),\n'
        "              [\n"
        '                ["left", t("Left")],\n'
        '                ["center", t("Centre")],\n'
        '                ["right", t("Right")],\n'
        "              ],\n"
        "              (align) =>\n"
        "                block\n"
        "                  ? patch(alignTextBlock(layer, align as CanvasTextAlign, bindings, time))\n"
        '                  : set("align", align),\n'
        "            )}\n"
        "            {choice(\n"
        '              "fit",\n'
        '              t("Fit"),\n'
        "              [\n"
        '                ["shrink", t("Shrink")],\n'
        '                ["wrap", t("Wrap")],\n'
        '                ["clip", t("Clip")],\n'
        '                ...(layer.type === "text" ? [["box", t("Text box")] as [string, string]] : []),\n'
        "              ],\n"
        "              setFit,\n"
        "            )}\n"
        "            {block &&\n"
        '              choice("valign", t("Vertical align"), [\n'
        '                ["middle", t("Middle")],\n'
        '                ["top", t("Top")],\n'
        '                ["bottom", t("Bottom")],\n'
        "              ])}\n",
    ),
    # An image's box follows the image.
    (INSPECTOR, 'import { evaluate, type Value, type Layer, type SceneBindings } from "../scene-renderer";\n', 'import {\n  evaluate,\n  loadSceneAssets,\n  type Value,\n  type Layer,\n  type SceneBindings,\n} from "../scene-renderer";\n'),
    (INSPECTOR, '    time = p.time ?? 0;\n  const changeScene =', '    time = p.time ?? 0;\n  const [images, setImages] = useState<SceneBindings["assets"]>();\n  const source = layer && isImage(layer) ? JSON.stringify(layer.src) : undefined;\n  useEffect(() => {\n    if (!layer || source === undefined) return;\n    let live = true;\n    void loadSceneAssets({ ...p.scene.document, layers: [layer] }, bindings)\n      .then((b) => {\n        if (live) setImages(b.assets);\n      })\n      .catch(() => {});\n    return () => {\n      live = false;\n    };\n  }, [source, p.bindings]);\n  const pictures = { ...bindings, assets: images };\n  const changeScene ='),
    (CANVAS, 'import { isTextBlock, toTextBlock } from "./text-block";\n', 'import { imageSize, isImage, toFilledImage, toWholeImage } from "./image-box";\nimport { isTextBlock, toTextBlock } from "./text-block";\n'),
    (CANVAS, '      const bounds = g.bounds ?? geometry,\n        box = g.box;\n', '      const bounds = g.bounds ?? geometry;\n      let box = g.box;\n'),
    (CANVAS, '              anchor = { x: corner.x, y: corner.y };\n            }\n          }\n', '              anchor = { x: corner.x, y: corner.y };\n            }\n          }\n          // An image\'s box follows the image, unless the owner chose to fill the box.\n          let whole = false;\n          if (isImage(l) && l.fit === "cover")\n            block = { ...l, ...toFilledImage(l, p.bindings, p.time) };\n          else if (isImage(l)) {\n            const size = imageSize(l, p.bindings, p.time);\n            if (size) {\n              whole = true;\n              const next = toWholeImage(l, size, p.bindings, p.time);\n              block = { ...l, ...next.patch };\n              const corner = new DOMMatrix(original.matrix).transformPoint(next.corner);\n              anchor = { x: corner.x, y: corner.y };\n              if (g.ids.length === 1)\n                box = {\n                  ...anchor,\n                  w: Math.abs(next.w * original.scaleX),\n                  h: Math.abs(next.h * original.scaleY),\n                  rotate: box.rotate,\n                };\n            }\n          }\n'),
    (CANVAS, '          if (e.shiftKey) {\n            const ratio = Math.abs(sx - 1)', '          if (e.shiftKey || whole) {\n            const ratio = Math.abs(sx - 1)'),
    (INSERT, 'import { insertLayer, newLayerId } from "./scene-edit";\n', 'import { insertLayer, newLayerId } from "./scene-edit";\nimport { libraryImageSize, newImageBox } from "./image-box";\n'),
    (INSERT, '  const add = (type: string, props: Partial<Layer> = {}) => {\n    const id = newLayerId(p.scene.document, type);\n    p.onChange({\n      ...p.scene,\n      document: insertLayer(p.scene.document, {\n', '  // What is on the screen now, for an image whose size takes a moment to read.\n  const latest = useRef(p);\n  latest.current = p;\n  const add = (type: string, props: Partial<Layer> = {}) => {\n    const { scene, onChange, onSelect } = latest.current;\n    const id = newLayerId(scene.document, type);\n    onChange({\n      ...scene,\n      document: insertLayer(scene.document, {\n'),
    (INSERT, '        ...props,\n      }),\n    });\n    p.onSelect([id]);\n', '        ...props,\n      }),\n    });\n    onSelect([id]);\n'),
    (INSERT, 'import { useEffect, useState, type ReactNode } from "react";', 'import { useEffect, useRef, useState, type ReactNode } from "react";'),
    (INSERT, '                  ...(slot.includes("poster") || slot.includes("backdrop")\n                    ? {}\n                    : slot', '                  ...(slot.includes("poster")\n                    ? { fit: "contain", x: 810, y: 315, w: 300, h: 450 }\n                    : slot.includes("backdrop")\n                      ? { fit: "contain", x: 560, y: 315, w: 800, h: 450 }\n                      : slot'),
    (INSERT, '                      ? { fit: "box", x: 560, w: 800, h: 60 }\n                      : { fit: "box", h: 60 }),\n', '                        ? { fit: "box", x: 560, w: 800, h: 60 }\n                        : { fit: "box", h: 60 }),\n'),
    (INSERT, '          else add("image", { src: asset.digest, name: asset.name });\n', '          else {\n            const insert = (size: { w: number; h: number }) =>\n              add("image", { src: asset.digest, name: asset.name, ...newImageBox(size) });\n            if (asset.width && asset.height) insert({ w: asset.width, h: asset.height });\n            else void libraryImageSize(asset.digest).then(insert);\n          }\n'),
    (INSPECTOR, 'import { alignTextBlock,', 'import { imageSize, isImage, toWholeImage } from "./image-box";\nimport { alignTextBlock,'),
    (INSPECTOR, '  const number = (key: keyof Layer) => {\n', '  // An image that isn\'t cut off keeps its proportions.\n  const setImageFit = (fit: string) => {\n    const size = fit === "contain" ? imageSize(layer, pictures, time) : undefined;\n    if (size) patch(toWholeImage(layer, size, bindings, time).patch);\n    else set("fit", fit);\n  };\n  const number = (key: keyof Layer) => {\n'),
    (INSPECTOR, '      if (size?.text) {\n', '      const picture =\n        (key === "w" || key === "h") && isImage(layer) && layer.fit !== "cover"\n          ? imageSize(layer, pictures, time)\n          : undefined;\n      if (picture) {\n        const side = Math.max(8, v);\n        patch({\n          ...toWholeImage(layer, picture, bindings, time).patch,\n          w: key === "w" ? side : (side * picture.w) / picture.h,\n          h: key === "h" ? side : (side * picture.h) / picture.w,\n        });\n        return;\n      }\n      if (size?.text) {\n'),
    (INSPECTOR, '          {choice("fit", t("Fit"), [\n            ["cover", t("Cover")],\n            ["contain", t("Contain")],\n          ])}\n', '          {choice(\n            "fit",\n            t("Fit"),\n            [\n              ["cover", t("Cover")],\n              ["contain", t("Contain")],\n            ],\n            setImageFit,\n          )}\n'),
    # A corner logo drawn in the editor airs as drawn.
    (
        PLAYOUT,
        "\t\tconfigureBug(&j.Doc, b, logo)\n",
        '\t\tif drawnBug(j.Doc.Layers, b.Source == "logo" && logo != "") {\n'
        '\t\t\tdrawn := StyleScene{Role: "bug", Document: j.Doc}\n'
        "\t\t\tcleanOverlayScene(&drawn)\n"
        "\t\t\tj.Doc = drawn.Document\n"
        "\t\t} else {\n"
        "\t\t\tconfigureBug(&j.Doc, b, logo)\n"
        "\t\t}\n",
    ),
    (OVERLAY, "source.Overlay(ctx, request)", "source.Overlay(p.s.withOnAirLogo(ctx, c, moment), request)"),
    (
        SAMPLES,
        "\t\t\tb, _, e := a.onairArtworkBytes(ctx, ref)\n",
        "\t\t\tload := a.onairArtworkBytes\n"
        "\t\t\tif livetv.IsOnAirLogo(ctx, ref) {\n"
        "\t\t\t\tvar cancel context.CancelFunc\n"
        "\t\t\t\tctx, cancel = context.WithTimeout(ctx, 10*time.Second)\n"
        "\t\t\t\tdefer cancel()\n"
        "\t\t\t\tload = a.images.GetUntrustedURL\n"
        "\t\t\t}\n"
        "\t\t\tb, _, e := load(ctx, ref)\n",
    ),
    (DESIGN, 'import { BugControls } from "./BugControls";\n', 'import { BugControls } from "./BugControls";\nimport { drawnBug } from "./drawn-bug";\n'),
    (
        DESIGN,
        '              <h2 className="font-semibold">{t("Corner logo")}</h2>\n',
        '              <h2 className="font-semibold">{t("Corner logo")}</h2>\n'
        "              {drawnBug(draft) && (\n"
        '                <p className="text-sm text-fg-muted">\n                  {t(\n                    "This style’s corner logo scene has its own artwork, so it airs exactly as drawn. Only the fade options apply.",\n                  )}\n                </p>\n'
        "              )}\n",
    ),
    (LOOKTAB, 'import { BugControls, ', 'import { drawnBug } from "./drawn-bug";\nimport { BugControls, '),
    (
        LOOKTAB,
        "          {settings.bug ? (\n            <BugControls\n",
        "          {drawnBug(look) && (\n"
        '            <p className="text-sm text-fg-muted">\n              {t(\n                "This style’s corner logo scene has its own artwork, so it airs exactly as drawn. Only the fade options apply.",\n              )}\n            </p>\n'
        "          )}\n"
        "          {settings.bug ? (\n            <BugControls\n",
    ),
    # A colour of the video can be transparent in any scene; the layers that fill the screen show through.
    (PICKER, 'import { LibraryPicker } from "../../library/LibraryPicker";\n', 'import { LibraryPicker } from "../../library/LibraryPicker";\nimport { ChromaKey } from "./ChromaKey";\n'),
    (CANVAS, '  video?: React.ReactNode;\n', '  video?: React.ReactNode;\n  /** What to draw over the video, when part of the document is behind it. */\n  picture?: Scene;\n'),
    (CANVAS, '    if (ctx) renderDocument(ctx, p.document, p.bindings, p.time);\n  }, [p.document, p.bindings, p.time]);\n', '    if (ctx) renderDocument(ctx, p.picture ?? p.document, p.bindings, p.time);\n  }, [p.picture, p.document, p.bindings, p.time]);\n'),
    (STAGE, 'import { useEffect, useRef, useState } from "react";\n', 'import { useEffect, useMemo, useRef, useState } from "react";\n'),
    (STAGE, 'import { programmeBackdrop, SceneVideoView } from "./SceneVideoView";\n', 'import { LayersBehindVideo, airsSound, programmeBackdrop, SceneVideoView } from "./SceneVideoView";\nimport { sceneChroma, splitBehindVideo } from "./behind-video";\n'),
    (STAGE, '        videoUrl || p.overProgramme ? (\n', '        videoUrl || p.overProgramme || parts ? (\n'),
    (STAGE, '            {videoUrl ? (\n              <SceneVideoView\n', '            {parts ? (\n              <LayersBehindVideo\n                canvas={under}\n                scene={parts.behind}\n                bindings={bindings}\n                time={p.time}\n              />\n            ) : null}\n            {videoUrl ? (\n              <SceneVideoView\n'),
    (SEQUENCE, 'import { SceneVideoView } from "../SceneVideoView";\n', 'import { LayersBehindVideo, airsSound, SceneVideoView } from "../SceneVideoView";\nimport { sceneChroma, splitBehindVideo } from "../behind-video";\n'),
    (SEQUENCE, 'import { StyleThumbnail } from "./RemixPanel";\n', 'import { styleBindings, StyleThumbnail } from "./RemixPanel";\n'),
    (SEQUENCE, '      {shown.video && videoSource ? (\n', '      {parts ? (\n        <LayersBehindVideo\n          canvas={under}\n          scene={parts.behind}\n          bindings={underBindings}\n          time={sceneTime}\n        />\n      ) : null}\n      {shown.video && videoSource ? (\n'),
    (SEQUENCE, '          scene={shown}\n', '          scene={parts ? { ...shown, document: parts.front } : shown}\n'),
    (VALIDATION, '(v.Fit != "cover" && v.Fit != "contain") || v.Start < 0 {\n', '(v.Fit != "cover" && v.Fit != "contain") || v.Start < 0 || !v.validKey() {\n'),
    (REPAIR, '\t\t\tvm["start"] = max(0, numOr(vm["start"], 0))\n', '\t\t\tvm["start"] = max(0, numOr(vm["start"], 0))\n\t\t\trepairKeyFields(vm)\n'),
    (SCENES, '\tj.Bind.Slots = staticSlots\n', '\tbackground, art := j.liveBackground(r.Art)\n\tfor slot, v := range background {\n\t\tstaticSlots[slot] = v\n\t}\n\tj.Bind.Slots = staticSlots\n'),
    (SCENES, '\texecReq.Art = nil\n', '\texecReq.Art = art\n'),
    (SCENES, '\t}{j.Bind.Bindings, cacheReq}, map[string]string(nil), encode.Profile)\n', '\t}{j.Bind.Bindings, cacheReq}, art, encode.Profile)\n'),
    (SCENES, '\t\tvar release func(error)\n', '\t\tif j.keyed() && background != nil {\n\t\t\tdrawn, stop := keyedFrames(ctx, s.o.FFmpeg(), j, *background, opts.Width, opts.Height)\n\t\t\tdefer stop()\n\t\t\tframes, opts.Background = drawn, nil\n\t\t}\n\t\tvar release func(error)\n'),
    (INSPECTOR, '              .map(number)}\n          </div>\n', '              .map(number)}\n          </div>\n          {block && (\n            <label className="flex items-center justify-between gap-2 text-xs">\n              {t("Break lines")}\n              <Switch\n                checked={wraps}\n                onChange={(e) => patch({ maxLines: e.target.checked ? 3 : undefined })}\n              />\n            </label>\n          )}\n'),
    # The corner logo leaves while the lower third is on screen.
    (OVERLAY, '\to.bug.blend(video, f, bugFade)\n', ''),
    (OVERLAY, '\tif !o.motion.blend(video, f, lowerAge, next) {\n', '\to.bug.blend(video, f, min(bugFade, o.logoFade(lowerAge, next)))\n\tif !o.motion.blend(video, f, lowerAge, next) {\n'),
    # The narrator: a cloned voice reads a phrase with the programmes' names over a full-screen scene.
    (SCENES, '\tUpcoming       func(context.Context) []core.ClipRequest\n', '\tUpcoming       func(context.Context) []core.ClipRequest\n\tNarrations     func(context.Context) []core.ClipRequest // scenes with a voice, in the next hour\n'),
    (SCENES, '\tlastVisMode    string\n', '\tlastVisMode    string\n\tnarrator       *narrator\n'),
    (SCENES, 'ctx: ctx, cancel: cancel}\n', 'ctx: ctx, cancel: cancel}\n\ts.narrator = newNarrator(o, os.Getenv("ETHER_NARRATOR_URL"))\n'),
    (SCENES, '\t\t\tgo s.runAssets()\n', '\t\t\tgo s.runAssets()\n\t\t\tif s.narrator.configured() {\n\t\t\t\ts.wg.Add(1)\n\t\t\t\tgo func(ctx context.Context) {\n\t\t\t\t\tdefer s.wg.Done()\n\t\t\t\t\ts.narrator.run(ctx, s.upcomingSpeech)\n\t\t\t\t}(s.ctx)\n\t\t\t}\n'),
    (SCENES, '\t\tif k != "studio.scene" && k != "slate.start" {\n\t\t\tb.Slots[k] = v\n', '\t\tif k != "studio.scene" && k != "slate.start" && !narrationName(k) {\n\t\t\tb.Slots[k] = v\n'),
    (SCENES, '\t\tif k != "studio.scene" && k != "slate.start" {\n\t\t\tcacheRequest.Bind[k] = v\n', '\t\tif k != "studio.scene" && k != "slate.start" && !narrationName(k) {\n\t\t\tcacheRequest.Bind[k] = v\n'),
    (MOMENTS, 'func (s *Service) OpenMoment(\n', 'func (s *Service) openMoment(\n'),
    (MOMENTS, 'func (m *MomentStream) ReadFrame(video []byte) ([]byte, error) {\n', 'func (m *MomentStream) readFrame(video []byte) ([]byte, error) {\n'),
    (MOMENTS, '\tmixer                      overlayMixer\n', '\tmixer                      overlayMixer\n\tvoice                      *voiceOver\n\ttimeline                   float64 // see timelineOf\n\treplays                    bool    // fills a wait, as often as it takes\n'),
    # A scene with a video or a voice keeps its own times while the channel opens.
    (MOMENTS, 'func (m *MomentStream) StartCompleteTitle() {\n', 'func (m *MomentStream) StartCompleteTitle() {\n\tif m.timeline > 0 {\n\t\tm.replays = true\n\t\treturn\n\t}\n'),
    (MOMENTS, '\t\t\tif m.settledTitle {\n\t\t\t\tm.StartCompleteTitle()\n\t\t\t}\n', '\t\t\tif m.settledTitle {\n\t\t\t\tm.StartCompleteTitle()\n\t\t\t}\n\t\t\tm.restart()\n'),
    (REPAIR, '\tif sliceContains(scene.LayerTypes, t) {\n', '\tif t == scene.NarrationType || sliceContains(scene.LayerTypes, t) {\n'),
    (VALIDATION, '\t\tif len(sc.Sounds) > 4 {\n', '\t\tif err = validateNarrations(sc, where); err != nil {\n\t\t\treturn err\n\t\t}\n\t\tif len(sc.Sounds) > 4 {\n'),
    (STYLES, '\tvar raw struct {\n\t\tDocument json.RawMessage `json:"document"`\n\t}\n', '\tvar raw struct {\n\t\tDocument  json.RawMessage `json:"document"`\n\t\tNarration *sceneNarration `json:"narration"`\n\t}\n'),
    (STYLES, '\tv.Document = d\n', '\tv.Document = d\n\tv.Document.Layers = raw.Narration.layerFor(StyleScene(v))\n'),
    # No plan has the voice: it is mixed in on air, and another phrase must not render the scene again.
    (SCENES, '\t// Plans mutate their own document (durations, bug layout, bindings). Copy it\n', '\tselected.Document.Layers, d.Layers = scene.WithoutNarration(selected.Document.Layers), scene.WithoutNarration(d.Layers)\n\t// Plans mutate their own document (durations, bug layout, bindings). Copy it\n'),
    (ROUTES, '\ts.StudioRoutes(r)\n', '\ts.StudioRoutes(r)\n\ts.narratorRoutes(r)\n'),
    # The sound of the video behind a scene, when the scene asks for it.
    (STYLES, '\tKeyGreen    bool ', '\tSound       bool    `json:"sound,omitempty"`       // heard behind the scene too\n\tKeyGreen    bool '),
    (SCENES, '\t\tbackground = &encode.VideoInput{Path: path, Fit: v.Fit, Start: v.Start}\n', '\t\tbackground = &encode.VideoInput{Path: path, Fit: v.Fit, Start: v.Start}\n\t\tsounds = append(sounds, s.backgroundSound(ctx, j.Scene, path)...)\n'),
    (MOMENTS, '\t\tbackground = &encode.VideoInput{Path: path, Fit: v.Fit, Start: v.Start}\n', '\t\tbackground = &encode.VideoInput{Path: path, Fit: v.Fit, Start: v.Start}\n\t\tsounds = append(sounds, s.backgroundSound(ctx, j.Scene, path)...)\n'),
    (STUDIO, "  crossfade?: boolean;\n", "  crossfade?: boolean;\n  /** The video is heard behind the scene too; one that replaces it always is. */\n  sound?: boolean;\n"),
    (PICKER, '          <ChromaKey role', '''          {video.mode === "background" && scene.role !== "lowerthird" && scene.role !== "bug" ? (
            <label>
              {t("Video sound")}
              <Switch
                checked={!!video.sound}
                onChange={(e) => patch({ sound: e.target.checked || undefined })}
              />
            </label>
          ) : null}
          <ChromaKey role'''),
    (UPLOADS, '\tif path == "/api/onair/assets" {\n', '\tif path == "/api/onair/assets" || path == "/api/onair/narrator/voices" {\n'),
    (SAMPLES, '\to.Upcoming = func(ctx context.Context) []core.ClipRequest { return a.livetv.GraphicsRequests(ctx, "") }\n', '\to.Upcoming = func(ctx context.Context) []core.ClipRequest { return a.livetv.GraphicsRequests(ctx, "") }\n\to.Narrations = func(ctx context.Context) []core.ClipRequest { return a.livetv.NarrationRequests(ctx) }\n'),
    (ONAIR, 'func (s *Service) clipRequest(c Channel, p Programme, snapshots ...[]Programme) core.ClipRequest {\n', 'func (s *Service) cardRequest(c Channel, p Programme, snapshots ...[]Programme) core.ClipRequest {\n'),
    (INSPECTOR, 'import { VideoPicker } from "./VideoPicker";\n', 'import { VideoPicker } from "./VideoPicker";\nimport { NarrationPanel } from "./NarrationPanel";\n'),
    (LIBRARY, '  LayoutGrid,\n  Type,\n', '  LayoutGrid,\n  Mic,\n  Type,\n'),
    (LIBRARY, 'import { useMediaURL } from "../onair/useMediaURL";\n', 'import { useMediaURL } from "../onair/useMediaURL";\nimport { NarratorVoices } from "./NarratorVoices";\n'),
    (LIBRARY, '  return <LibraryGrid filters={false} toolbarActions={toolbarActions} />;\n', '  const [params] = useSearchParams();\n  if (params.get("kind") === "voice") return <NarratorVoices toolbarActions={toolbarActions} />;\n  return <LibraryGrid filters={false} toolbarActions={toolbarActions} />;\n'),
    (LIBRARY, '    ["font", t("Fonts"), Type],\n  ];\n  return (\n    <nav', '    ["font", t("Fonts"), Type],\n    ["voice", t("Narrator"), Mic],\n  ];\n  return (\n    <nav'),
    (LIBRARY, '          {counts ? <span className="text-xs tabular-nums">{counts[key] ?? 0}</span> : null}\n', '          {counts && key !== "voice" ? (\n            <span className="text-xs tabular-nums">{counts[key] ?? 0}</span>\n          ) : null}\n'),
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
            (INSPECTOR, "Button, Input, Select, Textarea, Popover", "Button, Input, Select, Switch, Textarea", "../../../../components/FitPopover"),
            (INSERT, "Popover", "", "../../../../components/FitPopover"),
            (LAYERS, "Button, Input, Popover", "Button, Input", "../FitPopover"),
        ]
    ],
    # A video can be one of a scene's layers, with others behind it and in front.
    (SCENE, '\t"image", "art", "logo", "gradient", "grid", "particles", "noise",\n}', '\t"image", "art", "logo", "gradient", "grid", "particles", "noise",\n\t"video",\n}'),
    (SCENE, '\tLayers      []Layer    `json:"layers,omitempty"`\n}', '\tVideo       *VideoFile `json:"video,omitempty"`\n\tLayers      []Layer    `json:"layers,omitempty"`\n}'),
    (SCENE, 'one(l.Type, "noise blob particles grid")', 'one(l.Type, "noise blob particles grid video")'),
    (RASTER, '\tcase "image", "art", "logo", "noise":\n', '\tcase "image", "art", "logo", "noise", "video":\n'),
    (RASTER, '\t\tif l.Type == "noise" {\n\t\t\tr.noise(tmp, inv, w, h, seed)\n\t\t} else {\n\t\t\tr.sample(tmp, l, inv, w, h)\n\t\t}\n', '\t\tswitch l.Type {\n\t\tcase "noise":\n\t\t\tr.noise(tmp, inv, w, h, seed)\n\t\tcase "video":\n\t\t\tr.movie(tmp, l, inv, w, h)\n\t\tdefault:\n\t\t\tr.sample(tmp, l, inv, w, h)\n\t\t}\n'),
    (FRAMES, '\tcase "noise", "blob", "particles", "grid":\n\t\treturn true\n\t}\n\tfor _, v := range layerValues(&l) {\n', '\tcase "noise", "blob", "particles", "grid", "video":\n\t\treturn true\n\t}\n\tfor _, v := range layerValues(&l) {\n'),
    (FRAMES, '\tprocedural      bool\n', '\tprocedural      bool\n\tmovies          int // what movieVersions said at the previous picture\n'),
    (FRAMES, '\tif s.previous != nil && s.key == key && (!s.procedural || s.previousTime == t) {\n', '\tmovies := s.movieVersions()\n\tif s.previous != nil && s.key == key && (!s.procedural || s.previousTime == t) && s.movies == movies {\n'),
    (FRAMES, '\ts.key = key\n\ts.previousTime = t\n', '\ts.key = key\n\ts.movies = movies\n\ts.previousTime = t\n'),
    (REFERENCES, '\tmapAssetValue(&layer.Src, "image", visit)\n', '\tkind := "image"\n\tif layer.Type == "video" {\n\t\tkind = "video"\n\t}\n\tmapAssetValue(&layer.Src, kind, visit)\n'),
    (REFERENCES, '\t\tif d != "" && (kind == "image" || assetDigest(d)) {\n', '\t\tif d != "" && kind != "video" && (kind == "image" || assetDigest(d)) {\n'),
    (GUIDE, 'noise (x,y,w,h,seed,opacity).', 'noise (x,y,w,h,seed,opacity); video (src,x,y,w,h,fit:cover|contain — full-screen roles only, and only for supplied 64-hex Library video digests).'),
    (REPAIR, '"reveal": true, "layers": true,\n', '"reveal": true, "video": true, "layers": true,\n'),
    (REPAIR, '\tfor k := range lm {\n\t\tif !allowedLayerKeys[k] {\n', '\tif !repairVideoLayer(lm) {\n\t\treturn nil, false\n\t}\n\tfor k := range lm {\n\t\tif !allowedLayerKeys[k] {\n'),
    (VALIDATION, '\t\tvar walk func([]scene.Layer) error\n', '\t\tif err = validateVideoLayers(sc, where); err != nil {\n\t\t\treturn err\n\t\t}\n\t\tvar walk func([]scene.Layer) error\n'),
    (SCENES, '\t\tctx, stopRender = context.WithTimeout(ctx, 30*time.Second)\n', '\t\tctx, stopRender = context.WithTimeout(ctx, j.renderBudget())\n'),
    (SCENES, '\t\te = s.o.Render(ctx, j.Doc, j.Bind, out)\n\t} else {\n', '\t\te = s.o.Render(ctx, j.Doc, j.Bind, out)\n\t} else if j.hasVideoLayers() {\n\t\te = s.renderVideoLayers(ctx, j, out, sounds, background)\n\t} else {\n'),
    (MOMENTS, '\t\tseq := raster.NewSequence(stillJob.Doc, stillJob.Bind, 1280, 720)\n', '\t\ts.stillMovies(ctx, &stillJob, max(1, stillJob.Doc.Poster), 1280)\n\t\tseq := raster.NewSequence(stillJob.Doc, stillJob.Bind, 1280, 720)\n'),
    (MOMENTS, '\t\t\tplate := renderFn(rawJob.Doc, rawJob.Bind, max(1, rawJob.Doc.Poster), 1280, 720)\n', '\t\t\ts.stillMovies(ctx, &rawJob, max(1, rawJob.Doc.Poster), 1280)\n\t\t\tplate := renderFn(rawJob.Doc, rawJob.Bind, max(1, rawJob.Doc.Poster), 1280, 720)\n'),
    # A video among the layers of a scene, in the editor.
    (REMIX, 'import { onair, type Bindings } from "../model";\n', 'import { onair, type Bindings } from "../model";\nimport { showVideoStills } from "../layer-videos";\n'),
    (PICKER, '  const [frames, setFrames] = useState<string[]>([]);\n', ''),
    (PICKER, '''  useEffect(() => {
    setFrames([]);
    if (!video) return;
    let cancelled = false,
      url = "";
    const media = document.createElement("video");
    media.muted = true;
    media.preload = "auto";
    void apiBlob(studio.media(video.assetDigest))
      .then(async (blob) => {
        if (cancelled) return;
        url = URL.createObjectURL(blob);
        media.src = url;
        await new Promise<void>((resolve, reject) => {
          media.onloadedmetadata = () => resolve();
          media.onerror = () => reject(new Error("Video decode failed"));
        });
        const canvas = document.createElement("canvas");
        canvas.width = 160;
        canvas.height = 90;
        const ctx = canvas.getContext("2d")!;
        const result: string[] = [];
        for (let i = 0; i < 6 && !cancelled; i++) {
          media.currentTime = Math.max(0.001, ((media.duration - 0.05) * i) / 6);
          await new Promise<void>((resolve) => {
            media.onseeked = () => resolve();
          });
          if (cancelled) return;
          ctx.drawImage(media, 0, 0, 160, 90);
          result.push(canvas.toDataURL("image/jpeg"));
        }
        if (!cancelled) setFrames(result);
      })
      .catch(() => setFrames([]));
    return () => {
      cancelled = true;
      media.pause();
      media.removeAttribute("src");
      media.load();
      if (url) URL.revokeObjectURL(url);
    };
  }, [video?.assetDigest]);
''', '  const { frames } = useVideoFrames(video?.assetDigest);\n'),
    (PICKER, 'import { apiBlob } from "../../../../lib/api";\n', 'import { videoAsLayer } from "../behind-video";\nimport { useVideoFrames } from "./video-frames";\n'),
    (PICKER, '          <ChromaKey role={scene.role} video={video} frames={frames} onChange={patch} />\n', '''          <ChromaKey role={scene.role} video={video} frames={frames} onChange={patch} />
          {video.mode === "background" && scene.role !== "lowerthird" && scene.role !== "bug" ? (
            <div className="space-y-1">
              <Button variant="outline" onClick={() => onChange(videoAsLayer(scene, t("Video")))}>
                {t("Turn into a layer")}
              </Button>
              <p className="text-xs text-fg-muted">
                {t(
                  "As a layer, the video can be moved, resized and put in front of or behind anything in the scene.",
                )}
              </p>
            </div>
          ) : null}
'''),
    (DRAWER, '  src?: Value;\n  tint?: Value;\n', '''  src?: Value;
  /** Of a layer that shows a video: seconds to skip, its sound and the colour it is without. */
  video?: {
    offset?: number;
    sound?: boolean;
    keyGreen?: boolean;
    keyColor?: string;
    keyStrength?: number;
  };
  tint?: Value;
'''),
    (DRAWER, 'type Context = CanvasRenderingContext2D | OffscreenCanvasRenderingContext2D;\n', '/** Where in `SceneBindings.assets` a video layer finds what its video shows now. */\nexport const movieKey = (layerId: string) => `video:${layerId}`;\ntype Context = CanvasRenderingContext2D | OffscreenCanvasRenderingContext2D;\n'),
    (DRAWER, '        else if (["art", "logo", "image"].includes(l.type)) {\n          const src = s(l.src);\n', '        else if (["art", "logo", "image", "video"].includes(l.type)) {\n          const src = l.type === "video" ? movieKey(l.id) : s(l.src);\n'),
    (DRAWER, '      collect(l.src, l.tintBlend === "silhouette");\n', '      if (l.type !== "video") collect(l.src, l.tintBlend === "silhouette");\n'),
    (STAGE, 'import { useSceneBackdrop } from "./scene-backdrop";\n', 'import { useSceneBackdrop } from "./scene-backdrop";\nimport { showVideoStills, useLayerVideos } from "./layer-videos";\n'),
    (STAGE, '        bindings = b;\n        if (!p.playing) draw();\n      },\n', '''        showVideoStills(
          p.scene.document,
          b,
          () => live,
          (shown) => {
            bindings = shown;
            if (!p.playing) draw();
          },
        );
      },
'''),
    (STAGE, '  const shown = useSceneBackdrop(bindings, {\n', '''  const played = useLayerVideos(bindings, {
    document: p.sceneVideo?.mode === "replace" ? undefined : p.document,
    time: p.time,
    playing: !!p.playing,
    muted: !!p.muted,
  });
  const shown = useSceneBackdrop(played, {
'''),
    (REMIX, '  backdrop,\n}: {\n', '  backdrop,\n  films,\n}: {\n'),
    (REMIX, '  backdrop?: ImageBitmap;\n}) {\n', '''  backdrop?: ImageBitmap;
  /** What the videos among the layers show, when they are playing. */
  films?: SceneBindings["assets"];
}) {
'''),
    (REMIX, '          if (live) setLoaded(b);\n', '          if (!live) return;\n          if (films) setLoaded(b);\n          else showVideoStills(scene.document, b, () => live, setLoaded);\n'),
    (REMIX, '    const bindings = { ...(loaded ?? (JSON.parse(bindingKey) as SceneBindings)), backdrop };\n', '    const base = loaded ?? (JSON.parse(bindingKey) as SceneBindings);\n    const bindings = { ...base, assets: { ...base.assets, ...films }, backdrop };\n'),
    (REMIX, 'playing, hover, time, backdrop]);\n', 'playing, hover, time, backdrop, films]);\n'),
    (SEQUENCE, 'import { useSceneBackdrop } from "../scene-backdrop";\n', 'import { useSceneBackdrop } from "../scene-backdrop";\nimport { useLayerVideos } from "../layer-videos";\n'),
    (SEQUENCE, 'const noBindings: SceneBindings = { tokens: {}, slots: {} };\n', 'const noBindings: SceneBindings = { tokens: {}, slots: {}, assets: {} };\n'),
    (SEQUENCE, '  const { backdrop } = useSceneBackdrop(noBindings, {\n', '''  const { assets: films } = useLayerVideos(noBindings, {
    document: open && shown?.video?.mode !== "replace" ? scene : undefined,
    time: sceneTime,
    playing: open && playing,
    muted,
  });
  const { backdrop } = useSceneBackdrop(noBindings, {
'''),
    (SEQUENCE, '          backdrop={backdrop}\n', '          backdrop={backdrop}\n          films={films}\n'),
    (INSERT, 'import { libraryImageSize, newImageBox } from "./image-box";\n', 'import { libraryImageSize, newImageBox, newVideoBox } from "./image-box";\nimport { libraryVideoSize } from "../layer-videos";\n'),
    (INSERT, '    glow: t("Glow"),\n  };\n', '    glow: t("Glow"),\n    video: t("Video"),\n  };\n'),
    (INSERT, '          if (asset.kind === "video")\n            p.onChange({\n', '''          const overProgramme = p.scene.role === "lowerthird" || p.scene.role === "bug";
          if (asset.kind === "video" && !overProgramme) {
            const insert = (size: { w: number; h: number }) =>
              add("video", {
                src: asset.digest,
                name: asset.name,
                fill: undefined,
                ...newVideoBox(size),
              });
            if (asset.width && asset.height) insert({ w: asset.width, h: asset.height });
            else void libraryVideoSize(asset.digest).then(insert);
          } else if (asset.kind === "video")
            p.onChange({
'''),
    (INSPECTOR, '  loadSceneAssets,\n', ''),
    (INSPECTOR, 'import { imageSize, isImage, toWholeImage } from "./image-box";\n', 'import { imageSize, isImage, loadImageSize, toWholeImage } from "./image-box";\n'),
    (INSPECTOR, 'JSON.stringify(layer.src) : undefined;\n', 'JSON.stringify([layer.id, layer.src]) : undefined;\n'),
    (INSPECTOR, '    void loadSceneAssets({ ...p.scene.document, layers: [layer] }, bindings)\n      .then((b) => {\n        if (live) setImages(b.assets);\n', '    void loadImageSize(p.scene.document, layer, bindings)\n      .then((assets) => {\n        if (live) setImages(assets);\n'),
    (INSPECTOR, '        {layer.type !== "group" && color("fill", t("Fill"))}\n        {layer.type !== "group" && color("stroke", t("Stroke"))}\n', '        {!["group", "video"].includes(layer.type) && color("fill", t("Fill"))}\n        {!["group", "video"].includes(layer.type) && color("stroke", t("Stroke"))}\n'),
    (INSPECTOR, '          {layer.type !== "group" && number("strokeWidth")}\n', '          {!["group", "video"].includes(layer.type) && number("strokeWidth")}\n'),
    (INSPECTOR, '          .filter((key) => sourceFor(key)[key] !== undefined)\n', '          .filter((key) => sourceFor(key)[key] !== undefined)\n          .filter((key) => key !== "src" || layer.type !== "video")\n'),
    (INSPECTOR, '      {["image", "art", "logo"].includes(layer.type) && (\n', '''      {layer.type === "video" && (
        <VideoLayerPanel
          key={layer.id}
          layer={layer}
          role={p.scene.role}
          onChange={patch}
          onFit={setImageFit}
        />
      )}
      {["image", "art", "logo"].includes(layer.type) && (
'''),
    (INSPECTOR, 'import { VideoPicker } from "./VideoPicker";\n', 'import { VideoLayerPanel } from "./VideoLayerPanel";\nimport { VideoPicker } from "./VideoPicker";\n'),
    # A short clip of a programme as a layer, cut ahead of its scene.
    (SCENES, '\tNarrations     func(context.Context) []core.ClipRequest // scenes', '\tProgrammeClips func(context.Context)\n\tNarrations     func(context.Context) []core.ClipRequest // scenes'),
    (SCENES, '\t\t\tif s.narrator.configured() {\n\t\t\t\ts.wg.Add(1)\n', '\t\t\tif s.o.ProgrammeClips != nil && s.o.FFmpeg != nil {\n\t\t\t\ts.wg.Add(1)\n\t\t\t\tgo func(ctx context.Context) {\n\t\t\t\t\tdefer s.wg.Done()\n\t\t\t\t\ts.runClips(ctx, s.o.ProgrammeClips)\n\t\t\t\t}(s.ctx)\n\t\t\t}\n\t\t\tif s.narrator.configured() {\n\t\t\t\ts.wg.Add(1)\n'),
    (SCENES, '\td = own\n\tif assetLoop(r.Moment) ', '\td = own\n\ts.placeClips(d.Layers, r)\n\tif assetLoop(r.Moment) '),
    (ITEMS, 'type Service struct {\n', 'type Service struct {\n\tclipsRefused sync.Map // titles without a clip, and until when\n\n'),
    (SAMPLES, '\to.Narrations = func(ctx context.Context) ', '\to.ProgrammeClips = func(ctx context.Context) { a.livetv.PrepareProgrammeClips(ctx) }\n\to.Narrations = func(ctx context.Context) '),
    (DRAWER, '    keyStrength?: number;\n  };\n', '    keyStrength?: number;\n    /** What a programme\'s clip gives way to first: poster or backdrop. */\n    reserve?: string;\n  };\n'),
    (DRAWER, 'export const movieKey = (layerId: string) => `video:${layerId}`;\n', '''export const movieKey = (layerId: string) => `video:${layerId}`;
/** The programme whose clip a video layer shows, if it isn't a Library video. */
export const clipSlot = (l: Layer) =>
  l.type === "video" && typeof l.src === "string"
    ? /^\\{(now|next|later)\\.clip\\}$/.exec(l.src)?.[1]
    : undefined;
/** A layer as it is drawn here: a programme's clip is the artwork in its place. */
export function clipArtwork(l: Layer, bindings: SceneBindings): Layer {
  const slot = clipSlot(l);
  if (!slot) return l;
  const kinds = l.video?.reserve === "backdrop" ? ["backdrop", "poster"] : ["poster", "backdrop"];
  const kind = kinds.find((k) => resolve(`{${slot}.${k}}`, bindings)) ?? kinds[0]!;
  const fit = kind === "poster" ? "contain" : l.fit;
  return { ...l, type: "image", src: `{${slot}.${kind}}`, fit };
}
'''),
    (DRAWER, '          const src = l.type === "video" ? movieKey(l.id) : s(l.src);\n', '          const shown = clipArtwork(l, bindings);\n          const src = shown.type === "video" ? movieKey(l.id) : s(shown.src);\n'),
    (DRAWER, '            const scale = (l.fit === "contain" ? Math.min : Math.max)(w / im.width, h / im.height);\n', '            const scale = (shown.fit === "contain" ? Math.min : Math.max)(\n              w / im.width,\n              h / im.height,\n            );\n'),
    (DRAWER, '      if (l.type !== "video") collect(l.src, l.tintBlend === "silhouette");\n', '      const shown = clipArtwork(l, bindings);\n      if (shown.type !== "video") collect(shown.src, l.tintBlend === "silhouette");\n'),
    (CANVAS, '          if (isImage(l) && l.fit === "cover")\n', '          if (isImage(l) && (l.fit === "cover" || clipSlot(l)))\n'),
    (INSERT, '    ["next.backdrop", t("Next backdrop"), Image],\n', '    ["next.backdrop", t("Next backdrop"), Image],\n    ["next.clip", clipNames().next, Film],\n'),
    (INSERT, '    ["later.backdrop", t("Later backdrop"), Image],\n', '    ["later.backdrop", t("Later backdrop"), Image],\n    ["later.clip", clipNames().later, Film],\n'),
    (INSERT, '    ["now.title", t("Now playing"), Film],\n', '    ["now.title", t("Now playing"), Film],\n    ["now.clip", clipNames().now, Film],\n'),
    (INSERT, '    ["clock", t("Clock"), Clock],\n  ] as const;\n', '''    ["clock", t("Clock"), Clock],
  ] as const;
  const fullScreen = p.scene.role !== "lowerthird" && p.scene.role !== "bug";
  const live = slots.filter(([slot]) => fullScreen || !slot.endsWith(".clip"));
'''),
    (INSERT, '          {slots.map(([slot, label, Icon]) => (\n', '          {live.map(([slot, label, Icon]) => (\n'),
    (INSERT, '                add(slot.includes("poster") || ', '''                if (slot.endsWith(".clip")) {
                  add("video", newClip(slot.slice(0, -".clip".length)));
                  setPanel("");
                  return;
                }
                add(slot.includes("poster") || '''),
    (INSERT, 'import { libraryVideoSize } from "../layer-videos";\n', 'import { libraryVideoSize } from "../layer-videos";\nimport { clipNames, newClip } from "./ProgrammeClipPanel";\n'),
    (CANVAS, '  evaluate,\n  type Scene,\n', '  clipSlot,\n  evaluate,\n  type Scene,\n'),
    (INSPECTOR, 'import {\n  evaluate,\n  type Value,\n', 'import {\n  clipSlot,\n  evaluate,\n  type Value,\n'),
    (INSPECTOR, 'import { VideoLayerPanel } from "./VideoLayerPanel";\n', 'import { ProgrammeClipPanel } from "./ProgrammeClipPanel";\nimport { VideoLayerPanel } from "./VideoLayerPanel";\n'),
    (INSPECTOR, '      {layer.type === "video" && (\n', '''      {clipSlot(layer) && (
        <ProgrammeClipPanel
          key={layer.id}
          layer={layer}
          duration={p.scene.document.duration}
          onChange={patch}
        />
      )}
      {layer.type === "video" && !clipSlot(layer) && (
'''),
    # The background video's settings: one on each line.
    (PICKER, 'import { Button, Select, Switch, Input } from', 'import { Button, Select, Input } from'),
    (PICKER, 'import { ChromaKey } from "./ChromaKey";\n', 'import { ChromaKey } from "./ChromaKey";\nimport { SwitchRow } from "./SwitchRow";\n'),
    (PICKER, '          <label>\n            {t("Start offset")}\n', '          <label className="block space-y-1 text-xs">\n            <span>{t("Start offset")}</span>\n'),
    (PICKER, '''          <label>
            {t("Crossfade")}
            <Switch
              checked={!!video.crossfade}
              onChange={(e) => patch({ crossfade: e.target.checked })}
            />
          </label>
''', '''          <SwitchRow
            label={t("Crossfade")}
            checked={!!video.crossfade}
            onChange={(crossfade) => patch({ crossfade })}
          />
'''),
    (PICKER, '''            <label>
              {t("Video sound")}
              <Switch
                checked={!!video.sound}
                onChange={(e) => patch({ sound: e.target.checked || undefined })}
              />
            </label>
''', '''            <SwitchRow
              label={t("Video sound")}
              checked={!!video.sound}
              onChange={(on) => patch({ sound: on || undefined })}
            />
'''),
    # The timeline lists the layers in the same order as the list of layers.
    (TIMELINE, '    layers.map((layer) => {\n      const l = layer as Timed,\n', '    [...layers].reverse().map((layer) => {\n      const l = layer as Timed,\n'),
    # Uma cena dura de 4 a 30 segundos, de 1 em 1.
    (SCENE, '\tmaxDuration := 30.0\n\tif strings.HasPrefix(d.Moment, "plugin:") {\n\t\tmaxDuration = 600\n\t}\n', '\tmaxDuration, step := 30.0, 1.0\n\tif strings.HasPrefix(d.Moment, "plugin:") {\n\t\tmaxDuration, step = 600, 4\n\t}\n'),
    (SCENE, 'math.Mod(d.Duration, 4) != 0', 'math.Mod(d.Duration, step) != 0'),
    (SCENE, 'duration must be a multiple of 4 within the moment limit', 'duration must be in whole seconds (multiples of 4 for a plugin) within the moment limit'),
    (VALIDATION, 'math.Mod(seconds, 4) == 0', 'math.Mod(seconds, 1) == 0'),
    (VALIDATION, 'duration must be a multiple of 4 between 4 and 30 seconds', 'duration must be a whole number of seconds from 4 to 30'),
    (REPAIR, '\tsnapped := math.Round(d/4) * 4\n\treturn max(4, min(28, snapped))\n', '\treturn max(4, min(30, math.Round(d)))\n'),
    (GUIDE, 'Role durations are multiples of 4 between 4 and 28 seconds;', 'Role durations are whole seconds between 4 and 30;'),
    (PODS, 'ok && d > 0 && d%segmentDuration == 0 {', 'ok && d > 0 {'),
    (START, 'if !ok || clip.Duration <= 0 || clip.Duration%segmentDuration != 0 {', 'if !ok || clip.Duration <= 0 {'),
    (RULES, 'seconds >= 4 && seconds <= 30 && seconds % 4 === 0;', 'seconds >= 4 && seconds <= 30 && Number.isInteger(seconds);'),
    (STUDIO, 'a multiple of 4 from 4 to 30.', 'whole, from 4 to 30.'),
    (MOCK, 'sc.document.duration % 4 === 0 &&', 'Number.isInteger(sc.document.duration) &&'),
    (MOCK, 'Scene duration must be a multiple of four seconds and use', 'Scene duration must be in whole seconds and use'),
    (INSPECTOR, 'duration(Math.max(4, p.scene.document.duration - 4))', 'duration(p.scene.document.duration - 1)'),
    (INSPECTOR, 'duration(Math.min(28, p.scene.document.duration + 4))', 'duration(p.scene.document.duration + 1)'),
    (INSPECTOR, 'disabled={p.scene.document.duration >= 28}', 'disabled={p.scene.document.duration >= 30}'),
    (INSPECTOR, '              <span className="tabular-nums">\n                {t("{seconds}s", { seconds: p.scene.document.duration })}\n              </span>\n', '              <NumberInput\n                className="h-7 w-14 px-1 text-center text-xs"\n                aria-label={t("Scene duration in seconds")}\n                min={4}\n                max={30}\n                step={1}\n                value={p.scene.document.duration}\n                onChange={duration}\n              />\n'),
    (STRIP, 'duration(role, Math.max(4, roleDuration(p.style, role) - 4))', 'duration(role, roleDuration(p.style, role) - 1)'),
    (STRIP, 'duration(role, Math.min(28, roleDuration(p.style, role) + 4))', 'duration(role, roleDuration(p.style, role) + 1)'),
    (STRIP, 'disabled={roleDuration(p.style, role) >= 28}', 'disabled={roleDuration(p.style, role) >= 30}'),
    # Os testes oficiais têm a regra antiga escrita neles.
    (CORPUS, '    { "seconds": 30, "valid": false },\n    { "seconds": 32, "valid": false }\n  ],\n  "posters"', '    { "seconds": 10, "valid": true },\n    { "seconds": 30, "valid": true },\n    { "seconds": 31, "valid": false }\n  ],\n  "posters"'),
    (LIMITS, '`"duration":6`', '`"duration":6.5`'),
    (DRAFTS, 'repaired.Scenes[0].Document.Duration != 8 ||', 'repaired.Scenes[0].Document.Duration != 6 ||'),
    (DRAFTS, 'expected snapped duration 8 and', 'expected duration 6 and'),
    (DRAFTS, 'repaired.Scenes[1].Document.Duration != 28 ||', 'repaired.Scenes[1].Document.Duration != 30 ||'),
    (DRAFTS, 'expected lowerthird clamped to 28s', 'expected lowerthird clamped to 30s'),
    # Um arquivo que engasga é aberto de novo antes de ser trocado por outro.
    (PLAN, "\treopenedAt    time.Time // when a failed 4K copy", "\tsame          sameCopy\n\treopenedAt    time.Time // when a failed 4K copy"),
    (PLAN, "\t\t\t\tif !state.playingSince.IsZero() && p.s.o.Now().Sub(state.playingSince) >= programmePlayedWell {\n", "\t\t\t\tagain := state.playsAgain(err, p.s.o.Now())\n\t\t\t\tif !state.playingSince.IsZero() && p.s.o.Now().Sub(state.playingSince) >= programmePlayedWell {\n"),
    (PLAN, "\t\t\t\t\tstate.excluded[state.key] = append(state.excluded[state.key], state.release)\n", "\t\t\t\t\tif !again {\n\t\t\t\t\t\tstate.excluded[state.key] = append(state.excluded[state.key], state.release)\n\t\t\t\t\t}\n"),
    (COPIESOF, "\tresult.decoder, first, result.err = p.startProgrammeDecoder(ctx, life, transcode.DecoderRequest{", "\trequest := transcode.DecoderRequest{"),
    (COPIESOF, "DecodeOwner: group})\n\tif result.err != nil {\n\t\treturn\n\t}\n\tresult.decoder = &primedProgrammeDecoder{", "DecodeOwner: group}\n\tresult.decoder, first, result.err = p.startProgrammeDecoder(ctx, life, request)\n\tif result.err != nil {\n\t\treturn\n\t}\n\t// The guessed tracks of a file that isn't measured yet have only one audio.\n\tif audio, known := p.measuredAudioTrack(ctx, ps.ID, info, candidate.Item.Key); known && audio != request.AudioIndex {\n\t\tfirst.ReleaseVideo()\n\t\tresult.decoder.Close()\n\t\trequest.AudioIndex = audio\n\t\tif result.decoder, first, result.err = p.startProgrammeDecoder(ctx, life, request); result.err != nil {\n\t\t\treturn\n\t\t}\n\t}\n\tresult.decoder = &primedProgrammeDecoder{"),
    (CLOCK, '\tb.logger.Debug("broadcast input abandoned",', '\tb.logger.Log(b.ctx, abandonedLevel(p, now), "broadcast input abandoned",'),
    (BREAKSOFF, 'if fmt.Sprint(offsets) != "[0s 10m0s]" || len(pb.caps[1].BroadcastExclude) != 1 {', 'if fmt.Sprint(offsets) != "[0s 10m0s]" || len(pb.caps[1].BroadcastExclude) != 0 {'),
    # A narration is a layer: its place and its room in the timeline are its time on air.
    (SCENE, '\tVideo       *VideoFile `json:"video,omitempty"`\n', '\tVideo       *VideoFile `json:"video,omitempty"`\n\tNarration   *Narration `json:"narration,omitempty"`\n'),
    (SCENE, '\t\t\tif !one(l.Type, layerTypesAllowed) {\n', '\t\t\tif (l.Type == NarrationType) != (l.Narration != nil) {\n\t\t\t\treturn fmt.Errorf("layer %q: a narration needs a layer of its own", l.ID)\n\t\t\t}\n\t\t\tif l.Type != NarrationType && !one(l.Type, layerTypesAllowed) {\n'),
    (REPAIR, '\tif !repairVideoLayer(lm) {\n', '\tif !repairVideoLayer(lm) || !repairNarrationLayer(lm) {\n'),
    (REPAIR, '"reveal": true, "video": true,', '"reveal": true, "video": true, "narration": true,'),
    (DRAWER, 'import type { Bindings, Look } from "./model";\n', 'import type { Bindings, Look } from "./model";\nimport type { Narration } from "./narrator";\n'),
    (DRAWER, '  tint?: Value;\n  tintBlend?: string;\n', '  /** Of a layer that is heard, not seen: what a cloned voice says. */\n  narration?: Narration;\n  tint?: Value;\n  tintBlend?: string;\n'),
    (DRAWER, '      if (l.hidden || (l.start && t < l.start) || (l.end && t >= l.end)) continue;\n      const r = ', '      if (unseen(l, t)) continue;\n      const r = '),
    (DRAWER, '        if (l.hidden || (l.start && t < l.start) || (l.end && t >= l.end)) continue;\n        const {\n', '        if (unseen(l, t)) continue;\n        const {\n'),
    (DRAWER, '/** Where in `SceneBindings.assets` a video layer finds ', '''/** Layers that nothing draws now. A narration is heard, never drawn. */
export const unseen = (l: Layer, t: number) =>
  l.type === "narration" || l.hidden || (l.start && t < l.start) || (l.end && t >= l.end);
/** Where in `SceneBindings.assets` a video layer finds '''),
    (PANEL, 'import { Type, Square, Image, Folder, Grid2X2, Sparkles, Film } from', 'import { Type, Square, Image, Folder, Grid2X2, Sparkles, Film, Mic } from'),
    (PANEL, '    video: t("Video"),\n', '    video: t("Video"),\n    narration: t("Narration"),\n'),
    (PANEL, '    video: Film,\n', '    video: Film,\n    narration: Mic,\n'),
    (TIMELINE, '              {l.name || t("Layer")}\n', '              {l.name || (l.type === "narration" ? t("Narration") : t("Layer"))}\n'),
    (INSPECTOR, '  return (\n    <section>\n      <div className="mb-1 flex items-center gap-2 text-sm font-semibold">\n', '''  if (layer.type === "narration")
    return (
      <NarrationPanel
        key={layer.id}
        layer={layer}
        role={p.scene.role}
        slots={p.bindings?.slots}
        duration={p.scene.document.duration}
        onChange={patch}
      />
    );
  return (
    <section>
      <div className="mb-1 flex items-center gap-2 text-sm font-semibold">
'''),
    (INSERT, '  Film,\n  Database,\n', '  Film,\n  Mic,\n  Database,\n'),
    (INSERT, 'import { clipNames, newClip } from "./ProgrammeClipPanel";\n', 'import { insertNarration, narrationNames } from "./narration-layer";\nimport { clipNames, newClip } from "./ProgrammeClipPanel";\n'),
    (INSERT, '    ["next.clip", clipNames().next, Film],\n', '    ["next.clip", clipNames().next, Film],\n    ["next.narration", narrationNames().next, Mic],\n'),
    (INSERT, '    ["later.clip", clipNames().later, Film],\n', '    ["later.clip", clipNames().later, Film],\n    ["later.narration", narrationNames().later, Mic],\n'),
    (INSERT, '    ["now.clip", clipNames().now, Film],\n', '    ["now.clip", clipNames().now, Film],\n    ["now.narration", narrationNames().now, Mic],\n    ["own.narration", narrationNames().own, Mic],\n'),
    (INSERT, '(([slot]) => fullScreen || !slot.endsWith(".clip"));\n', '(([slot]) => fullScreen || !/\\.(clip|narration)$/.test(slot));\n'),
    (INSERT, '                if (slot.endsWith(".clip")) {\n', '''                if (slot.endsWith(".narration")) {
                  setPanel("");
                  const kind = slot.slice(0, -".narration".length);
                  void insertNarration(kind, () => latest.current);
                  return;
                }
                if (slot.endsWith(".clip")) {
'''),
    # O arquivo de uma cena também tem de 4 a 30 segundos, de 1 em 1.
    (ENCODE, "\t// MaxSeconds is 28 for look moments;", "\t// MaxSeconds is 30 for look moments;"),
    (ENCODE, "\t\tlimit = 28\n", "\t\tlimit = 30\n"),
    (ENCODE, "n > 0 && n%120 == 0 && n <= limit*30", "n > 0 && n%30 == 0 && n <= limit*30"),
    (ENCODE, "if n <= 0 || fps != 30 || n%120 != 0 || n > limit*30 {", "if n <= 0 || fps != 30 || n%30 != 0 || n > limit*30 {"),
    (ENCODE, 'return nil, fmt.Errorf("master requires 30 fps, 4-second multiples, within', 'return nil, fmt.Errorf("master requires 30 fps, whole seconds, within'),
    (MOMENTS, "masterFrames%120 == 0", "masterFrames%30 == 0"),
    # Cada bloco pode ter uma abertura: um vídeo da Biblioteca que toca quando ele começa.
    (TYPES, '\tWatched     string          `json:"watched,omitempty"`\n}\ntype ChannelLook struct {\n', '\tWatched     string          `json:"watched,omitempty"`\n\tOpening     *BlockOpening   `json:"opening,omitempty"`\n}\ntype ChannelLook struct {\n'),
    (TYPES, '\tprogrammingPinned    bool\n', '\tprogrammingPinned    bool\n\tprogrammingOpening   Item\n'),
    (WEEK, '\t\tprev := 0\n\t\tfor _, b := range blocks {\n', '\t\tprev, opened := 0, map[int]bool{}\n\t\tfor _, b := range blocks {\n'),
    (WEEK, '\t\t\tbc.programmingPinned = b.pinned\n', '\t\t\tbc.programmingPinned = b.pinned\n\t\t\tbc.programmingOpening = c.blockOpening(b, opened)\n'),
    (WEEK, '\tif len(seg.strips) > 0 || needsWalk(seg) || (c.Look', '\tanchor = c.openBlock(out, anchor, end, from, until)\n\tif len(seg.strips) > 0 || needsWalk(seg) || (c.Look'),
    (WEEK, '\tgapItems := orFiller(seg.filler, seg.fallback)\n', '\tgapItems := orFiller(seg.filler, seg.fallback)\n\topened := c.openedBlock(anchor, alignStep, loc)\n'),
    (WEEK, '\t\tif alignStep > 0 {\n\t\t\tstart := snapForward', '\t\tif alignStep > 0 && !cursor.Equal(opened.first) {\n\t\t\tstart := snapForward'),
    (WEEK, '\t\tif finish.After(end) {\n\t\t\tif seg.fit == "pad"', '\t\tfinish = opened.finish(cursor, finish, end, seg.fit == "pad")\n\t\tif finish.After(end) {\n\t\t\tif seg.fit == "pad"'),
    (ONAIR, '"welcome", "reel", "standby":\n', '"welcome", "reel", "standby", openingSlate:\n'),
    (ONAIR, '\tif c.clipDuration != nil && (hasInsert || c.Look != nil) {\n', '\tif c.clipDuration != nil && (hasInsert || c.Look != nil || c.hasOpenings()) {\n'),
    (ONAIR, '\tif c.clipDuration == nil || (c.Look == nil && !insert) {\n\t\treturn playback\n', '\tplayback = withoutOpenings(playback, c)\n\tif c.hasOpenings() && c.Look == nil && !insert {\n\t\treturn programmeSlice(playback, from, until)\n\t}\n\tif c.clipDuration == nil || (c.Look == nil && !insert) {\n\t\treturn playback\n'),
    (ONAIR, 'func (s *Service) cardRequest(c Channel, p Programme, snapshots ...[]Programme) core.ClipRequest {\n', 'func (s *Service) cardRequest(c Channel, p Programme, snapshots ...[]Programme) core.ClipRequest {\n\tif p.Item.Slate == openingSlate {\n\t\treturn c.openingRequest(p)\n\t}\n'),
    (ITEMS, '\tinvalidated, err := s.saveChannelWithMerges(ctx, &c, revision)\n\tif err == nil {\n', '\tif err := s.measureOpenings(ctx, &c); err != nil {\n\t\treturn c, err\n\t}\n\tinvalidated, err := s.saveChannelWithMerges(ctx, &c, revision)\n\tif err == nil {\n\t\ts.prepareOpenings(c)\n'),
    (PREVIEW, '\t\tfrom, until := s.o.Now(), s.o.Now().Add(6*time.Hour)\n', '\t\tif e := s.measureOpenings(r.Context(), &c); e != nil {\n\t\t\townerResult(w, nil, e, r.Header.Get("Accept-Language"))\n\t\t\treturn\n\t\t}\n\t\tfrom, until := s.o.Now(), s.o.Now().Add(6*time.Hour)\n'),
    (ASSETS, '\tif index {\n\t\treturn "livetv_channel_assets", nil\n', '\tif index && store.DialectOf(s.db) != store.Postgres {\n\t\treturn openingRefs, nil\n\t}\n\tif index {\n\t\treturn "livetv_channel_assets", nil\n'),
    (REPLACE, 'func replaceChannelAsset(ctx context.Context, tx *sql.Tx, refs, old, new string) error {\n', 'func replaceChannelAsset(ctx context.Context, tx *sql.Tx, refs, old, new string, facts *assetFacts) error {\n'),
    (REPLACE, '\t\tif rawPins := channel["pins"]; len(rawPins) > 0 {\n', '\t\tif blocks := channel["blocks"]; len(blocks) > 0 {\n\t\t\tnext, err := replaceBlockOpenings(blocks, old, new, facts)\n\t\t\tif err != nil {\n\t\t\t\treturn nil, err\n\t\t\t}\n\t\t\tchannel["blocks"] = next\n\t\t}\n\t\tif rawPins := channel["pins"]; len(rawPins) > 0 {\n'),
    # A WebM video with transparency keeps it when it is cut in the Library.
    (SHELF, '\tif a.Kind == "audio" {\n\t\text = ".m4a"\n\t}\n', '\tdecoder := clearVideoDecoder(source)\n\tif a.Kind == "audio" {\n\t\text = ".m4a"\n\t} else if decoder != nil {\n\t\text = ".webm"\n\t}\n'),
    (SHELF, '\targs := []string{"-nostdin", "-y", "-loglevel", "error", "-protocol_whitelist", "file,pipe", "-i", source, "-ss", ', '\targs := []string{"-nostdin", "-y", "-loglevel", "error", "-protocol_whitelist", "file,pipe"}\n\tif a.Kind == "video" {\n\t\targs = append(args, decoder...)\n\t}\n\targs = append(args, "-i", source, "-ss", '),
    (SHELF, 'fmt.Sprint(p.End - p.Start), "-threads", "1"}\n\tif a.Kind == "audio" {\n\t\targs = append(args, "-vn", "-c:a", "aac")\n\t} else {\n', 'fmt.Sprint(p.End-p.Start), "-threads", "1")\n\tif a.Kind == "audio" {\n\t\targs = append(args, "-vn", "-c:a", "aac")\n\t} else if decoder != nil {\n\t\targs = append(args, clearVideoEncoder...)\n\t} else {\n'),
    (SHELF, 'replaceChannelAsset(ctx, tx, channels, old.Digest, asset.Digest)', 'replaceChannelAsset(ctx, tx, channels, old.Digest, asset.Digest, facts)'),
    (BLOCKS, '  watched?: "" | "watched" | "unwatched";\n};\nexport type Pin = {\n', '  watched?: "" | "watched" | "unwatched";\n  /** The Library video that airs when the block starts. The server fills in its length. */\n  opening?: { digest: string; durationMs?: number };\n};\nexport type Pin = {\n'),
    (MODEL, 'export type OnAirAsset = {\n', 'export type OnAirAsset = {\n  durationMs?: number;\n'),
    (PROGRAMMING, 'import { ProgrammePicker } from "./ProgrammePicker";\n', 'import { BlockOpening } from "./BlockOpening";\nimport { ProgrammePicker } from "./ProgrammePicker";\n'),
    (PROGRAMMING, '            <Field label={t("No repeats within (days)")}>\n', '            {editing.kind === "block" && (\n              <BlockOpening\n                value={editing.value.opening}\n                onChange={(opening) => update({ opening })}\n              />\n            )}\n            <Field label={t("No repeats within (days)")}>\n'),
    (AIRINGS, '  | "ident"\n', '  | "opening"\n  | "ident"\n'),
    (AIRINGS, '  "spot",\n  "ident",\n', '  "spot",\n  "opening",\n  "ident",\n'),
    (AIRINGS, '    ident: t("Ident"),\n', '    opening: t("Block opening"),\n    ident: t("Ident"),\n'),
    (AIRCSS, '.schedule-ident,\n', '.schedule-opening,\n.schedule-ident,\n'),
    # O vídeo de uma cena pronta entra na hora dela, sem tocar antes uma cópia do começo.
    (CLOCK, "!b.current.lastFrameAt.IsZero() ||\n\t\tb.atSegmentBoundary()\n", "!b.current.lastFrameAt.IsZero() ||\n\t\tb.atSegmentBoundary() || b.sceneStartsNow(current)\n"),
    (CLOCK, "\t\tif b.momentCard != nil {\n\t\t\tselect {\n", "\t\tif b.momentCard != nil && b.cardMoves(momentFallback) {\n\t\t\tselect {\n"),
]
COPIES = [
    ("onair/background_sound.go", "internal/onair/background_sound.go"),
    ("onair/stremio_background_sound_test.go", "internal/onair/stremio_background_sound_test.go"),
    ("admin/stremio_narrator_test.go", "internal/admin/stremio_narrator_test.go"),
    ("onair/narration.go", "internal/onair/narration.go"),
    ("onair/scene_clock.go", "internal/onair/scene_clock.go"),
    ("onair/clear_video.go", "internal/onair/clear_video.go"),
    ("onair/stremio_clear_video_test.go", "internal/onair/stremio_clear_video_test.go"),
    ("onair/stremio_scene_clock_test.go", "internal/onair/stremio_scene_clock_test.go"),
    ("onair/narrator.go", "internal/onair/narrator.go"),
    ("onair/narrator_routes.go", "internal/onair/narrator_routes.go"),
    ("onair/stremio_narrator_test.go", "internal/onair/stremio_narrator_test.go"),
    ("livetv/narration.go", "internal/livetv/narration.go"),
    ("web/narrator.ts", "web/src/pages/livetv/onair/narrator.ts"),
    ("web/narrator.test.tsx", "web/src/pages/livetv/onair/narrator.test.tsx"),
    ("web/SpeechTest.tsx", "web/src/pages/livetv/onair/SpeechTest.tsx"),
    ("web/narration-layer.ts", "web/src/pages/livetv/onair/editor/narration-layer.ts"),
    ("web/NarrationPanel.tsx", "web/src/pages/livetv/onair/editor/NarrationPanel.tsx"),
    ("web/NarratorVoices.tsx", "web/src/pages/livetv/library/NarratorVoices.tsx"),
    ("livetv/stremio_narration_test.go", "internal/livetv/stremio_narration_test.go"),
    ("livetv/stremio_scene_length_test.go", "internal/livetv/stremio_scene_length_test.go"),
    ("livetv/same_copy.go", "internal/livetv/same_copy.go"),
    ("livetv/stremio_same_copy_test.go", "internal/livetv/stremio_same_copy_test.go"),
    ("web/scene-length.test.tsx", "web/src/pages/livetv/onair/scene-length.test.tsx"),
    ("onair/overlay_video.go", "internal/onair/overlay_video.go"),
    ("onair/overlay_video_test.go", "internal/onair/overlay_video_test.go"),
    ("livetv/animated_overlay.go", "internal/livetv/animated_overlay.go"),
    ("livetv/overlay_mix.go", "internal/livetv/overlay_mix.go"),
    ("livetv/stremio_overlay_mix_test.go", "internal/livetv/stremio_overlay_mix_test.go"),
    ("livetv/logo_yields.go", "internal/livetv/logo_yields.go"),
    ("livetv/stremio_logo_yields_test.go", "internal/livetv/stremio_logo_yields_test.go"),
    ("livetv/later.go", "internal/livetv/later.go"),
    ("livetv/stremio_later_test.go", "internal/livetv/stremio_later_test.go"),
    ("livetv/scene_start.go", "internal/livetv/scene_start.go"),
    ("livetv/stremio_scene_start_test.go", "internal/livetv/stremio_scene_start_test.go"),
    ("onair/overlay_mixer.go", "internal/onair/overlay_mixer.go"),
    ("onair/stremio_overlay_mixer_test.go", "internal/onair/stremio_overlay_mixer_test.go"),
    ("raster/over.go", "internal/onair/raster/over.go"),
    ("raster/text_box.go", "internal/onair/raster/text_box.go"),
    ("raster/stremio_text_box_test.go", "internal/onair/raster/stremio_text_box_test.go"),
    ("onair/drawn_bug.go", "internal/onair/drawn_bug.go"),
    ("onair/stremio_drawn_bug_test.go", "internal/onair/stremio_drawn_bug_test.go"),
    ("livetv/onair_logo.go", "internal/livetv/onair_logo.go"),
    ("web/text-box.ts", "web/src/pages/livetv/onair/text-box.ts"),
    ("web/text-box.test.ts", "web/src/pages/livetv/onair/text-box.test.ts"),
    ("web/text-block.ts", "web/src/pages/livetv/onair/editor/text-block.ts"),
    ("web/image-box.ts", "web/src/pages/livetv/onair/editor/image-box.ts"),
    ("web/image-box.test.ts", "web/src/pages/livetv/onair/editor/image-box.test.ts"),
    ("web/drawn-bug.ts", "web/src/pages/livetv/onair/drawn-bug.ts"),
    ("scene/over_video.go", "internal/onair/scene/over_video.go"),
    ("scene/video_layer.go", "internal/onair/scene/video_layer.go"),
    ("scene/narration_layer.go", "internal/onair/scene/narration_layer.go"),
    ("raster/movie.go", "internal/onair/raster/movie.go"),
    ("raster/stremio_movie_test.go", "internal/onair/raster/stremio_movie_test.go"),
    ("onair/video_layers.go", "internal/onair/video_layers.go"),
    ("onair/stremio_video_layers_test.go", "internal/onair/stremio_video_layers_test.go"),
    ("onair/programme_clip.go", "internal/onair/programme_clip.go"),
    ("onair/stremio_programme_clip_test.go", "internal/onair/stremio_programme_clip_test.go"),
    ("livetv/programme_clips.go", "internal/livetv/programme_clips.go"),
    ("livetv/stremio_programme_clips_test.go", "internal/livetv/stremio_programme_clips_test.go"),
    ("scene/stremio_over_video_test.go", "internal/onair/scene/stremio_over_video_test.go"),
    ("web/scene-backdrop.ts", "web/src/pages/livetv/onair/scene-backdrop.ts"),
    ("web/scene-backdrop.test.ts", "web/src/pages/livetv/onair/scene-backdrop.test.ts"),
    ("onair/color_key.go", "internal/onair/color_key.go"),
    ("onair/stremio_color_key_test.go", "internal/onair/stremio_color_key_test.go"),
    ("onair/video_frames.go", "internal/onair/video_frames.go"),
    ("onair/keyed_scene.go", "internal/onair/keyed_scene.go"),
    ("onair/stremio_keyed_scene_test.go", "internal/onair/stremio_keyed_scene_test.go"),
    ("livetv/stremio_animated_overlay_test.go", "internal/livetv/stremio_animated_overlay_test.go"),
    ("raster/font_fallback.go", "internal/onair/raster/font_fallback.go"),
    ("raster/stremio_font_fallback_test.go", "internal/onair/raster/stremio_font_fallback_test.go"),
    ("web/custom-fonts.test.ts", "web/src/pages/livetv/onair/custom-fonts.test.ts"),
    ("web/color-key.ts", "web/src/pages/livetv/onair/color-key.ts"),
    ("web/color-key.test.ts", "web/src/pages/livetv/onair/color-key.test.ts"),
    ("web/behind-video.ts", "web/src/pages/livetv/onair/behind-video.ts"),
    ("web/behind-video.test.ts", "web/src/pages/livetv/onair/behind-video.test.ts"),
    ("web/layer-videos.ts", "web/src/pages/livetv/onair/layer-videos.ts"),
    ("web/layer-videos.test.ts", "web/src/pages/livetv/onair/layer-videos.test.ts"),
    ("web/video-frames.ts", "web/src/pages/livetv/onair/editor/video-frames.ts"),
    ("web/timeline-order.test.tsx", "web/src/pages/livetv/onair/editor/timeline-order.test.tsx"),
    ("web/SwitchRow.tsx", "web/src/pages/livetv/onair/editor/SwitchRow.tsx"),
    ("web/VideoLayerPanel.tsx", "web/src/pages/livetv/onair/editor/VideoLayerPanel.tsx"),
    ("web/ProgrammeClipPanel.tsx", "web/src/pages/livetv/onair/editor/ProgrammeClipPanel.tsx"),
    ("web/programme-clip.test.tsx", "web/src/pages/livetv/onair/editor/programme-clip.test.tsx"),
    ("web/video-layer.test.tsx", "web/src/pages/livetv/onair/editor/video-layer.test.tsx"),
    ("web/ChromaKey.tsx", "web/src/pages/livetv/onair/editor/ChromaKey.tsx"),
    ("web/ChromaKey.test.tsx", "web/src/pages/livetv/onair/editor/ChromaKey.test.tsx"),
    ("web/SceneVideoView.tsx", "web/src/pages/livetv/onair/SceneVideoView.tsx"),
    ("web/FitPopover.tsx", "web/src/components/FitPopover.tsx"),
    ("web/FitPopover.test.ts", "web/src/components/FitPopover.test.ts"),
    ("onair/stremio_scene_file_test.go", "internal/onair/stremio_scene_file_test.go"),
    ("livetv/block_opening.go", "internal/livetv/block_opening.go"),
    ("livetv/stremio_block_opening_test.go", "internal/livetv/stremio_block_opening_test.go"),
    ("onair/block_opening.go", "internal/onair/block_opening.go"),
    ("onair/stremio_block_opening_test.go", "internal/onair/stremio_block_opening_test.go"),
    ("web/BlockOpening.tsx", "web/src/pages/livetv/BlockOpening.tsx"),
    ("web/block-opening.test.tsx", "web/src/pages/livetv/block-opening.test.tsx"),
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
