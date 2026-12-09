import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Payment } from "@/types/booking";
import type { Order } from "@/types/order";
import { cancelOrder, createOrder, createPayment, fetchOrder } from "./orders-api";

const { post, get } = vi.hoisted(() => ({ post: vi.fn(), get: vi.fn() }));
vi.mock("@/service/api", () => ({ api: { post, get } }));

const order = { id: "o1", status: "pending_payment" } as Order;
const envelope = { data: { apiVersion: "1.0.0", data: { kind: "order", item: order } } };
const body = { holdId: "H1", contact: { phone: "0812345678", email: "a@b.co" }, passengers: [] };

beforeEach(() => {
  post.mockReset();
  get.mockReset();
});

describe("orders api", () => {
  it("reports a 201 as created", async () => {
    post.mockResolvedValue({ status: 201, ...envelope });
    await expect(createOrder(body)).resolves.toEqual({ order, created: true });
    expect(post).toHaveBeenCalledWith("/api/v1/orders", body);
  });

  it("reports a 200 as the existing order", async () => {
    post.mockResolvedValue({ status: 200, ...envelope });
    await expect(createOrder(body)).resolves.toEqual({ order, created: false });
  });

  it("fetches an order by id", async () => {
    get.mockResolvedValue(envelope);
    await expect(fetchOrder("o 1")).resolves.toEqual(order);
    expect(get).toHaveBeenCalledWith("/api/v1/orders/o%201");
  });

  it("cancels an unpaid order", async () => {
    post.mockResolvedValue(envelope);
    await expect(cancelOrder("o 1")).resolves.toEqual(order);
    expect(post).toHaveBeenCalledWith("/api/v1/orders/o%201/cancel");
  });
});

describe("createPayment", () => {
  const payment = { id: "P1", status: "pending", amount: "2200.00" } as Payment;
  const paid = { data: { apiVersion: "1.0.0", data: { kind: "payment", item: payment } } };
  const pay = { outcome: "success" as const, duplicateCallback: false, lateCallback: false };

  it("pays the order with the Idempotency-Key header and maps 201 to created", async () => {
    post.mockResolvedValue({ status: 201, ...paid });
    await expect(createPayment("o1", pay, "key-12345678")).resolves.toEqual({
      payment,
      created: true,
    });
    expect(post).toHaveBeenCalledWith("/api/v1/orders/o1/payments", pay, {
      headers: { "Idempotency-Key": "key-12345678" },
    });
  });

  it("maps 200 to an existing attempt", async () => {
    post.mockResolvedValue({ status: 200, ...paid });
    await expect(createPayment("o1", pay, "key-12345678")).resolves.toEqual({
      payment,
      created: false,
    });
  });
});
