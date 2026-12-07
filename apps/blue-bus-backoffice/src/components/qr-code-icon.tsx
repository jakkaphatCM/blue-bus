import { cn } from "@/lib/utils";

/**
 * A QR code (three finder squares plus a few data modules) for the scan button. Decorative: the
 * button's text names the action.
 */
export function QrCodeIcon({ className }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinejoin="round"
      aria-hidden="true"
      data-testid="qr-code-icon"
      className={cn("size-[1.1em] flex-none", className)}
    >
      <rect x="3" y="3" width="7" height="7" rx="1.25" />
      <rect x="14" y="3" width="7" height="7" rx="1.25" />
      <rect x="3" y="14" width="7" height="7" rx="1.25" />
      <g fill="currentColor" stroke="none">
        <rect x="5.5" y="5.5" width="2" height="2" />
        <rect x="16.5" y="5.5" width="2" height="2" />
        <rect x="5.5" y="16.5" width="2" height="2" />
        <rect x="14" y="14" width="3" height="3" />
        <rect x="19" y="14" width="2" height="2" />
        <rect x="14" y="19" width="2" height="2" />
        <rect x="18" y="18" width="3" height="3" />
      </g>
    </svg>
  );
}
