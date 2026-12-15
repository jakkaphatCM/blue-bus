"use client";

import Image from "next/image";
import { useTranslations } from "next-intl";
import { useEffect, useRef } from "react";
import { cn } from "@/lib/utils";
import type { BusImage } from "../types";
import { stepIndex, viewerKey } from "../utils/bus-gallery";

export interface BusImageViewerProps {
  /** The visible images (failed ones already removed); never empty. */
  images: BusImage[];
  /** Shown image, already clamped to the list. */
  index: number;
  onIndex: (index: number) => void;
  /** Esc or ×. The opener takes focus back (BusGallery). */
  onClose: () => void;
  onImageError: (url: string) => void;
}

function Arrow({ dir, className }: { dir: "prev" | "next"; className: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2.5"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className={className}
    >
      <path d={dir === "prev" ? "M15 18l-6-6 6-6" : "M9 6l6 6-6 6"} />
    </svg>
  );
}

const ROUND_BUTTON =
  "flex size-13 flex-none items-center justify-center rounded-full bg-surface/15 text-surface hover:bg-surface/25 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-surface aria-disabled:cursor-default aria-disabled:opacity-35 aria-disabled:hover:bg-surface/15";

/**
 * The end arrows are `aria-disabled` with a no-op click, not `disabled`: a
 * disabled button that has focus drops it to <body>, outside the dialog.
 *
 * Full-screen bus photo viewer: a native modal `<dialog>` (`showModal()`
 * gives the inert background and the focus trap, like PopoverSheet's sheet).
 * ←/→ move between photos and stop at the ends; Esc closes. Rendered only
 * while open, so it opens on mount and closes on unmount.
 */
export function BusImageViewer({
  images,
  index,
  onIndex,
  onClose,
  onImageError,
}: BusImageViewerProps) {
  const t = useTranslations("seats.busImages");
  const ref = useRef<HTMLDialogElement>(null);
  const closeRef = useRef<HTMLButtonElement>(null);
  const count = images.length;
  const current = images[index] ?? images[0];

  // Latest values for the native listeners, attached once.
  const latest = useRef({ index, count, onIndex, onClose });
  useEffect(() => {
    latest.current = { index, count, onIndex, onClose };
  });

  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    if (!dialog.open) dialog.showModal();
    closeRef.current?.focus();
    // On document, not the dialog: keys still count if focus ever lands on
    // <body> (the modal dialog keeps the rest of the page inert anyway).
    const onKeyDown = (event: KeyboardEvent) => {
      const now = latest.current;
      const action = viewerKey(now.index, now.count, event.key);
      if (!action) return;
      event.preventDefault();
      if (action.kind === "close") now.onClose();
      else now.onIndex(action.index);
    };
    // Other close requests (e.g. a phone's back gesture) fire `cancel`;
    // keep the dialog under React's control.
    const onCancel = (event: Event) => {
      event.preventDefault();
      latest.current.onClose();
    };
    document.addEventListener("keydown", onKeyDown);
    dialog.addEventListener("cancel", onCancel);
    return () => {
      document.removeEventListener("keydown", onKeyDown);
      dialog.removeEventListener("cancel", onCancel);
      if (dialog.open) dialog.close();
    };
  }, []);

  if (!current) return null;
  const label = (n: number) => t("alt", { n, m: count });

  return (
    <dialog
      ref={ref}
      aria-label={t("dialog")}
      data-testid="bus-image-viewer"
      className="fixed inset-0 m-0 h-dvh max-h-none w-full max-w-none bg-ink p-0 text-surface backdrop:bg-ink open:flex open:flex-col"
    >
      <div className="flex h-header flex-none items-center justify-between px-4 lg:px-6">
        <span aria-live="polite" className="text-sm font-semibold tabular-nums">
          {label(index + 1)}
        </span>
        <button
          ref={closeRef}
          type="button"
          aria-label={t("close")}
          onClick={onClose}
          className={cn(ROUND_BUTTON, "size-touch")}
        >
          <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="2.5"
            strokeLinecap="round"
            aria-hidden="true"
            className="size-5"
          >
            <path d="M6 6l12 12M18 6L6 18" />
          </svg>
        </button>
      </div>

      {/* Below lg the arrows sit under the photo; from lg on either side. */}
      <div className="flex min-h-0 flex-1 flex-wrap content-center items-center justify-center gap-x-6 gap-y-5 lg:flex-nowrap lg:px-6">
        <button
          type="button"
          aria-label={t("prev")}
          aria-disabled={index === 0}
          onClick={() => {
            const next = stepIndex(index, count, "ArrowLeft");
            if (next !== null) onIndex(next);
          }}
          className={ROUND_BUTTON}
        >
          <Arrow dir="prev" className="size-5" />
        </button>
        <div className="relative order-first aspect-[3/2] max-h-[70dvh] basis-full lg:order-none lg:max-w-[56.25rem] lg:flex-1 lg:basis-auto lg:overflow-hidden lg:rounded-field">
          <Image
            key={current.url}
            src={current.url}
            alt={label(index + 1)}
            fill
            sizes="(min-width: 1024px) 56.25rem, 100vw"
            className="object-contain"
            onError={() => {
              onImageError(current.url);
            }}
          />
        </div>
        <button
          type="button"
          aria-label={t("next")}
          aria-disabled={index === count - 1}
          onClick={() => {
            const next = stepIndex(index, count, "ArrowRight");
            if (next !== null) onIndex(next);
          }}
          className={ROUND_BUTTON}
        >
          <Arrow dir="next" className="size-5" />
        </button>
      </div>

      <div
        role="group"
        aria-label={t("thumbs")}
        className="flex flex-none justify-center gap-3 px-4 pt-4 pb-6"
      >
        {images.map((image, i) => (
          <button
            key={image.url}
            type="button"
            aria-label={label(i + 1)}
            aria-current={i === index ? "true" : undefined}
            onClick={() => {
              onIndex(i);
            }}
            className={cn(
              "relative h-12 w-18 overflow-hidden rounded-md border-2 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-surface lg:h-14.5 lg:w-22",
              i === index ? "border-surface" : "border-transparent opacity-55 hover:opacity-80",
            )}
          >
            <Image
              src={image.url}
              alt=""
              fill
              sizes="6rem"
              className="object-cover"
              onError={() => {
                onImageError(image.url);
              }}
            />
          </button>
        ))}
      </div>
    </dialog>
  );
}
