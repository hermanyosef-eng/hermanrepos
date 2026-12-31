"use client";

import { Sparkles } from "lucide-react";
import { useEffect, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { Check } from "@/components/Check";
import { FormError } from "@/components/FormError";
import { MediaPicker } from "@/components/MediaPicker";
import { Modal } from "@/components/Modal";
import { useRegionConfig } from "@/components/RegionConfig";
import { api } from "@/lib/api";
import { fromInput, toInput } from "@/lib/inputTime";
import { SYMBOL, type Currency } from "@/lib/money";
import { toWebp } from "@/lib/toWebp";
import type { SpaceAddon, Media, Space, Voucher } from "@/lib/types";
import { checkMedia } from "@/lib/upload";
import { useSubmit } from "@/lib/useSubmit";
import { useUploads } from "@/lib/useUploads";
import { VoucherRuleFields } from "./VoucherRuleFields";

interface Props {
  path: string;
  /** Kosong berarti voucher baru. */
  voucher?: Voucher;
  /** Terisi untuk owner: space yang bisa dipilih. */
  spaces?: Space[];
  onClose: () => void;
  onSaved: () => void;
}

export function VoucherForm({ path, voucher, spaces, onClose, onSaved }: Props) {
  const t = useTranslations();
  const region = useRegionConfig();
  const { error, busy, run } = useSubmit(onSaved);
  const [spaceId, setSpaceId] = useState(voucher?.space_id ?? "");
  const [picked, setPicked] = useState<Currency>(voucher?.currency ?? spaces?.[0]?.currency ?? region.currency);
  // Voucher untuk satu space selalu memakai mata uang space itu.
  const fixed = spaces?.find((s) => s.id === spaceId)?.currency;
  const currency = fixed ?? picked;
  const uploads = useUploads<Media>("/provider/media", { check: (f) => checkMedia(f, "image"), prepare: toWebp });
  const [kept, setKept] = useState(voucher?.image_url ?? "");
  // Item gratis hanya bisa dipilih untuk voucher satu space.
  const [freeId, setFreeId] = useState(voucher?.free_addon_id ?? "");
  const [offered, setOffered] = useState<{ space: string; items: SpaceAddon[] } | null>(null);
  useEffect(() => {
    if (!spaces || !spaceId) return;
    api<SpaceAddon[]>(`/spaces/${spaceId}/addons`)
      .then((list) => setOffered({ space: spaceId, items: (Array.isArray(list) ? list : []).filter((a) => !a.pay_at_venue) }))
      .catch(() => undefined);
  }, [spaces, spaceId]);
  const freeItems = offered?.space === spaceId ? offered.items : [];
  const free = spaces && spaceId ? freeId : "";
  const image = uploads.results[0]?.url ?? kept;
  const [code, setCode] = useState(voucher?.code ?? "");
  // Hasil pengecekan hanya berlaku untuk kode yang ditanyakan.
  const [checked, setChecked] = useState<{ code: string; available: boolean } | null>(null);
  const status = checked && checked.code === code.trim().toUpperCase() ? checked : null;

  /** Tanpa kode, server membuatkan yang belum dipakai. */
  function checkCode(value: string) {
    api<{ code: string; available: boolean }>(`${path}/code?code=${encodeURIComponent(value)}`)
      .then((res) => {
        setChecked(res);
        if (!value) setCode(res.code);
      })
      .catch(() => setChecked(null)); // Saat disimpan backend tetap menolak kode kembar.
  }

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = new FormData(e.currentTarget);
    const text = (name: string) => String(form.get(name) ?? "").trim();
    const number = (name: string) => (text(name) ? Number(text(name)) : null);
    void run(async () => {
      await api(voucher ? `${path}/${voucher.id}` : path, {
        method: voucher ? "PATCH" : "POST",
        body: {
          code: code.trim().toUpperCase(),
          name: text("name"),
          discount_percent: number("discount_percent") ?? 0,
          free_addon_id: free || null,
          max_discount_amount: number("max_discount_amount"),
          min_transaction: number("min_transaction") ?? 0,
          usage_limit: number("usage_limit"),
          currency,
          space_id: spaceId || null,
          starts_at: fromInput(text("starts_at")),
          ends_at: fromInput(text("ends_at")),
          is_active: form.has("is_active"),
          is_public: form.has("is_public"),
          description: text("description"),
          terms: text("terms"),
          image_url: image,
          windows: form.getAll("window_days").map((days, i) => ({
            days: String(days).split(",").filter(Boolean).map(Number),
            from: String(form.getAll("window_from")[i]),
            to: String(form.getAll("window_to")[i]),
          })),
          min_hours: number("min_hours") ?? 0,
          room_ids: form.getAll("room_ids"),
        },
      });
      return "";
    });
  }

  return (
    <Modal title={t(voucher ? "vouchers.editTitle" : "vouchers.add")} onClose={onClose} wide>
      <form
        onSubmit={submit}
        className="grid gap-4 lg:grid-cols-[minmax(0,1.3fr)_minmax(0,1fr)_minmax(0,1fr)] lg:gap-x-6 lg:gap-y-3 lg:[&_.field]:gap-1 lg:[&_.glass-input]:px-3 lg:[&_.glass-input]:py-2"
      >
        <p className={`rounded-2xl p-4 lg:col-span-2 lg:row-start-2 lg:self-end lg:py-2 ${spaces ? "bg-amber-500/15 text-amber-900 dark:text-amber-200" : "bg-zinc-900/[0.05] dark:bg-white/10"}`}>
          {t(spaces ? "vouchers.ownerNote" : "vouchers.adminNote")}
        </p>
        <div className="grid content-start gap-4 sm:grid-cols-2 lg:gap-3">
        <div className="grid content-start gap-1 sm:col-span-2">
          <div className="flex items-end gap-2">
            <label className="field min-w-0 flex-1">
              {t("vouchers.code")}
              <input
                name="code"
                value={code}
                onChange={(e) => setCode(e.target.value)}
                onBlur={() => {
                  const value = code.trim().toUpperCase();
                  if (value.length >= 3 && value !== voucher?.code) checkCode(value);
                }}
                required
                minLength={3}
                maxLength={32}
                pattern="[A-Za-z0-9_\-]+"
                title={t("vouchers.codeHint")}
                dir="ltr"
                autoComplete="off"
                spellCheck={false}
                aria-invalid={status?.available === false}
                className="glass-input uppercase"
              />
            </label>
            <button type="button" className="btn-quiet min-h-11 shrink-0 gap-2 px-4" onClick={() => checkCode("")}>
              <Sparkles className="size-5" strokeWidth={1.5} aria-hidden />
              {t("vouchers.generate")}
            </button>
          </div>
          <p role="status" className={`text-sm ${!status ? "text-zinc-600 dark:text-zinc-300" : status.available ? "font-semibold text-emerald-800 dark:text-emerald-300" : "font-semibold text-rose-700 dark:text-rose-300"}`}>
            {t(!status ? "vouchers.codeHint" : status.available ? "vouchers.codeFree" : "vouchers.codeTaken")}
          </p>
        </div>
        <label className="field sm:col-span-2">
          {t("vouchers.name")}
          <input name="name" defaultValue={voucher?.name} required maxLength={120} dir="auto" className="glass-input" />
        </label>
        <label className="field">
          {t("vouchers.percent")}
          <input name="discount_percent" type="number" defaultValue={voucher?.discount_percent} required={!free} min={free ? 0 : 0.01} max={100} step={0.01} className="glass-input" />
        </label>
        {spaces && (
          <label className="field">
            {t("vouchers.space")}
            <select value={spaceId} onChange={(e) => setSpaceId(e.target.value)} className="glass-input">
              <option value="">{t("vouchers.allSpaces")}</option>
              {spaces.map((s) => (
                <option key={s.id} value={s.id}>
                  {s.title}
                </option>
              ))}
            </select>
          </label>
        )}
        {freeItems.length > 0 && (
          <label className="field">
            {t("addons.freeLabel")}
            <select value={freeId} onChange={(e) => setFreeId(e.target.value)} className="glass-input">
              <option value="">{t("addons.noFree")}</option>
              {freeItems.map((a) => (
                <option key={a.id} value={a.id}>
                  {a.name}
                </option>
              ))}
            </select>
          </label>
        )}
        {region.countries.length > 1 && (
          <label className="field">
            {t("vouchers.currency")}
            <select value={currency} disabled={!!fixed} onChange={(e) => setPicked(e.target.value as Currency)} className="glass-input">
              {region.countries.map((c) => (
                <option key={c.code}>{c.currency}</option>
              ))}
            </select>
          </label>
        )}
        <label className="field">
          {t("vouchers.max", { symbol: SYMBOL[currency] })}
          <input name="max_discount_amount" type="number" placeholder={t("vouchers.unlimited")} defaultValue={voucher?.max_discount_amount ?? ""} min={1} className="glass-input" />
        </label>
        <label className="field">
          {t("vouchers.min", { symbol: SYMBOL[currency] })}
          <input name="min_transaction" type="number" placeholder={t("vouchers.unlimited")} defaultValue={voucher?.min_transaction || ""} min={0} className="glass-input" />
        </label>
        <label className="field min-w-0 lg:col-span-2 xl:col-span-1">
          {t("vouchers.startsAt")}
          <input name="starts_at" type="datetime-local" defaultValue={toInput(voucher?.starts_at)} className="glass-input" />
        </label>
        <label className="field min-w-0 lg:col-span-2 xl:col-span-1">
          {t("vouchers.endsAt")}
          <input name="ends_at" type="datetime-local" defaultValue={toInput(voucher?.ends_at)} className="glass-input" />
        </label>
        <p className="text-sm text-zinc-600 sm:col-span-2 dark:text-zinc-300">{t("vouchers.timeHint")}</p>
        </div>
        <VoucherRuleFields voucher={voucher} rooms={spaces?.find((s) => s.id === spaceId)?.rooms ?? []}>
        <label className="field">
          {t("vouchers.quota")}
          <input name="usage_limit" type="number" placeholder={t("vouchers.unlimited")} defaultValue={voucher?.usage_limit ?? ""} min={1} max={2_000_000_000} className="glass-input" />
        </label>
        </VoucherRuleFields>
        <div className="grid content-start gap-4 border-t border-zinc-900/10 pt-4 lg:gap-3 lg:border-t-0 lg:border-s lg:ps-6 lg:pt-0 dark:border-white/10">
          <Check name="is_active" label={t("vouchers.activate")} on={voucher?.is_active ?? true} />
        <fieldset className="grid content-start gap-4 lg:gap-3">
          <legend className="pe-2 font-semibold">{t("vouchers.promoTitle")}</legend>
          <Check name="is_public" label={t("vouchers.isPublic")} on={voucher?.is_public ?? false} />
          <p className="text-sm text-zinc-600 dark:text-zinc-300">{t(spaces ? "vouchers.publicHint" : "vouchers.publicAdminHint")}</p>
          {image && (
            <div className="grid gap-2">
              <img src={image} alt="" className="aspect-[3/1] w-full rounded-2xl object-cover lg:aspect-auto lg:h-20" />
              <button
                type="button"
                className="btn-quiet w-fit px-4"
                onClick={() => {
                  uploads.clear();
                  setKept("");
                }}
              >
                {t("vouchers.removeImage")}
              </button>
            </div>
          )}
          <MediaPicker label={t("vouchers.image")} hint={t("vouchers.imageHint")} accept="image/jpeg,image/png,image/webp" uploads={uploads} />
          <label className="field">
            {t("vouchers.description")}
            <textarea name="description" defaultValue={voucher?.description} maxLength={1000} rows={2} dir="auto" className="glass-input" />
          </label>
          <label className="field">
            {t("vouchers.terms")}
            <textarea name="terms" defaultValue={voucher?.terms} maxLength={1000} rows={2} dir="auto" className="glass-input" />
          </label>
        </fieldset>
        </div>
        <div className="grid gap-3 lg:col-start-3 lg:row-start-2 lg:self-end">
          <FormError error={error} />
          <div className="flex flex-wrap justify-end gap-2">
            <button type="button" className="btn-quiet px-6 py-3" onClick={onClose}>
              {t("common.cancel")}
            </button>
            <button className="btn" disabled={busy || uploads.busy}>
              {t("common.save")}
            </button>
          </div>
        </div>
      </form>
    </Modal>
  );
}
