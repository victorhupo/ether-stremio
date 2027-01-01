import { useEffect, useRef, useState } from "react";
import { Button, Input, Select, Textarea } from "@braedonsaunders/appkit-ui";
import { Mic, RefreshCw } from "lucide-react";
import { NumberInput } from "../../../../components/fields";
import { InspectorSection } from "../../../../components/studio";
import { t } from "../../../../i18n";
import {
  INTENSITIES,
  MAX_PHRASE,
  MOODS,
  canNarrate,
  intensityName,
  moodName,
  narrator,
  narratorError,
  newNarration,
  phraseTags,
  standardTags,
  type Intensity,
  type Mood,
  type Narration,
  type NarratorOverview,
} from "../narrator";
import { SpeechTest } from "../SpeechTest";
import type { Layer } from "../scene-renderer";

/** The names the editor shows on this scene, to test the phrase with. */
function sampleNames(slots: Record<string, string>) {
  return {
    now: slots["now.title"] || t("Current programme"),
    next: slots["next.title"] || t("Next programme"),
    later: slots["later.title"] || t("Later programme"),
    channel: slots["channel.name"] || t("Channel"),
  };
}

/** How the voice says a phrase, here and in the library. */
export function MoodFields({
  mood,
  intensity,
  onChange,
}: {
  mood: Mood;
  intensity: Intensity;
  onChange(patch: { mood?: Mood; intensity?: Intensity }): void;
}) {
  return (
    <>
      <label className="space-y-1 text-xs">
        <span>{t("Way of speaking")}</span>
        <Select value={mood} onChange={(e) => onChange({ mood: e.target.value as Mood })}>
          {MOODS.map((id) => (
            <option key={id} value={id}>
              {moodName(id)}
            </option>
          ))}
        </Select>
      </label>
      <label className="space-y-1 text-xs">
        <span>{t("Intensity")}</span>
        <Select
          value={intensity}
          disabled={mood === "neutral"}
          onChange={(e) => onChange({ intensity: e.target.value as Intensity })}
        >
          {INTENSITIES.map((id) => (
            <option key={id} value={id}>
              {intensityName(id)}
            </option>
          ))}
        </Select>
      </label>
    </>
  );
}

const MIN_ROOM = 0.1;
const hundredths = (seconds: number) => Math.round(seconds * 100) / 100;

