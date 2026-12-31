import type { Layer } from "./scene-renderer";
import type { Style } from "./studio-model";

const drawn = (layers: Layer[]): boolean =>
  layers.some((l) => {
    if (l.hidden) return false;
    if (l.type === "group") return drawn(l.layers ?? []);
    if (["image", "art", "logo"].includes(l.type))
      return l.id !== "station-logo" && l.id !== "bug-shadow";
    return l.type === "text" && l.text !== "{channel.name}";
  });

/** Whether the corner logo has artwork of its own, and airs as drawn in the editor. */
export const drawnBug = (style: Pick<Style, "scenes">) =>
  style.scenes.some((s) => s.role === "bug" && s.enabled && drawn(s.document.layers));
