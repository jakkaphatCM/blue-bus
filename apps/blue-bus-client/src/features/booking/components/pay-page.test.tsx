// @vitest-environment jsdom
import { act, cleanup, fireEvent, render as mount, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { NextIntlClientProvider } from "next-intl";
import { renderToStaticMarkup } from "react-dom/server";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { Order } from "@/types/order";
import type * as UseOrders from "../api/use-orders";
import type { OmiseCardJs } from "../utils/omise";
import en from "../../../../messages/en.json";
import messages from "../../../../messages/th.json";
import { orderFixture, paymentFixture, pendingRoundTrip } from "../utils/test-fixtures";
import { OrderCancel } from "./order-cancel";
import { PayPage, PaySummary } from "./pay-page";

const mocks = vi.hoisted(() => ({
  order: undefined as Order | undefined,
  mutate:
    vi.fn<
      (
        vars: { body: unknown; idempotencyKey: string },
        opts: { onSuccess: (r: unknown) => void; onError: (e: unknown) => void },
      ) => void
    >(),
  replace: vi.fn(),
}));

vi.mock("next/navigation", () => ({
  useRouter: () => ({ replace: mocks.replace, push: vi.fn(), refresh: vi.fn() }),
}));

vi.mock("../api/use-orders", async (importOriginal) => ({
  ...(await importOriginal<typeof UseOrders>()),
  useOrder: () => ({
    data: mocks.order,
    dataUpdatedAt: Date.now(),
    isError: false,
    error: null,
    refetch: vi.fn(),
  }),
  useCreatePayment: () => ({ mutate: mocks.mutate, isPending: false }),
}));

function render(node: React.ReactNode) {
  return renderToStaticMarkup(
    <NextIntlClientProvider locale="th" messages={messages} timeZone="Asia/Bangkok">
      {node}
    </NextIntlClientProvider>,
  );
}

describe("PaySummary", () => {
  it("lists each booking of a pending round trip with its leg and reference, then the total", () => {
    const html = render(<PaySummary order={pendingRoundTrip()} />);
    expect(html.match(/data-testid="pay-booking"/g)).toHaveLength(2);
    expect(html.match(/data-testid="pay-reference"/g)).toHaveLength(2);
    expect(html).toContain("ขาไป");
    expect(html).toContain("ขากลับ");
    expect(html.indexOf("BX7K2M")).toBeLessThan(html.indexOf("P4R9TB"));
    expect(html).toContain("6A, 6B");
    expect(html).toContain("3C, 3D");
    expect(html).toContain("฿2,600.00");
  });

  it("lists the outbound first even when the order lists it second", () => {
    const o = pendingRoundTrip();
    const html = render(<PaySummary order={{ ...o, bookings: [...o.bookings].reverse() }} />);
    expect(html.indexOf("BX7K2M")).toBeLessThan(html.indexOf("P4R9TB"));
  });

  it("keeps the one-way layout without leg chips", () => {
    const html = render(<PaySummary order={orderFixture()} />);
    expect(html.match(/data-testid="pay-booking"/g)).toHaveLength(1);
    expect(html.match(/data-testid="pay-reference"/g)).toHaveLength(1);
    expect(html).not.toContain("ขาไป");
    expect(html).toContain(messages.booking.outbound);
  });
});

describe("OrderCancel", () => {
  const cancel = (order: Order, awaiting = false) =>
    render(<OrderCancel order={order} awaiting={awaiting} onRefetch={() => undefined} />);

  it("offers to cancel both bookings of a round trip", () => {
    const html = cancel(pendingRoundTrip());
    expect(html).toContain('data-testid="order-cancel"');
    expect(html).toContain("ยกเลิกการจองทั้ง 2 รายการ");
  });

  it("offers to cancel the one booking of a one-way order", () => {
    expect(cancel(orderFixture())).toContain(messages.cancellation.unpaid.link);
  });

  it("waits for the payment result", () => {
    const html = cancel(pendingRoundTrip(), true);
    expect(html).not.toContain('data-testid="order-cancel"');
    expect(html).toContain(messages.cancellation.unpaid.awaiting);
  });
});

describe("PayPage gateways", () => {
  const assign = vi.fn();
  const AUTHORIZE = "https://api.omise.co/payments/paym_test_1/authorize";

  // The order's clock: ten minutes left from now.
  function pending(over: Partial<Order> = {}): Order {
    const now = Date.now();
    return orderFixture({
      serverTime: new Date(now).toISOString(),
      expiresAt: new Date(now + 600_000).toISOString(),
      ...over,
    });
  }

  function renderPage(order: Order) {
    mocks.order = order;
    const view = mount(
      <NextIntlClientProvider locale="th" messages={messages} timeZone="Asia/Bangkok">
        <PayPage orderId={order.id} />
      </NextIntlClientProvider>,
    );
    return {
      rerender: (lang: "th" | "en" = "th") => {
        view.rerender(
          <NextIntlClientProvider
            locale={lang}
            messages={lang === "th" ? messages : en}
            timeZone="Asia/Bangkok"
          >
            <PayPage orderId={order.id} />
          </NextIntlClientProvider>,
        );
      },
    };
  }

  function stubOmiseCard() {
    const card = {
      configure: vi.fn<OmiseCardJs["configure"]>(),
      open: vi.fn<OmiseCardJs["open"]>(),
    };
    window.OmiseCard = card;
    return card;
  }

  function omiseScripts(): HTMLScriptElement[] {
    return [...document.querySelectorAll<HTMLScriptElement>("script")].filter(
      (s) => s.src === "https://cdn.omise.co/omise.js",
    );
  }

  const payButton = () => screen.getByTestId<HTMLButtonElement>("pay-submit");

  /** Presses pay and answers the Omise popup it opens. */
  async function openCard(card: ReturnType<typeof stubOmiseCard>) {
    await userEvent.click(await screen.findByTestId("pay-submit"));
    await waitFor(() => {
      expect(card.open).toHaveBeenCalled();
    });
    const settings = card.open.mock.lastCall?.[0];
    if (!settings) throw new Error("OmiseCard.open was not called");
    return settings;
  }

  async function payByCard(card: ReturnType<typeof stubOmiseCard>, nonce = "tokn_test_x") {
    const settings = await openCard(card);
    act(() => {
      settings.onCreateTokenSuccess(nonce);
      settings.onFormClosed();
    });
  }

  beforeEach(() => {
    vi.stubGlobal("location", {
      href: window.location.href,
      origin: window.location.origin,
      assign,
    });
    vi.stubEnv("NEXT_PUBLIC_OMISE_PUBLIC_KEY", "pkey_test_5abc");
    assign.mockReset();
    mocks.mutate.mockReset();
  });
  afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
    vi.unstubAllEnvs();
    delete window.OmiseCard;
    for (const s of omiseScripts()) s.remove();
  });

  it("shows no card fields for omise, only the test banner and the pay button", async () => {
    stubOmiseCard();
    renderPage(pending({ paymentGateway: "omise" }));
    expect(await screen.findByTestId("pay-submit")).toBeTruthy();
    expect(screen.getByTestId("pay-test-banner")).toBeTruthy();
    expect(screen.getByText(messages.payment.card.secureNote)).toBeTruthy();
    expect(screen.queryByRole("textbox")).toBeNull();
    expect(screen.queryByTestId("pay-form")).toBeNull();
    expect(screen.queryByTestId("pay-sim-banner")).toBeNull();
  });

  it("renders the simulator as before", async () => {
    renderPage(pending({ paymentGateway: "simulator" }));
    expect(await screen.findByTestId("pay-form")).toBeTruthy();
    expect(screen.getByTestId("pay-sim-banner")).toBeTruthy();
    expect(screen.queryByTestId("pay-test-banner")).toBeNull();
  });

  it("shows the config error and no way to pay for a key that is not a test key", async () => {
    vi.stubEnv("NEXT_PUBLIC_OMISE_PUBLIC_KEY", "pkey_5live");
    const card = stubOmiseCard();
    renderPage(pending({ paymentGateway: "omise" }));
    expect(await screen.findByTestId("card-config-error")).toBeTruthy();
    expect(payButton().disabled).toBe(true);
    fireEvent.click(payButton());
    expect(card.open).not.toHaveBeenCalled();
  });

  it("opens Omise's card form for the order total in satang, THB, the page language", async () => {
    const card = stubOmiseCard();
    renderPage(pending({ paymentGateway: "omise", total: "1300.50" }));
    const settings = await openCard(card);
    expect(settings).toMatchObject({
      amount: 130050,
      currency: "THB",
      defaultPaymentMethod: "credit_card",
    });
    expect(card.configure).toHaveBeenCalledWith(
      expect.objectContaining({
        publicKey: "pkey_test_5abc",
        currency: "THB",
        locale: "th",
        frameLabel: messages.common.appName,
        submitLabel: messages.payment.card.submitLabel,
        defaultPaymentMethod: "credit_card",
      }),
    );
  });

  it("pays with the card token under an idempotency key", async () => {
    const card = stubOmiseCard();
    renderPage(pending({ paymentGateway: "omise" }));
    await payByCard(card);
    expect(mocks.mutate).toHaveBeenCalledTimes(1);
    const vars = mocks.mutate.mock.calls[0]?.[0];
    expect(vars?.body).toEqual({ cardToken: "tokn_test_x" });
    expect(vars?.idempotencyKey).toMatch(/^[0-9a-f-]{36}$/u);
  });

  it("refuses a nonce that is not a card token without calling the API", async () => {
    const card = stubOmiseCard();
    renderPage(pending({ paymentGateway: "omise" }));
    await payByCard(card, "src_test_x");
    const error = await screen.findByTestId("card-error");
    expect(error.textContent).toBe(messages.payment.card.error.generic);
    expect(mocks.mutate).not.toHaveBeenCalled();
  });

  it("opens one popup at a time and returns to idle when it closes without a token", async () => {
    const card = stubOmiseCard();
    renderPage(pending({ paymentGateway: "omise" }));
    const settings = await openCard(card);
    expect(payButton().disabled).toBe(true);
    fireEvent.click(payButton());
    expect(card.open).toHaveBeenCalledTimes(1);
    act(() => {
      settings.onFormClosed();
    });
    expect(payButton().disabled).toBe(false);
    expect(mocks.mutate).not.toHaveBeenCalled();
    await openCard(card);
    expect(card.open).toHaveBeenCalledTimes(2);
  });

  it("pays once when the form closes before it hands over the token", async () => {
    const card = stubOmiseCard();
    renderPage(pending({ paymentGateway: "omise" }));
    const settings = await openCard(card);
    act(() => {
      settings.onFormClosed();
      settings.onCreateTokenSuccess("tokn_test_x");
    });
    expect(mocks.mutate).toHaveBeenCalledTimes(1);
    expect(mocks.mutate.mock.calls[0]?.[0].body).toEqual({ cardToken: "tokn_test_x" });
    expect(payButton().disabled).toBe(false);
  });

  it("frees the pay button after a token even when the form never reports closing", async () => {
    mocks.mutate.mockImplementation((_vars, opts) => {
      opts.onError(new Error("network down"));
    });
    const card = stubOmiseCard();
    renderPage(pending({ paymentGateway: "omise" }));
    const settings = await openCard(card);
    act(() => {
      settings.onCreateTokenSuccess("tokn_test_x");
    });
    expect(mocks.mutate).toHaveBeenCalledTimes(1);
    expect(await screen.findByTestId("pay-error")).toBeTruthy();
    expect(payButton().disabled).toBe(false);
    await openCard(card);
    expect(card.open).toHaveBeenCalledTimes(2);
  });

  it("configures Omise's form again in the new language before the next open", async () => {
    const card = stubOmiseCard();
    const page = renderPage(pending({ paymentGateway: "omise" }));
    const first = await openCard(card);
    expect(card.configure).toHaveBeenLastCalledWith(expect.objectContaining({ locale: "th" }));
    act(() => {
      first.onFormClosed();
    });
    page.rerender("en");
    await openCard(card);
    expect(card.open).toHaveBeenCalledTimes(2);
    expect(card.configure).toHaveBeenLastCalledWith(
      expect.objectContaining({ locale: "en", submitLabel: en.payment.card.submitLabel }),
    );
    const lastConfigure = card.configure.mock.invocationCallOrder.at(-1) ?? 0;
    const lastOpen = card.open.mock.invocationCallOrder.at(-1) ?? 0;
    expect(lastConfigure).toBeLessThan(lastOpen);
  });

  it("says card payment is unavailable when Omise.js does not load", async () => {
    renderPage(pending({ paymentGateway: "omise" }));
    await userEvent.click(await screen.findByTestId("pay-submit"));
    for (const s of omiseScripts()) s.dispatchEvent(new Event("error"));
    const error = await screen.findByTestId("card-error");
    expect(error.textContent).toBe(messages.payment.card.error.unavailable);
    await waitFor(() => {
      expect(payButton().disabled).toBe(false);
    });
  });

  it("follows the authorize URI the order shows after this page's submit, once", async () => {
    // A replay during the in-flight create answers without the URI.
    mocks.mutate.mockImplementation((_vars, opts) => {
      opts.onSuccess({ payment: paymentFixture("pending"), created: false });
    });
    const card = stubOmiseCard();
    const order = pending({ paymentGateway: "omise" });
    const page = renderPage(order);
    await payByCard(card);
    expect(mocks.mutate).toHaveBeenCalledTimes(1);
    expect(assign).not.toHaveBeenCalled();
    mocks.order = {
      ...order,
      payments: [{ ...paymentFixture("pending"), authorizeUri: AUTHORIZE }],
    };
    page.rerender();
    await waitFor(() => {
      expect(assign).toHaveBeenCalledWith(AUTHORIZE);
    });
    page.rerender();
    expect(assign).toHaveBeenCalledTimes(1);
  });

  it("offers a link to the bank, without leaving, on a page that did not submit", async () => {
    const attempt = { ...paymentFixture("pending"), authorizeUri: AUTHORIZE };
    renderPage(pending({ paymentGateway: "omise", payments: [attempt] }));
    const link = await screen.findByTestId("pay-authorize-link");
    expect(link.getAttribute("href")).toBe(AUTHORIZE);
    expect(link.textContent).toBe(messages.payment.authorizeLink);
    expect(assign).not.toHaveBeenCalled();
  });

  it("pays with the card token and follows the authorize URI of the new attempt", async () => {
    mocks.mutate.mockImplementation((_vars, opts) => {
      opts.onSuccess({
        payment: { ...paymentFixture("pending"), authorizeUri: AUTHORIZE },
        created: true,
      });
    });
    const card = stubOmiseCard();
    renderPage(pending({ paymentGateway: "omise" }));
    await payByCard(card);
    await waitFor(() => {
      expect(assign).toHaveBeenCalledWith(AUTHORIZE);
    });
    expect(mocks.mutate).toHaveBeenCalledTimes(1);
    expect(mocks.mutate.mock.calls[0]?.[0].body).toEqual({ cardToken: "tokn_test_x" });
  });
});
