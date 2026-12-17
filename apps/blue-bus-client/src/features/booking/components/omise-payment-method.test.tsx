// @vitest-environment jsdom
import { cleanup, render, screen, within } from "@testing-library/react";
import { NextIntlClientProvider } from "next-intl";
import { afterEach, describe, expect, it } from "vitest";
import th from "../../../../messages/th.json";
import { OmisePaymentMethod } from "./omise-payment-method";

afterEach(cleanup);

const method = th.payment.method;

describe("OmisePaymentMethod", () => {
  it("names the card method, the three steps and where the card is entered", () => {
    render(
      <NextIntlClientProvider locale="th" messages={th}>
        <OmisePaymentMethod />
      </NextIntlClientProvider>,
    );
    const card = screen.getByTestId("pay-method");
    expect(within(card).getByRole("heading", { name: method.title })).toBeTruthy();
    expect(card.textContent).toContain(method.card);
    expect(card.textContent).toContain(method.cardHint);
    const steps = within(card).getAllByRole("listitem");
    expect(steps).toHaveLength(3);
    [method.step1, method.step2, method.step3].forEach((text, i) => {
      expect(steps[i]?.textContent).toContain(text);
    });
    expect(card.textContent).toContain(th.payment.card.secureNote);
  });
});
