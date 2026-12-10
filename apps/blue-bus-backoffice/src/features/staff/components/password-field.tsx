"use client";

import { useTranslations } from "next-intl";
import { useState, type Ref } from "react";
import { Button } from "@/components/button";
import { cn } from "@/lib/utils";
import { generateStaffPassword } from "../utils/generate-password";

export interface PasswordFieldProps {
  /** Input id; the test ids are `<id>`, `<id>-toggle` and `<id>-regenerate`. */
  id: string;
  label: string;
  /** Controlled. The parent creates the first value once per dialog open. */
  value: string;
  onChange: (value: string) => void;
  /** Already translated; replaces the hint. */
  error?: string;
  disabled?: boolean;
  /** Overrides `staff.password.hint`. */
  hint?: string;
  ref?: Ref<HTMLInputElement>;
  onBlur?: () => void;
}

/**
 * P2: the password in clear text (the admin has to pass it on), a ซ่อน/แสดง
 * toggle and "สุ่มใหม่", which puts a fresh generated password through
 * `onChange`. The value lives in the parent's form state only.
 */
export function PasswordField({
  id,
  label,
  value,
  onChange,
  error,
  disabled,
  hint,
  ref,
  onBlur,
}: PasswordFieldProps) {
  const t = useTranslations("staff.password");
  const [visible, setVisible] = useState(true);
  const hintId = `${id}-hint`;
  const errorId = `${id}-error`;
  return (
    <div className="flex flex-col gap-1.5">
      <label htmlFor={id} className="text-sm font-medium">
        {label}
      </label>
      <div className="flex gap-2">
        <div className="relative min-w-0 flex-1">
          <input
            ref={ref}
            id={id}
            data-testid={id}
            type={visible ? "text" : "password"}
            value={value}
            disabled={disabled}
            autoComplete="new-password"
            autoCapitalize="off"
            autoCorrect="off"
            spellCheck={false}
            aria-invalid={error ? true : undefined}
            aria-describedby={error ? errorId : hintId}
            onChange={(event) => {
              onChange(event.target.value);
            }}
            onBlur={onBlur}
            className={cn(
              "h-field w-full rounded-field border border-line-strong bg-surface py-0 pr-16 pl-3.5 font-mono text-base text-ink focus-visible:border-brand focus-visible:outline-2 focus-visible:outline-offset-0 focus-visible:outline-brand disabled:opacity-60",
              error && "border-danger-strong",
            )}
          />
          <button
            type="button"
            data-testid={`${id}-toggle`}
            aria-pressed={visible}
            disabled={disabled}
            onClick={() => {
              setVisible((v) => !v);
            }}
            className="absolute inset-y-0 right-0 flex min-w-touch items-center justify-center rounded-r-field px-3 text-sm font-semibold text-brand focus-visible:outline-2 focus-visible:outline-brand disabled:opacity-60"
          >
            {visible ? t("hide") : t("show")}
          </button>
        </div>
        <Button
          intent="outline"
          size="lg"
          data-testid={`${id}-regenerate`}
          disabled={disabled}
          className="flex-none"
          onClick={() => {
            onChange(generateStaffPassword());
          }}
        >
          {t("regenerate")}
        </Button>
      </div>
      {error ? (
        <p id={errorId} data-testid="field-error-password" className="text-caption text-danger">
          {error}
        </p>
      ) : (
        <p id={hintId} className="text-caption text-muted">
          {hint ?? t("hint")}
        </p>
      )}
    </div>
  );
}
