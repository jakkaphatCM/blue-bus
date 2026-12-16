"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useLocale, useTranslations } from "next-intl";
import type { Locale } from "@/lib/format-date";
import { provinceName } from "@/lib/station-label";
import { useState, type ReactNode } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { parseApiError } from "@/lib/api-error";
import { cn } from "@/lib/utils";
import { useStation } from "../api/use-stations";
import type { StationDetail } from "../types";
import { StationFormDialog } from "./station-form-dialog";
import { StationRoutesCard } from "./station-routes-card";
import { StationStatusBadge } from "./station-status-badge";
import { StationStatusCard } from "./station-status-card";

const LIST_HREF = "/admin/stations";

function BackLink() {
  const t = useTranslations("stations");
  return (
    <Link
      href={LIST_HREF}
      className="-ml-1 inline-flex min-h-touch items-center gap-1 self-start text-lead font-semibold text-brand no-underline"
    >
      <span aria-hidden="true">‹</span>
      {t("back")}
    </Link>
  );
}

function Skeleton() {
  return (
    <div aria-hidden="true" className="flex flex-col gap-4" data-testid="station-page-loading">
      <div className="h-8 w-64 animate-pulse rounded-field bg-divider/60" />
      {[0, 1].map((i) => (
        <div key={i} className="h-36 animate-pulse rounded-card border border-line bg-surface" />
      ))}
    </div>
  );
}

function NotFound() {
  const t = useTranslations();
  return (
    <div data-testid="station-not-found" className="flex flex-col gap-4">
      <BackLink />
      <div className="flex flex-col gap-2 rounded-card border-2 border-dashed border-divider p-6 text-center">
        <h1 className="text-heading font-bold">{t("errors.STATION_NOT_FOUND")}</h1>
        <p className="text-lead text-muted">{t("stations.notFoundBody")}</p>
      </div>
    </div>
  );
}

function Fact({
  label,
  className,
  children,
}: {
  label: string;
  className?: string;
  children: ReactNode;
}) {
  return (
    <div
      className={cn("grid grid-cols-[5.625rem_1fr] gap-3.5 md:grid-cols-[6.875rem_1fr]", className)}
    >
      <dt className="text-muted">{label}</dt>
      <dd className="leading-normal font-medium wrap-anywhere">{children}</dd>
    </div>
  );
}

/** "ข้อมูลสถานี": the fields, "แก้ไข" (the form dialog) and where the address shows. */
function StationInfoCard({ station }: { station: StationDetail }) {
  const t = useTranslations("stations.info");
  const tForm = useTranslations("stations.form");
  const locale = useLocale() as Locale;
  const [editing, setEditing] = useState(false);
  return (
    <section
      data-testid="station-info-card"
      aria-labelledby="station-info-title"
      className="flex flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:p-5"
    >
      <div className="flex items-center justify-between gap-3">
        <h2 id="station-info-title" className="text-base font-semibold">
          {t("title")}
        </h2>
        <Button
          intent="outline"
          size="sm"
          data-testid="station-edit"
          aria-label={t("editLabel")}
          onClick={() => {
            setEditing(true);
          }}
        >
          {t("edit")}
        </Button>
      </div>
      {/* Below md the names are in the page header already (mockup A, mobile). */}
      <dl className="flex flex-col gap-2 text-sm">
        <Fact label={tForm("nameTh")} className="max-md:hidden">
          {station.nameTh}
        </Fact>
        <Fact label={tForm("nameEn")} className="max-md:hidden">
          {station.nameEn ? <span lang="en">{station.nameEn}</span> : "–"}
        </Fact>
        <Fact label={tForm("province")}>{provinceName(station, locale)}</Fact>
        <Fact label={tForm("address")}>
          <span data-testid="station-address-text">{station.address}</span>
        </Fact>
      </dl>
      <p className="text-caption leading-normal text-muted">{t("addressHint")}</p>
      {editing ? (
        <StationFormDialog
          station={station}
          onClose={() => {
            setEditing(false);
          }}
          onSaved={() => {
            setEditing(false);
          }}
        />
      ) : null}
    </section>
  );
}

/** STN-01/03: one station: its details, the routes through it, and its status actions. */
export function StationPage({ stationId }: { stationId: string }) {
  const t = useTranslations("stations");
  const locale = useLocale() as Locale;
  const router = useRouter();
  const query = useStation(stationId);

  const error = query.error ? parseApiError(query.error) : null;
  if (error?.status === 404) return <NotFound />;
  if (query.isPending) return <Skeleton />;
  if (!query.data) {
    return (
      <div className="flex flex-col gap-4">
        <BackLink />
        <Alert tone="error">
          <div className="flex flex-wrap items-center gap-3">
            <span>{t("loadError")}</span>
            <Button intent="outline" size="sm" onClick={() => void query.refetch()}>
              {t("retry")}
            </Button>
          </div>
        </Alert>
      </div>
    );
  }

  const station = query.data;
  return (
    <div data-testid="station-page" className="flex flex-col gap-4 lg:gap-5">
      <BackLink />
      <div className="-mt-2 flex flex-col gap-1">
        <div className="flex items-center gap-3">
          <h1 className="min-w-0 text-heading leading-tight font-bold break-words lg:text-title">
            {station.nameTh}
          </h1>
          <StationStatusBadge status={station.status} testId="station-status" />
        </div>
        <span className="text-sm text-muted">
          {provinceName(station, locale)}
          {station.nameEn ? (
            <>
              {" · "}
              <span lang="en">{station.nameEn}</span>
            </>
          ) : null}
        </span>
      </div>
      <div className="flex flex-col gap-4 lg:grid lg:grid-cols-[minmax(0,1fr)_21.25rem] lg:items-start lg:gap-6">
        <div className="flex min-w-0 flex-col gap-4 lg:gap-5">
          <StationInfoCard station={station} />
          <StationRoutesCard station={station} />
        </div>
        <StationStatusCard
          station={station}
          onDeleted={() => {
            router.push(LIST_HREF);
          }}
        />
      </div>
    </div>
  );
}
