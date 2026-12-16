"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useLocale, useTranslations } from "next-intl";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { RouteArrow } from "@/components/route-arrow";
import { parseApiError } from "@/lib/api-error";
import type { Locale } from "@/lib/format-date";
import { provinceName, stationName } from "@/lib/station-label";
import { useRoute } from "../api/use-routes";
import { RouteInfoCard } from "./route-info-card";
import { RouteStatusBadge } from "./route-status-badge";
import { RouteStatusCard } from "./route-status-card";

const LIST_HREF = "/admin/routes";

function BackLink() {
  const t = useTranslations("routes");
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
    <div aria-hidden="true" className="flex flex-col gap-4" data-testid="route-page-loading">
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
    <div data-testid="route-not-found" className="flex flex-col gap-4">
      <BackLink />
      <div className="flex flex-col gap-2 rounded-card border-2 border-dashed border-divider p-6 text-center">
        <h1 className="text-heading font-bold">{t("errors.ROUTE_NOT_FOUND")}</h1>
        <p className="text-lead text-muted">{t("routes.notFoundBody")}</p>
      </div>
    </div>
  );
}

/** RTE-01/03: one route: its stations, return route, and status actions. */
export function RoutePage({ routeId }: { routeId: string }) {
  const t = useTranslations("routes");
  const locale = useLocale() as Locale;
  const router = useRouter();
  const query = useRoute(routeId);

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

  const route = query.data;
  return (
    <div data-testid="route-page" className="flex flex-col gap-4 lg:gap-5">
      <BackLink />
      <div className="-mt-2 flex flex-col gap-1">
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
          <h1 className="min-w-0 text-heading leading-tight font-bold break-words lg:text-title">
            {stationName(route.origin, locale)} <RouteArrow />{" "}
            {stationName(route.destination, locale)}
          </h1>
          <RouteStatusBadge status={route.status} testId="route-status" />
        </div>
        <span className="text-sm text-muted">
          {provinceName(route.origin, locale)} <RouteArrow />{" "}
          {provinceName(route.destination, locale)}
        </span>
      </div>
      {route.status === "active" && !route.usable ? (
        <Alert tone="warn" data-testid="route-unusable">
          {t("unusable")}
        </Alert>
      ) : null}
      <div className="flex flex-col gap-4 lg:grid lg:grid-cols-[minmax(0,1fr)_21.25rem] lg:items-start lg:gap-6">
        <div className="flex min-w-0 flex-col gap-4 lg:gap-5">
          <RouteInfoCard route={route} />
        </div>
        <RouteStatusCard
          route={route}
          onDeleted={() => {
            router.push(LIST_HREF);
          }}
        />
      </div>
    </div>
  );
}