/** The settings of a narration: what it says, how, and where it is in the timeline. */
export function NarrationPanel({
  layer,
  role,
  slots = {},
  duration,
  onChange,
}: {
  layer: Layer;
  role: string;
  slots?: Record<string, string>;
  /** Of the scene, in seconds. */
  duration: number;
  onChange(patch: Partial<Layer>): void;
}) {
  const [overview, setOverview] = useState<NarratorOverview | null>(null);
  const [error, setError] = useState("");
  const phrase = useRef<HTMLTextAreaElement>(null);
  useEffect(() => {
    let live = true;
    narrator
      .overview()
      .then((v) => live && setOverview(v))
      .catch((e: unknown) => live && setError(narratorError(e)));
    return () => {
      live = false;
    };
  }, []);
  const voices = overview?.voices ?? [];
  const narration = layer.narration ?? newNarration("");
  const patch = (change: Partial<Narration>) =>
    onChange({ narration: { ...narration, ...change } });
  const text = standardTags(narration.text);
  const insert = (tag: string) => {
    const at = phrase.current?.selectionStart ?? text.length;
    patch({ text: (text.slice(0, at) + tag + text.slice(at)).slice(0, MAX_PHRASE) });
  };
  const start = layer.start ?? 0;
  const room = (layer.end || duration) - start;
  // A scene that repeats goes on for as long as the voice needs.
  const open = role === "offair" && (layer.end || duration) >= duration;
  return (
    <section>
      <div className="mb-1 flex items-center gap-2 text-sm font-semibold">
        <Mic size={15} />
        <span className="truncate">{layer.name || t("Narration")}</span>
      </div>
      <InspectorSection title={t("Narration")} open>
        {canNarrate(role) ? null : (
          <p role="alert" className="text-xs text-danger">
            {t(
              "The narrator speaks only on full-screen scenes, not on the lower third or the corner logo.",
            )}
          </p>
        )}
        <div className="space-y-1 text-xs">
          <Textarea
            ref={phrase}
            rows={3}
            className="w-full text-xs"
            aria-label={t("What the narrator says")}
            placeholder={t("What the narrator says")}
            value={text}
            onChange={(e) => patch({ text: e.target.value.slice(0, MAX_PHRASE) })}
          />
          <div className="flex flex-wrap items-center gap-1">
            {phraseTags().map(([tag, name]) => (
              <Button key={tag} size="sm" variant="outline" title={tag} onClick={() => insert(tag)}>
                {name}
              </Button>
            ))}
          </div>
          <p className="text-[11px] text-fg-muted">
            {t(
              "Now playing is the programme before this scene, the next one starts after it, and the later one comes after that. If a name is missing or repeated, its sentence is left out.",
            )}
          </p>
        </div>
        <div className="grid grid-cols-2 items-end gap-3 text-xs">
          <label className="space-y-1">
            <span>{t("Starts at (seconds)")}</span>
            <NumberInput
              value={hundredths(start)}
              min={0}
              max={hundredths(duration - room)}
              step={0.1}
              onChange={(v) => {
                const from = hundredths(Math.max(0, Math.min(duration - room, v)));
                onChange({ start: from, end: Math.min(duration, hundredths(from + room)) });
              }}
            />
          </label>
          <label className="space-y-1">
            <span>{t("Length (seconds)")}</span>
            <NumberInput
              value={hundredths(room)}
              min={MIN_ROOM}
              max={hundredths(duration - start)}
              step={0.1}
              onChange={(v) =>
                onChange({ end: Math.min(duration, hundredths(start + Math.max(MIN_ROOM, v))) })
              }
            />
          </label>
          <p className="col-span-2 text-[11px] text-fg-muted">
            {t(
              "This is the block in the timeline. A voice that takes longer speaks faster to fit in it; a shorter one stays as it is.",
            )}
          </p>
          <label className="col-span-2 space-y-1">
            <span>{t("Voice")}</span>
            <Select value={narration.voiceId} onChange={(e) => patch({ voiceId: e.target.value })}>
              {voices.some((v) => v.id === narration.voiceId) ? null : (
                <option value={narration.voiceId}>{t("Choose a voice")}</option>
              )}
              {voices.map((v) => (
                <option key={v.id} value={v.id}>
                  {v.name}
                </option>
              ))}
            </Select>
          </label>
          <MoodFields mood={narration.mood} intensity={narration.intensity} onChange={patch} />
          <label className="col-span-2 space-y-1">
            <span>
              {t("Music while speaking")} {Math.round(narration.duck * 100)}%
            </span>
            <Input
              type="range"
              min={0}
              max={100}
              step={5}
              value={Math.round(narration.duck * 100)}
              onChange={(e) => patch({ duck: Number(e.target.value) / 100 })}
            />
          </label>
        </div>
        {overview && !voices.length ? (
          <p role="alert" className="text-xs text-fg-muted">
            {t("Create a voice first: Library, Narrator.")}
          </p>
        ) : overview && overview.state !== "ready" ? (
          <p role="alert" className="text-xs text-fg-muted">
            {t("The voice service isn't ready. See Library, Narrator.")}
          </p>
        ) : null}
        {error ? (
          <p role="alert" className="text-xs text-danger">
            {error}
          </p>
        ) : null}
        <SpeechTest
          request={{
            text,
            voiceId: voices.some((v) => v.id === narration.voiceId) ? narration.voiceId : "",
            mood: narration.mood,
            intensity: narration.intensity,
            seed: narration.seed,
            ...sampleNames(slots),
          }}
          room={open ? undefined : room}
        />
        <Button
          size="sm"
          variant="outline"
          className="gap-2"
          title={t("The same phrase said another way")}
          onClick={() => patch({ seed: 1 + Math.floor(Math.random() * 1_000_000) })}
        >
          <RefreshCw size={13} />
          {t("Another take")}
        </Button>
      </InspectorSection>
    </section>
  );
}
