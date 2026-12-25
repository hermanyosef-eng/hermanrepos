"use client";

import { ImageOff, Plus } from "lucide-react";
import Link from "next/link";
import { useCallback, useEffect, useState } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { Modal } from "@/components/Modal";
import { api, setSession, toApiError, type ApiError } from "@/lib/api";
import { postHref } from "@/lib/blog";
import { useFormat } from "@/lib/format";
import type { BlogPostSummary } from "@/lib/types";
import { useAdminSession } from "@/lib/useAdminSession";
import { useSubmit } from "@/lib/useSubmit";
import { useAdminToast } from "../AdminShell";

export function BlogAdmin() {
  const session = useAdminSession();
  return session && <Posts token={session.access_token} />;
}

// Kolomnya sama untuk judul tabel dan setiap baris.
const COLUMNS = "min-[90rem]:grid-cols-[7rem_minmax(0,1fr)_9rem_7rem_9rem_12rem]";

function Posts({ token }: { token: string }) {
  const t = useTranslations("editor");
  const common = useTranslations("common");
  const toast = useAdminToast();
  const [posts, setPosts] = useState<BlogPostSummary[] | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [deleting, setDeleting] = useState<BlogPostSummary | null>(null);

  const load = useCallback(async () => {
    try {
      setPosts(await api<BlogPostSummary[]>("/admin/blog/posts", { token }));
      setError(null);
    } catch (err) {
      const apiErr = toApiError(err);
      if (apiErr.status === 401) setSession(null);
      setError(apiErr);
    }
  }, [token]);
  useEffect(() => void load(), [load]);

  return (
    <div className="grid grid-cols-1 gap-5">
      <Link href="/admin/blog/new" className="btn gap-2 justify-self-start ps-5">
        <Plus className="size-5" strokeWidth={1.75} aria-hidden />
        {t("write")}
      </Link>
      <FormError error={error} />
      <section aria-label={t("list")} className="glass-panel px-5 py-2 sm:px-8">
        {posts === null && !error && <p className="py-4">{t("loading")}</p>}
        {posts?.length === 0 && <p className="py-4">{t("empty")}</p>}
        {!!posts?.length && (
          <>
            <div aria-hidden className={`field-label hidden gap-4 pt-4 pb-2 min-[90rem]:grid ${COLUMNS}`}>
              <span />
              <span>{common("title")}</span>
              <span>{common("category")}</span>
              <span>{common("status")}</span>
              <span>{t("date")}</span>
            </div>
            <ul>
              {posts.map((p) => (
                <Row key={p.id} post={p} onDelete={() => setDeleting(p)} />
              ))}
            </ul>
          </>
        )}
      </section>
      {deleting && (
        <DeleteModal
          post={deleting}
          token={token}
          onClose={() => setDeleting(null)}
          onDone={(message) => {
            setDeleting(null);
            toast(message);
            void load();
          }}
        />
      )}
    </div>
  );
}

function Row({ post: p, onDelete }: { post: BlogPostSummary; onDelete: () => void }) {
  const t = useTranslations("editor");
  const common = useTranslations("common");
  const blog = useTranslations("blog");
  const f = useFormat();
  const date = p.status === "PUBLISHED" && p.published_at ? p.published_at : p.updated_at;
  return (
    <li className={`grid grid-cols-[5rem_minmax(0,1fr)] items-center gap-x-4 gap-y-3 border-zinc-900/10 py-4 not-first:border-t sm:grid-cols-[7rem_minmax(0,1fr)] dark:border-white/10 ${COLUMNS}`}>
      <div className="relative aspect-[4/3] self-start overflow-hidden rounded-2xl bg-zinc-900/[0.06] min-[90rem]:self-center dark:bg-white/10">
        {p.cover_url ? (
          <img src={p.cover_url} alt="" loading="lazy" className="absolute inset-0 size-full object-cover" />
        ) : (
          <ImageOff className="absolute inset-0 m-auto size-6 text-zinc-500 dark:text-zinc-400" strokeWidth={1.5} aria-hidden />
        )}
      </div>
      <h2 className="self-start wrap-anywhere min-[90rem]:self-center" dir="auto">
        {p.status === "PUBLISHED" ? (
          <Link href={postHref(p.category, p.slug)} className="underline-offset-4 hover:underline">
            {p.title}
          </Link>
        ) : (
          p.title
        )}
      </h2>
      <div className="col-span-2 flex flex-wrap items-center gap-x-4 gap-y-2 min-[90rem]:contents">
        <span>{blog(`category-${p.category}`)}</span>
        <span className="min-[90rem]:justify-self-start">
          <span className={p.status === "DRAFT" ? "badge" : "badge-success"}>{t(`status${p.status}`)}</span>
        </span>
        <time dateTime={date} className="text-sm text-zinc-500 dark:text-zinc-400">
          {f.mediumDate(date)}
        </time>
      </div>
      <div className="col-span-2 flex gap-2 min-[90rem]:col-span-1 min-[90rem]:justify-end">
        <Link href={`/admin/blog/${p.id}/edit`} className="btn-quiet" aria-label={common("editItem", { name: p.title })}>
          {common("edit")}
        </Link>
        <button type="button" className="btn-quiet text-danger dark:text-danger-soft" aria-label={common("deleteItem", { name: p.title })} onClick={onDelete}>
          {common("delete")}
        </button>
      </div>
    </li>
  );
}

function DeleteModal({ post, token, onClose, onDone }: { post: BlogPostSummary; token: string; onClose: () => void; onDone: (m: string) => void }) {
  const t = useTranslations("editor");
  const common = useTranslations("common");
  const { error, busy, run } = useSubmit(onDone);
  return (
    <Modal title={t("deleteTitle", { title: post.title })} onClose={onClose}>
      <p>{t("deleteNote")}</p>
      <FormError error={error} />
      <div className="flex flex-wrap gap-3">
        <button type="button" autoFocus className="btn-quiet px-6" onClick={onClose}>
          {common("cancel")}
        </button>
        <button
          type="button"
          disabled={busy}
          className="btn-danger"
          onClick={() =>
            void run(async () => {
              const { synced } = await api<{ synced: boolean }>(`/admin/blog/posts/${post.id}`, { method: "DELETE", token });
              return synced ? t("deleted") : `${t("deleted")} ${t("notDeleted")}`;
            })
          }
        >
          {t("deleteAction")}
        </button>
      </div>
    </Modal>
  );
}
