/**
 * A text box holds its text whatever its length: the lines break at the box's
 * width, and the letters shrink until every line fits. text_box.go does the same.
 */
export const FIRST_LINE = 0.8;
export const LINE_GAP = 1.15;

export const textHeight = (lines: number, size: number) =>
  size * (1 + LINE_GAP * (Math.max(1, lines) - 1));

const wordsOf = (text: string) => text.split(/\s+/).filter(Boolean);

/** How much smaller than `size` the letters are, and the lines. `measure` ignores tracking. */
export function fitTextBox(
  text: string,
  w: number,
  h: number,
  size: number,
  track: number,
  maxLines: number,
  measure: (word: string) => number,
) {
  const space = measure(" ") + 2 * track;
  const paragraphs = text
    .split("\n")
    .map((paragraph) =>
      wordsOf(paragraph).map((word) => ({
        word,
        width: measure(word) + ([...word].length - 1) * track,
      })),
    );
  for (let ratio = 1; ; ratio *= 0.99) {
    const limit = (w + 0.5) / ratio;
    const lines: string[] = [];
    let fits = true;
    for (const words of paragraphs) {
      let line = "",
        width = 0;
      for (const next of words) {
        if (next.width > limit) fits = false;
        if (line && width + space + next.width > limit) {
          lines.push(line);
          line = next.word;
          width = next.width;
        } else if (!line) {
          line = next.word;
          width = next.width;
        } else {
          line += " " + next.word;
          width += space + next.width;
        }
      }
      lines.push(line);
    }
    if (textHeight(lines.length, size * ratio) > h + 0.5 || (maxLines && lines.length > maxLines))
      fits = false;
    if (fits || ratio < 0.05) return { ratio, lines };
  }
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
