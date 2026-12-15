"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { useEffect, useId, useRef, useState } from "react";
import { FormProvider, useForm, type FieldPath } from "react-hook-form";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { PageMain } from "@/components/page-main";
import { useMe } from "@/features/profile";
import { useCountdown, type Countdown } from "@/hooks/use-countdown";
import { holdDeadline, holdKeys, useCreateHold, useCurrentHold } from "@/hooks/use-current-hold";
import { orderKeys, useCurrentOrder } from "@/hooks/use-current-order";
import { useErrorText } from "@/hooks/use-error-text";
import { parseApiError, unavailableSeatsFrom, type ApiError } from "@/lib/api-error";
import { orderPayHref } from "@/lib/order-urls";
import { cn } from "@/lib/utils";
import type { Hold } from "@/types/hold";
import { useCreateOrder } from "../api/use-orders";
import { useSessionUser } from "../hooks/use-session-user";
import {
  checkoutView,
  countFieldErrors,
  focusAfterStepChange,
  formFieldPath,
  initialCheckoutValues,
  isProfileSettled,
} from "../utils/checkout-state";
import {
  clearDraft,
  draftTripKey,
  loadDraft,
  reholdVariables,
  saveDraft,
} from "../utils/draft-storage";
import {
  checkoutSchema,
  type CheckoutParsed,
  type CheckoutValues,
} from "../utils/passenger-schema";
import { toBookingRequest } from "../utils/to-booking-request";
import { CheckoutExpired, type ReholdFailure } from "./checkout-expired";
import { CheckoutReview, type ConfirmError } from "./checkout-review";
import { ContactFields } from "./contact-fields";
import { DeadlineStrip } from "./deadline-strip";
import { PassengerFields } from "./passenger-fields";
import { PriceLines } from "./price-lines";
import { TripBrief } from "./trip-card";

type Step = 1 | 2;

function Steps({ step }: { step: Step }) {
  const t = useTranslations("booking");
  const circle = "flex size-6 items-center justify-center rounded-full text-caption";
  return (
    <ol aria-label={t("stepsLabel")} className="flex items-center gap-2 text-sm">
      <li
        aria-current={step === 1 ? "step" : undefined}
        className={cn(
          "flex items-center gap-1.5",
          step === 1 ? "font-semibold text-ink" : "text-muted",
        )}
      >
        <span
          aria-hidden="true"
          className={cn(
            circle,
            step === 1
              ? "bg-brand text-brand-foreground"
              : "bg-brand-subtle text-brand-subtle-foreground",
          )}
        >
          {step === 1 ? "1" : "✓"}
        </span>
        {t("stepFill")}
        {step === 2 ? <span className="sr-only"> {t("stepDone")}</span> : null}
      </li>
      <li
        aria-current={step === 2 ? "step" : undefined}
        className={cn(
          "flex items-center gap-1.5 before:mr-0.5 before:h-0.5 before:w-10 before:bg-line before:content-['']",
          step === 2 ? "font-semibold text-ink" : "text-muted",
        )}
      >
        <span
          aria-hidden="true"
          className={cn(
            circle,
            step === 2 ? "bg-brand text-brand-foreground" : "bg-line text-neutral-foreground",
          )}
        >
          2
        </span>
        {t("stepReview")}
      </li>
    </ol>
  );
}

function LoadingState() {
  const t = useTranslations("booking");
  return (
    <div
      role="status"
      aria-busy="true"
      data-testid="checkout-loading"
      className="flex flex-col gap-4"
    >
      <span className="sr-only">{t("loading")}</span>
      <div className="h-28 animate-pulse rounded-card border border-line bg-surface" />
      <div className="h-56 animate-pulse rounded-card border border-line bg-surface" />
    </div>
  );
}

function seatCount(hold: Hold): number {
  return hold.legs[0]?.seatNos.length ?? 0;
}

interface CheckoutFormProps {
  hold: Hold;
  countdown: Countdown;
  userId: string;
  email: string;
  /** The profile phone; a saved draft's phone wins over it. */
  phone: string;
}

