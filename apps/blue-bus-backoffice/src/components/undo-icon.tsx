import { cn } from "@/lib/utils";

/**
 * The undo arrow before "ย้อน…" links. Drawn as SVG because the "↶" glyph renders as a thin
 * bracket in IBM Plex Sans Thai. Decorative: the button's text names the action.
 */
export function UndoIcon({ className }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2.25"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      data-testid="undo-icon"
      className={cn("size-[1.1em] flex-none", className)}
    >
      <path d="M9 14 4 9l5-5" />
      <path d="M4 9h10.5a5.5 5.5 0 0 1 0 11H11" />
    </svg>
  );
}
