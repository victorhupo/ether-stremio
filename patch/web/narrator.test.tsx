import { act, fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { Inspector } from "./editor/Inspector";
import { NarrationPanel } from "./editor/NarrationPanel";
import type { Speech } from "./narrator";
import type { Style, StyleScene } from "./studio-model";
import { NarratorVoices } from "../library/NarratorVoices";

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

function Editor({ start, onChange }: { start: StyleScene; onChange?(s: StyleScene): void }) {
  const [value, setValue] = useState(start);
  return (
    <NarrationPanel
      scene={value}
      slots={slots}
      duration={8}
      onChange={(next) => {
        setValue(next);
        onChange?.(next);
      }}
    />
  );
}

it("uses the same tags as a text layer, also for phrases saved before", async () => {
  const onChange = vi.fn<(s: StyleScene) => void>();
  const before = { ...narration(), text: "Now, {now}. Then, {next} on {channel}." };
  render(<Editor start={{ ...scene, narration: before }} onChange={onChange} />);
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

it("is offered only on full-screen scenes", async () => {
  for (const role of ["lowerthird", "bug"] as const) {
    const { container, unmount } = render(<Editor start={{ ...scene, role }} />);
    await wait();
    expect(container.textContent).toContain("only on full-screen scenes");
    expect(screen.queryByRole("button", { name: "Add narration" })).toBeNull();
    unmount();
  }
  expect(calls).toHaveLength(0);
});

it("is in the scene's settings", async () => {
  const onChange = vi.fn<(s: Style) => void>();
  const style = { id: "st", name: "Style", scenes: [scene], controls: [] } as unknown as Style;
  const view = { style, scene, onChange, bindings: { tokens: {}, slots } };
  render(<Inspector {...view} selected={[]} />);
  await wait();
  fireEvent.click(screen.getByRole("button", { name: "Add narration" }));
  expect(onChange.mock.lastCall![0].scenes[0]!.narration).toMatchObject({ voiceId: "v1" });
});

it("adds a phrase, tests it with progress and plays it", async () => {
  const onChange = vi.fn<(s: StyleScene) => void>();
  render(<Editor start={scene} onChange={onChange} />);
  await wait();
  fireEvent.click(screen.getByRole("button", { name: "Add narration" }));
  const added = onChange.mock.lastCall![0].narration!;
  expect(added).toMatchObject({
    text: "Up next, {next.title}. Then, {later.title}.",
    voiceId: "v1",
    mood: "joy",
  });

  fireEvent.change(screen.getByLabelText("Way of speaking"), { target: { value: "awe" } });
  fireEvent.click(screen.getByRole("button", { name: "Test narration" }));
  await wait();
  const asked = calls.find((c) => c.path === "/tests" && c.method === "POST")!;
  expect(asked.body).toMatchObject({
    text: "Up next, {next.title}. Then, {later.title}.",
    voiceId: "v1",
    mood: "awe",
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
  expect(screen.getByLabelText("Generated voice")).toHaveAttribute("src", "blob:voice");
  expect(calls.some((c) => c.method === "DELETE")).toBe(false);

  // Another phrase needs another test.
  fireEvent.click(screen.getByRole("button", { name: "Another take" }));
  expect(onChange.mock.lastCall![0].narration!.seed).not.toBe(added.seed);
  expect(screen.queryByLabelText("Generated voice")).toBeNull();
});

it("warns when the phrase doesn't fit the scene, and stops a test nobody waits for", async () => {
  render(<Editor start={{ ...scene, narration: narration() }} />);
  await wait();
  speech = { ...speech, status: "done", progress: 100, durationMs: 9100 };
  fireEvent.click(screen.getByRole("button", { name: "Test narration" }));
  await wait();
  expect(screen.getByRole("alert")).toHaveTextContent("9.1 s");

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

function narration() {
  return {
    ...{ text: "{next.title}", voiceId: "v1", mood: "joy", intensity: "normal" },
    ...{ at: 0.5, duck: 0.3, seed: 42 },
  } as NonNullable<StyleScene["narration"]>;
}
