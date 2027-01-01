import { useEffect, useState, type ReactNode } from "react";
import { Button, Input, Progress, Textarea, confirmDialog } from "@braedonsaunders/appkit-ui";
import { Plus, Trash2 } from "lucide-react";
import { t } from "../../../i18n";
import {
  narrator,
  narratorError,
  type Intensity,
  type Mood,
  type NarratorOverview,
  type NarratorVoice,
  type Pronunciation,
} from "../onair/narrator";
import { MoodFields } from "../onair/editor/NarrationPanel";
import { SpeechTest } from "../onair/SpeechTest";
import { useMediaURL } from "../onair/useMediaURL";

const card = "space-y-4 rounded-lg border border-border bg-surface p-4";

/** The library's voices: recordings the narrator of a scene is cloned from. */
export function NarratorVoices({ toolbarActions }: { toolbarActions?: ReactNode }) {
  const [overview, setOverview] = useState<NarratorOverview | null>(null);
  const [error, setError] = useState("");
  const [adding, setAdding] = useState(false);
  const reload = async () => {
    try {
      setOverview(await narrator.overview());
      setError("");
    } catch (e) {
      setError(narratorError(e));
    }
  };
  useEffect(() => {
    void reload();
  }, []);
  const state = overview?.state;
  useEffect(() => {
    if (state !== "downloading" && state !== "error") return;
    const timer = setInterval(() => void reload(), 3000);
    return () => clearInterval(timer);
  }, [state]);
  return (
    <section className="space-y-5">
      <div className="flex flex-wrap items-center gap-2.5">
        <h2 className="min-w-0 flex-1 text-xl font-semibold">{t("Narrator")}</h2>
        <Button size="sm" className="gap-2" onClick={() => setAdding(true)}>
          <Plus size={14} />
          {t("New voice")}
        </Button>
        {toolbarActions}
      </div>
      <p className="max-w-3xl text-sm text-fg-muted">
        {t(
          "A voice cloned from a short recording, to announce the programmes on the full-screen scenes. Use it in Design, in the scene's settings.",
        )}
      </p>
      {error ? (
        <p role="alert" className="text-sm text-danger">
          {error}
        </p>
      ) : null}
      {state === "off" ? (
        <p role="alert" className="text-sm">
          {t("The voice service isn't connected to this server yet.")}
        </p>
      ) : null}
      {state === "error" ? (
        <p role="alert" className="text-sm">
          {t("The voice service isn't answering.")}
        </p>
      ) : null}
      {state === "downloading" ? (
        <div className={card}>
          <Progress value={overview?.percent ?? 0} aria-label={t("Downloading the voice model")} />
          <p role="status" className="text-sm text-fg-muted">
            {t("Downloading the voice model… {percent}%", { percent: overview?.percent ?? 0 })}
          </p>
        </div>
      ) : null}
      {adding ? (
        <NewVoice
          onCancel={() => setAdding(false)}
          onAdded={() => {
            setAdding(false);
            void reload();
          }}
        />
      ) : null}
      {overview && !overview.voices.length && !adding ? (
        <p className="text-sm text-fg-muted">{t("No voices yet.")}</p>
      ) : null}
      {overview?.voices.map((voice) => (
        <VoiceCard key={voice.id} voice={voice} onChanged={reload} />
      ))}
      {overview ? <Pronunciations saved={overview.pronunciations} /> : null}
    </section>
  );
}

function NewVoice({ onAdded, onCancel }: { onAdded(): void; onCancel(): void }) {
  const [name, setName] = useState(""),
    [transcript, setTranscript] = useState(""),
    [file, setFile] = useState<File | null>(null),
    [busy, setBusy] = useState(false),
    [error, setError] = useState("");
  const save = async () => {
    if (!file) return;
    setBusy(true);
    setError("");
    try {
      await narrator.addVoice(name, transcript, file);
      onAdded();
    } catch (e) {
      setError(narratorError(e));
      setBusy(false);
    }
  };
  return (
    <form
      aria-label={t("New voice")}
      className={card}
      onSubmit={(e) => {
        e.preventDefault();
        void save();
      }}
    >
      <label className="block space-y-1 text-sm">
        <span>{t("Name")}</span>
        <Input value={name} maxLength={80} onChange={(e) => setName(e.target.value)} />
      </label>
      <label className="block space-y-1 text-sm">
        <span>{t("Voice recording")}</span>
        <Input
          type="file"
          accept="audio/*,video/*"
          onChange={(e) => setFile(e.target.files?.[0] ?? null)}
        />
        <span className="block text-xs text-fg-muted">
          {t(
            "From 6 to 12 seconds of one person speaking, without music or noise. The narrator copies the pace of the recording too.",
          )}
        </span>
      </label>
      <label className="block space-y-1 text-sm">
        <span>{t("What is said in the recording")}</span>
        <Textarea
          rows={3}
          className="w-full"
          value={transcript}
          maxLength={1000}
          onChange={(e) => setTranscript(e.target.value)}
        />
        <span className="block text-xs text-fg-muted">
          {t("Word for word. A wrong transcript makes the voice stumble.")}
        </span>
      </label>
      <p className="text-xs text-fg-muted">
        {t("Use only your own voice, or the voice of somebody who agreed to it.")}
      </p>
      {error ? (
        <p role="alert" className="text-sm text-danger">
          {error}
        </p>
      ) : null}
      <div className="flex gap-2">
        <Button type="submit" disabled={busy || !file || !name.trim() || !transcript.trim()}>
          {t("Save voice")}
        </Button>
        <Button type="button" variant="outline" disabled={busy} onClick={onCancel}>
          {t("Cancel")}
        </Button>
      </div>
    </form>
  );
}

