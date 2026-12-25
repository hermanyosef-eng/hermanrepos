import { Suspense } from "react";
import { guardedTitle, requireAccess } from "@/lib/guard";
import { Messages } from "./Messages";

export const generateMetadata = guardedTitle("messages", "member");

export default async function MessagesPage() {
  await requireAccess("member");
  return (
    <Suspense>
      <Messages />
    </Suspense>
  );
}
