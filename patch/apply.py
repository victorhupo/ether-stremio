"""Aplica a lista de lançamentos, os canais ao vivo, o limite dos canais e a busca de packs sobre o código oficial do Ether.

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
]
COPIES = [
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
