"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { useEffect, useMemo, useState } from "react";
import { useController, useForm, type Resolver } from "react-hook-form";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { useErrorText } from "@/hooks/use-error-text";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { parseApiError } from "@/lib/api-error";
import { bangkokDateKey } from "@/lib/bangkok-time";
import { cn } from "@/lib/utils";
import { useStations } from "../api/use-stations";
import { useTripSearch } from "../api/use-trip-search";
import {
  defaultReturnDate,
  followReturnDate,
  returnErrorResolved,
  searchFormSchema,
  toSearchUrl,
  type SearchCriteria,
  type SearchFormValues,
} from "../utils/search-params";
import { DateField } from "./date-field";
import { SearchSubmit } from "./search-submit";
import { useSearchNavigation } from "./search-pending";
import { StationField } from "./station-field";
import { TripTypeToggle } from "./trip-type-toggle";

export interface SearchFormProps {
  /** Prefill, e.g. from the results url. Date defaults to today. */
  initial?: Partial<SearchCriteria>;
  /**
   * The outbound trip already chosen for this search. It is kept in the url
   * while the search itself stays the same.
   */
  outId?: string | null;
  /** A destination picked outside the form; each new object fills "to" once. */
  picked?: PickedDestination | null;
}

export interface PickedDestination {
  stationId: string;
}

const FORM_FIELDS = ["from", "to", "date", "returnDate"] as const;

