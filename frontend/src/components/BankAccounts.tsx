"use client";

import { X } from "lucide-react";
import { useEffect, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import type { Country } from "@/lib/address";
import { api, toApiError, type ApiError } from "@/lib/api";
import type { Bank, BankAccount } from "@/lib/types";
import { useSubmit } from "@/lib/useSubmit";
import { ConfirmModal } from "./ConfirmModal";
import { FormError } from "./FormError";
import { useCountry } from "./RegionConfig";

interface Props {
  /** Negara akun; hanya bank di negara ini yang bisa dihubungkan. */
  country: Country | null;
  accounts: BankAccount[];
  onChanged: () => Promise<void>;
}

/** Rekening penerima payout. Nomor lengkapnya tidak pernah dikirim balik oleh backend. */
export function BankAccounts({ country, accounts, onChanged }: Props) {
  const t = useTranslations("onboarding");
  const [adding, setAdding] = useState(false);
  const [removing, setRemoving] = useState<BankAccount | null>(null);
  const { error, busy, run } = useSubmit(() => setRemoving(null));
  const unlink = (id: string) =>
    void run(async () => {
      await api(`/bank-accounts/${id}`, { method: "DELETE" });
      await onChanged();
      return "";
    });
  return (
    <div className="grid gap-5">
      {accounts.length > 0 && (
        <ul>
          {accounts.map((a) => (
            <li key={a.id} className="flex items-center gap-3 border-zinc-900/10 py-3 not-first:border-t dark:border-white/10">
              <div className="min-w-0 flex-1">
                <p className="font-semibold">
                  {a.bank_name} <bdi dir="ltr">{a.account_number}</bdi>
                </p>
                <p className="text-sm text-zinc-600 dark:text-zinc-300">
                  <bdi>{a.account_holder_name}</bdi>
                </p>
                {!a.is_verified && <p className="text-sm font-semibold text-amber-800 dark:text-amber-300">{t("bankUnverified")}</p>}
                {a.is_primary && accounts.length > 1 && <p className="text-sm font-semibold text-emerald-800 dark:text-emerald-300">{t("primary")}</p>}
              </div>
              <button
                type="button"
                className="grid size-10 shrink-0 place-items-center rounded-full transition-all duration-300 hover:bg-zinc-900/[0.07] active:scale-[0.98] dark:hover:bg-white/10"
                aria-label={t("unlink", { account: `${a.bank_name} ${a.account_number}` })}
                onClick={() => setRemoving(a)}
              >
                <X className="size-5" strokeWidth={1.5} aria-hidden />
              </button>
            </li>
          ))}
        </ul>
      )}
      {removing && (
        <ConfirmModal title={t("unlinkTitle")} confirm={t("unlinkConfirm")} danger busy={busy} error={error} onConfirm={() => unlink(removing.id)} onClose={() => setRemoving(null)}>
          <p className="font-semibold">
            {removing.bank_name} <bdi dir="ltr">{removing.account_number}</bdi>
          </p>
          <p>{t(accounts.length === 1 ? "unlinkLast" : "unlinkNote")}</p>
        </ConfirmModal>
      )}
      {accounts.length === 0 || adding ? (
        <LinkForm
          country={country}
          onLinked={async () => {
            await onChanged();
            setAdding(false);
          }}
        />
      ) : (
        <button type="button" className="btn-quiet justify-self-start px-6" onClick={() => setAdding(true)}>
          {t("addBank")}
        </button>
      )}
    </div>
  );
}

function LinkForm({ country, onLinked }: Pick<Props, "country"> & { onLinked: () => Promise<void> }) {
  const t = useTranslations("onboarding");
  const { code, bank_account } = useCountry(country);
  const [banks, setBanks] = useState<Bank[]>([]);
  const [loadError, setLoadError] = useState<ApiError | null>(null);
  const { error, busy, run } = useSubmit(() => undefined);
  useEffect(() => {
    api<Bank[]>(`/banks?country=${code}`)
      .then(setBanks)
      .catch((err: unknown) => setLoadError(toApiError(err)));
  }, [code]);

  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const body = Object.fromEntries(new FormData(e.currentTarget));
    void run(async () => {
      await api<BankAccount>("/bank-accounts/link", { method: "POST", body });
      await onLinked();
      return "";
    });
  }

  return (
    <form onSubmit={submit} className="grid gap-4 sm:grid-cols-2">
      <label className="field">
        {t("bankName")}
        <select name="bank_code" required defaultValue="" className="glass-input">
          <option value="" disabled>
            {t("pickBank")}
          </option>
          {banks.map((b) => (
            <option key={b.code} value={b.code}>
              {b.name}
            </option>
          ))}
        </select>
      </label>
      <label className="field">
        {t("accountNumber")}
        <input name="account_number" required inputMode="numeric" maxLength={24} autoComplete="off" dir="ltr" className="glass-input rtl:text-end" />
        {code !== "ID" && <span className="field-hint">{t(`accountHint${code}`, { min: bank_account.min_digits, max: bank_account.max_digits })}</span>}
      </label>
      <div className="grid gap-4 sm:col-span-2">
        <FormError error={error ?? loadError} />
        <button className="btn justify-self-start" disabled={busy}>
          {t("linkBank")}
        </button>
      </div>
    </form>
  );
}
