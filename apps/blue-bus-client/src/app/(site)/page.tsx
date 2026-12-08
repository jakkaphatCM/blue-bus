import { PageMain } from "@/components/page-main";
import { HoldResumeBanner } from "@/features/seat-hold";
import { parseSearchParams, SearchForm } from "@/features/trips";
import { bangkokDateKey } from "@/lib/bangkok-time";
import { firstParam, prefillDate, type SearchParamValue } from "@/lib/search-params";

interface HomePageProps {
  searchParams: Promise<Record<string, SearchParamValue>>;
}

export async function HomePage({ searchParams }: HomePageProps) {
  const query = await searchParams;
  const params = new URLSearchParams();
  for (const key of ["from", "to", "date", "return", "out"]) {
    const value = firstParam(query[key]);
    if (value !== undefined) params.set(key, value);
  }
  // Only prefills the form (a cancelled hold sends its trip's filters here).
  // Nothing is searched.
  const today = bangkokDateKey(new Date());
  const { criteria } = parseSearchParams(params, today);
  // A past or invalid date falls back to today, like a missing one.
  const date = prefillDate(criteria.date, today);
  if (date) criteria.date = date;
  else delete criteria.date;
  return (
    <>
      <HoldResumeBanner />
      <PageMain className="gap-3.5 px-4 pt-4 pb-8 lg:max-w-6xl lg:py-6">
        <SearchForm key={params.toString()} initial={criteria} />
      </PageMain>
    </>
  );
}

// Next.js requires route files as default exports (eslint carve-out).
export default HomePage;
