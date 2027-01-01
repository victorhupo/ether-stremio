import { expect, it } from "vitest";
import { measureText, type Layer } from "./scene-renderer";
import { fitTextBox, typedLines } from "./text-box";
import { alignTextBlock, fromTextBlock, toTextBlock } from "./editor/text-block";

const none = { tokens: {}, slots: {} };

// The same cases are in stremio_text_box_test.go: the editor and the channel must agree.
it.each([
  ["Up next", 200, 20, 0, 1, ["Up next"]],
  ["Up next", 700, 60, 0, 3, ["Up next"]],
  ["The Suite Life", 70, 40, 0, 0.5, ["The Suite Life"]],
  ["The Suite Life", 100, 43, 2, 0.99, ["The Suite", "Life"]],
  ["The Suite Life", 700, 40, 2, 2, ["The Suite Life"]],
  ["Extraordinary", 65, 43, 3, 0.5, ["Extraordinary"]],
  ["Now\nNext", 200, 43, 0, 1, ["Now", "Next"]],
  ["", 200, 20, 0, 1, [""]],
] as const)("fits %j in %i×%i", (text, w, h, maxLines, ratio, lines) => {
  const fitted = fitTextBox(text, w, h, 20, 0, maxLines, (s) => [...s].length * 10);
  expect(Math.abs(fitted.ratio - ratio)).toBeLessThan(0.011);
  expect(fitted.lines).toEqual(lines);
});

it("types a text line by line", () => {
  expect(typedLines(["The Suite", "Life"], 12)).toEqual(["The Suite", "Li"]);
});

// Letters half as wide as their size.
const context = () => {
  const c = {
    font: "",
    measureText: (s: string) => ({
      width: ([...s].length * Number(/ ([\d.]+)px/.exec(c.font)![1])) / 2,
      actualBoundingBoxAscent: 0,
      actualBoundingBoxDescent: 0,
    }),
  };
  return c as unknown as CanvasRenderingContext2D;
};
const measured = (l: Layer) => measureText(context(), l, none, 0);

it("keeps a box the same for any text", () => {
  const block: Layer = { id: "a", type: "text", fit: "box", w: 400, h: 60, size: 60 };
  for (const text of ["Zack", "Zack & Cody: Gêmeos em Ação e mais um nome bem comprido"]) {
    const m = measured({ ...block, text });
    expect([m.x, m.y, m.w, m.h]).toEqual([0, 0, 400, 60]);
    expect(Math.max(...m.widths)).toBeLessThanOrEqual(400.001);
    expect(m.lines).toEqual([text]);
  }
  expect(measured({ ...block, text: "Zack" }).size).toBe(60);
});

it("turns a stretched text into a box and back", () => {
  const text: Layer = {
    ...{ id: "a", type: "text", text: "Zack", size: 50 },
    ...{ x: 100, y: 200, scaleX: 3, scaleY: 2 },
  };
  const block = { ...text, ...toTextBlock(text, measured(text), none, 0) };
  expect(block).toMatchObject({ x: 100, y: 120, w: 300, h: 100, size: 100, scaleX: 1, scaleY: 1 });
  expect(measured(block)).toMatchObject({ lines: ["Zack"], size: 100, base: 80 });
  const plain = { ...block, ...fromTextBlock(block, "wrap", measured(block), none, 0) };
  expect(plain).toMatchObject({ x: 100, y: 200, maxWidth: 300, fit: "wrap" });
});

it("moves every step of an animated text", () => {
  const y = (from: number, to: number): Layer["y"] => ({
    keys: [
      [0, from],
      [1, to, "out"],
    ],
  });
  const text: Layer = { id: "a", type: "text", text: "Zack", size: 50, x: 0, y: y(300, 200) };
  expect(toTextBlock(text, measured(text), none, 0).y).toEqual(y(260, 160));
});

it("aligns the text without moving the box", () => {
  const block: Layer = { id: "a", type: "text", text: "Zack", fit: "box", x: 100, w: 400, h: 60 };
  const right = { ...block, ...alignTextBlock(block, "right", none, 0) };
  expect(right).toMatchObject({ x: 500, align: "right" });
  expect(measured(right).x).toBe(-400);
});
