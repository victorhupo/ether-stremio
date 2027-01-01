import { useEffect, useRef, useState } from "react";
import { Button, Input, Select, Textarea } from "@braedonsaunders/appkit-ui";
import { Mic, RefreshCw, Trash2 } from "lucide-react";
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
  type NarratorOverview,
  type SceneNarration,
} from "../narrator";
import { SpeechTest } from "../SpeechTest";
import type { StyleScene } from "../studio-model";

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

/** What the narrator says while this scene is on. */
export function NarrationPanel({
  scene,
  slots = {},
  duration,
  onChange,
}: {
  scene: StyleScene;
  slots?: Record<string, string>;
  duration: number;
  onChange(scene: StyleScene): void;
}) {
  const allowed = canNarrate(scene.role);
  const [overview, setOverview] = useState<NarratorOverview | null>(null);
  const [error, setError] = useState("");
  const phrase = useRef<HTMLTextAreaElement>(null);
  const narration = scene.narration;
  useEffect(() => {
    if (!allowed) return;
    let live = true;
    narrator
      .overview()
      .then((v) => live && setOverview(v))
      .catch((e: unknown) => live && setError(narratorError(e)));
    return () => {
      live = false;
    };
  }, [allowed]);
  if (!allowed)
    return (
      <InspectorSection title={t("Narration")} open>
        <p className="text-[11px] text-fg-muted">
          {t(
            "The narrator speaks only on full-screen scenes, not on the lower third or the corner logo.",
          )}
        </p>
      </InspectorSection>
    );
  const voices = overview?.voices ?? [];
  if (!narration)
    return (
      <InspectorSection title={t("Narration")} open>
        <Button
          size="sm"
          className="gap-2"
          disabled={!voices.length}
          onClick={() => onChange({ ...scene, narration: newNarration(voices[0]!.id) })}
        >
          <Mic size={14} />
          {t("Add narration")}
        </Button>
        {overview && !voices.length ? (
          <p className="text-[11px] text-fg-muted">
            {t("Create a voice first: Library, Narrator.")}
          </p>
        ) : null}
        {error ? (
          <p role="alert" className="text-[11px] text-danger">
            {error}
          </p>
        ) : null}
      </InspectorSection>
    );
  const patch = (change: Partial<SceneNarration>) =>
    onChange({ ...scene, narration: { ...narration, ...change } });
  const text = standardTags(narration.text);
  const insert = (tag: string) => {
    const at = phrase.current?.selectionStart ?? text.length;
    patch({ text: (text.slice(0, at) + tag + text.slice(at)).slice(0, MAX_PHRASE) });
  };
  const loops = scene.role === "offair";
  return (
    <InspectorSection title={t("Narration")} open>
      <div className="space-y-1 text-xs">
        <Textarea
          ref={phrase}
          rows={3}
          className="w-full text-xs"
          aria-label={t("What the narrator says")}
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
        <label className="space-y-1">
          <span>{t("Starts at (seconds)")}</span>
          <NumberInput
            value={narration.at}
            min={0}
            max={Math.max(0, duration - 0.5)}
            step={0.1}
            onChange={(at) => patch({ at: Math.max(0, Math.min(duration - 0.5, at)) })}
          />
        </label>
        <label className="space-y-1">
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
      {overview && overview.state !== "ready" ? (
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
        room={loops ? undefined : duration}
      />
      <div className="flex flex-wrap gap-2">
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
        <Button
          size="sm"
          variant="ghost"
          className="gap-2"
          onClick={() => onChange({ ...scene, narration: undefined })}
        >
          <Trash2 size={13} />
          {t("Remove narration")}
        </Button>
      </div>
    </InspectorSection>
  );
}
