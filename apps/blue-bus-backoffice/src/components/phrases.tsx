import { Fragment } from "react";

/**
 * Keeps each space-separated phrase on one line. Thai separates phrases with
 * spaces, but the browser's dictionary line-breaker may still split inside a
 * compound ("ผู้|ดูแลระบบ"). A phrase longer than its line still wraps.
 */
export function Phrases({ text }: { text: string }) {
  return text.split(" ").map((phrase, index) => (
    <Fragment key={index}>
      {index > 0 ? " " : null}
      <span className="inline-block">{phrase}</span>
    </Fragment>
  ));
}
