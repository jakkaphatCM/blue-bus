"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { useState } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { cn } from "@/lib/utils";
import { useStaffList } from "../api/use-staff";
import type { StaffStatus } from "../types";
import { CreateStaffDialog } from "./create-staff-dialog";
import { StaffCard } from "./staff-card";
import { StaffTable } from "./staff-table";

const TABS: readonly StaffStatus[] = ["active", "inactive"];

function tabHref(status: StaffStatus): string {
  return status === "active" ? "/admin/staff" : "/admin/staff?status=inactive";
}

function Tabs({ active }: { active: StaffStatus }) {
  const t = useTranslations("staff");
  return (
    <nav
      aria-label={t("statusTabs.label")}
      className="flex gap-1 self-start rounded-xl bg-divider/60 p-1 max-md:self-stretch"
    >
      {TABS.map((status) => (
        <Link
          key={status}
          href={tabHref(status)}
          aria-current={status === active ? "page" : undefined}
          data-testid={`staff-tab-${status}`}
          className={cn(
            "flex min-h-10 flex-1 items-center justify-center rounded-lg px-3.5 text-lead font-semibold whitespace-nowrap no-underline hover:no-underline",
            status === active ? "bg-surface text-ink shadow-sm" : "text-muted hover:text-ink",
          )}
        >
          {t(`statusTabs.${status}`)}
        </Link>
      ))}
    </nav>
  );
}

function Skeleton() {
  return (
    <div aria-hidden="true" className="flex flex-col gap-3" data-testid="staff-loading">
      {[0, 1, 2].map((i) => (
        <div key={i} className="h-16 animate-pulse rounded-card border border-line bg-surface" />
      ))}
    </div>
  );
}

export function StaffListPage({ status }: { status: StaffStatus }) {
  const t = useTranslations("staff");
  const query = useStaffList(status);
  const items = query.data?.pages.flatMap((page) => page.items) ?? [];
  const router = useRouter();
  const [creating, setCreating] = useState(false);

  return (
    <div data-testid="staff-list" className="flex flex-1 flex-col gap-4">
      <div className="flex flex-col gap-4 md:flex-row md:items-start md:justify-between">
        <div className="flex flex-col gap-1.5">
          <h1 className="text-title leading-tight font-bold">{t("title")}</h1>
          <p className="text-lead text-muted">{t("subtitle")}</p>
        </div>
        <Button
          data-testid="staff-create-open"
          className="max-md:h-field max-md:w-full max-md:text-base md:flex-none"
          onClick={() => {
            setCreating(true);
          }}
        >
          {t("create.open")}
        </Button>
      </div>
      <Tabs active={status} />
      <div aria-live="polite" aria-busy={query.isPending} className="flex flex-col gap-4">
        {query.isPending ? <Skeleton /> : null}
        {query.isError ? (
          <Alert tone="error">
            <div className="flex flex-wrap items-center gap-3">
              <span>{t("loadError")}</span>
              <Button
                intent="outline"
                size="sm"
                onClick={() =>
                  void (query.isFetchNextPageError ? query.fetchNextPage() : query.refetch())
                }
              >
                {t("retry")}
              </Button>
            </div>
          </Alert>
        ) : null}
        {query.data && items.length === 0 ? (
          <div
            data-testid="staff-empty"
            className="flex min-h-40 items-center justify-center rounded-card border-2 border-dashed border-divider p-6 text-center text-lead text-muted"
          >
            {t("empty")}
          </div>
        ) : null}
        {items.length > 0 ? (
          <>
            <div className="max-md:hidden">
              <StaffTable items={items} />
            </div>
            <ul className="flex flex-col gap-3 md:hidden">
              {items.map((member) => (
                <StaffCard key={member.id} member={member} />
              ))}
            </ul>
          </>
        ) : null}
        {query.hasNextPage ? (
          <Button
            intent="outline"
            className="self-center"
            disabled={query.isFetchingNextPage}
            onClick={() => void query.fetchNextPage()}
          >
            {t("loadMore")}
          </Button>
        ) : null}
      </div>
      {creating ? (
        <CreateStaffDialog
          onClose={() => {
            setCreating(false);
          }}
          onCreated={(id) => {
            setCreating(false);
            router.push(`/admin/staff/${id}`);
          }}
        />
      ) : null}
    </div>
  );
}
