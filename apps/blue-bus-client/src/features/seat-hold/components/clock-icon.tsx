import { cn } from "@/lib/utils";

/** Clock face for hold notices; `stopwatch` adds the button on top (resume banner). */
export function ClockIcon({
  stopwatch = false,
  className,
}: {
  stopwatch?: boolean;
  className?: string;
}) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      aria-hidden="true"
      className={cn("size-5", className)}
    >
      <circle cx="12" cy="13" r="8" />
      <path d={stopwatch ? "M12 9v4l2.5 2M9 2h6" : "M12 9v4l2.5 2"} />
    </svg>
  );
}