function VoiceCard({ voice, onChanged }: { voice: NarratorVoice; onChanged(): Promise<void> }) {
  const [name, setName] = useState(voice.name),
    [transcript, setTranscript] = useState(voice.transcript),
    [phrase, setPhrase] = useState(""),
    [how, setHow] = useState<{ mood: Mood; intensity: Intensity }>({
      mood: "joy",
      intensity: "normal",
    }),
    [busy, setBusy] = useState(false),
    [error, setError] = useState("");
  const recording = useMediaURL(narrator.voiceAudio(voice.id));
  const words = (text: string) => text.trim().split(/\s+/).join(" ");
  const changed = words(name) !== voice.name || words(transcript) !== voice.transcript;
  const run = async (action: () => Promise<unknown>) => {
    setBusy(true);
    setError("");
    try {
      await action();
      await onChanged();
    } catch (e) {
      setError(narratorError(e));
    } finally {
      setBusy(false);
    }
  };
  const remove = async () => {
    if (
      await confirmDialog({
        title: t("Delete this voice?"),
        message: t("The scenes that use it will air without a narrator."),
        confirmLabel: t("Delete"),
        tone: "danger",
      })
    )
      await run(() => narrator.deleteVoice(voice.id));
  };
  return (
    <section aria-label={voice.name} className={card}>
      <div className="flex items-end gap-2">
        <label className="flex-1 space-y-1 text-sm">
          <span>{t("Name")}</span>
          <Input value={name} maxLength={80} onChange={(e) => setName(e.target.value)} />
        </label>
        <Button
          variant="ghost"
          aria-label={t("Delete voice")}
          disabled={busy}
          onClick={() => void remove()}
        >
          <Trash2 size={15} />
        </Button>
      </div>
      <audio
        controls
        preload="metadata"
        src={recording || undefined}
        aria-label={t("Voice recording")}
        className="h-9 w-full"
      />
      <label className="block space-y-1 text-sm">
        <span>{t("What is said in the recording")}</span>
        <Textarea
          rows={2}
          className="w-full"
          value={transcript}
          maxLength={1000}
          onChange={(e) => setTranscript(e.target.value)}
        />
      </label>
      {changed ? (
        <Button
          size="sm"
          disabled={busy || !name.trim() || !transcript.trim()}
          onClick={() => void run(() => narrator.editVoice(voice.id, name, transcript))}
        >
          {t("Save")}
        </Button>
      ) : null}
      <div className="grid gap-3 border-t border-border pt-4 sm:grid-cols-[1fr_10rem_8rem]">
        <label className="space-y-1 text-xs">
          <span>{t("Phrase to test")}</span>
          <Input value={phrase} maxLength={300} onChange={(e) => setPhrase(e.target.value)} />
        </label>
        <MoodFields {...how} onChange={(change) => setHow({ ...how, ...change })} />
      </div>
      <SpeechTest
        request={{
          text: phrase,
          voiceId: voice.id,
          ...how,
          seed: 42,
          now: "",
          next: "",
          later: "",
          channel: "",
        }}
      />
      {error ? (
        <p role="alert" className="text-sm text-danger">
          {error}
        </p>
      ) : null}
    </section>
  );
}

function Pronunciations({ saved }: { saved: Pronunciation[] }) {
  const [list, setList] = useState<Pronunciation[]>(saved),
    [kept, setKept] = useState(saved),
    [busy, setBusy] = useState(false),
    [error, setError] = useState("");
  const edit = (i: number, change: Partial<Pronunciation>) =>
    setList(list.map((p, at) => (at === i ? { ...p, ...change } : p)));
  const save = async () => {
    setBusy(true);
    setError("");
    try {
      const next = await narrator.savePronunciations(list);
      setList(next);
      setKept(next);
    } catch (e) {
      setError(narratorError(e));
    } finally {
      setBusy(false);
    }
  };
  return (
    <section aria-label={t("Pronunciation")} className={card}>
      <div>
        <h3 className="font-semibold">{t("Pronunciation")}</h3>
        <p className="text-sm text-fg-muted">
          {t("For a name the voice reads wrong, write it the way it sounds.")}
        </p>
      </div>
      {list.map((p, i) => (
        <div key={i} className="flex items-center gap-2">
          <Input
            aria-label={t("Written as")}
            placeholder={t("Written as")}
            value={p.written}
            onChange={(e) => edit(i, { written: e.target.value })}
          />
          <Input
            aria-label={t("Spoken as")}
            placeholder={t("Spoken as")}
            value={p.spoken}
            onChange={(e) => edit(i, { spoken: e.target.value })}
          />
          <Button
            variant="ghost"
            aria-label={t("Remove")}
            onClick={() => setList(list.filter((_, at) => at !== i))}
          >
            <Trash2 size={14} />
          </Button>
        </div>
      ))}
      <div className="flex gap-2">
        <Button
          size="sm"
          variant="outline"
          onClick={() => setList([...list, { written: "", spoken: "" }])}
        >
          {t("Add")}
        </Button>
        <Button
          size="sm"
          disabled={busy || JSON.stringify(list) === JSON.stringify(kept)}
          onClick={() => void save()}
        >
          {t("Save")}
        </Button>
      </div>
      {error ? (
        <p role="alert" className="text-sm text-danger">
          {error}
        </p>
      ) : null}
    </section>
  );
}
