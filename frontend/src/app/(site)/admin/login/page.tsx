import { PRIVATE, titled } from "@/lib/meta";
import { AdminLoginForm } from "./AdminLoginForm";

// Halaman ini sengaja tidak ditautkan dari mana pun dan tidak diindeks mesin pencari.
export const generateMetadata = titled("adminLogin", PRIVATE);

export default function AdminLoginPage() {
  return <AdminLoginForm />;
}
