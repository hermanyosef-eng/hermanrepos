import { ForgotPasswordForm } from "@/components/ForgotPasswordForm";
import { PRIVATE, titled } from "@/lib/meta";

export const generateMetadata = titled("forgotPassword", PRIVATE);

export default function ForgotPasswordPage() {
  return <ForgotPasswordForm />;
}
