"use client";

import { useLocale, useTranslations } from "next-intl";
import { useId, useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { parseApiError } from "@/lib/api-error";
import type { Locale } from "@/lib/format-date";
import { useUpdatePreset } from "../api/use-staff";
import type { StaffMember, StaffPreset } from "../types";
import { writeErrorView, type WriteErrorView } from "../utils/staff";
import { Spinner } from "./spinner";
import { WriteErrorAlert } from "./write-error-alert";

const PRESETS: readonly StaffPreset[] = ["checker", "supervisor"];

/**
 * "สิทธิ์การทำงาน" (S2, S6, S9): two radio cards; "บันทึก" is enabled only
 * when the choice differs from the saved preset. Allowed for inactive staff.
 */
export function PresetForm({ member }: { member: StaffMember }) {
  const t = useTranslations("staff.presetSection");
  const tPreset = useTranslations("staff.preset");
  const locale = useLocale() as Locale;
  const name = useId();
  const update = useUpdatePreset(member.id);
  const [choice, setChoice] = useState<StaffPreset>(member.preset);
  // Follow a preset changed elsewhere (a refetch), without an effect.
  const [seen, setSeen] = useState<StaffPreset>(member.preset);
  if (seen !== member.preset) {
    setSeen(member.preset);
    setChoice(member.preset);
  }
  const [saved, setSaved] = useState<StaffPreset | null>(null);
  const [error, setError] = useState<WriteErrorView | null>(null);
  const busy = update.isPending;
  const dirty = choice !== member.preset;

  const submit = async () => {
    if (!dirty || busy) return;
    setSaved(null);
    setError(null);
    try {
      // Resolves after the hook's refetch, so `member.preset` is already `choice`.
      await update.mutateAsync(choice);
      setSaved(choice);
    } catch (raw) {
      setError(writeErrorView(parseApiError(raw)));
    }
  };

  const hint = (preset: StaffPreset) =>
    preset === "supervisor" ? (
      t("supervisorHint")
    ) : (
      <>
        <span className="max-md:hidden">{t("checkerHint")}</span>
        <span className="md:hidden">{t("checkerHintShort")}</span>
      </>
    );

  return (
    <form
      data-testid="preset-form"
      onSubmit={(event) => {
        event.preventDefault();
        void submit();
      }}
      className="flex flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:p-5"
    >
      <fieldset disabled={busy} className="flex min-w-0 flex-col gap-3">
        <legend className="float-left w-full text-base font-semibold">{t("title")}</legend>
        {saved ? (
          <Alert tone="success" data-testid="preset-saved" className="clear-left">
            {saved === "supervisor"
              ? t("savedSupervisor", { name: member.name })
              : t("savedChecker", { name: member.name })}
          </Alert>
        ) : null}
        <div className="clear-left flex flex-col gap-2 md:flex-row md:gap-2.5">
          {PRESETS.map((preset) => (
            <label
              key={preset}
              className="grid min-h-14 flex-1 cursor-pointer grid-cols-[auto_1fr] content-start gap-x-2.5 gap-y-0.5 rounded-field border border-divider bg-surface px-3.5 py-2.5 has-checked:border-brand has-checked:bg-[#f5f8ff] has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-brand"
            >
              <input
                type="radio"
                name={name}
                value={preset}
                checked={choice === preset}
                data-testid={`preset-${preset}`}
                onChange={() => {
                  setChoice(preset);
                  setSaved(null);
                  setError(null);
                }}
                className="row-span-2 mt-0.5 size-4.5 accent-brand focus-visible:outline-none"
              />
              <span className="text-lead font-semibold">{tPreset(preset)}</span>
              <span className="text-caption text-muted">{hint(preset)}</span>
            </label>
          ))}
        </div>
      </fieldset>
      {error ? <WriteErrorAlert view={error} locale={locale} testId="preset-error" /> : null}
      <div className="flex flex-col gap-2.5 md:flex-row md:items-center md:justify-between">
        <p className="text-caption text-muted">{t("appliesNow")}</p>
        <Button
          type="submit"
          size="sm"
          data-testid="preset-save"
          disabled={!dirty || busy}
          aria-busy={busy}
          className="max-md:h-field max-md:w-full max-md:text-base"
        >
          {busy ? <Spinner /> : null}
          {t("save")}
        </Button>
      </div>
    </form>
  );
}
