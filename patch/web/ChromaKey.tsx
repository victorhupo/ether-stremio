import { useState } from "react";
import { Button, Input } from "@braedonsaunders/appkit-ui";
import { Pipette } from "lucide-react";
import { NativeColorPicker } from "../../../../components/ColorPicker";
import { t } from "../../../../i18n";
import { DEFAULT_KEY_COLOR, DEFAULT_KEY_STRENGTH, sampleColor } from "../color-key";
import type { SceneVideo } from "../studio-model";
import { SwitchRow } from "./SwitchRow";

/** The colour that a video is without. */
export type KeyFields = Pick<SceneVideo, "keyGreen" | "keyColor" | "keyStrength">;

/** Makes one colour of a video transparent. */
export function ChromaKey({
  role,
  video,
  frames,
  onChange,
  layer = false,
}: {
  role: string;
  video: KeyFields & { mode?: SceneVideo["mode"] };
  /** Pictures of the video, to take the colour from. */
  frames: string[];
  onChange(patch: KeyFields): void;
  /** The video is one of the scene's layers. */
  layer?: boolean;
}) {
  const [picking, setPicking] = useState(false);
  const [shown, setShown] = useState(0);
  const note = (text: string) => <p className="text-xs text-fg-muted">{text}</p>;
  if (role === "bug")
    return note(t("On air the corner logo is a still picture, without this video."));
  const overProgramme = role === "lowerthird";
  if (!overProgramme && video.mode === "replace")
    return note(t("To remove a background colour in this scene, set the video to Background."));
  const color = video.keyColor ?? DEFAULT_KEY_COLOR,
    strength = video.keyStrength ?? DEFAULT_KEY_STRENGTH;
  const picture = frames[Math.min(shown, frames.length - 1)];
  const pick = (image: HTMLImageElement, clientX: number, clientY: number) => {
    const box = image.getBoundingClientRect();
    const canvas = document.createElement("canvas");
    canvas.width = image.naturalWidth;
    canvas.height = image.naturalHeight;
    const ctx = canvas.getContext("2d");
    if (!ctx || !canvas.width || !canvas.height || !box.width || !box.height) return;
    ctx.drawImage(image, 0, 0);
    const at = (point: number, from: number, size: number, count: number) =>
      Math.max(0, Math.min(count - 1, Math.floor(((point - from) / size) * count)));
    onChange({
      keyColor: sampleColor(
        ctx.getImageData(0, 0, canvas.width, canvas.height),
        at(clientX, box.left, box.width, canvas.width),
        at(clientY, box.top, box.height, canvas.height),
      ),
    });
    setPicking(false);
  };
  return (
    <div className="space-y-2">
      <SwitchRow
        label={t("Remove a background colour (chroma key)")}
        checked={!!video.keyGreen}
        onChange={(on) => onChange({ keyGreen: on || undefined })}
      />
      {video.keyGreen ? (
        <>
          <div className="flex items-center gap-2">
            <NativeColorPicker
              value={color}
              label={color}
              ariaLabel={t("Colour to remove")}
              onChange={(keyColor) => onChange({ keyColor })}
              className="flex-1"
            />
            <Button
              variant={picking ? "default" : "outline"}
              size="sm"
              className="gap-2"
              aria-pressed={picking}
              disabled={!frames.length}
              onClick={() => setPicking(!picking)}
            >
              <Pipette size={14} />
              {t("Eyedropper")}
            </Button>
          </div>
          {picking && picture ? (
            <div className="space-y-2">
              {note(t("Click the colour to remove in the picture."))}
              <img
                src={picture}
                alt={t("Video picture {n}", { n: shown + 1 })}
                draggable={false}
                className="w-full cursor-crosshair rounded-md"
                onClick={(e) => pick(e.currentTarget, e.clientX, e.clientY)}
              />
              <div className="flex gap-1">
                {frames.map((frame, i) => (
                  <button
                    key={i}
                    type="button"
                    aria-label={t("Video picture {n}", { n: i + 1 })}
                    aria-pressed={i === shown}
                    className={`flex-1 overflow-hidden rounded-sm border ${i === shown ? "border-primary" : "border-transparent"}`}
                    onClick={() => setShown(i)}
                  >
                    <img src={frame} alt="" className="w-full" />
                  </button>
                ))}
              </div>
            </div>
          ) : null}
          <label className="block space-y-1 text-xs">
            {t("Strength")} {strength}%
            <Input
              type="range"
              min={1}
              max={100}
              step={1}
              value={strength}
              onChange={(e) => onChange({ keyStrength: Math.round(Number(e.target.value)) })}
            />
          </label>
        </>
      ) : layer || overProgramme ? (
        note(t("A WebM video with transparency doesn't need this."))
      ) : null}
      {note(
        layer
          ? t("Where this colour was, the layers below this one show.")
          : overProgramme
            ? t("Where this colour was, the programme shows through.")
            : t(
                "Where this colour was, the scene's background shows: the layers at the bottom that fill the screen. The other layers stay in front of the video.",
              ),
      )}
    </div>
  );
}
