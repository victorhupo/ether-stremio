import { useState } from "react";
import { Button, Input, Select, Switch } from "@braedonsaunders/appkit-ui";
import { InspectorSection } from "../../../../components/studio";
import { t } from "../../../../i18n";
import { LibraryPicker } from "../../library/LibraryPicker";
import type { Layer } from "../scene-renderer";
import { ChromaKey } from "./ChromaKey";
import { useVideoFrames } from "./video-frames";

/** The settings of a layer that shows a video. */
export function VideoLayerPanel({
  layer,
  role,
  onChange,
  onFit,
}: {
  layer: Layer;
  role: string;
  onChange(patch: Partial<Layer>): void;
  onFit(fit: string): void;
}) {
  const [picking, setPicking] = useState(false);
  const { frames, duration } = useVideoFrames(
    typeof layer.src === "string" ? layer.src : undefined,
  );
  const video = layer.video ?? {};
  const set = (patch: NonNullable<Layer["video"]>) => onChange({ video: { ...video, ...patch } });
  return (
    <InspectorSection title={t("Video")} open>
      <Button variant="outline" size="sm" onClick={() => setPicking(true)}>
        {t("Choose another video")}
      </Button>
      <LibraryPicker
        open={picking}
        kinds={["video"]}
        onPick={(asset) => {
          setPicking(false);
          onChange({ src: asset.digest, name: asset.name });
        }}
        onClose={() => setPicking(false)}
      />
      <label className="block space-y-1 text-xs">
        <span>{t("Fit")}</span>
        <Select value={layer.fit ?? "cover"} onChange={(e) => onFit(e.target.value)}>
          <option value="contain">{t("Contain")}</option>
          <option value="cover">{t("Cover")}</option>
        </Select>
      </label>
      <label className="block text-xs">
        {t("Start offset")} {t("{seconds}s", { seconds: (video.offset ?? 0).toFixed(1) })}
        <Input
          type="range"
          min={0}
          max={Math.max(video.offset ?? 0, (duration ?? 30) - 0.1)}
          step={0.1}
          value={video.offset ?? 0}
          onChange={(e) => set({ offset: Number(e.target.value) || undefined })}
        />
      </label>
      <label className="flex items-center justify-between text-xs">
        {t("Video sound")}
        <Switch
          checked={!!video.sound}
          onChange={(e) => set({ sound: e.target.checked || undefined })}
        />
      </label>
      <ChromaKey role={role} video={video} frames={frames} onChange={set} layer />
      <p className="text-xs text-fg-muted">
        {t("In the timeline, the length of this layer is how long the video plays.")}
      </p>
    </InspectorSection>
  );
}
