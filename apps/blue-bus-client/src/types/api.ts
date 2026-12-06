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

/** Offset paging as the API's `engine.Pagination` writes it. */
export interface Pagination {
  total: number;
  previousPage: number | null;
  currentPage: number;
  nextPage: number | null;
  lastPage: number | null;
  perPage: number;
}

/** Success envelope of a paged list response. */
export interface PageEnvelope<T> {
  apiVersion: string;
  data: { kind: string; items: T[]; pagination: Pagination };
}
