"use client";

import { useState } from "react";
import type { SearchCriteria } from "../utils/search-params";
import { DestinationList } from "./destination-list";
import { SearchForm, type PickedDestination } from "./search-form";

/** The home page's search form with the destination shortcuts that fill it. */
export function HomeSearch({ initial }: { initial?: Partial<SearchCriteria> }) {
  const [picked, setPicked] = useState<PickedDestination | null>(null);
  return (
    <>
      <SearchForm initial={initial} picked={picked} />
      <DestinationList
        onPick={(stationId) => {
          setPicked({ stationId });
        }}
      />
    </>
  );
}
