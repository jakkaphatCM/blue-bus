/** The parts of a DOM node the check reads, so it runs in node without a DOM. */
interface Connectable {
  readonly isConnected: boolean;
}

/**
 * Focus fell out of the card: the control that last had focus in it left the
 * page (its row was removed, the add tile went at 3 images, a replace swapped
 * the slot) and the browser dropped focus to `<body>`. Focus that moved
 * anywhere else is left alone.
 */
export function focusFellOut(
  last: Connectable | null,
  active: Connectable | null,
  body: Connectable | null,
): boolean {
  if (!last || last.isConnected) return false;
  return active === null || active === body;
}
