"use client";

import Image from "next/image";
import { useTranslations } from "next-intl";
import { useEffect, useRef, useState, type MouseEvent } from "react";
import { createPortal } from "react-dom";
import type { BusImage } from "../types";
import { clampIndex, settleViewer, visibleImages } from "../utils/bus-gallery";
import { BusImageViewer } from "./bus-image-viewer";

export interface BusGalleryProps {
  /** The seat map's `busImages`: `[]` when the bus has none or hides them. */
  images: BusImage[];
  /** `aside`: desktop trip card (large + 2 thumbnails). `strip`: mobile card row. */
  variant: "aside" | "strip";
}

const FOCUS = "focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand";

/**
 * The bus photos on the seat page. Any photo opens the full-screen viewer at
 * that photo; focus goes back to it on close. A photo that fails to load is
 * dropped (by url: a replaced photo keeps its id), and with none left the
 * gallery renders nothing, so the card looks as it does without photos.
 */
export function BusGallery({ images, variant }: BusGalleryProps) {
  const t = useTranslations("seats.busImages");
  const [failed, setFailed] = useState<ReadonlySet<string>>(() => new Set());
  const [viewer, setViewer] = useState<number | null>(null);
  const opener = useRef<HTMLElement | null>(null);
  const wasOpen = useRef(false);

  const shown = visibleImages(images, failed);
  // Adjusted during render (React's pattern for state derived from props).
  const settled = settleViewer(viewer, shown.length);
  if (settled !== viewer) setViewer(settled);
  const open = settled !== null;

  // Runs after the viewer's own cleanup has closed the modal dialog, so the
  // opener is no longer inert when it takes focus back.
  useEffect(() => {
    if (open) {
      wasOpen.current = true;
      return;
    }
    if (!wasOpen.current) return;
    wasOpen.current = false;
    if (opener.current?.isConnected) opener.current.focus();
  }, [open]);

  if (shown.length === 0) return null;

  const fail = (url: string) => {
    setFailed((prev) => new Set(prev).add(url));
  };
  const openAt = (index: number) => (event: MouseEvent<HTMLButtonElement>) => {
    opener.current = event.currentTarget;
    setViewer(index);
  };
  const label = (n: number) => t("alt", { n, m: shown.length });

  // Portalled to <body>: the mobile card is `lg:hidden`, and a modal dialog
  // under a hidden ancestor would stay modal but invisible after a resize.
  const viewerNode = open
    ? createPortal(
        <BusImageViewer
          images={shown}
          index={clampIndex(settled, shown.length)}
          onIndex={setViewer}
          onClose={() => {
            setViewer(null);
          }}
          onImageError={fail}
        />,
        document.body,
      )
    : null;

  if (variant === "strip") {
    return (
      <div className="mt-1 flex items-center gap-1.5">
        {shown.map((image, i) => (
          <button
            key={image.url}
            type="button"
            data-gallery="thumb"
            onClick={openAt(i)}
            className={`relative h-11 w-16 flex-none overflow-hidden rounded-md bg-page ${FOCUS}`}
          >
            <Image
              src={image.url}
              alt={label(i + 1)}
              fill
              sizes="4rem"
              className="object-cover"
              onError={() => {
                fail(image.url);
              }}
            />
          </button>
        ))}
        <button
          type="button"
          onClick={openAt(0)}
          className={`ml-1 min-h-touch rounded-md px-1 text-sm font-semibold text-brand hover:text-brand-hover ${FOCUS}`}
        >
          {t("open")}
        </button>
        {viewerNode}
      </div>
    );
  }

  const [first, ...rest] = shown;
  const thumbs = rest.slice(0, 2);
  return (
    <>
      <div className="flex flex-col gap-2.5">
        {first ? (
          <button
            type="button"
            data-gallery="large"
            onClick={openAt(0)}
            className={`relative aspect-video w-full overflow-hidden rounded-field bg-page ${FOCUS}`}
          >
            <Image
              src={first.url}
              alt={label(1)}
              fill
              sizes="(min-width: 1024px) 24rem, 100vw"
              className="object-cover"
              onError={() => {
                fail(first.url);
              }}
            />
            {shown.length > 1 ? (
              <span className="absolute right-2 bottom-2 rounded-full bg-ink/80 px-2.5 py-1 text-xs font-semibold text-surface">
                {t("viewAll", { count: shown.length })}
              </span>
            ) : null}
          </button>
        ) : null}
        {thumbs.length > 0 ? (
          <div className="grid grid-cols-2 gap-2.5">
            {thumbs.map((image, i) => (
              <button
                key={image.url}
                type="button"
                data-gallery="thumb"
                onClick={openAt(i + 1)}
                className={`relative aspect-video overflow-hidden rounded-field bg-page ${FOCUS}`}
              >
                <Image
                  src={image.url}
                  alt={label(i + 2)}
                  fill
                  sizes="(min-width: 1024px) 12rem, 50vw"
                  className="object-cover"
                  onError={() => {
                    fail(image.url);
                  }}
                />
              </button>
            ))}
          </div>
        ) : null}
      </div>
      <div className="h-px bg-line" />
      {viewerNode}
    </>
  );
}
