"use client";

import { useTranslations } from "next-intl";
import { AddonMenu } from "@/components/AddonMenu";
import { PackageBox } from "@/components/PackageBox";
import { PolicyNote } from "@/components/PolicyNote";
import { PriceSummary } from "@/components/PriceSummary";
import { RoomSelector } from "@/components/RoomSelector";
import { SlotPicker } from "@/components/SlotPicker";
import type { Space } from "@/lib/types";
import { useBooking } from "@/lib/useBooking";
import { DateStrip } from "./DateStrip";
import { DurationControl } from "./DurationControl";
import { SessionCard } from "./SessionCard";

/** Pertanyaan khusus untuk kategori yang punya kalimatnya sendiri di messages. */
type Question = "question-other";

export function BookingFlow({ space }: { space: Space }) {
  const t = useTranslations("booking");
  const question = `question-${space.category_slug}` as Question;
  const booking = useBooking(space, `/spaces/${space.slug}/book`);
  return (
    <>
      <section aria-label={t("schedule")} className="glass-panel grid content-start gap-7 p-5 sm:p-8 lg:col-start-1 lg:row-span-2 lg:row-start-1">
        <h1>{t(t.has(question) ? question : "question-other")}</h1>
        <RoomSelector space={space} value={booking.room} onChange={booking.pickRoom} className="md:grid-cols-2" />
        <DateStrip earliest={booking.earliest} value={booking.date} hours={space.operating_hours} timezone={space.timezone} onChange={booking.pickDate} />
        <DurationControl options={booking.durations} value={booking.hours} onChange={booking.pickHours} />
        <SlotPicker
          spaceId={space.id}
          roomId={booking.room.id}
          date={booking.date}
          duration={booking.hours}
          value={booking.slot}
          onChange={booking.pickSlot}
          refreshKey={booking.refreshKey}
          columns="grid-cols-4 sm:grid-cols-6"
        />
        <PackageBox spaceId={booking.spaceId} roomId={booking.room.id} hours={booking.hours} selected={booking.packageId} onSelect={booking.pickPackage} />
        <AddonMenu booking={booking} />
        <PriceSummary booking={booking} currency={space.currency} />
        <PolicyNote policy={space} />
      </section>
      <SessionCard space={space} booking={booking} />
    </>
  );
}
