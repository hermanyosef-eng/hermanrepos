import type { Metadata } from "next";
import { cookies } from "next/headers";
import { forbidden, notFound, redirect } from "next/navigation";
import { cache } from "react";
import { GATE_PAGES, isGate, type AdminGate } from "./adminGate";
import { PRIVATE, titled } from "./meta";
import { canOwnSpaces, capabilities, isAdmin, isPartner, isSuperadmin } from "./roles";
import type { User } from "./types";

/** Cookie HttpOnly buatan auth-service. Namanya sama dengan di handlers/auth.go dan api-gateway/security.go. */
export const TOKEN_COOKIE = "lockinspace.token";

// Khusus server. member = sudah login, owner = boleh menyewakan space, events dan experiences = boleh hosting jenis itu,
// partner = salah satu jenis hosting (admin termasuk semuanya), admin = superadmin dan co_admin.
export type Access = "member" | "owner" | "events" | "experiences" | "partner" | "admin" | "superadmin";

type Viewer = Pick<User, "role" | "is_spaceowner" | "partner_capabilities"> & {
  /** Alasan co_admin belum boleh memakai area admin. */
  gate: AdminGate | null;
};

const ALLOWED: Record<Access, (viewer: Viewer) => boolean> = {
  member: () => true,
  owner: canOwnSpaces,
  events: (viewer) => capabilities(viewer).includes("events"),
  experiences: (viewer) => capabilities(viewer).includes("experiences"),
  partner: isPartner,
  admin: (viewer) => isAdmin(viewer.role),
  superadmin: (viewer) => isSuperadmin(viewer.role),
};

/**
 * Pengunjung menurut auth-service: tanda tangan token, akun aktif, role, dan logout diperiksa di sana. null berarti belum login.
 * Melempar error kalau auth-service mati, jadi halaman private tidak pernah terbuka tanpa pemeriksaan.
 * cache(): layout, metadata, dan halamannya berbagi satu pemeriksaan.
 */
export const getViewer = cache(async (): Promise<Viewer | null> => {
  const token = (await cookies()).get(TOKEN_COOKIE)?.value;
  if (!token || !/^[\w-]+\.[\w-]+\.[\w-]+$/.test(token)) return null;
  const res = await fetch(`${process.env.AUTH_SERVICE_URL}/internal/session`, {
    headers: { Authorization: `Bearer ${token}` },
    cache: "no-store",
    signal: AbortSignal.timeout(5000),
  });
  if (res.status === 401) return null;
  if (!res.ok) throw new Error(`auth-service membalas ${res.status}`);
  const gate = res.headers.get("X-Admin-Gate");
  // Aman dibaca langsung: isinya baru saja dicocokkan auth-service dengan database.
  const claims = JSON.parse(Buffer.from(token.split(".")[1], "base64url").toString()) as Partial<Viewer>;
  return { role: claims.role ?? "customer", is_spaceowner: claims.is_spaceowner ?? false, partner_capabilities: claims.partner_capabilities, gate: isGate(gate) ? gate : null };
});

/**
 * Area admin menjawab 404 untuk yang tidak berhak, supaya keberadaannya tidak ketahuan.
 * co_admin yang belum ganti password atau belum mengirim identitas dialihkan ke halaman untuk menyelesaikannya.
 * Halaman customer dan space owner menjawab 403 (app/forbidden.tsx) dengan langkah untuk mendapat akses.
 */
export async function requireAccess(access: Access): Promise<void> {
  const viewer = await getViewer();
  if (viewer && ALLOWED[access](viewer)) {
    if (access === "admin" && viewer.gate) redirect(GATE_PAGES[viewer.gate]);
    return;
  }
  if (access === "admin" || access === "superadmin") notFound();
  forbidden();
}

/** Untuk halaman yang cukup login: tamu diarahkan ke halaman masuk lalu kembali, bukan ditolak. */
export async function requireLogin(next: string): Promise<void> {
  if (!(await getViewer())) redirect(`/auth?next=${encodeURIComponent(next)}`);
}

/** Untuk halaman yang menyelesaikan kewajiban co_admin: 404 untuk selain admin, tanpa pengalihan. */
export async function requireAdminStep(): Promise<Viewer> {
  const viewer = await getViewer();
  if (!viewer || !isAdmin(viewer.role)) notFound();
  return viewer;
}

/** generateMetadata untuk halaman private. Judulnya pun hanya dikirim ke yang berhak. */
export const guardedTitle = (key: Parameters<typeof titled>[0], access: Access) => async (): Promise<Metadata> => {
  await requireAccess(access);
  return titled(key, PRIVATE)();
};
