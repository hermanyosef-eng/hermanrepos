import { guardedTitle, requireAccess } from "@/lib/guard";
import { RoomManager } from "./RoomManager";

export const generateMetadata = guardedTitle("ownerSpaceRooms", "owner");

export default async function SpaceRoomsPage({ params }: { params: Promise<{ id: string }> }) {
  await requireAccess("owner");
  return <RoomManager id={(await params).id} />;
}