/**
 * Steps 1 and 2 for one live hold (keyed by hold ID, so a new hold starts
 * again from the draft at step 1). Every change is saved to the draft (B9).
 */
function CheckoutForm({ hold, countdown, userId, email, phone }: CheckoutFormProps) {
  const t = useTranslations("booking");
  const { formError, fieldError } = useErrorText();
  const router = useRouter();
  const queryClient = useQueryClient();
  const headingRef = useRef<HTMLHeadingElement>(null);
  const passengersHeadingId = useId();
  const [initial] = useState(() => {
    const draft = loadDraft({ userId, tripKey: draftTripKey(hold) });
    return initialCheckoutValues(draft?.values ?? null, seatCount(hold), email, phone);
  });
  const form = useForm<CheckoutValues, unknown, CheckoutParsed>({
    resolver: zodResolver(checkoutSchema),
    defaultValues: initial,
  });
  const { watch, getValues, handleSubmit, setError, setFocus } = form;
  const [step, setStep] = useState<Step>(1);
  const [showFix, setShowFix] = useState(false);
  const [unmappedCodes, setUnmappedCodes] = useState<string[]>([]);
  const [confirmError, setConfirmError] = useState<ConfirmError | null>(null);
  const pendingFocus = useRef<FieldPath<CheckoutValues> | null>(null);
  const stepChanged = useRef(false);
  const createOrder = useCreateOrder();

  useEffect(() => {
    const save = () => {
      saveDraft(hold, getValues(), userId);
    };
    save();
    const sub = watch(save);
    return () => {
      sub.unsubscribe();
    };
  }, [hold, userId, watch, getValues]);

  // Runs only when the step changes. The pending field lives in a ref, so
  // clearing it does not re-run this effect and pull focus to the heading.
  useEffect(() => {
    if (!stepChanged.current) return;
    stepChanged.current = false;
    const target = focusAfterStepChange(step, pendingFocus.current);
    pendingFocus.current = null;
    if (target.kind === "field") setFocus(target.path);
    // The heading also scrolls the top of the new step into view.
    else headingRef.current?.focus();
  }, [step, setFocus]);

  const goTo = (next: Step) => {
    stepChanged.current = true;
    setStep(next);
  };

  const onReview = handleSubmit(
    () => {
      setShowFix(false);
      setUnmappedCodes([]);
      setConfirmError(null);
      goTo(2);
    },
    // react-hook-form focuses the first invalid field itself.
    () => {
      setShowFix(true);
    },
  );

  const onConfirmFailed = (error: ApiError) => {
    switch (error.code) {
      case "HOLD_EXPIRED":
      case "HOLD_NOT_FOUND":
        // The server no longer has this hold: refetch it. The refetch finds
        // no live hold, so the page shows the B9 expired state (or the
        // pending order, if one exists).
        void queryClient.invalidateQueries({ queryKey: holdKeys.current() });
        return;
      case "TRIP_NOT_BOOKABLE":
        setConfirmError({ kind: "closed" });
        return;
      case "VALIDATION_FAILED": {
        const unmapped: string[] = [];
        let first: FieldPath<CheckoutValues> | null = null;
        for (const field of error.fields) {
          const path = formFieldPath(field.field);
          if (path) {
            setError(path, { type: "server", message: field.code });
            first ??= path;
          } else if (!unmapped.includes(field.code)) {
            unmapped.push(field.code);
          }
        }
        setUnmappedCodes(unmapped);
        setShowFix(first !== null);
        pendingFocus.current = first;
        goTo(1);
        return;
      }
      default:
        setConfirmError({ kind: "code", code: error.code });
    }
  };

  const onConfirm = async () => {
    setConfirmError(null);
    let orderId: string;
    try {
      const { order } = await createOrder.mutateAsync(toBookingRequest(hold, getValues()));
      orderId = order.id;
    } catch (error) {
      onConfirmFailed(parseApiError(error));
      return;
    }
    // The values hold full document numbers: gone once the order exists.
    clearDraft();
    router.replace(orderPayHref(orderId));
  };

  const errorCount = countFieldErrors(form.formState.errors);
  const expired = countdown.tone === "expired";

  return (
    <FormProvider {...form}>
      <div className="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
        <h1 ref={headingRef} tabIndex={-1} className="text-title font-bold outline-none">
          {step === 1 ? t("title") : t("review")}
        </h1>
        <Steps step={step} />
      </div>
      {step === 2 ? (
        <CheckoutReview
          hold={hold}
          values={getValues()}
          face={countdown}
          confirming={createOrder.isPending}
          confirmDisabled={expired || createOrder.isSuccess}
          error={confirmError}
          errorText={formError}
          onConfirm={() => void onConfirm()}
          onEdit={() => {
            setConfirmError(null);
            goTo(1);
          }}
        />
      ) : (
        <form
          noValidate
          onSubmit={onReview}
          className="flex flex-col gap-4 lg:flex-row lg:items-start lg:gap-6"
        >
          {/* Below lg both columns are `display: contents`: one flat column,
              reordered with `order` so the timer and trip come first (M1). */}
          <div className="contents lg:flex lg:min-w-0 lg:flex-1 lg:flex-col lg:gap-4">
            {showFix && errorCount > 0 ? (
              <Alert tone="error" data-testid="checkout-fix-errors" className="max-lg:-order-2">
                {t("fixErrors", { count: errorCount })}
              </Alert>
            ) : null}
            {unmappedCodes.length > 0 ? (
              <Alert tone="error" className="max-lg:-order-2">
                {unmappedCodes.map((code) => fieldError("passengers", { message: code })).join(" ")}
              </Alert>
            ) : null}
            <section
              aria-labelledby={passengersHeadingId}
              className="flex flex-col gap-4 lg:gap-3 lg:rounded-card lg:border lg:border-line lg:bg-surface lg:p-5"
            >
              <h2 id={passengersHeadingId} className="text-base font-semibold max-lg:sr-only">
                {t("passengers")}
              </h2>
              <p className="text-caption text-muted lg:-mt-1.5">{t("hint")}</p>
              {initial.passengers.map((_, i) => (
                <PassengerFields
                  key={i}
                  index={i}
                  seatNos={hold.legs.flatMap((leg) => {
                    const seatNo = leg.seatNos[i];
                    return seatNo === undefined ? [] : [seatNo];
                  })}
                />
              ))}
            </section>
            <ContactFields />
          </div>
          <div className="contents lg:flex lg:w-85 lg:flex-none lg:flex-col lg:gap-3.5">
            <DeadlineStrip
              face={countdown}
              activeLabel={t("holdTimer")}
              className="max-lg:-order-3"
            />
            <TripBrief
              className="max-lg:-order-1"
              trips={hold.legs.map((leg) => leg.trip)}
              price={
                <PriceLines
                  rule={false}
                  lines={hold.legs.map((leg) => ({
                    key: leg.trip.id,
                    count: leg.seatNos.length,
                    price: leg.price,
                    subtotal: leg.subtotal,
                  }))}
                  total={hold.total}
                  totalLabel={t("total")}
                  totalClassName="text-2xl"
                />
              }
            />
            <Button type="submit" size="lg" block data-testid="checkout-review" disabled={expired}>
              {t("review")}
            </Button>
            <Link
              href="/hold"
              className="flex min-h-touch items-center justify-center text-lead font-semibold text-ink hover:text-ink"
            >
              {t("backToSeats")}
            </Link>
          </div>
        </form>
      )}
    </FormProvider>
  );
}

