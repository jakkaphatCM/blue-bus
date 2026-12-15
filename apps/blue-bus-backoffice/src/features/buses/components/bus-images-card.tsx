"use client";

import { useTranslations } from "next-intl";
import { useEffect, useId, useLayoutEffect, useRef, useState, type ReactNode } from "react";
import { Alert } from "@/components/alert";
import { Button } from "@/components/button";
import { errorMessageKey } from "@/features/auth";
import { parseApiError, type ApiError } from "@/lib/api-error";
import { cn } from "@/lib/utils";
import { useDeleteBusImage, useUpdateBus } from "../api/use-buses";
import {
  isUploadRunning,
  useBusImageUpload,
  type UploadState,
  type UploadTarget,
  type UploaderSnapshot,
} from "../hooks/use-bus-image-upload";
import type { BusDetail, BusImage } from "../types";
import { BUS_IMAGE_LIMIT, BUS_IMAGE_TYPES } from "../utils/bus-image-file";
import { uploadFailureKey } from "../utils/bus-image-errors";
import { focusFellOut } from "../utils/focus-fallback";
import { ConfirmImageDialog } from "./confirm-image-dialog";

/** One image row: a list row below lg (thumbnail left, actions right), a tile in a 3-column grid from lg. */
const SLOT = "flex gap-3 lg:flex-col lg:gap-2";
const THUMB =
  "relative aspect-[4/3] w-28 flex-none overflow-hidden rounded-field border border-line bg-page lg:w-full";
const COLUMN = "flex min-w-0 flex-1 flex-col justify-between gap-2";
const ACTIONS = "grid grid-cols-2 gap-2";
const BADGE =
  "absolute top-2 left-2 rounded-full bg-ink/70 px-2 py-0.5 text-caption font-semibold text-brand-foreground max-lg:hidden";

/** A local preview of the picked file; revoked when the file changes or the slot goes. */
function useObjectUrl(file: File | null): string | null {
  const [url, setUrl] = useState<string | null>(null);
  useEffect(() => {
    if (!file) {
      setUrl(null);
      return;
    }
    const next = URL.createObjectURL(file);
    setUrl(next);
    return () => {
      URL.revokeObjectURL(next);
    };
  }, [file]);
  return url;
}

/** Thumbnails are plain `<img>`: storage URLs are not in next.config's image hosts. */
function Thumb({
  src,
  alt,
  badge,
  failed = false,
  children,
}: {
  src: string | null;
  alt: string;
  badge?: string;
  failed?: boolean;
  children?: ReactNode;
}) {
  return (
    <div className={cn(THUMB, failed && "border-2 border-danger")}>
      {src ? (
        <img src={src} alt={alt} className={cn("size-full object-cover", failed && "opacity-50")} />
      ) : null}
      {badge ? <span className={BADGE}>{badge}</span> : null}
      {children}
    </div>
  );
}

function Progress({ state, className }: { state: UploadState; className?: string }) {
  const t = useTranslations("buses.images");
  const attaching = state.phase === "attaching";
  const percent =
    state.phase === "uploading" ? Math.round(state.fraction * 100) : attaching ? 100 : 0;
  const label = attaching ? t("attaching") : t("uploading", { percent });
  return (
    <div className={cn("flex flex-col gap-1.5", className)}>
      <span className="text-sm font-semibold tabular-nums">{label}</span>
      <div
        role="progressbar"
        aria-valuenow={percent}
        aria-valuetext={label}
        aria-valuemin={0}
        aria-valuemax={100}
        aria-label={t("progressLabel")}
        className="h-2 overflow-hidden rounded-full bg-divider"
      >
        <div className="h-full rounded-full bg-brand" style={{ width: `${String(percent)}%` }} />
      </div>
    </div>
  );
}

