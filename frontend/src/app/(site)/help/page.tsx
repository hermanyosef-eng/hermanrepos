import { titled } from "@/lib/meta";
import { HelpCenter } from "./HelpCenter";

export const generateMetadata = titled("help");

/** Publik: tamu dan user yang login sama-sama bisa mengirim tiket. */
export default function HelpPage() {
  return <HelpCenter />;
}
