import { redirect } from "next/navigation";
import { getTranslations } from "next-intl/server";
import { auth } from "@/auth";
import { isSignedIn } from "@/features/auth";
import { OrderPage } from "@/features/booking";
import { orderHref } from "@/lib/order-urls";

interface OrderRouteProps {
  params: Promise<{ orderId: string }>;
}

export async function generateMetadata() {
  const t = await getTranslations("order");
  return { title: t("title") };
}

export async function OrderRoute({ params }: OrderRouteProps) {
  const { orderId } = await params;
  // Second guard layer: src/proxy.ts already redirects signed-out visitors.
  const session = await auth();
  if (!isSignedIn(session)) {
    redirect(`/login?callbackUrl=${encodeURIComponent(orderHref(orderId))}`);
  }
  // Keyed so another order starts from a fresh query.
  return <OrderPage key={orderId} orderId={orderId} />;
}

// Next.js requires route files as default exports (eslint carve-out).
export default OrderRoute;
