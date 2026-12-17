// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { NextIntlClientProvider } from "next-intl";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import th from "../../../../messages/th.json";
import type { OmiseJs, OmiseTokenResponse } from "../utils/omise";
import { OmiseCardForm, OmiseTestBanner } from "./omise-card-form";

const KEY = "pkey_test_5abc";

function stubOmise(status: number, response: OmiseTokenResponse): OmiseJs {
  const omise: OmiseJs = {
    setPublicKey: vi.fn(),
    createToken: vi.fn<OmiseJs["createToken"]>((_type, _card, cb) => {
      cb(status, response);
    }),
  };
  window.Omise = omise;
  return omise;
}

function renderForm(props: { publicKey?: string; onToken?: (token: string) => void } = {}) {
  const onToken = props.onToken ?? vi.fn();
  render(
    <NextIntlClientProvider locale="th" messages={th} timeZone="Asia/Bangkok">
      <OmiseCardForm id="card-form" publicKey={props.publicKey ?? KEY} onToken={onToken} />
    </NextIntlClientProvider>,
  );
  return onToken;
}

async function fillCard(number = "4242424242424242") {
  await userEvent.type(screen.getByLabelText(th.payment.card.name), "Somchai Jaidee");
  await userEvent.type(screen.getByLabelText(th.payment.card.number), number);
  await userEvent.type(screen.getByLabelText(th.payment.card.expiry), "1230");
  await userEvent.type(screen.getByLabelText(th.payment.card.cvc), "123");
}

const submit = () => fireEvent.submit(screen.getByTestId("card-form"));

beforeEach(() => {
  delete window.Omise;
});
afterEach(() => {
  cleanup();
  delete window.Omise;
});

describe("OmiseCardForm", () => {
  it("gives no input a name attribute, so card data is never posted as a form", () => {
    renderForm();
    const inputs = screen.getByTestId("card-form").querySelectorAll("input");
    expect(inputs).toHaveLength(4);
    for (const input of inputs) expect(input.hasAttribute("name")).toBe(false);
  });

  it("sets the autocomplete and numeric keyboard hints", () => {
    renderForm();
    const number = screen.getByLabelText(th.payment.card.number);
    expect(number.getAttribute("autocomplete")).toBe("cc-number");
    expect(number.getAttribute("inputmode")).toBe("numeric");
    expect(screen.getByLabelText(th.payment.card.name).getAttribute("autocomplete")).toBe(
      "cc-name",
    );
    expect(screen.getByLabelText(th.payment.card.expiry).getAttribute("autocomplete")).toBe(
      "cc-exp",
    );
    expect(screen.getByLabelText(th.payment.card.cvc).getAttribute("autocomplete")).toBe("cc-csc");
  });

  it("formats the number as typed", async () => {
    renderForm();
    await fillCard();
    expect(screen.getByLabelText<HTMLInputElement>(th.payment.card.number).value).toBe(
      "4242 4242 4242 4242",
    );
    expect(screen.getByLabelText<HTMLInputElement>(th.payment.card.expiry).value).toBe("12/30");
  });

  it("stops typing at the card's length, the CVC's length and the name limit", () => {
    renderForm();
    const field = (label: string) => screen.getByLabelText<HTMLInputElement>(label);
    fireEvent.change(field(th.payment.card.number), { target: { value: "4242424242424242424" } });
    fireEvent.change(field(th.payment.card.cvc), { target: { value: "1234" } });
    expect(field(th.payment.card.number).value).toBe("4242 4242 4242 4242");
    expect(field(th.payment.card.cvc).value).toBe("123");
    expect(field(th.payment.card.name).maxLength).toBe(50);
  });

  it("tokenizes the card and hands over the token on submit", async () => {
    const omise = stubOmise(200, { object: "token", id: "tokn_test_x" });
    const onToken = renderForm();
    await fillCard();
    submit();
    await waitFor(() => {
      expect(onToken).toHaveBeenCalledWith("tokn_test_x");
    });
    expect(omise.setPublicKey).toHaveBeenCalledWith(KEY);
    expect(omise.createToken).toHaveBeenCalledWith(
      "card",
      expect.objectContaining({ number: "4242424242424242", expiration_year: 2030 }),
      expect.any(Function),
    );
  });

  it("shows field errors and does not tokenize an invalid card", async () => {
    const omise = stubOmise(200, { object: "token", id: "tokn_test_x" });
    const onToken = renderForm();
    await fillCard("4242424242424241");
    submit();
    expect(await screen.findByTestId("field-error-number")).toBeTruthy();
    expect(omise.createToken).not.toHaveBeenCalled();
    expect(onToken).not.toHaveBeenCalled();
  });

  it.each([
    ["invalid_card", th.payment.card.error.invalid_card],
    ["invalid_security_code", th.payment.card.error.invalid_security_code],
    ["invalid_expiration_date", th.payment.card.error.invalid_expiration_date],
    ["something_else", th.payment.card.error.generic],
  ])("translates the Omise code %s and makes no payment", async (code, text) => {
    stubOmise(400, { object: "error", code, message: "x" });
    const onToken = renderForm();
    await fillCard();
    submit();
    expect((await screen.findByTestId("card-error")).textContent).toContain(text);
    expect(onToken).not.toHaveBeenCalled();
  });

  it("shows a config error in place of the form for a key that is not a test key", () => {
    renderForm({ publicKey: "pkey_5live" });
    expect(screen.queryByTestId("card-form")).toBeNull();
    expect(screen.getByTestId("card-config-error").textContent).toContain(
      th.payment.card.configError,
    );
  });
});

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
