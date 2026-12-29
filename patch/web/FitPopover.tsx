import { useCallback, type ComponentProps } from "react";
import { Popover as BasePopover } from "@braedonsaunders/appkit-ui";

const MARGIN = 8;

/** How far a menu must move so that all of it is inside the window. */
export function fitShift(start: number, size: number, room: number) {
  const past = Math.max(0, start + size - (room - MARGIN));
  return Math.max(-past, MARGIN - start) + 0;
}

/**
 * AppKit's popover opens to one fixed side of its button, so near an edge its
 * content ended up outside the window. This one is moved back inside, and
 * scrolls if it is taller than the window.
 */
export function Popover({ children, ...props }: ComponentProps<typeof BasePopover>) {
  const marker = useCallback((node: HTMLSpanElement | null) => {
    const panel = node?.closest<HTMLElement>("[data-ui-overlay]");
    if (!panel) return undefined;
    const limit = parseFloat(getComputedStyle(panel).maxHeight);
    const place = () => {
      const room = window.innerHeight - 2 * MARGIN;
      // Some menus already have a lower limit of their own.
      const tall = panel.scrollHeight > room && !(limit <= room);
      const height = tall ? `${room}px` : "";
      if (panel.style.maxHeight !== height) {
        panel.style.maxHeight = height;
        panel.style.overflowY = tall ? "auto" : "";
      }
      // offset* leave out the opening animation and the shift itself.
      const x = fitShift(panel.offsetLeft, panel.offsetWidth, window.innerWidth);
      const y = fitShift(panel.offsetTop, panel.offsetHeight, window.innerHeight);
      const shift = x || y ? `${x}px ${y}px` : "";
      if (panel.dataset.shift !== shift) {
        panel.dataset.shift = shift;
        panel.style.translate = shift;
      }
    };
    place();
    const moved = new MutationObserver(place);
    moved.observe(panel, { attributes: true, attributeFilter: ["style"] });
    const resized = typeof ResizeObserver === "undefined" ? undefined : new ResizeObserver(place);
    resized?.observe(panel);
    window.addEventListener("resize", place);
    return () => {
      moved.disconnect();
      resized?.disconnect();
      window.removeEventListener("resize", place);
    };
  }, []);
  return (
    <BasePopover {...props}>
      <span ref={marker} hidden />
      {children}
    </BasePopover>
  );
}
