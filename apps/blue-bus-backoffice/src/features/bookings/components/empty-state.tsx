import Link from "next/link";
import { useTranslations } from "next-intl";

/**
 * LE: no booking matches the search or filters (with "ล้างตัวกรอง", which
 * clears the search too), or there are no bookings at all.
 */
export function EmptyState({ filtered }: { filtered: boolean }) {
  const t = useTranslations("bookings");
  return (
    <div
      data-testid="bookings-empty"
      className="flex min-h-40 flex-col items-center justify-center gap-1.5 rounded-card border-2 border-dashed border-divider p-6 text-center text-sm text-muted"
    >
      <b className="text-lead font-semibold text-ink">
        {filtered ? t("empty.filteredTitle") : t("empty.noneTitle")}
      </b>
      <span>{filtered ? t("empty.filteredBody") : t("empty.noneBody")}</span>
      {filtered ? (
        <Link
          href="/admin/bookings"
          replace
          data-testid="bookings-empty-clear"
          className="mt-1 inline-flex min-h-touch items-center px-2 font-semibold text-brand"
        >
          {t("filters.clear")}
        </Link>
      ) : null}
    </div>
  );
}
