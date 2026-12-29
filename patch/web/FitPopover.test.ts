import { expect, it } from "vitest";
import { fitShift } from "./FitPopover";

it.each([
  ["fits", 100, 224, 1280, 0],
  ["left edge", -150, 224, 1280, 158],
  ["right edge", 1200, 224, 1280, -152],
  ["bottom edge", 700, 200, 720, -188],
  ["wider than the window", 10, 400, 300, -2],
])("%s", (_name, start, size, room, shift) => {
  expect(fitShift(start, size, room)).toBe(shift);
});