/** The slot of a running or failed write: progress and ยกเลิก, or the reason, ลองใหม่ and ยกเลิก. */
function PendingSlot({
  state,
  fallbackSrc,
  label,
  onRetry,
  onCancel,
}: {
  state: Exclude<UploadState, { phase: "idle" } | { phase: "done" }>;
  fallbackSrc: string | null;
  label: string;
  onRetry: () => void;
  onCancel: () => void;
}) {
  const t = useTranslations("buses.images");
  const tRoot = useTranslations();
  const preview = useObjectUrl(state.file);
  const failed = state.phase === "failed";

  return (
    <li data-testid="bus-image-pending" className={SLOT}>
      <Thumb src={preview ?? fallbackSrc} alt={label} failed={failed}>
        {failed ? null : (
          <div className="absolute inset-x-2 bottom-2 rounded-field bg-surface/90 p-2 max-lg:hidden">
            <Progress state={state} />
          </div>
        )}
      </Thumb>
      <div className={COLUMN}>
        {failed ? (
          <>
            <p role="alert" className="text-sm leading-normal text-danger">
              {t("failed", { reason: tRoot(uploadFailureKey(state.error)) })}
            </p>
            <div className={ACTIONS}>
              <Button size="sm" data-testid="bus-image-retry" onClick={onRetry}>
                {t("retry")}
              </Button>
              <Button intent="outline" size="sm" data-testid="bus-image-cancel" onClick={onCancel}>
                {t("cancel")}
              </Button>
            </div>
          </>
        ) : (
          <>
            <Progress state={state} className="lg:hidden" />
            <Button
              intent="outline"
              size="sm"
              data-testid="bus-image-cancel"
              // The attach cannot be taken back once sent.
              disabled={state.phase === "attaching"}
              onClick={onCancel}
              className="w-full"
            >
              {t("cancel")}
            </Button>
          </>
        )}
      </div>
    </li>
  );
}

function ImageSlot({
  image,
  disabled,
  onReplace,
  onRemove,
}: {
  image: BusImage;
  disabled: boolean;
  onReplace: () => void;
  onRemove: () => void;
}) {
  const t = useTranslations("buses.images");
  const label = t("imageLabel", { n: image.position });
  return (
    <li data-testid="bus-image" className={SLOT}>
      <Thumb src={image.url} alt={label} badge={label} />
      <div className={COLUMN}>
        <span className="text-sm font-semibold lg:hidden">{label}</span>
        <div className={ACTIONS}>
          <Button
            intent="outline"
            size="sm"
            data-testid={`bus-image-replace-${image.id}`}
            aria-label={t("replaceLabel", { n: image.position })}
            disabled={disabled}
            onClick={onReplace}
          >
            {t("replace")}
          </Button>
          <Button
            intent="danger-outline"
            size="sm"
            data-testid={`bus-image-remove-${image.id}`}
            aria-label={t("removeLabel", { n: image.position })}
            disabled={disabled}
            onClick={onRemove}
          >
            {t("remove")}
          </Button>
        </div>
      </div>
    </li>
  );
}

function ShowImagesSwitch({
  bus,
  pending,
  error,
  onToggle,
}: {
  bus: BusDetail;
  pending: boolean;
  error: ApiError | null;
  onToggle: (next: boolean) => void;
}) {
  const t = useTranslations("buses.images.show");
  const tRoot = useTranslations();
  const labelId = useId();
  const captionId = useId();
  const on = bus.showImages;
  const caption = !on ? t("off") : bus.images.length === 0 ? t("onEmpty") : t("on");

  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-center justify-between gap-3 rounded-field border border-line bg-page px-3.5 py-3">
        <div className="flex min-w-0 flex-col gap-0.5">
          <span id={labelId} className="text-sm font-semibold">
            {t("label")}
          </span>
          <span id={captionId} className="text-caption leading-normal text-muted">
            {caption}
          </span>
        </div>
        <button
          type="button"
          role="switch"
          aria-checked={on}
          aria-labelledby={labelId}
          aria-describedby={captionId}
          data-testid="bus-show-images"
          // aria-disabled, not disabled: a disabled button drops its focus to <body>.
          aria-disabled={pending}
          onClick={() => {
            if (!pending) onToggle(!on);
          }}
          className="inline-flex min-h-touch min-w-touch flex-none items-center justify-center rounded-full focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand aria-disabled:cursor-not-allowed aria-disabled:opacity-60"
        >
          <span
            aria-hidden="true"
            className={cn(
              "relative h-7 w-12 rounded-full transition-colors",
              on ? "bg-brand" : "bg-line-strong/60",
            )}
          >
            <span
              className={cn(
                "absolute top-0.5 size-6 rounded-full bg-surface shadow transition-[left]",
                on ? "left-5.5" : "left-0.5",
              )}
            />
          </span>
        </button>
      </div>
      {error ? (
        <Alert tone="error" data-testid="bus-show-images-error">
          {tRoot(errorMessageKey(error.code))}
        </Alert>
      ) : null}
    </div>
  );
}

