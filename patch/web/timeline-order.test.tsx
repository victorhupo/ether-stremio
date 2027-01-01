import { render, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import type { StyleScene } from "../studio-model";
import { Timeline } from "./Timeline";

vi.mock("../../library/LibraryPicker", () => ({ LibraryPicker: () => null }));

it("lists the layers as the list of layers does, the one in front first", () => {
  const layer = (name: string) => ({ id: name, name, type: "rect" });
  const scene = {
    ...{ id: "s", role: "upnext", name: "Next", enabled: true, weight: 1, sounds: [] },
    document: {
      ...{ v: 1, moment: "upnext", duration: 8, poster: 1 },
      layers: [layer("Backdrop"), layer("Film"), layer("Words")],
    },
  } as unknown as StyleScene;
  render(
    <Timeline
      {...{ scene, duration: 8, time: 0, playing: false, selected: [] }}
      previewMix={{ muted: [], solo: "" }}
      onPreviewMixChange={() => {}}
      onTime={() => {}}
      onSelect={() => {}}
      onChange={() => {}}
    />,
  );
  const names = screen.getAllByText(/^(Backdrop|Film|Words)$/).map((row) => row.textContent);
  expect(names).toEqual(["Words", "Film", "Backdrop"]);
  expect(scene.document.layers.map((l) => l.id)).toEqual(["Backdrop", "Film", "Words"]);
});
