"use client";

import { useTranslations } from "next-intl";
import { useEffect, useRef } from "react";
import { MAX_PAX, MIN_PAX } from "../utils/search-params";

export interface PassengerDialogProps {
  open: boolean;
  pax: number;
  onChange: (pax: number) => void;
  onClose: () => void;
}

const STEP =
  "flex min-h-touch w-11 items-center justify-center rounded-lg bg-line text-xl text-ink disabled:opacity-40";

/**
 * Native `<dialog>` (H21): a bottom sheet on mobile, a centred modal from lg.
 * The browser provides the focus trap, Esc and the inert background.
 */
export function PassengerDialog({ open, pax, onChange, onClose }: PassengerDialogProps) {
  const t = useTranslations("search.paxDialog");
  const ref = useRef<HTMLDialogElement>(null);

  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    if (open && !dialog.open) dialog.showModal();
    if (!open && dialog.open) dialog.close();
  }, [open]);

  return (
    <dialog
      ref={ref}
      aria-labelledby="pax-title"
      onClose={onClose}
      className="m-0 mt-auto w-full max-w-none rounded-t-2xl bg-surface p-0 text-ink backdrop:bg-ink/45 lg:m-auto lg:w-110 lg:rounded-2xl lg:shadow-xl"
    >
      <div className="flex flex-col gap-4 px-5 pt-2 pb-6 lg:gap-5 lg:px-6 lg:py-5">
        <span
          aria-hidden="true"
          className="h-1 w-10 self-center rounded-full bg-divider lg:hidden"
        />
        <div className="flex items-center justify-between">
          <h2 id="pax-title" className="text-lg font-bold">
            {t("title")}
          </h2>
          <button
            type="button"
            aria-label={t("close")}
            onClick={onClose}
            className="flex min-h-touch min-w-touch items-center justify-center text-muted"
          >
            <svg
              width="20"
              height="20"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="2.5"
              strokeLinecap="round"
              aria-hidden="true"
            >
              <path d="M6 6l12 12M18 6L6 18" />
            </svg>
          </button>
        </div>
        <div className="flex items-center gap-3">
          <svg
            width="32"
            height="32"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.6"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
          >
            <circle cx="12" cy="7" r="3.5" />
            <path d="M5 21v-2a7 7 0 0 1 14 0v2" />
          </svg>
          <div className="flex flex-1 flex-col border-l border-ink pl-3">
            <span className="text-base font-semibold">{t("label")}</span>
            <span className="text-caption text-muted">{t("range")}</span>
          </div>
          <button
            type="button"
            aria-label={t("decrease")}
            data-testid="pax-decrease"
            disabled={pax <= MIN_PAX}
            onClick={() => {
              onChange(Math.max(MIN_PAX, pax - 1));
            }}
            className={STEP}
          >
            −
          </button>
          <span aria-live="polite" className="w-7 text-center text-base font-semibold">
            {pax}
          </span>
          <button
            type="button"
            aria-label={t("increase")}
            data-testid="pax-increase"
            disabled={pax >= MAX_PAX}
            onClick={() => {
              onChange(Math.min(MAX_PAX, pax + 1));
            }}
            className={STEP}
          >
            +
          </button>
        </div>
        <div className="flex lg:justify-end">
          <button
            type="button"
            data-testid="pax-confirm"
            onClick={onClose}
            className="h-field w-full rounded-field bg-brand font-semibold text-brand-foreground hover:bg-brand-hover lg:w-auto lg:px-6"
          >
            {t("confirm")}
          </button>
        </div>
      </div>
    </dialog>
  );
}
