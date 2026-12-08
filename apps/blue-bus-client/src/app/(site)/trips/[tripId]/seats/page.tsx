import { getTranslations } from "next-intl/server";
import { parseSeatList, SeatPage, type SeatPageLeg } from "@/features/seat-hold";
import { firstParam, type SearchParamValue } from "@/lib/search-params";

interface SeatsPageProps {
  params: Promise<{ tripId: string }>;
  searchParams: Promise<Record<string, SearchParamValue>>;
}

export async function generateMetadata() {
  const t = await getTranslations("seats");
  return { title: t("title") };
}

export async function SeatsPage({ params, searchParams }: SeatsPageProps) {
  const [{ tripId }, query] = await Promise.all([params, searchParams]);
  // `?return=` makes it a round trip. One equal to the outbound is passed on:
  // the page shows the not-found state on the return tab.
  const returnParam = firstParam(query.return);
  const returnId = returnParam === "" ? undefined : returnParam;
  const legs: SeatPageLeg[] = [{ tripId, initialSeats: parseSeatList(firstParam(query.seats)) }];
  if (returnId) {
    legs.push({ tripId: returnId, initialSeats: parseSeatList(firstParam(query.returnSeats)) });
  }
  return (
    // Keyed by both trips so other trips start with a fresh selection and streams.
    // A legacy `?pax=` is ignored: the passenger count is the seats picked.
    <SeatPage key={`${tripId}+${returnId ?? ""}`} legs={legs} />
  );
}

// Next.js requires route files as default exports (eslint carve-out).
export default SeatsPage;
