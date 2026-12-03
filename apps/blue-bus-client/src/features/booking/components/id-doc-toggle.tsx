"use client";

import { useTranslations } from "next-intl";
import { type UseFormRegisterReturn } from "react-hook-form";
import { cn } from "@/lib/utils";
import type { IdDocType } from "@/types/booking";

const OPTIONS: { value: IdDocType; key: "nationalId" | "passport" }[] = [
  { value: "national_id", key: "nationalId" },
  { value: "passport", key: "passport" },
];

export interface IdDocToggleProps {
  /** The element that names the group ("เอกสารยืนยันตัวตน" / "ประเภทเอกสาร"). */
  labelledBy: string;
  /** `checkout-idtype-{i}`; each option adds `-national_id` or `-passport`. */
  testIdPrefix: string;
  registration: UseFormRegisterReturn;
}

/**
 * The document type as a segmented control. Native radios inside the labels
 * give the radiogroup its keyboard behaviour (arrows move and select); the
 * segment shows the checked radio and its focus ring.
 */
export function IdDocToggle({ labelledBy, testIdPrefix, registration }: IdDocToggleProps) {
  const t = useTranslations("booking");
  return (
    <div
      role="radiogroup"
      aria-labelledby={labelledBy}
      className="flex h-10 overflow-hidden rounded-field border border-line-strong text-sm font-medium lg:h-field"
    >
      {OPTIONS.map((option, i) => (
        <label
          key={option.value}
          data-testid={`${testIdPrefix}-${option.value}`}
          className={cn(
            "flex flex-1 cursor-pointer items-center justify-center bg-surface px-2 text-center text-neutral-foreground",
            "has-checked:bg-brand-subtle has-checked:font-semibold has-checked:text-brand-subtle-foreground",
            "has-focus-visible:outline-2 has-focus-visible:-outline-offset-2 has-focus-visible:outline-brand",
            i > 0 && "border-l border-line-strong",
          )}
        >
          <input type="radio" value={option.value} className="sr-only" {...registration} />
          {t(option.key)}
        </label>
      ))}
    </div>
  );
}
