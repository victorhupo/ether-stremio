import { t } from "../../../i18n";
import { apiFetch, errorMessage } from "../../../lib/api";

export const MOODS = [
  "neutral",
  "joy",
  "sad",
  "ang",
  "fear",
  "surprise",
  "disgust",
  "awe",
  "nostalgia",
  "contempt",
  "disapproval",
  "remorse",
  "outrage",
  "despair",
] as const;
export type Mood = (typeof MOODS)[number];
export const INTENSITIES = ["light", "normal", "strong"] as const;
export type Intensity = (typeof INTENSITIES)[number];
export const MAX_PHRASE = 300;

/** A phrase a cloned voice says while a full-screen scene is on. */
export type SceneNarration = {
  /** May have the tags in phraseTags, filled for each airing. */
  text: string;
  voiceId: string;
  mood: Mood;
  intensity: Intensity;
  /** Seconds into the scene. */
  at: number;
  /** Volume of the scene's sound while the voice speaks, 0..1. */
  duck: number;
  /** Another number gives another take of the same phrase. */
  seed: number;
};

export type NarratorVoice = {
  id: string;
  name: string;
  transcript: string;
  durationMs: number;
  createdAt: number;
};
export type Pronunciation = { written: string; spoken: string };
export type NarratorOverview = {
  state: "off" | "downloading" | "ready" | "error";
  percent: number;
  voices: NarratorVoice[];
  pronunciations: Pronunciation[];
};

export type SpeechRequest = Pick<
  SceneNarration,
  "text" | "voiceId" | "mood" | "intensity" | "seed"
> & { now: string; next: string; later: string; channel: string };
export type Speech = {
  id: string;
  text: string;
  status: "queued" | "working" | "done" | "error";
  progress: number;
  error?: string;
  durationMs?: number;
};

const enc = encodeURIComponent;
const send = <T>(path: string, method: string, body?: unknown) =>
  apiFetch<T>(`/onair/narrator${path}`, {
    method,
    body: body instanceof FormData || body === undefined ? body : JSON.stringify(body),
  });

export const narrator = {
  overview: () => apiFetch<NarratorOverview>("/onair/narrator"),
  addVoice: (name: string, transcript: string, file: File) => {
    const data = new FormData();
    data.append("name", name);
    data.append("transcript", transcript);
    data.append("file", file);
    return send<NarratorVoice>("/voices", "POST", data);
  },
  editVoice: (id: string, name: string, transcript: string) =>
    send<NarratorVoice>(`/voices/${enc(id)}`, "PUT", { name, transcript }),
  deleteVoice: (id: string) => send<void>(`/voices/${enc(id)}`, "DELETE"),
  voiceAudio: (id: string) => `/ether/api/onair/narrator/voices/${enc(id)}/audio`,
  savePronunciations: (list: Pronunciation[]) =>
    send<Pronunciation[]>("/pronunciations", "PUT", list),
  test: (request: SpeechRequest) => send<Speech>("/tests", "POST", request),
  testStatus: (id: string) => apiFetch<Speech>(`/onair/narrator/tests/${enc(id)}`),
  cancelTest: (id: string) => send<void>(`/tests/${enc(id)}`, "DELETE"),
  testAudio: (id: string) => `/ether/api/onair/narrator/tests/${enc(id)}/audio`,
};

/** Scenes drawn over a programme have no narrator: somebody else is speaking. */
export const canNarrate = (role: string) => role !== "bug" && role !== "lowerthird";

export const moodName = (mood: Mood) =>
  ({
    neutral: t("Neutral"),
    joy: t("Joy"),
    sad: t("Sadness"),
    ang: t("Anger"),
    fear: t("Fear"),
    surprise: t("Surprise"),
    disgust: t("Disgust"),
    awe: t("Admiration"),
    nostalgia: t("Nostalgia"),
    contempt: t("Contempt"),
    disapproval: t("Disapproval"),
    remorse: t("Remorse"),
    outrage: t("Outrage"),
    despair: t("Despair"),
  })[mood];
export const intensityName = (intensity: Intensity) =>
  ({ light: t("Subtle"), normal: t("Normal"), strong: t("Strong") })[intensity];

/** The names a phrase may have: the same tags, and the same words, as a text layer. */
export const phraseTags = (): [string, string][] => [
  ["{now.title}", t("Now playing")],
  ["{next.title}", t("Next programme")],
  ["{later.title}", t("Later programme")],
  ["{channel.name}", t("Channel name")],
];
/** Phrases saved with the narrator's first tags, where {now} was what starts after the scene. */
export const standardTags = (text: string) =>
  text
    .replaceAll("{now}", "{next.title}")
    .replaceAll("{next}", "{later.title}")
    .replaceAll("{channel}", "{channel.name}");

export const newNarration = (voiceId: string): SceneNarration => ({
  text: t("Up next, {next}. Then, {later}.", { next: "{next.title}", later: "{later.title}" }),
  voiceId,
  mood: "joy",
  intensity: "normal",
  at: 0.5,
  duck: 0.3,
  seed: 42,
});

/** The server's message, in the owner's language. */
export function narratorMessage(message: string) {
  switch (message) {
    case "Give the voice a name of up to 80 letters.":
      return t("Give the voice a name of up to 80 letters.");
    case "Write exactly what is said in the recording.":
      return t("Write exactly what is said in the recording.");
    case "This file has no sound that can be read.":
      return t("This file has no sound that can be read.");
    case "Use a recording of 3 to 30 seconds.":
      return t("Use a recording of 3 to 30 seconds.");
    case "The pronunciation list is too long.":
      return t("The pronunciation list is too long.");
    case "Choose a voice.":
      return t("Choose a voice.");
    case "Write what the narrator says.":
      return t("Write what the narrator says.");
    case "This phrase is too long.":
      return t("This phrase is too long.");
    case "The voice service isn't connected to this server yet.":
      return t("The voice service isn't connected to this server yet.");
    case "The voice service isn't answering.":
      return t("The voice service isn't answering.");
    case "The voice model is still downloading.":
      return t("The voice model is still downloading.");
    case "The voice's recording is missing.":
      return t("The voice's recording is missing.");
    case "The voice engine failed.":
    case "The voice engine made no sound.":
    case "The voice service stopped before the end.":
      return t("The voice could not be generated. Try again.");
    default:
      return message;
  }
}
export const narratorError = (e: unknown) => narratorMessage(errorMessage(e));
