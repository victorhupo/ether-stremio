import { act, fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { InsertBar } from "./editor/InsertBar";
import { Inspector } from "./editor/Inspector";
import { NarrationPanel } from "./editor/NarrationPanel";
import type { Speech } from "./narrator";
import { unseen, type Layer } from "./scene-renderer";
import type { Style, StyleScene } from "./studio-model";
import { NarratorVoices } from "../library/NarratorVoices";

vi.mock("../library/LibraryPicker", () => ({ LibraryPicker: () => null }));

const voice = { id: "v1", name: "My voice", transcript: "Hello.", durationMs: 7000, createdAt: 1 };
const scene = {
  id: "s",
  role: "upnext",
  name: "Next",
  enabled: true,
  weight: 1,
  document: { v: 1, moment: "upnext", duration: 8, poster: 1, layers: [] },
  sounds: [],
} as unknown as StyleScene;
const slots = {
  "now.title": "Lizzie",
  "next.title": "Grachi",
  "later.title": "Kim Possible",
  "channel.name": "Disney",
};

let calls: { path: string; method: string; body?: Record<string, unknown> }[] = [];
let state = "ready";
let speech: Speech;

beforeEach(() => {
  vi.useFakeTimers();
  calls = [];
  state = "ready";
  speech = { id: "abc", text: "Now, Grachi.", status: "queued", progress: 0 };
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const path = String(input).replace("/ether/api/onair/narrator", "");
      const method = init?.method ?? "GET";
      const body = typeof init?.body === "string" ? JSON.parse(init.body) : undefined;
      if (path.startsWith("/ether/")) return Response.json([]);
      calls.push({ path, method, body });
      // The test page's Blob is not the one Response reads.
      if (path.endsWith("/audio")) return { ok: true, blob: async () => new Blob(["RIFF"]) };
      if (method === "DELETE") return new Response(null, { status: 204 });
      if (path.startsWith("/tests")) return Response.json(speech);
      if (path === "/pronunciations") return Response.json(body);
      return Response.json({ state, percent: 37, voices: [voice], pronunciations: [] });
    }),
  );
  URL.createObjectURL = vi.fn(() => "blob:voice");
  URL.revokeObjectURL = vi.fn();
});
afterEach(() => {
  vi.useRealTimers();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

// The timers are fake, but reading an answer's body takes real time.
const realTimeout = globalThis.setTimeout;
const wait = (ms = 0) =>
  act(async () => {
    await vi.advanceTimersByTimeAsync(ms);
    await new Promise((done) => realTimeout(done, 30));
  });

const narration = {
  ...{ text: "{next.title}", voiceId: "v1", mood: "joy", intensity: "normal" },
  ...{ duck: 0.3, seed: 42 },
} as NonNullable<Layer["narration"]>;
const layer: Layer = { id: "n", type: "narration", name: "Voice", start: 1, end: 4, narration };

function Editor({
  start = layer,
  role = "upnext",
  onChange,
}: {
  start?: Layer;
  role?: string;
  onChange?(l: Layer): void;
}) {
  const [value, setValue] = useState(start);
  return (
    <NarrationPanel
      layer={value}
      role={role}
      slots={slots}
      duration={8}
      onChange={(patch) => {
        const next = { ...value, ...patch };
        setValue(next);
        onChange?.(next);
      }}
    />
  );
}

it("is inserted from the live data, one layer for each narration", async () => {
  let current = scene;
  const onSelect = vi.fn<(ids: string[]) => void>();
  const bar = (role: string) => (
    <InsertBar
      scene={{ ...current, role } as StyleScene}
      onChange={(next) => {
        current = next;
      }}
      onSelect={onSelect}
    />
  );
  const { rerender, unmount } = render(bar("upnext"));
  const pick = async (name: string) => {
    fireEvent.click(screen.getByRole("button", { name: "Live data" }));
    fireEvent.click(screen.getByText(name));
    await wait();
    rerender(bar("upnext"));
  };
  await pick("Narration of the next programme");
  const first = current.document.layers[0]!;
  expect(first).toMatchObject({ type: "narration", start: 0, end: 5 });
  expect(first.narration).toMatchObject({ text: "{next.title}", voiceId: "v1", mood: "joy" });
  expect(onSelect).toHaveBeenLastCalledWith([first.id]);

  // The next ones go after it, in the same voice.
  current.document.layers[0] = { ...first, narration: { ...first.narration!, mood: "awe" } };
  await pick("Narration of the later programme");
  const second = current.document.layers[1]!;
  expect(second).toMatchObject({ type: "narration", start: 5, end: 8 });
  expect(second.narration).toMatchObject({ text: "{later.title}", voiceId: "v1", mood: "awe" });
  await pick("Narration of the current programme");
  await pick("Narration with your own phrase");
  const phrases = current.document.layers.map((l) => l.narration?.text);
  expect(phrases).toEqual(["{next.title}", "{later.title}", "{now.title}", ""]);
  expect(new Set(current.document.layers.map((l) => l.id)).size).toBe(4);
  // It is heard, not seen.
  expect(unseen(second, 6)).toBe(true);
  unmount();
  render(bar("lowerthird"));
  fireEvent.click(screen.getByRole("button", { name: "Live data" }));
  expect(screen.queryByText("Narration of the next programme")).toBeNull();
});

it("uses the same tags as a text layer, also for phrases saved before", async () => {
  const onChange = vi.fn<(l: Layer) => void>();
  const before = { ...narration, text: "Now, {now}. Then, {next} on {channel}." };
  render(<Editor start={{ ...layer, narration: before }} onChange={onChange} />);
  await wait();
  const phrase = screen.getByLabelText<HTMLTextAreaElement>("What the narrator says");
  const same = "Now, {next.title}. Then, {later.title} on {channel.name}.";
  expect(phrase.value).toBe(same);
  phrase.setSelectionRange(0, 0);
  for (const name of ["Now playing", "Next programme", "Later programme", "Channel name"])
    fireEvent.click(screen.getByRole("button", { name }));
  const saved = onChange.mock.lastCall![0].narration!.text;
  for (const tag of ["{now.title}", "{next.title}", "{later.title}", "{channel.name}"])
    expect(saved.split(tag).length).toBe(same.split(tag).length + 1);
});

it("has its settings where a selected layer has them", async () => {
  const onChange = vi.fn<(s: Style) => void>();
  const shown = { ...scene, document: { ...scene.document, layers: [layer] } };
  const style = { id: "st", name: "Style", scenes: [shown], controls: [] } as unknown as Style;
  const view = { style, scene: shown, onChange, bindings: { tokens: {}, slots } };
  render(<Inspector {...view} selected={["n"]} />);
  await wait();
  expect(screen.getByText("Voice", { selector: ".truncate" })).toBeInTheDocument();
  fireEvent.change(screen.getByLabelText("Way of speaking"), { target: { value: "awe" } });
  const saved = onChange.mock.lastCall![0].scenes[0]!.document.layers[0]!;
  expect(saved).toEqual({ ...layer, narration: { ...narration, mood: "awe" } });
});

it("moves and resizes its block in the timeline", async () => {
  const onChange = vi.fn<(l: Layer) => void>();
  render(<Editor onChange={onChange} />);
  await wait();
  const type = (label: string, value: string) => {
    const field = screen.getByLabelText(label);
    fireEvent.change(field, { target: { value } });
    fireEvent.blur(field);
  };
  type("Starts at (seconds)", "2.5");
  expect(onChange.mock.lastCall![0]).toMatchObject({ start: 2.5, end: 5.5 });
  type("Length (seconds)", "1.2");
  expect(onChange.mock.lastCall![0]).toMatchObject({ start: 2.5, end: 3.7 });
});

it("tests the phrase with progress and plays it", async () => {
  const onChange = vi.fn<(l: Layer) => void>();
  render(<Editor start={{ ...layer, end: 7 }} onChange={onChange} />);
  await wait();
  fireEvent.click(screen.getByRole("button", { name: "Test narration" }));
  await wait();
  const asked = calls.find((c) => c.path === "/tests" && c.method === "POST")!;
  expect(asked.body).toMatchObject({
    text: "{next.title}",
    voiceId: "v1",
    mood: "joy",
    now: "Lizzie",
    next: "Grachi",
    later: "Kim Possible",
    channel: "Disney",
  });
  expect(screen.getByRole("status")).toHaveTextContent("Waiting its turn");

  speech = { ...speech, status: "working", progress: 63 };
  await wait(800);
  expect(screen.getByRole("status")).toHaveTextContent("63%");
  expect(screen.getByRole("button", { name: "Test narration" })).toBeDisabled();

  speech = { ...speech, status: "done", progress: 100, durationMs: 5800 };
  await wait(800);
  await wait();
  expect(screen.getByText("5.8 s of voice")).toBeInTheDocument();
  expect(calls.at(-1)!.path).toBe("/tests/abc/audio");
  expect(URL.createObjectURL).toHaveBeenCalled();
  const player = screen.getByLabelText<HTMLAudioElement>("Generated voice");
  expect(player).toHaveAttribute("src", "blob:voice");
  expect(player.playbackRate).toBe(1);
  expect(calls.some((c) => c.method === "DELETE")).toBe(false);

  // Another phrase needs another test.
  fireEvent.click(screen.getByRole("button", { name: "Another take" }));
  expect(onChange.mock.lastCall![0].narration!.seed).not.toBe(narration.seed);
  expect(screen.queryByLabelText("Generated voice")).toBeNull();
});

it("plays a long phrase as fast as its block needs, and can be cancelled", async () => {
  render(<Editor />);
  await wait();
  speech = { ...speech, status: "done", progress: 100, durationMs: 3750 };
  fireEvent.click(screen.getByRole("button", { name: "Test narration" }));
  await wait();
  await wait();
  expect(screen.getByRole("status")).toHaveTextContent("3.8 s of voice in 3.0 s");
  expect(screen.getByRole("status")).toHaveTextContent("1.25 times faster");
  const player = screen.getByLabelText<HTMLAudioElement>("Generated voice");
  expect(player.playbackRate).toBe(1.25);
  // The same voice serves a block of another size.
  const room = screen.getByLabelText("Length (seconds)");
  fireEvent.change(room, { target: { value: "1.5" } });
  fireEvent.blur(room);
  expect(screen.getByRole("status")).toHaveTextContent("hard to understand");
  expect(screen.getByLabelText<HTMLAudioElement>("Generated voice").playbackRate).toBe(2.5);
  expect(calls.filter((c) => c.method === "POST")).toHaveLength(1);

  speech = { id: "def", text: "", status: "working", progress: 10 };
  fireEvent.click(screen.getByRole("button", { name: "Another take" }));
  fireEvent.click(screen.getByRole("button", { name: "Test narration" }));
  await wait(800);
  fireEvent.click(screen.getByRole("button", { name: "Cancel the test" }));
  await wait();
  expect(calls.at(-1)).toMatchObject({ path: "/tests/def", method: "DELETE" });
  expect(screen.queryByRole("status")).toBeNull();
});

it("shows the voices, the model's download and the pronunciations", async () => {
  state = "downloading";
  render(<NarratorVoices />);
  await wait();
  expect(screen.getByRole("status")).toHaveTextContent("37%");
  state = "ready";
  await wait(3100);
  expect(screen.queryByRole("status")).toBeNull();
  expect(screen.getByDisplayValue("My voice")).toBeInTheDocument();

  fireEvent.click(screen.getByRole("button", { name: "Add" }));
  fireEvent.change(screen.getByLabelText("Written as"), { target: { value: "Kim" } });
  fireEvent.change(screen.getByLabelText("Spoken as"), { target: { value: "Quim" } });
  fireEvent.click(screen.getByRole("button", { name: "Save" }));
  await wait();
  expect(calls.at(-1)).toMatchObject({
    path: "/pronunciations",
    method: "PUT",
    body: [{ written: "Kim", spoken: "Quim" }],
  });
});