export interface BusImagesViewProps {
  bus: BusDetail;
  upload: UploaderSnapshot;
  switchPending: boolean;
  switchError: ApiError | null;
  /** An image delete is on its way. */
  removeBusy: boolean;
  onToggleShow: (next: boolean) => void;
  /** Open the file picker for this target. */
  onPick: (target: UploadTarget) => void;
  onRetry: () => void;
  onCancel: () => void;
  onDismissRefused: () => void;
  onRemove: (image: BusImage) => void;
  /** The hidden file input and the open dialog. */
  children?: ReactNode;
}

/**
 * "รูปรถ" as a pure view of the bus and the upload machine (the page's tests
 * render it statically). One write at a time: while one is running, every
 * other add, replace and remove is disabled.
 */
export function BusImagesView({
  bus,
  upload,
  switchPending,
  switchError,
  removeBusy,
  onToggleShow,
  onPick,
  onRetry,
  onCancel,
  onDismissRefused,
  onRemove,
  children,
}: BusImagesViewProps) {
  const t = useTranslations("buses.images");
  const tRoot = useTranslations();
  const { state, refused } = upload;
  const { images } = bus;
  const locked = isUploadRunning(state) || removeBusy;
  const pending = state.phase === "idle" || state.phase === "done" ? null : state;
  const target = pending?.target;
  const replacing = target?.kind === "replace" ? target.imageId : null;
  const replacedImage = replacing ? images.find((image) => image.id === replacing) : undefined;
  // A new image, or a replace whose image is gone: its own slot after the images.
  const extraSlot = pending && !replacedImage ? pending : null;
  const showAdd = images.length + (extraSlot ? 1 : 0) < BUS_IMAGE_LIMIT;
  const full = images.length >= BUS_IMAGE_LIMIT;
  const sectionRef = useRef<HTMLElement>(null);
  const headingRef = useRef<HTMLHeadingElement>(null);
  const lastFocused = useRef<Element | null>(null);

  useEffect(() => {
    const section = sectionRef.current;
    if (!section) return;
    const onFocusIn = (event: FocusEvent) => {
      lastFocused.current = event.target instanceof Element ? event.target : null;
    };
    section.addEventListener("focusin", onFocusIn);
    return () => {
      section.removeEventListener("focusin", onFocusIn);
    };
  }, []);

  // A write removed the focused control (a deleted row, the add tile at 3
  // images, a replaced slot), or the remove dialog closed with its opener gone:
  // focus lands on the heading instead of <body>. A layout effect, so it runs
  // after the dialog's own cleanup has tried the opener.
  useLayoutEffect(() => {
    if (focusFellOut(lastFocused.current, document.activeElement, document.body)) {
      lastFocused.current = null;
      headingRef.current?.focus();
    }
  });

  return (
    <section
      ref={sectionRef}
      data-testid="bus-images-card"
      aria-labelledby="bus-images-title"
      className="flex flex-col gap-3 rounded-card border border-line bg-surface p-4 lg:p-5"
    >
      <div className="flex flex-col gap-1">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <h2
            ref={headingRef}
            id="bus-images-title"
            tabIndex={-1}
            className="text-base font-semibold focus:outline-none"
          >
            {t("title")}
          </h2>
          <span data-testid="bus-images-count" className="text-sm text-muted tabular-nums">
            {t("counter", { count: images.length, limit: BUS_IMAGE_LIMIT })}
          </span>
        </div>
        <p className="text-sm leading-normal text-muted">
          {images.length === 0 ? t("emptyCaption", { limit: BUS_IMAGE_LIMIT }) : t("caption")}
        </p>
      </div>
      <ShowImagesSwitch
        bus={bus}
        pending={switchPending}
        error={switchError}
        onToggle={onToggleShow}
      />
      {refused ? (
        <Alert tone="error" data-testid="bus-image-refused">
          <div className="flex flex-wrap items-start justify-between gap-2">
            <span>
              {t("refused", {
                name: refused.name,
                reason: tRoot(`fieldErrors.${refused.code}`),
              })}
            </span>
            <button
              type="button"
              onClick={onDismissRefused}
              className="font-semibold underline focus-visible:outline-2 focus-visible:outline-brand"
            >
              {t("dismiss")}
            </button>
          </div>
        </Alert>
      ) : null}
      <ul className="m-0 grid list-none grid-cols-1 gap-3 p-0 lg:grid-cols-3">
        {images.map((image) =>
          pending && image.id === replacing ? (
            <PendingSlot
              key={image.url}
              state={pending}
              fallbackSrc={image.url}
              label={t("imageLabel", { n: image.position })}
              onRetry={onRetry}
              onCancel={onCancel}
            />
          ) : (
            <ImageSlot
              key={image.url}
              image={image}
              disabled={locked}
              onReplace={() => {
                onPick({ kind: "replace", imageId: image.id });
              }}
              onRemove={() => {
                onRemove(image);
              }}
            />
          ),
        )}
        {extraSlot ? (
          <PendingSlot
            state={extraSlot}
            fallbackSrc={null}
            label={t("newImage")}
            onRetry={onRetry}
            onCancel={onCancel}
          />
        ) : null}
        {showAdd ? (
          <li className="flex">
            <button
              type="button"
              data-testid="bus-image-add"
              // aria-disabled keeps the focus of a tile that just started an upload.
              aria-disabled={locked}
              onClick={() => {
                if (!locked) onPick({ kind: "add" });
              }}
              className="flex min-h-touch w-full items-center justify-center gap-2 rounded-field border-2 border-dashed border-line-strong bg-surface px-4 py-3 font-semibold text-brand hover:bg-brand-subtle focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand aria-disabled:cursor-not-allowed aria-disabled:opacity-60 aria-disabled:hover:bg-surface lg:aspect-[4/3] lg:flex-col lg:gap-1"
            >
              <span
                aria-hidden="true"
                className="text-lg leading-none lg:flex lg:size-9 lg:items-center lg:justify-center lg:rounded-full lg:bg-brand-subtle"
              >
                +
              </span>
              <span>{t("add")}</span>
              <span className="text-caption font-normal text-muted max-lg:hidden">
                {t("addHint")}
              </span>
            </button>
          </li>
        ) : null}
      </ul>
      <p data-testid="bus-images-hint" className="text-caption leading-normal text-muted">
        {full ? (
          t("full")
        ) : (
          <>
            {t("hint")}
            <span className="max-lg:hidden"> · {t("hintWide")}</span>
          </>
        )}
      </p>
      {children}
    </section>
  );
}

