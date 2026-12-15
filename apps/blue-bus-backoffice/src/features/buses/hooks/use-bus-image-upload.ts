"use client";

import { useEffect, useRef, useState } from "react";
import { parseApiError, type ApiError } from "@/lib/api-error";
import { presignBusImage } from "../api/buses-api";
import { uploadToStorage } from "../api/upload-to-storage";
import { useAttachBusImage } from "../api/use-buses";
import type { BusImageUpload } from "../types";
import { checkImageFile } from "../utils/bus-image-file";

/** A new image, or a new file for an existing one. */
export type UploadTarget = { kind: "add" } | { kind: "replace"; imageId: string };

/**
 * One image write: `checking` is the presign, `uploading` the PUT to storage, `attaching` the
 * attach. A failure keeps the file, so "ลองใหม่" sends it again with a new presign.
 */
export type UploadState =
  | { phase: "idle" }
  | { phase: "checking"; target: UploadTarget; file: File }
  | { phase: "uploading"; target: UploadTarget; file: File; fraction: number }
  | { phase: "attaching"; target: UploadTarget; file: File }
  | { phase: "failed"; target: UploadTarget; file: File; error: ApiError }
  | { phase: "done"; target: UploadTarget };

/** A file refused before any request (wrong type or too large). */
export interface RefusedFile {
  name: string;
  code: "UNSUPPORTED_TYPE" | "TOO_LARGE";
}

export interface UploaderSnapshot {
  state: UploadState;
  refused: RefusedFile | null;
}

export interface UploaderDeps {
  presign: (body: {
    contentType: string;
    size: number;
    replaceImageId?: string;
  }) => Promise<BusImageUpload>;
  upload: (
    upload: BusImageUpload,
    file: File,
    onProgress: (fraction: number) => void,
    signal: AbortSignal,
  ) => Promise<void>;
  attach: (body: { uploadId: string; replaceImageId?: string }) => Promise<unknown>;
}

/** The PUT went to storage, not to the API: any failure there reads as storage being down. */
const STORAGE_FAILED: ApiError = { status: 0, code: "STORAGE_UNAVAILABLE", fields: [] };

/** A write is on its way: nothing else may start (one image write at a time). */
export function isUploadRunning(state: UploadState): boolean {
  return state.phase === "checking" || state.phase === "uploading" || state.phase === "attaching";
}

/**
 * The upload state machine without React, so it can be tested in node. `onChange` gets every
 * new snapshot. A cancelled or superseded run never writes its late results.
 */
export function createBusImageUploader(
  deps: UploaderDeps,
  onChange: (snapshot: UploaderSnapshot) => void,
) {
  let snap: UploaderSnapshot = { state: { phase: "idle" }, refused: null };
  let controller: AbortController | null = null;
  let run = 0;

  const set = (next: Partial<UploaderSnapshot>) => {
    snap = { ...snap, ...next };
    onChange(snap);
  };

  const go = async (target: UploadTarget, file: File, id: number, signal: AbortSignal) => {
    const replace = target.kind === "replace" ? { replaceImageId: target.imageId } : {};
    const live = () => id === run && !signal.aborted;
    const fail = (error: ApiError) => {
      if (live()) set({ state: { phase: "failed", target, file, error } });
    };

    let presigned: BusImageUpload;
    try {
      presigned = await deps.presign({ contentType: file.type, size: file.size, ...replace });
    } catch (raw) {
      fail(parseApiError(raw));
      return;
    }
    if (!live()) return;
    set({ state: { phase: "uploading", target, file, fraction: 0 } });
    try {
      await deps.upload(
        presigned,
        file,
        (fraction) => {
          if (live()) set({ state: { phase: "uploading", target, file, fraction } });
        },
        signal,
      );
    } catch {
      fail(STORAGE_FAILED);
      return;
    }
    if (!live()) return;
    // The attach is not abortable: once it is sent, its answer decides.
    set({ state: { phase: "attaching", target, file } });
    try {
      await deps.attach({ uploadId: presigned.uploadId, ...replace });
    } catch (raw) {
      if (id === run) set({ state: { phase: "failed", target, file, error: parseApiError(raw) } });
      return;
    }
    if (id === run) set({ state: { phase: "done", target } });
  };

  const start = (target: UploadTarget, file: File) => {
    if (isUploadRunning(snap.state)) return;
    const refusal = checkImageFile(file);
    if (refusal) {
      set({ refused: { name: file.name, code: refusal } });
      return;
    }
    run += 1;
    controller = new AbortController();
    set({ state: { phase: "checking", target, file }, refused: null });
    void go(target, file, run, controller.signal);
  };

  return {
    snapshot: () => snap,
    start,
    /** Sends the kept file again, with a new presign. */
    retry: () => {
      const { state } = snap;
      if (state.phase === "failed") start(state.target, state.file);
    },
    /** Stops a running upload (aborting the PUT) or clears a failure. */
    cancel: () => {
      if (snap.state.phase === "attaching") return;
      run += 1;
      controller?.abort();
      controller = null;
      set({ state: { phase: "idle" } });
    },
    dismissRefused: () => {
      set({ refused: null });
    },
    /** The page is leaving: stop the PUT; nothing is written afterwards. */
    dispose: () => {
      run += 1;
      controller?.abort();
      controller = null;
    },
  };
}

export type BusImageUploader = ReturnType<typeof createBusImageUploader>;

/** The bus page's upload machine; the attach goes through `useAttachBusImage`, which sets the detail. */
export function useBusImageUpload(busId: string) {
  const attach = useAttachBusImage(busId);
  const attachRef = useRef(attach.mutateAsync);
  useEffect(() => {
    attachRef.current = attach.mutateAsync;
  });
  const [snap, setSnap] = useState<UploaderSnapshot>({ state: { phase: "idle" }, refused: null });
  const [uploader] = useState(() =>
    createBusImageUploader(
      {
        presign: (body) => presignBusImage(busId, body),
        upload: uploadToStorage,
        attach: (body) => attachRef.current(body),
      },
      setSnap,
    ),
  );
  useEffect(
    () => () => {
      uploader.dispose();
    },
    [uploader],
  );
  return { ...snap, uploader };
}
