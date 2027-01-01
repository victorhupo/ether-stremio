import { Select } from "@braedonsaunders/appkit-ui";
import { InspectorSection } from "../../../../components/studio";
import { t } from "../../../../i18n";
import { clipSlot, type Layer } from "../scene-renderer";

/** The longest clip that the server cuts. */
const LONGEST = 30;

/** The names of the layers that show a clip of a programme. */
export const clipNames = (): Record<string, string> => ({
  now: t("Clip of the current programme"),
  next: t("Clip of the next programme"),
  later: t("Clip of the later programme"),
});

/** Where a new clip goes, and how it is shown. */
export const newClip = (slot: string): Partial<Layer> => ({
  name: clipNames()[slot],
  src: `{${slot}.clip}`,
  fill: undefined,
  ...{ fit: "cover", x: 480, y: 270, w: 960, h: 540 },
});

/** The settings of a layer that shows a clip of a programme. */
export function ProgrammeClipPanel({
  layer,
  duration,
  onChange,
}: {
  layer: Layer;
  /** Of the scene, in seconds. */
  duration: number;
  onChange(patch: Partial<Layer>): void;
}) {
  const names = clipNames();
  const slot = clipSlot(layer) ?? "next";
  const shown = (layer.end || duration) - (layer.start ?? 0);
  const seconds = Math.min(LONGEST, Math.max(1, Math.ceil(shown - 1e-6)));
  const note = (text: string) => <p className="text-xs text-fg-muted">{text}</p>;
  return (
    <InspectorSection title={t("Programme clip")} open>
      <label className="block space-y-1 text-xs">
        <span>{t("Programme")}</span>
        <Select
          value={slot}
          onChange={({ target: { value } }) =>
            onChange({
              src: `{${value}.clip}`,
              // A name that the owner wrote stays.
              ...(layer.name === names[slot] ? { name: names[value] } : {}),
            })
          }
        >
          <option value="now">{t("Current programme")}</option>
          <option value="next">{t("Next programme")}</option>
          <option value="later">{t("Later programme")}</option>
        </Select>
      </label>
      <label className="block space-y-1 text-xs">
        <span>{t("Without a clip, show")}</span>
        <Select
          value={layer.video?.reserve ?? "poster"}
          onChange={({ target: { value } }) =>
            onChange({
              video: { ...layer.video, reserve: value === "backdrop" ? value : undefined },
            })
          }
        >
          <option value="poster">{t("Poster")}</option>
          <option value="backdrop">{t("Backdrop")}</option>
        </Select>
      </label>
      <label className="block space-y-1 text-xs">
        <span>{t("Fit")}</span>
        <Select value={layer.fit ?? "cover"} onChange={(e) => onChange({ fit: e.target.value })}>
          <option value="contain">{t("Contain")}</option>
          <option value="cover">{t("Cover")}</option>
        </Select>
      </label>
      <p className="text-xs">{t("Clip length: {seconds} s", { seconds })}</p>
      {note(
        t(
          "The clip is as long as this layer in the timeline, up to 30 seconds. It has no sound.",
        ),
      )}
      {note(
        t(
          "Here you see the picture in its place. The server makes the clip before the scene airs, while somebody watches the channel.",
        ),
      )}
    </InspectorSection>
  );
}
