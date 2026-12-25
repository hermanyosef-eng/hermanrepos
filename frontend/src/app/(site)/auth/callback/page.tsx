import { PRIVATE, titled } from "@/lib/meta";
import { OAuthCallback } from "./OAuthCallback";

export const generateMetadata = titled("auth", PRIVATE);

export default function OAuthCallbackPage() {
  return <OAuthCallback />;
}
