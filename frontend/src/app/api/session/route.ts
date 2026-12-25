import { cookies } from "next/headers";
import { TOKEN_COOKIE } from "@/lib/guard";

/** Dipakai logout saat backend tidak menjawab. Atributnya sama dengan cookie yang dibuat auth-service. */
export async function DELETE() {
  (await cookies()).set(TOKEN_COOKIE, "", { path: "/", domain: process.env.COOKIE_DOMAIN || undefined, httpOnly: true, sameSite: "lax", maxAge: 0 });
  return new Response(null, { status: 204 });
}
