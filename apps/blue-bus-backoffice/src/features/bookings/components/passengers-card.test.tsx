import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import { bookingDetail } from "../utils/test-booking";
import { PassengersCard } from "./passengers-card";

const html = renderToStaticMarkup(
  <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
    <PassengersCard booking={bookingDetail()} />
  </NextIntlClientProvider>,
);

describe("PassengersCard", () => {
  it("titles the card ผู้โดยสาร (N) below md (D-m)", () => {
    expect(html).toMatch(/<span class="(?:[^"]*\s)?md:hidden(?:\s[^"]*)?">ผู้โดยสาร \(2\)<\/span>/);
  });

  it("titles it ผู้โดยสารและตั๋ว with N คน from md (D1)", () => {
    expect(html).toMatch(
      /<span class="(?:[^"]*\s)?max-md:hidden(?:\s[^"]*)?">ผู้โดยสารและตั๋ว<\/span>/,
    );
    expect(html).toMatch(/<span class="(?:[^"]*\s)?max-md:hidden(?:\s[^"]*)?">2 คน<\/span>/);
  });

  it("moves the ticket state into the sub-line below md and keeps the badge from md", () => {
    expect(html).toMatch(/<span class="md:hidden"> · ตั๋วใช้ได้<\/span>/);
    expect(html).toMatch(/class="(?:[^"]*\s)?max-md:hidden(?:\s[^"]*)?">ตั๋วใช้ได้<\/span>/);
  });

  it("names the seat chip with screen-reader text, not an aria-label on a plain span", () => {
    expect(html).not.toContain("aria-label");
    expect(html).toMatch(/<span class="sr-only">ที่นั่ง <\/span>3A<\/span>/);
    expect(html).toMatch(/<span class="sr-only">ที่นั่ง <\/span>3B<\/span>/);
  });
});