export function SearchForm({ initial, outId, picked }: SearchFormProps) {
  const t = useTranslations("search");
  const router = useRouter();
  const navigation = useSearchNavigation();
  const locale = useTimeLocale();
  const { fieldError, formError } = useErrorText();
  // Fixed for this mount; Bangkok "today" is also the earliest selectable day.
  const [today] = useState(() => bangkokDateKey(new Date()));
  const schema = useMemo(() => searchFormSchema(today), [today]);

  const stations = useStations();
  const {
    control,
    handleSubmit,
    setError,
    clearErrors,
    setValue,
    getValues,
    setFocus,
    formState: { errors, isSubmitting },
  } = useForm<SearchFormValues>({
    // The schema leaves the round-trip fields optional so one-way input stays valid.
    resolver: zodResolver(schema) as Resolver<SearchFormValues>,
    defaultValues: {
      from: initial?.from ?? "",
      to: initial?.to ?? "",
      date: initial?.date ?? today,
      tripType: initial?.returnDate ? "round" : "one-way",
      returnDate: initial?.returnDate ?? "",
    },
  });
  const { field: fromField } = useController({ control, name: "from" });
  const { field: toField } = useController({ control, name: "to" });
  const { field: dateField } = useController({ control, name: "date" });
  const { field: returnField } = useController({ control, name: "returnDate" });
  const { field: typeField } = useController({ control, name: "tripType" });
  const isRound = typeField.value === "round";

  // The results url's search shares its cache entry with TripResults. If the
  // API rejects it, show the field errors under the matching fields.
  const urlSearch = useTripSearch(
    initial?.from && initial.to && initial.date
      ? { from: initial.from, to: initial.to, date: initial.date }
      : null,
  );
  useEffect(() => {
    if (!urlSearch.error) return;
    for (const f of parseApiError(urlSearch.error).fields) {
      const field = FORM_FIELDS.find((name) => name === f.field);
      if (field) setError(field, { type: "server", message: f.code });
    }
  }, [urlSearch.error, setError]);

  useEffect(() => {
    if (!picked) return;
    clearErrors("to");
    setValue("to", picked.stationId, { shouldDirty: true });
    // The two ends must differ, so a pick equal to the origin frees the origin.
    if (getValues("from") === picked.stationId) setValue("from", "", { shouldDirty: true });
    // Focus also scrolls the form back into view; go to what is still missing.
    setFocus(getValues("from") === "" ? "from" : "date");
  }, [picked, clearErrors, setValue, getValues, setFocus]);

  const onValid = (values: SearchFormValues) => {
    const criteria: SearchCriteria = { from: values.from, to: values.to, date: values.date };
    if (values.tripType === "round") criteria.returnDate = values.returnDate;
    // The chosen outbound trip stays only while the outbound search is unchanged.
    const keepOut =
      values.tripType === "round" &&
      values.from === initial?.from &&
      values.to === initial.to &&
      values.date === initial.date;
    const url = toSearchUrl(criteria, keepOut ? outId : null);
    navigation.start(() => {
      router.push(url);
    });
  };

  const swap = () => {
    const [a, b] = getValues(["from", "to"]);
    setValue("from", b, { shouldDirty: true });
    setValue("to", a, { shouldDirty: true });
  };

  const stationList = stations.data ?? [];
  // A choice clears that field's error (also a server one from the url's
  // search); once the form was submitted, onChange re-validates it.
  const choose = (field: (typeof FORM_FIELDS)[number], onChange: (v: string) => void) => {
    return (next: string) => {
      clearErrors(field);
      onChange(next);
    };
  };

  return (
    <form
      role="search"
      aria-label={t("formLabel")}
      data-testid="search-form"
      noValidate
      onSubmit={(e) => {
        void handleSubmit(onValid)(e);
      }}
      className="flex flex-col gap-2.5 rounded-card border border-line bg-surface p-3 min-[390px]:p-3.5 lg:gap-3.5 lg:rounded-2xl lg:px-6 lg:pt-5 lg:pb-6"
    >
      <div className="flex items-center">
        <TripTypeToggle
          value={typeField.value}
          onChange={(next) => {
            clearErrors("returnDate");
            typeField.onChange(next);
            // Round trip with no return date yet: prefill the day after departure.
            if (next === "round" && getValues("returnDate") === "") {
              setValue("returnDate", defaultReturnDate(getValues("date"), today));
            }
          }}
        />
      </div>

      {stations.isError ? (
        <Alert tone="error" data-testid="stations-error">
          <span className="flex flex-wrap items-center gap-3">
            {t("stationsError")}
            <Button
              intent="outline"
              size="sm"
              onClick={() => void stations.refetch()}
              data-testid="stations-retry"
            >
              {t("retry")}
            </Button>
          </span>
        </Alert>
      ) : null}

      <div
        className={cn(
          "grid gap-2.5 lg:items-stretch",
          // Round trip adds a date column; the button wraps under it below xl.
          isRound
            ? "lg:grid-cols-[1fr_auto_1fr_11.875rem_11.875rem] xl:grid-cols-[1fr_auto_1fr_11.875rem_11.875rem_9.375rem]"
            : "lg:grid-cols-[1fr_auto_1fr_11.875rem_9.375rem]",
        )}
      >
        <div className="relative flex flex-col gap-1.5 lg:contents">
          <StationField
            kind="from"
            stations={stationList}
            loading={stations.isPending}
            failed={stations.isError}
            locale={locale}
            value={fromField.value}
            otherValue={toField.value}
            error={fieldError("from", errors.from)}
            onSelect={choose("from", fromField.onChange)}
            onBlur={fromField.onBlur}
            ref={fromField.ref}
          />
          <button
            type="button"
            aria-label={t("swap")}
            data-testid="search-swap"
            onClick={swap}
            className="absolute top-1/2 right-3 z-10 flex size-touch -translate-y-1/2 items-center justify-center rounded-full border border-divider bg-surface text-brand lg:static lg:translate-y-0 lg:self-center"
          >
            <svg
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="2"
              strokeLinecap="round"
              strokeLinejoin="round"
              aria-hidden="true"
              className="size-5 lg:hidden"
            >
              <path d="M7 4v16M7 20l-3-3M7 20l3-3M17 20V4M17 4l-3 3M17 4l3 3" />
            </svg>
            <svg
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="2"
              strokeLinecap="round"
              strokeLinejoin="round"
              aria-hidden="true"
              className="size-5 hidden lg:block"
            >
              <path d="M4 7h16M20 7l-3-3M20 7l-3 3M20 17H4M4 17l3-3M4 17l3 3" />
            </svg>
          </button>
          <StationField
            kind="to"
            stations={stationList}
            loading={stations.isPending}
            failed={stations.isError}
            locale={locale}
            value={toField.value}
            otherValue={fromField.value}
            error={fieldError("to", errors.to)}
            onSelect={choose("to", toField.onChange)}
            onBlur={toField.onBlur}
            ref={toField.ref}
          />
        </div>
        <DateField
          kind="depart"
          value={dateField.value}
          min={today}
          locale={locale}
          error={fieldError("date", errors.date)}
          onSelect={(next) => {
            const prev = getValues("date");
            choose("date", dateField.onChange)(next);
            // A prefilled (or empty) return follows the departure; a return
            // the user picked stays.
            if (getValues("tripType") === "round") {
              const followed = followReturnDate(prev, next, getValues("returnDate"), today);
              if (followed !== null) setValue("returnDate", followed);
            }
            // Moving the departure back to or before the return date ends a
            // "return before departure" error on the return field.
            if (returnErrorResolved(next, getValues("returnDate"), errors.returnDate?.message)) {
              clearErrors("returnDate");
            }
          }}
          onBlur={dateField.onBlur}
          ref={dateField.ref}
        />
        {isRound ? (
          <DateField
            kind="return"
            value={returnField.value}
            min={dateField.value || today}
            locale={locale}
            error={fieldError("returnDate", errors.returnDate)}
            onSelect={choose("returnDate", returnField.onChange)}
            onBlur={returnField.onBlur}
            ref={returnField.ref}
          />
        ) : null}
        <SearchSubmit
          label={t("submit")}
          busy={isSubmitting || navigation.pending || urlSearch.isLoading}
          className={cn(isRound && "lg:col-span-5 xl:col-span-1")}
        />
      </div>

      {errors.root?.message ? (
        <Alert tone="error" data-testid="form-error">
          {formError(errors.root.message)}
        </Alert>
      ) : null}
    </form>
  );
}
