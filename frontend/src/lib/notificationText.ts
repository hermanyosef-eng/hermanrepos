import { useTranslations } from "next-intl";
import { useFormat } from "./format";
import { SYMBOL, type Currency } from "./money";
import type { NotificationList } from "./types";

const CURRENCIES = Object.keys(SYMBOL) as Currency[];

const TALENT = {
  "Profil talent kamu tayang": "talentPublished",
  "Profil talent ditolak": "talentRejected",
  "Profil talent disembunyikan": "talentHidden",
  "Ada permintaan job baru": "talentRequest",
  "Job diterima talent": "talentAccepted",
  "Job ditolak talent": "talentDeclined",
  "Job ditandai selesai": "talentCompleted",
  "Job dibatalkan": "talentCancelled",
  "Ada ulasan baru": "talentReviewed",
  "Sertifikasi disetujui": "certificateApproved",
  "Sertifikasi ditolak": "certificateRejected",
  "Talent menunggu persetujuan": "talentWaiting",
  "Ulasanmu disembunyikan admin": "reviewHiddenNotice",
  "Badge verified akan habis": "badgeEnding",
  "Badge verified sudah habis": "badgeEnded",
} as Record<string, "talentPublished" | "talentRejected" | "talentHidden" | "talentRequest" | "talentAccepted" | "talentDeclined" | "talentCompleted" | "talentCancelled" | "talentReviewed" | "certificateApproved" | "certificateRejected" | "talentWaiting" | "reviewHiddenNotice" | "badgeEnding" | "badgeEnded" | undefined>;

type Notification = NotificationList["notifications"][number];

/** Backend menyimpan notifikasi dalam bahasa Indonesia. Yang ditulis orang (isi pesan, alasan) tetap apa adanya. */
export function useNotificationText() {
  const t = useTranslations("notifications");
  const f = useFormat();
  return (n: Notification): { title: string; body: string } => {
    switch (n.type) {
      case "booking.created": {
        const renter = /^(.*) menunggu pembayaranmu\./s.exec(n.body);
        if (renter) return { title: t("bookingCreated"), body: t("bookingCreatedBody", { space: renter[1] }) };
        const owner = /^(.*) baru saja dibooking/s.exec(n.body);
        if (owner) return { title: t("bookingReceived"), body: t("bookingReceivedBody", { space: owner[1] }) };
        return n;
      }
      case "cancellation.requires_admin":
        return { title: t("refund"), body: n.body };
      case "refund.credited": {
        const refund = /^(Rp|A\$|¥)([\d.]+) dari (.*)$/s.exec(n.body);
        const currency = CURRENCIES.find((c) => SYMBOL[c] === refund?.[1]);
        if (!refund || !currency) return n;
        return { title: t("refundCredited"), body: t("refundCreditedBody", { amount: f.money(Number(refund[2].replaceAll(".", "")), currency), space: refund[3] }) };
      }
      case "booking.reminder": {
        const key = n.title === "Jadwalmu besok" ? "reminderDay" : n.title === "Selesaikan pembayaranmu" ? "reminderPayment" : "reminderHour";
        return { title: t(key), body: n.body };
      }
      case "talent": {
        const key = TALENT[n.title];
        return key ? { title: t(key), body: n.body } : n;
      }
      case "space.taken_down":
        return { title: t("takenDown", { space: n.title.replace(/ diturunkan admin$/, "") }), body: n.body };
      case "message.received":
        return { title: t("message", { name: n.title.replace(/^Pesan dari /, "") }), body: n.body };
      case "ticket.created":
        return { title: t("ticketCreated"), body: n.body };
      case "ticket.replied":
        return { title: t("ticket"), body: n.body };
      case "kyc.submitted": {
        const applicant = /^(.*) mengirim (?:KTP|identitas) dan foto\.$/s.exec(n.body);
        return applicant ? { title: t("kycSubmitted"), body: t("kycSubmittedBody", { name: applicant[1] }) } : n;
      }
      case "kyc.reviewed":
        if (n.title === "Verifikasi identitas ditolak") return { title: t("kycRejected"), body: n.body };
        return { title: t("kycVerified"), body: t(n.link_url.startsWith("/admin") ? "kycVerifiedAdmin" : "kycVerifiedOwner") };
      default:
        return n;
    }
  };
}
