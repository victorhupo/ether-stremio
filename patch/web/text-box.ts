/**
 * In a text box the letters are as large as the box allows, whatever the text's
 * length. It stays on one line unless more are allowed. text_box.go does the same.
 */
export const FIRST_LINE = 0.8;
export const LINE_GAP = 1.15;

export const textHeight = (lines: number, size: number) =>
  size * (1 + LINE_GAP * (Math.max(1, lines) - 1));

const wordsOf = (text: string) => text.split(/\s+/).filter(Boolean);

/** The letters' size, as a multiple of `size`, and the lines. `measure` ignores tracking. */
export function fitTextBox(
  text: string,
  w: number,
  h: number,
  size: number,
  track: number,
  maxLines: number,
  measure: (text: string) => number,
) {
  const width = (s: string) => measure(s) + Math.max(0, [...s].length - 1) * track;
  const paragraphs = text.split("\n").map((paragraph) => wordsOf(paragraph).join(" "));
  const widest = Math.max(...paragraphs.map(width));
  const largest = h / textHeight(paragraphs.length, size);
  const single = widest * largest > w ? w / widest : largest;
  if (maxLines <= paragraphs.length || single === largest)
    return { ratio: single, lines: paragraphs };
  for (let ratio = largest; ratio > single; ratio *= 0.99) {
    const limit = w / ratio;
    const lines: string[] = [];
    let fits = true;
    for (const paragraph of paragraphs) {
      let line = "";
      for (const word of wordsOf(paragraph)) {
        if (width(word) > limit) fits = false;
        if (!line) line = word;
        else if (width(line + " " + word) > limit) {
          lines.push(line);
          line = word;
        } else line += " " + word;
      }
      lines.push(line);
    }
    if (fits && lines.length <= maxLines && textHeight(lines.length, size * ratio) <= h)
      return { ratio, lines };
  }
  return { ratio: single, lines: paragraphs };
}

/** The first `count` characters, for text that is being typed. */
export function typedLines(lines: string[], count: number) {
  let left = count;
  return lines.map((line) => {
    const letters = [...line];
    const shown = letters.slice(0, Math.max(0, left)).join("");
    left -= letters.length + 1;
    return shown;
  });
}