/** "รูปรถ": up to 3 images, the customer switch, and one image write at a time. */
export function BusImagesCard({ bus }: { bus: BusDetail }) {
  const { state, refused, uploader } = useBusImageUpload(bus.id);
  const update = useUpdateBus(bus.id);
  const remove = useDeleteBusImage(bus.id);
  const [removing, setRemoving] = useState<BusImage | null>(null);
  const inputRef = useRef<HTMLInputElement>(null);
  const targetRef = useRef<UploadTarget>({ kind: "add" });

  // While the switch's PATCH runs, show the value it asked for.
  const asked = update.isPending ? update.variables.showImages : undefined;
  const shown = asked === undefined ? bus : { ...bus, showImages: asked };

  return (
    <BusImagesView
      bus={shown}
      upload={{ state, refused }}
      switchPending={update.isPending}
      switchError={update.error ? parseApiError(update.error) : null}
      removeBusy={remove.isPending}
      onToggleShow={(next) => {
        update.mutate({ showImages: next });
      }}
      onPick={(target) => {
        targetRef.current = target;
        inputRef.current?.click();
      }}
      onRetry={uploader.retry}
      onCancel={uploader.cancel}
      onDismissRefused={uploader.dismissRefused}
      onRemove={setRemoving}
    >
      <input
        ref={inputRef}
        type="file"
        hidden
        accept={BUS_IMAGE_TYPES.join(",")}
        data-testid="bus-image-input"
        onChange={(event) => {
          const file = event.target.files?.[0];
          // Cleared so picking the same file again still fires a change.
          event.target.value = "";
          if (file) uploader.start(targetRef.current, file);
        }}
      />
      {removing ? (
        <ConfirmImageDialog
          image={removing}
          count={bus.images.length}
          onConfirm={() => remove.mutateAsync(removing.id)}
          onClose={() => {
            setRemoving(null);
          }}
        />
      ) : null}
    </BusImagesView>
  );
}
