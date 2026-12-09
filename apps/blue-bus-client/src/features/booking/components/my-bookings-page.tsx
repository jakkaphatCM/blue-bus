"use client";

import { useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useTranslations } from "next-intl";
import { useCallback } from "react";
import { Button } from "@/components/button";
import { PageMain } from "@/components/page-main";
import { orderKeys } from "@/hooks/use-current-order";
import { bookingKeys } from "@/lib/booking-keys";
import { cn } from "@/lib/utils";
import type { BookingTab } from "@/types/booking";
import { useBookingList } from "../api/use-bookings";
import { parseBookingTab } from "../utils/booking-list";
import { BookingListEmpty, BookingListError, BookingListLoading } from "./booking-list-states";
import { BookingSummaryCard } from "./booking-summary-card";

const TABS: { tab: BookingTab; href: string; label: "tabUpcoming" | "tabHistory" }[] = [
  { tab: "upcoming", href: "/bookings", label: "tabUpcoming" },
  { tab: "history", href: "/bookings?tab=history", label: "tabHistory" },
];

/** The segmented control: one link per tab, since each tab is its own URL. */
function BookingTabs({ active }: { active: BookingTab }) {
  const t = useTranslations("myBookings");
  return (
    <nav
      aria-label={t("title")}
      className="flex gap-1 rounded-xl bg-line p-1 lg:w-90 lg:self-start"
    >
      {TABS.map(({ tab, href, label }) => {
        const on = tab === active;
        return (
          <Link
            key={tab}
            href={href}
            aria-current={on ? "page" : undefined}
            data-testid={`bookings-tab-${tab}`}
            className={cn(
              "flex min-h-10 flex-1 items-center justify-center rounded-[0.5625rem] px-2 text-center text-lead font-semibold text-muted no-underline hover:text-ink hover:no-underline",
              on && "bg-surface text-ink shadow-[0_1px_2px_rgb(15_23_42/0.12)]",
            )}
          >
            {t(label)}
          </Link>
        );
      })}
    </nav>
  );
}

function BookingList({ tab }: { tab: BookingTab }) {
  const t = useTranslations("myBookings");
  const queryClient = useQueryClient();
  const query = useBookingList(tab);

  // A pending card ran out (a second ago, so the server's deadline has passed
  // too): both tabs and the current order (the resume banner) are stale. A
  // refetch that still reads it pending makes the card ask again.
  const onExpired = useCallback(() => {
    void queryClient.invalidateQueries({ queryKey: [...bookingKeys.all, "list"] });
    void queryClient.invalidateQueries({ queryKey: orderKeys.current() });
  }, [queryClient]);

  if (query.data) {
    if (query.data.length === 0) return <BookingListEmpty tab={tab} />;
    return (
      <>
        <div className="flex flex-col gap-3">
          {query.data.map(({ summary, receivedAt }) => (
            <BookingSummaryCard
              key={summary.id}
              summary={summary}
              tab={tab}
              receivedAt={receivedAt}
              onExpired={onExpired}
            />
          ))}
        </div>
        {query.hasNextPage ? (
          <div className="flex flex-col items-center gap-2">
            {/* A failed page keeps the button: clicking it again retries. */}
            {query.isFetchNextPageError && !query.isFetchingNextPage ? (
              <p
                role="alert"
                data-testid="bookings-load-more-error"
                className="text-center text-sm text-danger"
              >
                {t("loadMoreError")}
              </p>
            ) : null}
            <Button
              intent="outline"
              data-testid="bookings-load-more"
              disabled={query.isFetchingNextPage}
              onClick={() => void query.fetchNextPage()}
              className="rounded-full border-divider px-5.5 text-lead font-semibold"
            >
              {t("loadMore")}
            </Button>
          </div>
        ) : null}
      </>
    );
  }
  if (query.isError) return <BookingListError onRetry={() => void query.refetch()} />;
  return <BookingListLoading />;
}

/** `/bookings` (M1/M2, D1/D2): the customer's bookings, upcoming or history. */
export function MyBookingsPage() {
  const t = useTranslations("myBookings");
  const tab = parseBookingTab(useSearchParams().get("tab"));
  return (
    <PageMain
      data-testid="my-bookings-page"
      className="gap-3.5 pt-4 pb-6 lg:max-w-240 lg:gap-4.5 lg:pt-7 lg:pb-10"
    >
      <h1 className="text-title font-bold">{t("title")}</h1>
      <BookingTabs active={tab} />
      {/* Keyed so a tab switch starts from its own query state. */}
      <BookingList key={tab} tab={tab} />
    </PageMain>
  );
}
