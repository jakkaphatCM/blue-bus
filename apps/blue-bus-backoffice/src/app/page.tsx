import { redirect } from "next/navigation";
import { auth } from "@/auth";
import { isSignedIn } from "@/features/auth";

/** No page of its own: sends each role to its home, everyone else to /login. */
export async function HomePage() {
  const session = await auth();
  if (!isSignedIn(session)) redirect("/login");
  redirect(session.user.role === "admin" ? "/admin" : "/staff");
}

// Next.js requires route files as default exports (eslint carve-out).
export default HomePage;
