"use client";

import Link from "next/link";
import { useTranslations } from "next-intl";
import { useEffect, useRef, useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { parseApiError } from "@/lib/api-error";
import { cn } from "@/lib/utils";
import { useStaffMember } from "../api/use-staff";
import { takeOneTimePassword } from "../store/one-time-password";
import type { StaffStatus, StaffTripScope } from "../types";
import { AccountCard } from "./account-card";
import { HomeStationsCard } from "./home-stations-card";
import { Note } from "./note";
import { OneTimePasswordPanel } from "./one-time-password-panel";
import { PresetForm } from "./preset-form";
import { StaffTrips } from "./staff-trips";

const LIST_HREF = "/admin/staff";

function BackLink() {
  const t = useTranslations("staff");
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

const STATUS_TONE: Record<StaffStatus, string> = {
  active: "border-[#86efac] bg-[#f0fdf4] text-[#166534]",
  inactive: "border-divider bg-[#f1f5f9] text-muted",
};

function StatusBadge({ status }: { status: StaffStatus }) {
  const t = useTranslations("staff.status");
  return (
    <span
      data-testid="staff-status"
      className={cn(
        "inline-flex items-center rounded-full border px-2.5 py-1 text-caption font-semibold whitespace-nowrap",
        STATUS_TONE[status],
      )}
    >
      {t(status)}
    </span>
  );
}

function Skeleton() {
  return (
    <div aria-hidden="true" className="flex flex-col gap-4" data-testid="staff-page-loading">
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
    <div data-testid="staff-not-found" className="flex flex-col gap-4">
      <BackLink />
      <div className="flex flex-col gap-2 rounded-card border-2 border-dashed border-divider p-6 text-center">
        <h1 className="text-heading font-bold">{t("errors.STAFF_NOT_FOUND")}</h1>
        <p className="text-lead text-muted">{t("staff.notFoundBody")}</p>
      </div>
    </div>
  );
}

/** S2/S6/S7 (desktop) and S9 (mobile): one staff member's preset, home stations and trips. */
export function StaffPage({
  staffId,
  scope = "upcoming",
}: {
  staffId: string;
  /** The extra-trips tab, from `?scope=past`. */
  scope?: StaffTripScope;
}) {
  const t = useTranslations("staff");
  const query = useStaffMember(staffId);
  // The created member's one-time password (C2). Taken once, in an effect with a
  // ref guard so Strict Mode's second effect run does not find the store empty.
  const [created, setCreated] = useState<string | null>(null);
  const takenFor = useRef<string | null>(null);
  useEffect(() => {
    if (takenFor.current === staffId) return;
    takenFor.current = staffId;
    setCreated(takeOneTimePassword(staffId));
  }, [staffId]);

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

  const member = query.data;
  return (
    <div data-testid="staff-page" className="flex flex-col gap-4 lg:gap-5">
      <BackLink />
      <div className="-mt-2 flex flex-col gap-1">
        <div className="flex items-center justify-between gap-3">
          <h1 className="min-w-0 text-heading leading-tight font-bold break-words lg:text-title">
            {member.name}
          </h1>
          <StatusBadge status={member.status} />
        </div>
        <span className="text-sm wrap-anywhere text-muted">{member.email}</span>
      </div>
      {member.status === "inactive" ? (
        // A standing fact about the page, not an event: no live announcement.
        <Alert tone="warn" role="note" data-testid="staff-inactive-notice">
          {t("inactiveNotice")}
        </Alert>
      ) : null}
      {created ? (
        <OneTimePasswordPanel variant="created" name={member.name} password={created} />
      ) : null}
      <AccountCard member={member} />
      <PresetForm member={member} />
      {member.preset === "supervisor" ? (
        <Note testId="staff-supervisor-note">{t("presetSection.supervisorNote")}</Note>
      ) : null}
      <HomeStationsCard member={member} />
      <StaffTrips member={member} scope={scope} />
    </div>
  );
}
