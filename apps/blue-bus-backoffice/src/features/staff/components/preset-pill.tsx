import { useTranslations } from "next-intl";
import { cn } from "@/lib/utils";
import type { StaffPreset } from "../types";

const TONE: Record<StaffPreset, string> = {
  checker: "border-[#93c5fd] bg-[#eff6ff] text-[#1e40af]",
  supervisor: "border-[#c4b5fd] bg-[#f5f3ff] text-[#5b21b6]",
};

export function PresetPill({ preset }: { preset: StaffPreset }) {
  const t = useTranslations("staff.preset");
  return (
    <span
      className={cn(
        "inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-semibold whitespace-nowrap",
        TONE[preset],
      )}
    >
      {t(preset)}
    </span>
  );
}
