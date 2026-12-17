// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { NextIntlClientProvider } from "next-intl";
import { afterEach, describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import { OmiseTestBanner } from "./omise-test-banner";

afterEach(cleanup);

describe("OmiseTestBanner", () => {
  it("names test mode and lists the success and insufficient-funds cards", () => {
    render(
      <NextIntlClientProvider locale="th" messages={th}>
        <OmiseTestBanner />
      </NextIntlClientProvider>,
    );
    const text = screen.getByTestId("pay-test-banner").textContent;
    expect(text).toContain(th.payment.testBanner);
    expect(text).toContain("4242 4242 4242 4242");
    expect(text).toContain("4111 1111 1114 0011");
    expect(text).toContain(th.payment.reason.insufficient_funds);
  });
});
