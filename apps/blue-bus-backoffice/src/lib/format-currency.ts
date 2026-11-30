/**
 * Shared THB formatter — plain function (not a hook), reused across features,
 * so it lives in the shared `src/lib/` layer.
 */
export function formatCurrency(amount: number, currency = "THB"): string {
  return new Intl.NumberFormat("th-TH", {
    style: "currency",
    currency,
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(amount);
}
