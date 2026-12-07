import type { QueryClient } from "@tanstack/react-query";
import { tripsKeys } from "./keys";

/**
 * After a delete: stop and drop the trip's detail and cancel-preview queries (an
 * in-flight fetch would otherwise land a 404), then refetch every other trip query.
 */
export async function forgetDeletedTrip(queryClient: QueryClient, id: string): Promise<void> {
  const own = [tripsKeys.detail(id), tripsKeys.cancelPreview(id)];
  await Promise.all(own.map((queryKey) => queryClient.cancelQueries({ queryKey, exact: true })));
  for (const queryKey of own) queryClient.removeQueries({ queryKey, exact: true });
  await queryClient.invalidateQueries({ queryKey: tripsKeys.all });
}
