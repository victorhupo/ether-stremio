"""Aplica a lista de lançamentos, os canais ao vivo e a busca de packs sobre o código oficial do Ether.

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
CATALOG = "internal/frontends/stremio/catalog.go"
META = "internal/frontends/stremio/meta.go"
SEARCH = "internal/newznab/client.go"
EDITS = [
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
        STREAM,
        '\trawID := strings.TrimSuffix(raw, ".json")\n',
        '\trawID := strings.TrimSuffix(raw, ".json")\n'
        '\tif channel, ok := liveChannelID(typ, rawID); ok {\n'
        '\t\ti.liveStream(w, r, credential, viewer, channel)\n'
        '\t\treturn\n'
        '\t}\n',
    ),
    (
        META,
        '\trawID := strings.TrimSuffix(raw, ".json")\n',
        '\trawID := strings.TrimSuffix(raw, ".json")\n'
        '\tif channel, ok := liveChannelID(typ, rawID); ok {\n'
        '\t\ti.liveDetail(w, r, credential, viewer, channel)\n'
        '\t\treturn\n'
        '\t}\n',
    ),
    (
        MANIFEST,
        '\tcatalogs = append(catalogs, collections...)\n',
        '\tcatalogs = append(catalogs, collections...)\n'
        '\tcatalogs = append(catalogs, i.liveCatalogs(r, viewer)...)\n',
    ),
    (
        CATALOG,
        '\tif !allowed {\n',
        '\tlive := typ == liveType && catalogID == liveCatalogID\n'
        '\tif !allowed && !live {\n',
    ),
    (
        CATALOG,
        '\tif genre := extra.Get("genre"); genre != "" {\n',
        '\tif live {\n'
        '\t\ti.liveCatalog(w, r, credential, viewer, extra, q.Offset)\n'
        '\t\treturn\n'
        '\t}\n'
        '\tif genre := extra.Get("genre"); genre != "" {\n',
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
    ("app/stremio_live_playback_test.go", "internal/app/stremio_live_playback_test.go"),
    ("stremio/live.go", "internal/frontends/stremio/live.go"),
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
