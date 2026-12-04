import { beforeEach, describe, expect, it, vi } from "vitest";
import type { Payment } from "@/types/booking";
import { createPayment } from "./payments-api";

const { post } = vi.hoisted(() => ({ post: vi.fn() }));
vi.mock("@/service/api", () => ({ api: { post } }));

const payment = { id: "P1", status: "pending", amount: "1100.00" } as Payment;
const envelope = { data: { apiVersion: "1.0.0", data: { kind: "payment", item: payment } } };
const body = {
  outcome: "success" as const,
  duplicateCallback: false,
  lateCallback: false,
};

beforeEach(() => post.mockReset());

describe("createPayment", () => {
  it("sends the Idempotency-Key header and maps 201 to created", async () => {
    post.mockResolvedValue({ status: 201, ...envelope });
    await expect(createPayment("B 1", body, "key-12345678")).resolves.toEqual({
      payment,
      created: true,
    });
    expect(post).toHaveBeenCalledWith("/api/v1/bookings/B%201/payments", body, {
      headers: { "Idempotency-Key": "key-12345678" },
    });
  });

  it("maps 200 to an existing attempt", async () => {
    post.mockResolvedValue({ status: 200, ...envelope });
    await expect(createPayment("B1", body, "key-12345678")).resolves.toEqual({
      payment,
      created: false,
    });
  });
});
