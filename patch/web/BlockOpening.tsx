import { useEffect, useState } from "react";
import { Select } from "@braedonsaunders/appkit-ui";
import { Field } from "../../components/fields";
import { t } from "../../i18n";
import type { Block } from "./model";
import { onair, type OnAirAsset } from "./onair/model";

/** Seconds as a clock, such as 0:30. */
function clockLength(ms: number): string {
  const seconds = Math.round(ms / 1000);
  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, "0")}`;
}

/** The Library video that airs when a block starts. */
export function BlockOpening({
  value,
  onChange,
}: {
  value: Block["opening"];
  onChange: (opening: Block["opening"]) => void;
}) {
  const [videos, setVideos] = useState<OnAirAsset[]>();
  useEffect(() => {
    let live = true;
    onair
      .assets()
      .then((assets) => {
        if (live)
          setVideos(
            assets.filter((a) => a.kind === "video" && (!a.status || a.status === "ready")),
          );
      })
      .catch(() => {});
    return () => {
      live = false;
    };
  }, []);
  const known = videos?.some((a) => a.digest === value?.digest);
  return (
    <Field
      label={t("Block opening")}
      hint={
        videos?.length === 0
          ? t("Add a video of up to 30 seconds to the Library first.")
          : t("Plays with its sound when the block starts. The first episode comes right after it.")
      }
    >
      <Select
        aria-label={t("Block opening")}
        value={value?.digest || ""}
        onChange={(e) =>
          onChange(e.currentTarget.value ? { digest: e.currentTarget.value } : undefined)
        }
      >
        <option value="">{t("None")}</option>
        {value && !known && <option value={value.digest}>{t("Chosen video")}</option>}
        {videos?.map((a) => (
          <option key={a.digest} value={a.digest}>
            {a.durationMs ? `${a.name} (${clockLength(a.durationMs)})` : a.name}
          </option>
        ))}
      </Select>
    </Field>
  );
}
