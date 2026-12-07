"use client";

import { useEffect, useLayoutEffect, type RefObject } from "react";

/** Space kept between the popover and its anchor, and the popover and the viewport edge. */
const GAP = 4;
const EDGE = 8;

export interface AnchoredPopoverOptions {
  open: boolean;
  /** The element the popover hangs from (its trigger). */
  anchorRef: RefObject<HTMLElement | null>;
  /** The `popover="manual"` element, rendered while open. */
  popoverRef: RefObject<HTMLElement | null>;
  /** Presses inside it do not close the popover: the trigger plus the popover. */
  rootRef: RefObject<HTMLElement | null>;
  onClose: () => void;
  /** Cap on the popover's height before it scrolls, in px. */
  maxHeight?: number;
  /** Make the popover at least as wide as its anchor. */
  matchWidth?: boolean;
}

/**
 * Shows a manual popover in the top layer (so a scrolling dialog never clips
 * it) under its anchor, or above it when there is more room there, kept inside
 * the viewport and following scroll and resize. A press outside `rootRef`
 * closes it (Safari does not focus a clicked button, so blur alone is not enough).
 */
export function useAnchoredPopover({
  open,
  anchorRef,
  popoverRef,
  rootRef,
  onClose,
  maxHeight,
  matchWidth = false,
}: AnchoredPopoverOptions): void {
  useLayoutEffect(() => {
    const pop = popoverRef.current;
    if (!open || !pop) return;
    if (typeof pop.showPopover === "function" && !pop.matches(":popover-open")) {
      pop.showPopover();
    }
    const place = () => {
      const anchor = anchorRef.current;
      if (!anchor) return;
      const r = anchor.getBoundingClientRect();
      const below = window.innerHeight - r.bottom - GAP - EDGE;
      const above = r.top - GAP - EDGE;
      const cap = maxHeight ?? Number.POSITIVE_INFINITY;
      const natural = Math.min(pop.scrollHeight, cap);
      const up = below < natural && above > below;
      if (matchWidth) pop.style.minWidth = `${String(r.width)}px`;
      pop.style.maxHeight = `${String(Math.max(0, Math.min(cap, up ? above : below)))}px`;
      const left = Math.min(r.left, window.innerWidth - EDGE - pop.offsetWidth);
      pop.style.left = `${String(Math.max(EDGE, left))}px`;
      pop.style.top = `${String(up ? r.top - GAP - pop.offsetHeight : r.bottom + GAP)}px`;
    };
    place();
    window.addEventListener("resize", place);
    window.addEventListener("scroll", place, true);
    return () => {
      window.removeEventListener("resize", place);
      window.removeEventListener("scroll", place, true);
    };
  }, [open, anchorRef, popoverRef, maxHeight, matchWidth]);

  useEffect(() => {
    if (!open) return;
    const onDown = (e: PointerEvent) => {
      if (!rootRef.current?.contains(e.target as Node)) onClose();
    };
    document.addEventListener("pointerdown", onDown);
    return () => {
      document.removeEventListener("pointerdown", onDown);
    };
  }, [open, rootRef, onClose]);
}
