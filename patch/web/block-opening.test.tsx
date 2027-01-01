import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { expect, it, vi } from "vitest";
import type { Block, Channel } from "./model";
import { ProgrammingEditor } from "./ProgrammingEditor";
import { TIMELINE_KINDS, kindLabel } from "./schedule-layout";

const first = "a".repeat(64);
const second = "b".repeat(64);
vi.mock("../../lib/api", async (original) => ({
  ...(await original<object>()),
  apiFetch: vi.fn(async (path: string) =>
    path === "/onair/assets"
      ? [
          { digest: "a".repeat(64), name: "Morning", kind: "video", durationMs: 30000 },
          { digest: "b".repeat(64), name: "Night", kind: "video", durationMs: 9400 },
          { digest: "c".repeat(64), name: "Logo", kind: "image" },
          { digest: "d".repeat(64), name: "Coming", kind: "video", status: "downloading" },
        ].map((a) => ({ size: 1, usedBy: [], ...a }))
      : [],
  ),
}));

function edit(
  block: Partial<Block>,
  editRequest: { blockId?: string; pinId?: string } = { blockId: "b1" },
) {
  const channel: Channel = {
    id: "c1",
    number: "1",
    name: "Kids",
    kind: "virtual",
    enabled: true,
    favorite: false,
    epoch: "2026-01-01",
    seed: 1,
    shuffle: false,
    items: [],
    blocks: [
      {
        id: "b1",
        name: "Morning",
        start: 480,
        end: 540,
        items: [],
        shuffle: false,
        sources: [{ kind: "movies", pool: 40 }],
        ...block,
      },
    ],
    pins: [{ id: "p1", name: "Special", start: 600, end: 660, sources: [], items: [] }],
  };
  const onChange = vi.fn<(patch: Partial<Channel>) => void>();
  render(
    <MemoryRouter>
      <ProgrammingEditor
        channel={channel}
        onChange={onChange}
        collections={[]}
        editRequest={editRequest}
      />
    </MemoryRouter>,
  );
  return () => {
    fireEvent.click(screen.getByRole("button", { name: "Apply" }));
    return onChange.mock.calls.at(-1)![0].blocks![0]!.opening;
  };
}

/** Opens the list once the Library has answered. AppKit's select is a button. */
async function openList() {
  await waitFor(() => expect(document.querySelector(`option[value="${second}"]`)).not.toBeNull());
  const select = screen.getByRole("button", { name: "Block opening" });
  fireEvent.click(select);
  await screen.findByRole("option", { name: "Morning (0:30)" });
  return select;
}

it("chooses a Library video as the block's opening", async () => {
  const apply = edit({});
  expect(await openList()).toHaveTextContent("None");
  expect(screen.queryByRole("option", { name: /Logo|Coming/ })).toBeNull();
  fireEvent.click(screen.getByRole("option", { name: "Night (0:09)" }));
  expect(apply()).toEqual({ digest: second });
});

it("keeps and removes the block's opening", async () => {
  const apply = edit({ opening: { digest: first, durationMs: 30000 } });
  expect(await openList()).toHaveTextContent("Morning (0:30)");
  expect(screen.queryByRole("option", { name: "Chosen video" })).toBeNull();
  fireEvent.click(screen.getByRole("option", { name: "None" }));
  expect(apply()).toBeUndefined();
});

it("has no opening for a pinned slot", async () => {
  edit({}, { pinId: "p1" });
  expect(await screen.findByRole("button", { name: "Apply" })).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Block opening" })).toBeNull();
});

it("shows the opening in the timeline", () => {
  expect(TIMELINE_KINDS).toContain("opening");
  expect(kindLabel("opening")).toBe("Block opening");
});
