"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { parseApiError } from "@/lib/api-error";
import { useBus } from "../api/use-buses";
import { BusImagesCard } from "./bus-images-card";
import { BusInfoCard } from "./bus-info-card";
import { BusLayoutCard } from "./bus-layout-card";
import { BusStatusBadge } from "./bus-status-badge";
import { BusStatusCard } from "./bus-status-card";

const LIST_HREF = "/admin/buses";

function BackLink() {
  const t = useTranslations("buses");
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
    <div aria-hidden="true" className="flex flex-col gap-4" data-testid="bus-page-loading">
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
    <div data-testid="bus-not-found" className="flex flex-col gap-4">
      <BackLink />
      <div className="flex flex-col gap-2 rounded-card border-2 border-dashed border-divider p-6 text-center">
        <h1 className="text-heading font-bold">{t("errors.BUS_NOT_FOUND")}</h1>
        <p className="text-lead text-muted">{t("buses.notFoundBody")}</p>
      </div>
    </div>
  );
}

/** BUS-01/03/05: one bus: its details, images, seat layout, and status actions. */
export function BusPage({ busId }: { busId: string }) {
  const t = useTranslations("buses");
  const router = useRouter();
  const query = useBus(busId);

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

  const bus = query.data;
  return (
    <div data-testid="bus-page" className="flex flex-col gap-4 lg:gap-5">
      <BackLink />
      <div className="-mt-2 flex flex-wrap items-center gap-x-3 gap-y-1">
        <h1 className="min-w-0 text-heading leading-tight font-bold break-words lg:text-title">
          {bus.plate}
        </h1>
        <BusStatusBadge status={bus.status} testId="bus-status" />
      </div>
      <div className="flex flex-col gap-4 lg:grid lg:grid-cols-[minmax(0,1fr)_21.25rem] lg:items-start lg:gap-6">
        <div className="flex min-w-0 flex-col gap-4 lg:gap-5">
          <BusInfoCard bus={bus} />
          <BusImagesCard bus={bus} />
          <BusLayoutCard bus={bus} />
        </div>
        <BusStatusCard
          bus={bus}
          onDeleted={() => {
            router.replace(LIST_HREF);
          }}
        />
      </div>
    </div>
  );
}
