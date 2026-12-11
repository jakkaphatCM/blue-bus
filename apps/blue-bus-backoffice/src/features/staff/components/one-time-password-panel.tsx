"use client";

import { useTranslations } from "next-intl";
import { useRef, useState } from "react";
import { Button } from "@/components/button";
import { cn } from "@/lib/utils";

export type OneTimePasswordVariant = "created" | "reset";

/**
 * C2 / R2: the password in a dashed monospace box with "คัดลอก" inside it. It is shown once and
 * lives in the caller's component state only. If the clipboard refuses, the
 * text is selected so the Admin can copy it by hand.
 */
export function OneTimePasswordPanel({
  variant,
  name,
  password,
}: {
  variant: OneTimePasswordVariant;
  name: string;
  password: string;
}) {
  const t = useTranslations("staff.account.panel");
  const boxRef = useRef<HTMLElement>(null);
  const [state, setState] = useState<"idle" | "copied" | "failed">("idle");

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(password);
      setState("copied");
    } catch {
      const box = boxRef.current;
      if (box) {
        const range = document.createRange();
        range.selectNodeContents(box);
        const selection = window.getSelection();
        selection?.removeAllRanges();
        selection?.addRange(range);
      }
      setState("failed");
    }
  };

  const box = (
    <div className="flex items-center justify-between gap-3 rounded-field border border-dashed border-line-strong bg-surface-muted py-2 pr-2 pl-3.5">
      <code
        ref={boxRef}
        data-testid="one-time-password"
        className="min-w-0 font-mono text-xl tracking-[0.06em] break-all select-all"
      >
        {password}
      </code>
      <Button
        size="sm"
        intent="outline"
        data-testid="one-time-password-copy"
        onClick={() => void copy()}
        className="flex-none"
      >
        {t("copy")}
      </Button>
    </div>
  );
  // Announced always; it takes space only once there is something to show.
  const status = (
    <p role="status" className={cn("text-caption text-muted", state === "idle" && "sr-only")}>
      {state === "copied" ? t("copied") : state === "failed" ? t("copyFailed") : null}
    </p>
  );

  if (variant === "reset") {
    // R2: a green note inside the account card, the box under it. Not a
    // heading: the card's "บัญชี" is the section heading.
    return (
      <div data-testid="one-time-password-panel-reset" className="flex flex-col gap-3">
        <p className="rounded-field border border-success-border bg-success-subtle px-3.5 py-3 text-sm leading-normal text-success-foreground">
          {t("resetBody", { name })}
        </p>
        {box}
        {status}
      </div>
    );
  }

  // C2: a green card on the page with its title, the note, the box and the hint.
  return (
    <section
      data-testid="one-time-password-panel-created"
      aria-labelledby="otp-created-title"
      className="flex flex-col gap-3 rounded-card border border-success-border bg-[#f0fdf4] p-4 lg:p-5"
    >
      <h2 id="otp-created-title" className="text-base font-semibold">
        {t("createdTitle", { name })}
      </h2>
      <p className="text-sm">{t("createdBody")}</p>
      {box}
      {status}
      <p className="text-caption text-muted">{t("createdNote")}</p>
    </section>
  );
}
