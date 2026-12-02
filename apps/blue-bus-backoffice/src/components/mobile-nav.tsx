"use client";

import { usePathname } from "next/navigation";
import { useTranslations } from "next-intl";
import { type ReactNode, useCallback, useEffect, useId, useRef, useState } from "react";

export interface MobileNavProps {
  /** Brand mark + product name, shown beside the hamburger and in the drawer. */
  brand: ReactNode;
  /** The role's menu (AppNav). */
  nav: ReactNode;
}

const FOCUSABLE = 'a[href], button:not(:disabled), [tabindex]:not([tabindex="-1"])';

/**
 * Below lg: the hamburger with the brand, and the drawer it opens. The drawer
 * content mounts only while open, so test ids are never duplicated in the DOM.
 */
export function MobileNav({ brand, nav }: MobileNavProps) {
  const t = useTranslations("nav");
  const pathname = usePathname();
  const drawerId = useId();
  const titleId = useId();
  const [open, setOpen] = useState(false);
  const [prevPath, setPrevPath] = useState(pathname);
  const toggleRef = useRef<HTMLButtonElement>(null);
  const drawerRef = useRef<HTMLDivElement>(null);
  const closeRef = useRef<HTMLButtonElement>(null);

  // Close on route change (adjust state during render, no effect needed).
  if (prevPath !== pathname) {
    setPrevPath(pathname);
    setOpen(false);
  }

  const close = useCallback(() => {
    setOpen(false);
    toggleRef.current?.focus();
  }, []);

  useEffect(() => {
    if (!open) return;
    closeRef.current?.focus();
    const previous = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        close();
        return;
      }
      if (event.key !== "Tab" || !drawerRef.current) return;
      const items = drawerRef.current.querySelectorAll<HTMLElement>(FOCUSABLE);
      const first = items[0];
      const last = items[items.length - 1];
      if (!first || !last) return;
      if (event.shiftKey && document.activeElement === first) {
        event.preventDefault();
        last.focus();
      } else if (!event.shiftKey && document.activeElement === last) {
        event.preventDefault();
        first.focus();
      }
    };
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("keydown", onKey);
      document.body.style.overflow = previous;
    };
  }, [open, close]);

  return (
    <div className="flex items-center gap-1 lg:hidden">
      <button
        ref={toggleRef}
        type="button"
        data-testid="nav-toggle"
        aria-label={t("open")}
        aria-expanded={open}
        aria-controls={drawerId}
        onClick={() => {
          setOpen(true);
        }}
        className="-ml-2 inline-flex size-touch items-center justify-center rounded-lg text-ink hover:bg-page focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand"
      >
        <svg
          width="22"
          height="22"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
          strokeLinecap="round"
          aria-hidden="true"
        >
          <path d="M4 6h16M4 12h16M4 18h16" />
        </svg>
      </button>
      <div className="flex items-center gap-2.5 text-[17px] font-bold">{brand}</div>

      {open ? (
        <div className="fixed inset-0 z-50">
          <div
            data-testid="nav-backdrop"
            aria-hidden="true"
            onClick={close}
            className="absolute inset-0 bg-slate-900/50 motion-safe:animate-fade-in"
          />
          <div
            id={drawerId}
            ref={drawerRef}
            role="dialog"
            aria-modal="true"
            aria-labelledby={titleId}
            className="absolute inset-y-0 left-0 flex w-70 max-w-[85vw] flex-col gap-5 overflow-y-auto bg-surface px-3.5 py-4 shadow-xl motion-safe:animate-drawer-in"
          >
            <div className="flex items-center justify-between gap-2 pl-2">
              <div id={titleId} className="flex items-center gap-2.5 text-[17px] font-bold">
                {brand}
              </div>
              <button
                ref={closeRef}
                type="button"
                aria-label={t("close")}
                onClick={close}
                className="inline-flex size-touch items-center justify-center rounded-lg text-ink hover:bg-page focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand"
              >
                <svg
                  width="20"
                  height="20"
                  viewBox="0 0 24 24"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="2"
                  strokeLinecap="round"
                  aria-hidden="true"
                >
                  <path d="M6 6l12 12M18 6L6 18" />
                </svg>
              </button>
            </div>
            <div className="flex-1">{nav}</div>
          </div>
        </div>
      ) : null}
    </div>
  );
}
