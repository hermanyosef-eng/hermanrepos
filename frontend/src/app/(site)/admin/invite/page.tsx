import { PRIVATE, titled } from "@/lib/meta";
import { InviteForm } from "./InviteForm";

export const generateMetadata = titled("invite", PRIVATE);

export default function InvitePage() {
  return <InviteForm />;
}
