import { PRIVATE, titled } from "@/lib/meta";
import { ResetPasswordForm } from "./ResetPasswordForm";

export const generateMetadata = titled("resetPassword", PRIVATE);

export default function ResetPasswordPage() {
  return <ResetPasswordForm />;
}
