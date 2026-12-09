/** The order page (the receipt). */
export function orderHref(id: string): string {
  return `/orders/${encodeURIComponent(id)}`;
}

/** The order's pay page: one payment for every booking of it. */
export function orderPayHref(id: string): string {
  return `${orderHref(id)}/pay`;
}
