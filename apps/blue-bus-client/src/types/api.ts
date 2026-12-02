/** Success envelope of a single-item response. */
export interface ItemEnvelope<T> {
  apiVersion: string;
  data: { kind: string; item: T };
}

/** Success envelope of a list response. */
export interface ItemsEnvelope<T> {
  apiVersion: string;
  data: { kind: string; items: T[] };
}