function reholdFailure(error: ApiError): ReholdFailure {
  if (error.code === "SEATS_UNAVAILABLE") {
    return { kind: "taken", seatNos: unavailableSeatsFrom(error) };
  }
  if (error.code === "TRIP_NOT_BOOKABLE") return { kind: "closed" };
  return { kind: "code", code: error.code };
}

/** B9 from the draft; "จองที่นั่งเดิมต่อ" holds the same trip(s) and seats again. */
function ExpiredSection({ userId, tripKey }: { userId: string; tripKey: string | undefined }) {
  const t = useTranslations("booking");
  const queryClient = useQueryClient();
  const [draft] = useState(() => loadDraft({ userId, tripKey }));
  const createHold = useCreateHold();
  const failure = createHold.error ? reholdFailure(parseApiError(createHold.error)) : null;
  return (
    <>
      <h1 className="text-title font-bold">{t("title")}</h1>
      <CheckoutExpired
        draft={draft}
        reholding={createHold.isPending}
        failure={failure}
        onRehold={() => {
          // Success writes the new hold; the page then shows the form again.
          if (!draft) return;
          createHold.mutate(reholdVariables(draft), {
            onError: (error) => {
              // A pending order exists (made in another tab): refetch it,
              // so the page sends the user to it instead of a dead end.
              if (parseApiError(error).code === "PENDING_BOOKING_EXISTS") {
                void queryClient.invalidateQueries({ queryKey: orderKeys.current() });
              }
            },
          });
        }}
      />
    </>
  );
}

