import { cn } from "@/lib/utils";

/** The mockup's 44×26 switch track; the control around it carries the role and label. */
export function SwitchTrack({ on, className }: { on: boolean; className?: string }) {
  return (
    <span
      aria-hidden="true"
      className={cn(
        "relative inline-block h-6.5 w-11 flex-none rounded-full transition-colors",
        on ? "bg-brand" : "bg-divider",
        className,
      )}
    >
      <span
        className={cn(
          "absolute top-0.75 size-5 rounded-full bg-surface shadow-sm transition-[left]",
          on ? "left-5.25" : "left-0.75",
        )}
      />
    </span>
  );
}
