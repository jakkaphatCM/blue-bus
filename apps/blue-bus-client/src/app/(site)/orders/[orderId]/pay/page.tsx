import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { auth } from "@/auth";
import { isSignedIn } from "@/features/auth";
import { PayPage } from "@/features/booking";
import { orderPayHref } from "@/lib/order-urls";

interface OrderPayRouteProps {
  params: Promise<{ orderId: string }>;
}

export async function generateMetadata() {
  const t = await getTranslations("payment");
  return { title: t("title") };
}

export async function OrderPayRoute({ params }: OrderPayRouteProps) {
  const { orderId } = await params;
  // Second guard layer: src/proxy.ts already redirects signed-out visitors.
  const session = await auth();
  if (!isSignedIn(session)) {
    redirect(`/login?callbackUrl=${encodeURIComponent(orderPayHref(orderId))}`);
  }
  // Keyed so another order starts from a fresh query, form and key.
  return <PayPage key={orderId} orderId={orderId} />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default OrderPayRoute;
