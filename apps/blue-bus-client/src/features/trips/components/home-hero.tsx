import { useTranslations } from "next-intl";

/** A coach seen from the side, driving right. Its wheels touch the bottom edge. */
function Coach({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 360 132" aria-hidden="true" className={className}>
      <path
        className="fill-navy-foreground"
        d="M22 10h282c14 0 23 7 28 20l17 46c2 5 3 10 3 15v13c0 6-4 10-10 10H18c-6 0-10-4-10-10V24c0-8 6-14 14-14z"
      />
      <path
        className="fill-brand"
        d="M8 78h342c1 4 2 8 2 13v13c0 6-4 10-10 10H18c-6 0-10-4-10-10z"
      />
      <path className="fill-brand-glow" d="M8 78h342l2 8H8z" />
      <g className="fill-navy">
        <rect x="22" y="26" width="46" height="36" rx="5" />
        <rect x="74" y="26" width="46" height="36" rx="5" />
        <rect x="126" y="26" width="46" height="36" rx="5" />
        <rect x="178" y="26" width="46" height="36" rx="5" />
        <rect x="230" y="26" width="32" height="76" rx="5" />
        <path d="M270 26h34c7 0 11 3 13 9l12 33h-59z" />
      </g>
      <path
        className="stroke-navy-accent"
        strokeWidth="3"
        strokeLinecap="round"
        opacity="0.55"
        d="M34 52l14-16M86 52l14-16M138 52l14-16M190 52l14-16M284 54l14-18"
      />
      <path className="stroke-navy-accent" strokeWidth="2" opacity="0.5" d="M246 30v68" />
      <rect className="fill-sim-subtle" x="338" y="88" width="13" height="9" rx="3" />
      <rect className="fill-danger-border" x="8" y="88" width="6" height="12" rx="2" />
      {[78, 290].map((cx) => (
        <g key={cx}>
          <circle className="fill-navy" cx={cx} cy="110" r="22" />
          <circle className="fill-ink" cx={cx} cy="112" r="19" />
          <circle className="fill-divider" cx={cx} cy="112" r="9" />
          <circle className="fill-muted" cx={cx} cy="112" r="3" />
        </g>
      ))}
    </svg>
  );
}

/** Layered hills along the bottom of the band. */
function Hills() {
  return (
    <svg
      viewBox="0 0 1440 220"
      preserveAspectRatio="none"
      aria-hidden="true"
      className="absolute inset-x-0 bottom-0 h-4/5 w-full fill-navy-accent"
    >
      <path
        opacity="0.08"
        d="M0 130C140 60 250 50 390 110s230 50 360-20 270-80 400 0 200 60 290 20v110H0z"
      />
      <path opacity="0.1" d="M0 180c180-60 330-50 480-10s300 30 450-20 330-40 510 20v50H0z" />
    </svg>
  );
}

/**
 * The home page's opening band. The search card below overlaps its last 4rem
 * (the page's `-mt-16`), so the coach stands on the card's top edge.
 */
export function HomeHero() {
  const t = useTranslations("home");
  return (
    <div className="relative overflow-hidden bg-navy pb-16 text-navy-foreground">
      <Hills />
      <div className="relative mx-auto flex w-full max-w-6xl flex-col px-4 pt-7 lg:flex-row lg:items-end lg:justify-between lg:gap-10 lg:pt-14">
        <div className="flex flex-col gap-2 lg:gap-3 lg:pb-12">
          <h1 className="text-title font-bold lg:text-[2.75rem] lg:leading-[1.3]">
            {t("tagline")}
          </h1>
          <p className="text-lead text-navy-muted lg:text-lg">{t("subtitle")}</p>
        </div>
        <Coach className="mt-5 mr-2 w-44 flex-none self-end lg:mt-0 lg:mr-8 lg:w-96" />
      </div>
    </div>
  );
}
