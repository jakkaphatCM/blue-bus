import type { ReactNode } from "react";
import { cn } from "@/lib/utils";

/** One card of the booking page (the mockup's `.card`). */
export function DetailCard({
  testId,
  className,
  children,
}: {
  testId: string;
  className?: string;
  children: ReactNode;
}) {
  return (
    <section
      data-testid={testId}
      className={cn(
        "flex min-w-0 flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:p-5",
        className,
      )}
    >
      {children}
    </section>
  );
}

/** The card heading row: the title, and an optional item on the right. */
export function CardHead({ title, aside }: { title: ReactNode; aside?: ReactNode }) {
  return (
    <div className="flex items-center justify-between gap-2">
      <h2 className="text-base font-semibold">{title}</h2>
      {aside}
    </div>
  );
}

/** Label/value rows (the mockup's `.kv2`). */
export function Rows({ rows }: { rows: [string, ReactNode][] }) {
  return (
    <dl className="grid grid-cols-[90px_minmax(0,1fr)] gap-x-3 gap-y-1.5 text-sm">
      {rows.map(([label, value]) => (
        <div key={label} className="contents">
          <dt className="text-muted">{label}</dt>
          <dd className="min-w-0 font-medium break-words">{value}</dd>
        </div>
      ))}
    </dl>
  );
}

export const LINK =
  "inline-flex items-center gap-1 text-sm font-semibold text-brand hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand";
