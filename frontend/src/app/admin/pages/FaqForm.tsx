"use client";

import { useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { MarkdownField } from "@/components/MarkdownField";
import { MediaPicker } from "@/components/MediaPicker";
import { Modal } from "@/components/Modal";
import { directionOf, type AppLocale } from "@/i18n/config";
import { api } from "@/lib/api";
import { FAQ_CATEGORIES, FAQ_DEFAULT_CATEGORY } from "@/lib/faqs";
import type { AdminFaq } from "@/lib/types";
import { checkFaqImage } from "@/lib/upload";
import { useSubmit } from "@/lib/useSubmit";
import { useUploads } from "@/lib/useUploads";

interface Props {
  /** Kosong berarti pertanyaan baru. */
  item?: AdminFaq;
  locale: AppLocale;
  onClose: () => void;
  onSaved: () => void;
}

export function FaqForm({ item, locale, onClose, onSaved }: Props) {
  const t = useTranslations();
  const { error, busy, run } = useSubmit(onSaved);
  const [saved, setSaved] = useState(item?.image_url ?? null);
  const uploads = useUploads<{ image_url: string }>("/admin/faqs/image", { check: checkFaqImage });
  const image = uploads.results[0]?.image_url ?? saved;
  const [category, setCategory] = useState(item?.category ?? FAQ_DEFAULT_CATEGORY);
  const [question, setQuestion] = useState(item?.question ?? "");
  const [answer, setAnswer] = useState(item?.answer ?? "");
  const dir = directionOf(locale);

  function submit(e: FormEvent) {
    e.preventDefault();
    void run(async () => {
      const body = { category, question, answer, image_url: image };
      await (item ? api(`/admin/faqs/${item.id}`, { method: "PATCH", body }) : api("/admin/faqs", { method: "POST", body: { locale, ...body } }));
      return "";
    });
  }

  return (
    <Modal title={t(item ? "faq.editTitle" : "faq.add")} onClose={onClose}>
      <form onSubmit={submit} className="grid grid-cols-1 gap-4">
        <label className="field">
          {t("common.category")}
          <select value={category} onChange={(e) => setCategory(e.target.value)} className="glass-input">
            {FAQ_CATEGORIES.map((c) => (
              <option key={c.value} value={c.value}>
                {t(`faq.category-${c.key}`)}
              </option>
            ))}
          </select>
        </label>
        <label className="field">
          {t("faq.question")}
          <input value={question} required maxLength={300} lang={locale} dir={dir} onChange={(e) => setQuestion(e.target.value)} className="glass-input" />
        </label>
        <MarkdownField label={t("faq.answer")} value={answer} rows={8} maxLength={20_000} lang={locale} dir={dir} onChange={setAnswer} />
        <div className="grid grid-cols-1 gap-3">
          {image && (
            <div className="grid justify-items-start gap-2">
              <img src={image} alt={t("faq.image")} className="max-h-56 max-w-full rounded-2xl object-contain" />
              <button
                type="button"
                className="btn-quiet text-danger dark:text-danger-soft"
                onClick={() => {
                  uploads.clear();
                  setSaved(null);
                }}
              >
                {t("faq.removeImage")}
              </button>
            </div>
          )}
          <MediaPicker label={t(image ? "banners.changeImage" : "faq.pickImage")} hint={t("faq.imageHint")} accept="image/jpeg,image/png,image/webp" uploads={uploads} />
        </div>
        <FormError error={error} />
        <div className="flex flex-wrap justify-end gap-2">
          <button type="button" className="btn-quiet px-6 py-3" onClick={onClose}>
            {t("common.cancel")}
          </button>
          <button className="btn" disabled={busy || uploads.busy}>
            {uploads.busy ? t("upload.wait") : t("common.save")}
          </button>
        </div>
      </form>
    </Modal>
  );
}
