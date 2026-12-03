"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { useEffect, useMemo, useState } from "react";
import { useController, useForm } from "react-hook-form";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { useErrorText } from "@/hooks/use-error-text";
import { useTimeLocale } from "@/hooks/use-time-locale";
import { parseApiError } from "@/lib/api-error";
import { bangkokDateKey } from "@/lib/bangkok-time";
import { useStations } from "../api/use-stations";
import { useTripSearch } from "../api/use-trip-search";
import {
  MIN_PAX,
  searchFormSchema,
  toSearchUrl,
  type SearchCriteria,
} from "../utils/search-params";
import { DateField } from "./date-field";
import { PassengerDialog } from "./passenger-dialog";
import { StationField } from "./station-field";
import { TripTypeToggle } from "./trip-type-toggle";

export interface SearchFormProps {
  /** Prefill, e.g. from the results url. Date defaults to today, pax to 1. */
  initial?: Partial<SearchCriteria>;
}

const FORM_FIELDS = ["from", "to", "date"] as const;

export function SearchForm({ initial }: SearchFormProps) {
  const t = useTranslations("search");
  const router = useRouter();
  const locale = useTimeLocale();
  const { fieldError, formError } = useErrorText();
  // Fixed for this mount; Bangkok "today" is also the earliest selectable day.
  const [today] = useState(() => bangkokDateKey(new Date()));
  const schema = useMemo(() => searchFormSchema(today), [today]);
  const [paxOpen, setPaxOpen] = useState(false);

  const stations = useStations();
  const {
    control,
    handleSubmit,
    setError,
    clearErrors,
    setValue,
    watch,
    getValues,
    formState: { errors, isSubmitting },
  } = useForm<SearchCriteria>({
    resolver: zodResolver(schema),
    defaultValues: {
      from: initial?.from ?? "",
      to: initial?.to ?? "",
      date: initial?.date ?? today,
      pax: initial?.pax ?? MIN_PAX,
    },
  });
  const { field: fromField } = useController({ control, name: "from" });
  const { field: toField } = useController({ control, name: "to" });
  const { field: dateField } = useController({ control, name: "date" });
  const pax = watch("pax");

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

  const onValid = (values: SearchCriteria) => {
    router.push(toSearchUrl(values));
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
      <div className="flex flex-wrap items-center justify-between gap-1.5 min-[390px]:gap-2 lg:justify-start lg:gap-2.5">
        <TripTypeToggle />
        <button
          type="button"
          aria-haspopup="dialog"
          data-testid="search-pax-open"
          onClick={() => {
            setPaxOpen(true);
          }}
          className="relative flex h-9.5 shrink-0 items-center gap-1 rounded-full border border-divider bg-surface pr-2 pl-2.5 text-sm whitespace-nowrap text-ink before:absolute before:inset-x-0 before:-inset-y-0.75 before:content-[''] min-[390px]:gap-1.5 min-[390px]:pr-2.5 min-[390px]:pl-3.5"
        >
          {t("pax", { count: pax })}
          <svg
            width="16"
            height="16"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="2.5"
            strokeLinecap="round"
            className="text-brand"
            aria-hidden="true"
          >
            <path d="M6 9l6 6 6-6" />
          </svg>
        </button>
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

      <div className="grid gap-2.5 lg:grid-cols-[1fr_auto_1fr_190px_150px] lg:items-stretch">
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
              width="20"
              height="20"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="2"
              strokeLinecap="round"
              strokeLinejoin="round"
              aria-hidden="true"
              className="lg:hidden"
            >
              <path d="M7 4v16M7 20l-3-3M7 20l3-3M17 20V4M17 4l-3 3M17 4l3 3" />
            </svg>
            <svg
              width="20"
              height="20"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="2"
              strokeLinecap="round"
              strokeLinejoin="round"
              aria-hidden="true"
              className="hidden lg:block"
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
          value={dateField.value}
          min={today}
          locale={locale}
          error={fieldError("date", errors.date)}
          onSelect={choose("date", dateField.onChange)}
          onBlur={dateField.onBlur}
          ref={dateField.ref}
        />
        <Button
          type="submit"
          size="lg"
          data-testid="search-submit"
          disabled={isSubmitting}
          className="text-base lg:h-auto lg:text-xl"
        >
          {t("submit")}
        </Button>
      </div>

      {errors.root?.message ? (
        <Alert tone="error" data-testid="form-error">
          {formError(errors.root.message)}
        </Alert>
      ) : null}

      <PassengerDialog
        open={paxOpen}
        pax={pax}
        onChange={(next) => {
          setValue("pax", next, { shouldDirty: true });
        }}
        onClose={() => {
          setPaxOpen(false);
        }}
      />
    </form>
  );
}
