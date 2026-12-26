import { redirect } from "next/navigation";
import { requireAccess } from "@/lib/guard";

/** Alamat lama. Profil semua akun ada di /profile; selain admin tetap mendapat 404. */
export default async function AdminProfilePage() {
  await requireAccess("admin");
  redirect("/profile");
}
