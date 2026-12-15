import type { BusImageUpload } from "../types";

function abortError(): DOMException {
  return new DOMException("Upload aborted", "AbortError");
}

/**
 * PUTs the file to the presigned storage URL. This is the one network path that is neither the
 * axios singleton nor EventSource: the axios interceptor adds `Authorization: Bearer`, which would
 * break the presigned signature, the request goes to the storage origin, and axios gives no
 * dependable upload progress in the browser. It sends the headers the presign returned (all but
 * Content-Length, which the browser sets itself) and nothing else.
 */
export function uploadToStorage(
  upload: BusImageUpload,
  file: File,
  onProgress: (fraction: number) => void,
  signal: AbortSignal,
): Promise<void> {
  return new Promise<void>((resolve, reject) => {
    if (signal.aborted) {
      reject(abortError());
      return;
    }
    const xhr = new XMLHttpRequest();
    const onAbort = () => {
      xhr.abort();
    };
    const cleanup = () => {
      signal.removeEventListener("abort", onAbort);
    };

    xhr.open(upload.method, upload.url);
    for (const [name, value] of Object.entries(upload.headers)) {
      // Content-Length is a forbidden header: the browser refuses it ("Refused to set unsafe
      // header") and sends the Blob's own length anyway, which is the length that was signed.
      if (name.toLowerCase() === "content-length") continue;
      xhr.setRequestHeader(name, value);
    }
    xhr.upload.onprogress = (e) => {
      if (e.lengthComputable && e.total > 0) onProgress(e.loaded / e.total);
    };
    xhr.onload = () => {
      cleanup();
      if (xhr.status >= 200 && xhr.status < 300) resolve();
      else reject(new Error(`Storage upload failed with status ${String(xhr.status)}`));
    };
    xhr.onerror = () => {
      cleanup();
      reject(new Error("Storage upload failed"));
    };
    xhr.onabort = () => {
      cleanup();
      reject(abortError());
    };
    signal.addEventListener("abort", onAbort, { once: true });
    xhr.send(file);
  });
}
