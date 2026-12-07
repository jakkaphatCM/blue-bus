import { cn } from "@/lib/utils";

/** A small busy ring for a button; colour follows the text (`currentColor`). */
export function Spinner({ className }: { className?: string }) {
  return (
    <span
      aria-hidden="true"
      className={cn(
        "inline-block size-4 flex-none animate-spin rounded-full border-2 border-current border-t-transparent",
        className,
      )}
    />
  );
}
