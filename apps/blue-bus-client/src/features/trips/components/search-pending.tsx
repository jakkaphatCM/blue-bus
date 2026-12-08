"use client";

import { createContext, useContext, useTransition, type ReactNode } from "react";

interface SearchNavigation {
  /** A new search is on its way: the route is changing and the old results are stale. */
  pending: boolean;
  /** Runs the navigation of a submitted search as a transition. */
  start: (navigate: () => void) => void;
}

const SearchNavigationContext = createContext<SearchNavigation | null>(null);

/**
 * Shares one search transition between the form and the results on `/trips`,
 * so the results switch to their skeleton the moment a new search is
 * submitted, not only once the new route has rendered.
 */
export function SearchNavigationProvider({ children }: { children: ReactNode }) {
  const [pending, start] = useTransition();
  return <SearchNavigationContext value={{ pending, start }}>{children}</SearchNavigationContext>;
}

/** The shared search transition, or a local one outside the provider (the home page). */
export function useSearchNavigation(): SearchNavigation {
  const shared = useContext(SearchNavigationContext);
  const [pending, start] = useTransition();
  return shared ?? { pending, start };
}
