import type { Metadata } from "next";
import { getTranslations } from "next-intl/server";
import { getFaqs } from "@/lib/wordpress";
import { FaqBrowser } from "./FaqBrowser";

export async function generateMetadata(): Promise<Metadata> {
  const [title, description] = await Promise.all([getTranslations("pages"), getTranslations("faq")]);
  return { title: title("faqs"), description: description("intro") };
}

export default async function FaqPage() {
  const [entries, t] = await Promise.all([getFaqs(), getTranslations("pages")]);
  return (
    <div className="mx-auto grid max-w-3xl grid-cols-1 gap-5">
      <h1 className="text-3xl md:text-4xl">{t("faqs")}</h1>
      <FaqBrowser entries={entries} />
    </div>
  );
}
