"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { useTranslations } from "next-intl";
import { type ReactNode, useEffect, useId, useRef, useState } from "react";

export interface UserMenuProps {
  name: string;
  email: string;
  /** The role badge. */
  badge: ReactNode;
  /** The sign-out control. */
  logout: ReactNode;
  /** The role's profile page. */
  profileHref: string;
}

/**
 * Below lg: the avatar button at the top right and the card it opens with the
 * user's name, email, role and sign-out. The card mounts only while open.
 */
export function UserMenu({ name, email, badge, logout, profileHref }: UserMenuProps) {
  const t = useTranslations("nav");
  const pathname = usePathname();
  const menuId = useId();
  const [open, setOpen] = useState(false);
  const [prevPath, setPrevPath] = useState(pathname);
  const rootRef = useRef<HTMLDivElement>(null);
  const toggleRef = useRef<HTMLButtonElement>(null);

  if (prevPath !== pathname) {
    setPrevPath(pathname);
    setOpen(false);
  }

  useEffect(() => {
    if (!open) return;
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        setOpen(false);
        toggleRef.current?.focus();
      }
    };
    const onPointer = (event: PointerEvent) => {
      if (event.target instanceof Node && !rootRef.current?.contains(event.target)) {
        setOpen(false);
      }
    };
    document.addEventListener("keydown", onKey);
    document.addEventListener("pointerdown", onPointer);
    return () => {
      document.removeEventListener("keydown", onKey);
      document.removeEventListener("pointerdown", onPointer);
    };
  }, [open]);

  const initial = Array.from(name.trim())[0]?.toUpperCase() ?? "?";

  return (
    <div ref={rootRef} className="relative lg:hidden">
      <button
        ref={toggleRef}
        type="button"
        data-testid="user-menu-toggle"
        aria-label={t("userMenu")}
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={open ? menuId : undefined}
        onClick={() => {
          setOpen((v) => !v);
        }}
        className="-mr-1 inline-flex size-touch items-center justify-center rounded-full focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand"
      >
        <span
          aria-hidden="true"
          className="inline-flex size-9 items-center justify-center rounded-full bg-brand-subtle text-sm font-bold text-navy"
        >
          {initial}
        </span>
      </button>
      {open ? (
        <div
          id={menuId}
          role="menu"
          aria-label={t("userMenu")}
          className="absolute top-full right-0 z-40 mt-1 w-60 max-w-[calc(100vw-2rem)] rounded-card border border-line bg-surface p-2 shadow-xl"
        >
          <div className="flex flex-col items-start gap-1 px-2 py-2">
            <span data-testid="user-menu-name" className="max-w-full truncate font-bold">
              {name}
            </span>
            <span className="max-w-full truncate text-caption text-muted">{email}</span>
            <span className="mt-1">{badge}</span>
          </div>
          <div role="separator" className="my-1 border-t border-line" />
          <Link
            href={profileHref}
            role="menuitem"
            onClick={() => {
              setOpen(false);
            }}
            className="flex min-h-touch items-center rounded-md px-2 text-sm font-medium hover:bg-page focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand"
          >
            {t("profile")}
          </Link>
          {logout}
        </div>
      ) : null}
    </div>
  );
}