/**
 * `/booking` (feature 10, B9). Steps 1 and 2 while the hold is live; the
 * expired state from the draft once it is not; a pending order without a
 * live hold sends the user to its pay page with `replace`, so Back never
 * lands on a form that could be sent again (Review Focus 5).
 */
export function CheckoutPage() {
  const t = useTranslations("booking");
  const router = useRouter();
  const { known, signedIn, userId, email } = useSessionUser();
  const holdQuery = useCurrentHold({ enabled: signedIn });
  const orderQuery = useCurrentOrder({ enabled: signedIn });
  const meQuery = useMe({ enabled: signedIn });
  const countdown = useCountdown(holdDeadline(holdQuery.data));
  const hold = holdQuery.data?.hold ?? null;
  const view = checkoutView({
    ready: known && signedIn && userId !== "",
    profileSettled: isProfileSettled(meQuery),
    holdLoaded: holdQuery.data !== undefined,
    holdFailed: holdQuery.isError && holdQuery.data === undefined,
    orderLoaded: orderQuery.data !== undefined || orderQuery.isError,
    hasHold: hold !== null,
    holdTone: countdown?.tone ?? null,
    pendingOrderId: orderQuery.data?.order?.id ?? null,
  });
  const redirectTo = view.kind === "redirect" ? view.orderId : null;

  useEffect(() => {
    if (redirectTo) router.replace(orderPayHref(redirectTo));
  }, [redirectTo, router]);

  let body;
  if (view.kind === "form" && hold && countdown) {
    body = (
      <CheckoutForm
        key={hold.id}
        hold={hold}
        countdown={countdown}
        userId={userId}
        email={email}
        phone={meQuery.data?.phone ?? ""}
      />
    );
  } else if (view.kind === "expired") {
    body = <ExpiredSection userId={userId} tripKey={hold ? draftTripKey(hold) : undefined} />;
  } else if (view.kind === "error") {
    body = (
      <>
        <h1 className="text-title font-bold">{t("title")}</h1>
        <Alert tone="error" data-testid="checkout-error" className="items-center">
          <span className="flex flex-wrap items-center justify-between gap-3">
            <span>{t("loadError")}</span>
            <Button intent="outline" size="sm" onClick={() => void holdQuery.refetch()}>
              {t("retry")}
            </Button>
          </span>
        </Alert>
      </>
    );
  } else {
    body = (
      <>
        <h1 className="text-title font-bold">{t("title")}</h1>
        <LoadingState />
      </>
    );
  }

  return (
    <PageMain data-testid="checkout-page" className="gap-4 pt-5 pb-8 lg:max-w-240 lg:gap-5 lg:py-8">
      {body}
    </PageMain>
  );
}
