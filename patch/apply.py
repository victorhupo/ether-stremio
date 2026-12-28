"""Aplica a lista de lançamentos do Stremio sobre o código oficial do Ether.

Uso: python patch/apply.py <pasta do código do Ether>

Cada trecho precisa aparecer exatamente uma vez. Se o autor mudar um deles,
o script para e nenhuma imagem nova é gerada.
"""
import pathlib
import shutil
import sys

HERE = pathlib.Path(__file__).resolve().parent
STREAM = "internal/frontends/stremio/stream.go"
EDITS = [
    (
        '\t"github.com/braedonsaunders/ether/internal/frontend/kit/mediasafety"\n',
        '\t"github.com/braedonsaunders/ether/internal/frontend/kit/mediasafety"\n'
        '\t"github.com/braedonsaunders/ether/internal/frontend/kit/streamlist"\n',
    ),
    (
        '\twriteJSON(w, map[string]any{"streams": []any{stream}})\n',
        '\tstreams := append([]any{stream}, streamlist.Streams(ctx, &i.host, credential, plan, web, func(path string) (string, bool) {\n'
        '\t\treturn frontend.LazyStreamURL(*base, strings.TrimSuffix(base.Path, "/image/"), path)\n'
        '\t})...)\n'
        '\twriteJSON(w, map[string]any{"streams": streams})\n',
    ),
]
COPIES = [
    ("streamlist/streamlist.go", "internal/frontend/kit/streamlist/streamlist.go"),
    ("streamlist/format.go", "internal/frontend/kit/streamlist/format.go"),
    ("streamlist/format_test.go", "internal/frontend/kit/streamlist/format_test.go"),
    ("streamlist/streamlist_test.go", "internal/frontend/kit/streamlist/streamlist_test.go"),
    ("sessions/stremio_release_list_test.go", "internal/sessions/stremio_release_list_test.go"),
]


def main() -> None:
    root = pathlib.Path(sys.argv[1])
    target = root / STREAM
    text = target.read_bytes().decode("utf-8")
    for old, new in EDITS:
        found = text.count(old)
        if found != 1:
            sys.exit(f"ERRO: o Ether mudou {STREAM}; trecho encontrado {found} vezes:\n{old}")
        text = text.replace(old, new)
    for source, dest in COPIES:
        if (root / dest).exists():
            sys.exit(f"ERRO: {dest} já existe no código oficial")
    for source, dest in COPIES:
        (root / dest).parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(HERE / source, root / dest)
    target.write_bytes(text.encode("utf-8"))
    print("Mudança aplicada.")


main()
