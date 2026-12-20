import { HoldResumeBanner } from "@/features/seat-hold";
import { HomeGuide, HomeHero, HomeSearch, parseSearchParams } from "@/features/trips";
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
      <main className="flex flex-1 flex-col">
        <HomeHero />
        <div className="relative mx-auto -mt-16 flex w-full max-w-6xl flex-col gap-8 px-4 pb-10 lg:gap-12 lg:pb-16">
          <HomeSearch key={params.toString()} initial={criteria} />
          <HomeGuide />
        </div>
      </main>
    </>
  );
}

// Next.js requires route files as default exports (eslint carve-out).
export default HomePage;
