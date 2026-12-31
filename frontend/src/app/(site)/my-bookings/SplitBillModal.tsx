"use client";

import { useState } from "react";
import { useTranslations } from "next-intl";
import { Modal } from "@/components/Modal";
import { useFormat } from "@/lib/format";
import { splitEvenly } from "@/lib/splitBill";
import type { MyBooking } from "@/lib/types";

const MIN_PEOPLE = 2;
const MAX_PEOPLE = 30;

/** Kalkulator patungan. Pembayaran antar teman terjadi di luar aplikasi, jadi tidak ada yang disimpan atau ditagih. */
export function SplitBillModal({ booking: b, onClose }: { booking: MyBooking; onClose: () => void }) {
  const t = useTranslations("split");
  const f = useFormat();
  const money = (n: number) => f.money(n, b.currency);
  const [names, setNames] = useState<string[]>(["", ""]);
  const [amounts, setAmounts] = useState(() => splitEvenly(b.total_price, MIN_PEOPLE));
  const [copied, setCopied] = useState(false);
  const left = b.total_price - amounts.reduce((sum, n) => sum + n, 0);
  const nameOf = (i: number) => names[i]?.trim() || t("person", { number: i + 1 });

  function resize(people: number) {
    if (people < MIN_PEOPLE || people > MAX_PEOPLE) return;
    setNames(Array.from({ length: people }, (_, i) => names[i] ?? ""));
    setAmounts(splitEvenly(b.total_price, people));
    setCopied(false);
  }

  const summary = () =>
    [`${b.space_title}, ${f.localTime(b.start_time, b.timezone)}`, `${t("total")}: ${money(b.total_price)}`, ...amounts.map((n, i) => `${nameOf(i)}: ${money(n)}`)].join("\n");

  async function share() {
    const text = summary();
    if (navigator.share) return navigator.share({ text }).catch(() => undefined);
    await navigator.clipboard.writeText(text);
    setCopied(true);
  }

  return (
    <Modal title={`${t("title")}: ${b.space_title}`} onClose={onClose}>
      <div className="grid gap-3">
        <p className="text-sm">{t("hint")}</p>
        <p className="font-semibold">
          {t("total")}: <bdi>{money(b.total_price)}</bdi>
        </p>
        <div className="flex items-center gap-2">
          <button type="button" className="btn-quiet min-h-11 min-w-11" aria-label={t("fewer")} onClick={() => resize(amounts.length - 1)}>
            −
          </button>
          <span className="flex-1 text-center font-semibold">{t("people", { count: amounts.length })}</span>
          <button type="button" className="btn-quiet min-h-11 min-w-11" aria-label={t("more")} onClick={() => resize(amounts.length + 1)}>
            +
          </button>
        </div>
        <ul className="grid gap-2">
          {amounts.map((amount, i) => (
            <li key={i} className="grid grid-cols-[1fr_9rem] gap-2">
              <input
                aria-label={t("nameOf", { number: i + 1 })}
                placeholder={t("person", { number: i + 1 })}
                value={names[i]}
                maxLength={60}
                onChange={(e) => setNames(names.map((n, j) => (j === i ? e.target.value : n)))}
                className="glass-input min-w-0"
              />
              <input
                type="number"
                min={0}
                aria-label={t("amountOf", { name: nameOf(i) })}
                value={amount}
                onChange={(e) => {
                  setAmounts(amounts.map((n, j) => (j === i ? Math.max(0, Math.floor(Number(e.target.value))) : n)));
                  setCopied(false);
                }}
                className="glass-input min-w-0 tabular-nums"
              />
            </li>
          ))}
        </ul>
        <p role="status" className="text-sm font-semibold">
          {left === 0 ? t("balanced") : left > 0 ? t("left", { amount: money(left) }) : t("over", { amount: money(-left) })}
        </p>
        <div className="flex flex-wrap gap-2">
          <button type="button" className="btn min-h-11" disabled={left !== 0} onClick={() => void share()}>
            {copied ? t("copied") : t("share")}
          </button>
          <button type="button" className="btn-quiet min-h-11" onClick={() => setAmounts(splitEvenly(b.total_price, amounts.length))}>
            {t("even")}
          </button>
        </div>
      </div>
    </Modal>
  );
}
