"use client";

import { useEffect, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { useSubmit } from "@/lib/useSubmit";

interface Props {
  title: string;
  hint?: string;
  load: () => Promise<string>;
  save: (note: string) => Promise<unknown>;
  onClose: () => void;
  onSaved: (message: string) => void;
}

/** Form catatan akses, untuk bawaan ruangan maupun satu booking. */
export function AccessNoteModal({ title, hint, load, save, onClose, onSaved }: Props) {
  const t = useTranslations("access");
  const [note, setNote] = useState<string | null>(null);
  const { error, busy, run } = useSubmit(onSaved);
  // Isinya hanya dimuat sekali, saat form dibuka.
  useEffect(() => {
    load().then(setNote, () => setNote(""));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    void run(async () => {
      await save(note ?? "");
      return t("saved");
    });
  }

  return (
    <Modal title={title} onClose={onClose}>
      <form onSubmit={submit} className="grid gap-3">
        <p className="text-sm">{t("hint")}</p>
        {hint && <p className="text-sm">{hint}</p>}
        <label className="field">
          {t("title")}
          <textarea rows={4} maxLength={500} disabled={note === null} value={note ?? ""} onChange={(e) => setNote(e.target.value)} className="glass-input" />
        </label>
        <FormError error={error} />
        <button className="btn justify-self-start" disabled={busy || note === null}>
          {t("save")}
        </button>
      </form>
    </Modal>
  );
}
