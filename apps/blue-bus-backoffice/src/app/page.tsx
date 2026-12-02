import { redirect } from "next/navigation";
import { auth } from "@/auth";
import { homePathFor } from "@/features/auth";

/** No page of its own: sends each role to its home, everyone else to /login. */
export async function HomePage() {
  const session = await auth();
  redirect(homePathFor(session));
}

// Next.js requires route files as default exports (eslint carve-out).
export default HomePage;
