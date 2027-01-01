import { fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { Inspector } from "./editor/Inspector";
import type { Style } from "./studio-model";

const start = {
  ...{ id: "st", name: "Style", controls: [], roles: { upnext: { duration: 8 } } },
  scenes: [
    {
      ...{ id: "s", role: "upnext", name: "Next", enabled: true, weight: 1, sounds: [] },
      document: { v: 1, moment: "upnext", duration: 8, poster: 1, layers: [] },
    },
  ],
} as unknown as Style;

beforeEach(() => vi.stubGlobal("fetch", vi.fn(async () => Response.json([]))));
afterEach(() => vi.unstubAllGlobals());

function Editor() {
  const [style, setStyle] = useState(start);
  const view = { style, scene: style.scenes[0]!, bindings: { tokens: {}, slots: {} } };
  return (
    <>
      <Inspector {...view} selected={[]} onChange={setStyle} />
      <output>{`${style.roles.upnext!.duration}/${view.scene.document.duration}`}</output>
    </>
  );
}

it("gives a scene any whole number of seconds from 4 to 30", () => {
  const { container } = render(<Editor />);
  const length = () => container.querySelector("output")!.textContent;
  const field = screen.getByLabelText("Scene duration in seconds");
  const type = (value: string) => fireEvent.change(field, { target: { value } });
  // "1" on the way to "10" changes nothing.
  type("1");
  expect(length()).toBe("8/8");
  type("10");
  expect(length()).toBe("10/10");
  fireEvent.click(screen.getByRole("button", { name: "Lengthen scene" }));
  expect(length()).toBe("11/11");
  fireEvent.click(screen.getByRole("button", { name: "Shorten scene" }));
  fireEvent.click(screen.getByRole("button", { name: "Shorten scene" }));
  expect(length()).toBe("9/9");
  for (const wrong of ["3", "31", "9.5"]) {
    type(wrong);
    expect(length()).toBe("9/9");
  }
  type("30");
  expect(screen.getByRole("button", { name: "Lengthen scene" })).toBeDisabled();
  type("4");
  expect(screen.getByRole("button", { name: "Shorten scene" })).toBeDisabled();
});
