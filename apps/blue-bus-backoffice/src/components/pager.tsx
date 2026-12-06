import Link from "next/link";
import { cn } from "@/lib/utils";

export interface PagerLabels {
  /** The nav landmark's accessible name. */
  nav: string;
  prev: string;
  next: string;
  /** Already formatted, e.g. "หน้า 2 จาก 3". */
  status: string;
}

export interface PagerProps {
  page: number;
  lastPage: number;
  /** URL of a page, so the pager works as links (like a date stepper). */
  href: (page: number) => string;
  labels: PagerLabels;
  testIdPrefix?: string;
}

const control =
  "inline-flex min-h-touch min-w-touch items-center justify-center gap-1.5 rounded-field border border-line-strong bg-surface px-3.5 text-sm font-medium text-ink no-underline hover:bg-page hover:no-underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand";
const disabled = "cursor-not-allowed text-muted opacity-60 hover:bg-surface";

/** ‹ ก่อนหน้า · หน้า X จาก Y · ถัดไป ›, as links. Nothing for a single page. */
export function Pager({ page, lastPage, href, labels, testIdPrefix = "pager" }: PagerProps) {
  if (lastPage <= 1) return null;
  const item = (target: number, enabled: boolean, text: string, kind: "prev" | "next") => {
    const content = (
      <>
        {kind === "prev" ? <span aria-hidden="true">‹</span> : null}
        <span className="max-sm:sr-only">{text}</span>
        {kind === "next" ? <span aria-hidden="true">›</span> : null}
      </>
    );
    return enabled ? (
      <Link
        href={href(target)}
        rel={kind}
        aria-label={text}
        data-testid={`${testIdPrefix}-${kind}`}
        className={control}
      >
        {content}
      </Link>
    ) : (
      <span
        role="link"
        aria-disabled="true"
        aria-label={text}
        data-testid={`${testIdPrefix}-${kind}`}
        className={cn(control, disabled)}
      >
        {content}
      </span>
    );
  };
  return (
    <nav
      aria-label={labels.nav}
      data-testid={testIdPrefix}
      className="flex items-center justify-between gap-3 max-md:justify-center"
    >
      {item(page - 1, page > 1, labels.prev, "prev")}
      <span
        aria-live="polite"
        data-testid={`${testIdPrefix}-status`}
        className="text-sm text-muted tabular-nums"
      >
        {labels.status}
      </span>
      {item(page + 1, page < lastPage, labels.next, "next")}
    </nav>
  );
}
