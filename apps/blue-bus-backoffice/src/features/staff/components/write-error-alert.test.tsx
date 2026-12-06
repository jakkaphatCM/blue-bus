import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import { WriteErrorAlert } from "./write-error-alert";

function render(code: string, refreshed: boolean): string {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
      <WriteErrorAlert view={{ kind: "code", code, refreshed }} locale="th" />
    </NextIntlClientProvider>,
  );
}

describe("WriteErrorAlert", () => {
  it("shows the translated text of a staff write code, not the generic error", () => {
    const html = render("STAFF_INACTIVE", true);
    expect(html).toContain(th.errors.STAFF_INACTIVE);
    expect(html).not.toContain(th.errors.INTERNAL_SERVER_ERROR);
  });
});
