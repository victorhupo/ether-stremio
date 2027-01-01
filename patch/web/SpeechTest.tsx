import { useEffect, useRef, useState } from "react";
import { Button, Progress } from "@braedonsaunders/appkit-ui";
import { Volume2, X } from "lucide-react";
import { t } from "../../../i18n";
import { narrator, narratorError, narratorMessage, type Speech, type SpeechRequest } from "./narrator";
import { useMediaURL } from "./useMediaURL";

const POLL_MS = 700;
/** How much faster a voice can speak before words get lost. */
const HURRIED = 1.5;

/** Silence that ends every phrase: it may go past its room. */
const TOLERANCE = 0.05;

/** Generates a phrase on the server, shows how far it is and plays it as on air. */
export function SpeechTest({
  request,
  room,
}: {
  request: SpeechRequest;
  /** Seconds that the voice has; a longer one speaks faster. */
  room?: number;
}) {
  const key = JSON.stringify(request);
  const [test, setTest] = useState<(Speech & { key: string }) | null>(null);
  const [starting, setStarting] = useState(false);
  const [error, setError] = useState("");
  // A result belongs to the phrase it was made for.
  const current = test?.key === key ? test : null;
  const id = current?.id ?? "";
  const running = current?.status === "queued" || current?.status === "working";
  const audio = useMediaURL(id ? narrator.testAudio(id) : "", current?.status === "done");
  useEffect(() => setError(""), [key]);
  useEffect(() => {
    if (!running) return;
    let live = true;
    let timer = 0;
    let finished = false;
    const poll = async () => {
      try {
        const next = await narrator.testStatus(id);
        if (!live) return;
        finished = next.status === "done" || next.status === "error";
        setTest((old) =>
          old?.id === id ? { ...old, ...next, text: next.text || old.text, key: old.key } : old,
        );
      } catch (e) {
        if (!live) return;
        finished = true;
        setTest(null);
        setError(narratorError(e));
      }
      if (!finished) timer = window.setTimeout(() => void poll(), POLL_MS);
    };
    timer = window.setTimeout(() => void poll(), POLL_MS);
    return () => {
      live = false;
      window.clearTimeout(timer);
      // Nobody is waiting for it any more.
      if (!finished) void narrator.cancelTest(id).catch(() => {});
    };
  }, [id, running]);
  const start = async () => {
    setError("");
    setStarting(true);
    try {
      setTest({ ...(await narrator.test(request)), key });
    } catch (e) {
      setError(narratorError(e));
    } finally {
      setStarting(false);
    }
  };
  const seconds = (current?.durationMs ?? 0) / 1000;
  const rate = room !== undefined && seconds > room + TOLERANCE ? seconds / room : 1;
  const player = useRef<HTMLAudioElement>(null);
  useEffect(() => {
    if (!player.current) return;
    // Browsers stop at 16 times; nobody understands a voice long before that.
    const speed = Math.min(16, rate);
    player.current.defaultPlaybackRate = speed;
    player.current.playbackRate = speed;
  }, [rate, audio]);
  const problem =
    error || (current?.status === "error" ? narratorMessage(current.error ?? "") : "");
  return (
    <div className="space-y-2">
      <div className="flex flex-wrap items-center gap-3">
        <Button
          size="sm"
          className="gap-2"
          disabled={starting || running || !request.voiceId || !request.text.trim()}
          onClick={() => void start()}
        >
          <Volume2 size={14} />
          {t("Test narration")}
        </Button>
        {running ? (
          <>
            <Progress
              value={current.progress}
              aria-label={t("Generating the voice")}
              className="h-1.5 min-w-16 flex-1"
            />
            <span role="status" className="text-xs tabular-nums text-fg-muted">
              {current.status === "queued"
                ? t("Waiting its turn")
                : t("Generating… {percent}%", { percent: current.progress })}
            </span>
            <Button
              size="sm"
              variant="ghost"
              aria-label={t("Cancel the test")}
              onClick={() => setTest(null)}
            >
              <X size={14} />
            </Button>
          </>
        ) : null}
      </div>
      {current ? <p className="text-xs text-fg-muted">{current.text}</p> : null}
      {current?.status === "done" && audio ? (
        <audio
          ref={player}
          controls
          autoPlay
          src={audio}
          aria-label={t("Generated voice")}
          className="h-9 w-full"
        />
      ) : null}
      {current?.status === "done" && seconds ? (
        rate > 1 ? (
          <p role="status" className="text-xs text-fg-muted">
            {t("{seconds} s of voice in {room} s: it speaks {rate} times faster.", {
              seconds: seconds.toFixed(1),
              room: room!.toFixed(1),
              rate: rate.toFixed(2),
            })}{" "}
            {rate > HURRIED ? t("It may be hard to understand.") : null}
          </p>
        ) : (
          <p className="text-xs text-fg-muted">
            {t("{seconds} s of voice", { seconds: seconds.toFixed(1) })}
          </p>
        )
      ) : null}
      {problem ? (
        <p role="alert" className="text-xs text-danger">
          {problem}
        </p>
      ) : null}
    </div>
  );
}
