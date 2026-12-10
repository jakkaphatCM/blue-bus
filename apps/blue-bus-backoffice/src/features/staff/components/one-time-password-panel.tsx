"use client";

import { useTranslations } from "next-intl";
import { useRef, useState } from "react";
import { Button } from "@/components/button";

export type OneTimePasswordVariant = "created" | "reset";

/**
 * C2 / R2: the password in a monospace box with "คัดลอก". It is shown once and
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

  return (
    <section
      data-testid={`one-time-password-panel-${variant}`}
      aria-labelledby={`otp-${variant}-title`}
      className="flex flex-col gap-3 rounded-card border border-success-border bg-success-subtle p-4 lg:p-5"
    >
      {variant === "created" ? (
        <>
          <h2 id="otp-created-title" className="text-base font-semibold">
            {t("createdTitle", { name })}
          </h2>
          <p className="text-sm">{t("createdBody")}</p>
        </>
      ) : (
        <h2 id="otp-reset-title" className="text-base font-semibold">
          {t("resetBody", { name })}
        </h2>
      )}
      <div className="flex flex-col gap-2.5 md:flex-row md:items-center">
        <code
          ref={boxRef}
          data-testid="one-time-password"
          className="min-w-0 flex-1 rounded-field border border-line-strong bg-surface px-3.5 py-3 text-center font-mono text-lead font-semibold tracking-wide break-all select-all"
        >
          {password}
        </code>
        <Button
          size="lg"
          intent="outline"
          data-testid="one-time-password-copy"
          onClick={() => void copy()}
          className="max-md:w-full"
        >
          {t("copy")}
        </Button>
      </div>
      <p role="status" className="min-h-5 text-caption text-muted">
        {state === "copied" ? t("copied") : state === "failed" ? t("copyFailed") : null}
      </p>
      {variant === "created" ? <p className="text-caption text-muted">{t("createdNote")}</p> : null}
    </section>
  );
}
