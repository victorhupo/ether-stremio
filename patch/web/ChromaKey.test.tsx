import { fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ChromaKey } from "./ChromaKey";

const video = { assetDigest: "a", mode: "background", fit: "cover", start: 0 } as const;
const frames = ["data:image/png;base64,AA==", "data:image/png;base64,AB=="];

afterEach(() => vi.restoreAllMocks());

it("is offered in every scene whose video airs", () => {
  const view = (role: string, mode: "background" | "replace") =>
    render(
      <ChromaKey role={role} video={{ ...video, mode }} frames={[]} onChange={() => {}} />,
    );
  for (const role of ["ident", "upnext", "break", "lowerthird"]) {
    const { unmount } = view(role, "background");
    expect(screen.getByRole("switch")).not.toBeChecked();
    unmount();
  }
  for (const [role, mode] of [
    ["ident", "replace"],
    ["bug", "background"],
  ] as const) {
    const { unmount } = view(role, mode);
    expect(screen.queryByRole("switch")).toBeNull();
    unmount();
  }
});

it("takes the colour from the video and changes the strength", () => {
  const onChange = vi.fn();
  render(
    <ChromaKey
      role="ident"
      video={{ ...video, keyGreen: true }}
      frames={frames}
      onChange={onChange}
    />,
  );
  fireEvent.change(screen.getByRole("slider"), { target: { value: "80" } });
  expect(onChange).toHaveBeenLastCalledWith({ keyStrength: 80 });

  fireEvent.click(screen.getByRole("button", { name: "Eyedropper" }));
  const [picture] = screen.getAllByRole("img", { name: "Video picture 1" });
  Object.defineProperties(picture, { naturalWidth: { value: 40 }, naturalHeight: { value: 20 } });
  vi.spyOn(picture!, "getBoundingClientRect").mockReturnValue({
    ...{ left: 100, top: 50, width: 200, height: 100 },
  } as DOMRect);
  // Blue on the right half, red on the left.
  const data = new Uint8ClampedArray(40 * 20 * 4).fill(255);
  for (let i = 0; i < 40 * 20; i++) data.set(i % 40 < 20 ? [255, 0, 0] : [0, 71, 187], 4 * i);
  vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue({
    drawImage: () => {},
    getImageData: () => ({ data, width: 40, height: 20 }),
  } as unknown as CanvasRenderingContext2D);
  fireEvent.click(picture!, { clientX: 260, clientY: 90 });
  expect(onChange).toHaveBeenLastCalledWith({ keyColor: "#0047bb" });
  expect(screen.queryByRole("img", { name: "Video picture 1" })).toBeNull();
});

it("says that a transparent video needs no colour removed", () => {
  const note = "A WebM video with transparency doesn't need this.";
  const shown = (role: string, layer: boolean, keyGreen?: boolean) => {
    const { unmount } = render(
      <ChromaKey
        role={role}
        video={{ keyGreen }}
        frames={[]}
        onChange={() => {}}
        layer={layer}
      />,
    );
    const found = !!screen.queryByText(note);
    unmount();
    return found;
  };
  expect(shown("upnext", true)).toBe(true);
  expect(shown("lowerthird", false)).toBe(true);
  expect(shown("upnext", true, true)).toBe(false);
  // Behind a full-screen scene, the video hides what it is over.
  expect(shown("upnext", false)).toBe(false);
});
