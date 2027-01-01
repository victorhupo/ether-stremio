import { t } from "../../../../i18n";
import { narrator, newNarration } from "../narrator";
import type { Layer } from "../scene-renderer";
import type { StyleScene } from "../studio-model";
import { insertLayer, newLayerId } from "./scene-edit";

/** Seconds of a new narration in the timeline: enough for a programme's name. */
const ROOM = 5;

/** The narrations that the editor offers: of a programme, or a phrase of the owner's. */
export const narrationNames = (): Record<string, string> => ({
  now: t("Narration of the current programme"),
  next: t("Narration of the next programme"),
  later: t("Narration of the later programme"),
  own: t("Narration with your own phrase"),
});

const narrations = (layers: Layer[]): Layer[] =>
  layers.flatMap((l) => (l.type === "narration" ? [l] : narrations(l.layers ?? [])));

/** Adds a narration after the others of the scene, with the same voice as the last one. */
export async function insertNarration(
  kind: string,
  /** The scene that is open, which may change while the voices are read. */
  open: () => {
    scene: StyleScene;
    onChange(scene: StyleScene): void;
    onSelect(ids: string[]): void;
  },
) {
  const like = narrations(open().scene.document.layers).at(-1)?.narration;
  const first = async () => {
    try {
      return (await narrator.overview()).voices[0]?.id ?? "";
    } catch {
      return "";
    }
  };
  const voice = like ?? newNarration(await first());
  const { scene, onChange, onSelect } = open();
  const { document } = scene;
  const free = Math.max(0, ...narrations(document.layers).map((l) => l.end || document.duration));
  const start = document.duration - free >= 1 ? free : 0;
  const id = newLayerId(document, "narration");
  onChange({
    ...scene,
    document: insertLayer(document, {
      id,
      type: "narration",
      name: narrationNames()[kind],
      start,
      end: Math.min(document.duration, start + ROOM),
      narration: { ...voice, text: kind === "own" ? "" : `{${kind}.title}` },
    }),
  });
  onSelect([id]);
}
