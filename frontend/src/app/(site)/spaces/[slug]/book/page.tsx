import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { getSpace } from "@/lib/getSpace";
import { BookingUnavailable } from "../BookingPicker";
import { BookingFlow } from "./BookingFlow";
import { SpacePhoto } from "./SpacePhoto";

interface Props {
  params: Promise<{ slug: string }>;
}

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const space = await getSpace((await params).slug);
  return { title: (await getTranslations("meta"))("book", { space: space.title }) };
}

export default async function BookPage({ params }: Props) {
  const space = await getSpace((await params).slug);
  return (
    // Di HP: foto, pilihan, lalu kartu sesi yang menempel di bawah layar. Di desktop kartu sesi pindah ke kolom kanan.
    <div className="flex flex-col gap-4 lg:grid lg:grid-cols-[1fr_23rem] lg:grid-rows-[auto_1fr]">
      <SpacePhoto space={space} />
      {space.is_available ? <BookingFlow space={space} /> : <BookingUnavailable space={space} />}
    </div>
  );
}
