"use client";

import Link from "next/link";
import { useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { ReviewItem } from "@/components/ReviewItem";
import { api } from "@/lib/api";
import type { Review } from "@/lib/types";
import { useReviews } from "@/lib/useReviews";
import { useSubmit } from "@/lib/useSubmit";
import { useOwner } from "../OwnerShell";

export function OwnerReviews() {
  const t = useTranslations("reviews");
  const { reviews, more, error, busy, loadMore, replace } = useReviews("/owner/reviews");
  return (
    <div className="grid max-w-3xl grid-cols-1 gap-4">
      <p className="max-w-prose text-zinc-600 dark:text-zinc-300">{t("ownerNote")}</p>
      <FormError error={error} />
      {!reviews && !error && <p role="status">{t("loading")}</p>}
      {reviews?.length === 0 && <p className="glass-panel p-6 sm:p-8">{t("ownerEmpty")}</p>}
      <ul className="grid grid-cols-1 gap-4 empty:hidden">
        {reviews?.map((r) => (
          <li key={r.id} className="glass-panel p-6 sm:p-8">
            <ReviewItem
              review={r}
              title={
                <Link href={`/spaces/${r.space_slug}`} dir="auto" className="underline underline-offset-4">
                  {r.space_title}
                </Link>
              }
            >
              <ReplyForm review={r} onSaved={replace} />
            </ReviewItem>
          </li>
        ))}
      </ul>
      {more && (
        <button type="button" className="btn-quiet min-h-11 justify-self-start" disabled={busy} onClick={loadMore}>
          {t("more")}
        </button>
      )}
    </div>
  );
}

function ReplyForm({ review: r, onSaved }: { review: Review; onSaved: (review: Review) => void }) {
  const t = useTranslations("reviews");
  const common = useTranslations("common");
  const { toast } = useOwner();
  const [text, setText] = useState<string | null>(null);
  const { error, busy, run } = useSubmit(toast);
  const name = r.reviewer_name || t("someone");

  if (text === null) {
    return (
      <button
        type="button"
        className={`${r.owner_reply ? "btn-quiet" : "btn py-2"} min-h-11 justify-self-start px-5`}
        aria-label={t(r.owner_reply ? "editReplyAria" : "replyAria", { name })}
        onClick={() => setText(r.owner_reply ?? "")}
      >
        {t(r.owner_reply ? "editReply" : "reply")}
      </button>
    );
  }
  return (
    <form
      className="grid grid-cols-1 gap-3"
      onSubmit={(e) => {
        e.preventDefault();
        void run(async () => {
          onSaved(await api<Review>(`/owner/reviews/${r.id}/reply`, { method: "POST", body: { reply: text.trim() } }));
          setText(null);
          return t("replySaved");
        });
      }}
    >
      <label className="field">
        {t("replyLabel", { name })}
        <textarea required autoFocus rows={3} dir="auto" maxLength={1000} value={text} onChange={(e) => setText(e.target.value)} className="glass-input" />
      </label>
      <FormError error={error} />
      <div className="flex flex-wrap gap-3">
        <button className="btn min-h-11 px-5 py-2" disabled={busy || !text.trim()}>
          {t("saveReply")}
        </button>
        <button type="button" className="btn-quiet min-h-11 px-5" onClick={() => setText(null)}>
          {common("cancel")}
        </button>
      </div>
    </form>
  );
}
