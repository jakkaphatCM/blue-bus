import Link from "next/link";
import { cn } from "@/lib/utils";
import { pageItems } from "./page-items";

export interface PagerLabels {
  /** The nav landmark's accessible name. */
  nav: string;
  prev: string;
  next: string;
  /** Already formatted, e.g. "หน้า 2 จาก 3"; shown on small screens in place of the numbers. */
  status: string;
  /** Accessible name of a numbered link, e.g. "หน้า 3". */
  page: (page: number) => string;
}

export interface PagerProps {
  page: number;
  lastPage: number;
  /** URL of a page, so the pager works as links (like a date stepper). */
  href: (page: number) => string;
  labels: PagerLabels;
  testIdPrefix?: string;
}

const cell =
  "inline-flex size-11 items-center justify-center rounded-field text-base text-ink tabular-nums no-underline hover:no-underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand";
const linkCell = "hover:bg-page hover:text-ink";

function Chevron({ kind }: { kind: "prev" | "next" }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.75"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className="size-5"
    >
      <path d={kind === "prev" ? "M15 5l-7 7 7 7" : "M9 5l7 7-7 7"} />
    </svg>
  );
}

/**
 * ‹ 1 2 3 4 5 ••• 9 ›, as links: bare numbers, the current page outlined in
 * the brand colour, a gap as three dots. Below md only ‹ หน้า X จาก Y ›.
 * Nothing for a single page. The caller places it (the trip list: far right).
 */
export function Pager({ page, lastPage, href, labels, testIdPrefix = "pager" }: PagerProps) {
  if (lastPage <= 1) return null;
  const item = (target: number, enabled: boolean, text: string, kind: "prev" | "next") =>
    enabled ? (
      <Link
        href={href(target)}
        rel={kind}
        aria-label={text}
        data-testid={`${testIdPrefix}-${kind}`}
        className={cn(cell, linkCell)}
      >
        <Chevron kind={kind} />
      </Link>
    ) : (
      <span
        role="link"
        aria-disabled="true"
        aria-label={text}
        data-testid={`${testIdPrefix}-${kind}`}
        className={cn(cell, "cursor-not-allowed text-disabled")}
      >
        <Chevron kind={kind} />
      </span>
    );
  return (
    <nav
      aria-label={labels.nav}
      data-testid={testIdPrefix}
      className="flex items-center gap-1 max-md:justify-center"
    >
      {item(page - 1, page > 1, labels.prev, "prev")}
      <span
        aria-live="polite"
        data-testid={`${testIdPrefix}-status`}
        className="px-2 text-sm text-muted tabular-nums md:sr-only"
      >
        {labels.status}
      </span>
      <ol className="flex items-center gap-1 max-md:hidden">
        {pageItems(page, lastPage).map((it, i) => (
          <li key={`${String(it)}-${String(i)}`}>
            {it === "…" ? (
              <span aria-hidden="true" className={cn(cell, "gap-1 text-faint")}>
                <span className="size-1.5 rounded-full bg-current" />
                <span className="size-1.5 rounded-full bg-current" />
                <span className="size-1.5 rounded-full bg-current" />
              </span>
            ) : it === page ? (
              <span
                aria-current="page"
                aria-label={labels.page(it)}
                data-testid={`${testIdPrefix}-page-${String(it)}`}
                className={cn(cell, "border-[1.5px] border-brand font-semibold text-brand")}
              >
                {it}
              </span>
            ) : (
              <Link
                href={href(it)}
                aria-label={labels.page(it)}
                data-testid={`${testIdPrefix}-page-${String(it)}`}
                className={cn(cell, linkCell)}
              >
                {it}
              </Link>
            )}
          </li>
        ))}
      </ol>
      {item(page + 1, page < lastPage, labels.next, "next")}
    </nav>
  );
}
