"use client";

import { ArrowLeft, Eye, PenLine } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState, type FormEvent } from "react";
import { useTranslations } from "next-intl";
import { FormError } from "@/components/FormError";
import { MediaPicker } from "@/components/MediaPicker";
import { Modal } from "@/components/Modal";
import { RichTextEditor } from "@/components/RichTextEditor";
import { api, setSession, toApiError, type ApiError } from "@/lib/api";
import { BLOG_CATEGORIES, infoPageOf, slugify } from "@/lib/blog";
import type { BlogCategory, BlogPost, Media } from "@/lib/types";
import { checkMedia } from "@/lib/upload";
import { useAdminSession } from "@/lib/useAdminSession";
import { useSubmit } from "@/lib/useSubmit";
import { useUploads } from "@/lib/useUploads";
import { useAdminToast } from "../AdminShell";

const LIST = "/admin/blog";

/** Halaman tulis (tanpa id) dan edit artikel. */
export function PostEditor({ id }: { id?: string }) {
  const token = useAdminSession()?.access_token;
  const t = useTranslations("editor");
  const [post, setPost] = useState<BlogPost | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  useEffect(() => {
    if (!id || !token) return;
    api<BlogPost>(`/admin/blog/posts/${id}`, { token })
      .then(setPost)
      .catch((err: unknown) => {
        const apiErr = toApiError(err);
        if (apiErr.status === 401) setSession(null);
        setError(apiErr);
      });
  }, [id, token]);

  if (!token) return null;
  if (id && !post) {
    return (
      <div className="mx-auto grid w-full max-w-5xl grid-cols-1 gap-5">
        <Link href={LIST} className="btn-quiet justify-self-start">
          {t("backToList")}
        </Link>
        {error ? <FormError error={error} /> : <p>{t("loadingOne")}</p>}
      </div>
    );
  }
  return <PostForm post={post} token={token} />;
}

function PostForm({ post, token }: { post: BlogPost | null; token: string }) {
  const t = useTranslations("editor");
  const common = useTranslations("common");
  const upload = useTranslations("upload");
  const blog = useTranslations("blog");
  const router = useRouter();
  const toast = useAdminToast();
  const [dirty, setDirty] = useState(false);
  const [leaving, setLeaving] = useState(false);
  const [preview, setPreview] = useState(false);
  const [title, setTitle] = useState(post?.title ?? "");
  const [slug, setSlug] = useState(post?.slug ?? "");
  // Slug mengikuti judul sampai diubah sendiri. Artikel lama tidak ikut berubah supaya link-nya tetap hidup.
  const [autoSlug, setAutoSlug] = useState(!post);
  const [category, setCategory] = useState<BlogCategory>(post?.category ?? "artikel");
  const [content, setContent] = useState(post?.content ?? "");
  const [cover, setCover] = useState(post?.cover_url ?? "");
  const [status, setStatus] = useState<BlogPost["status"]>(post?.status ?? "DRAFT");
  const coverUpload = useUploads<Media>("/provider/media", token, {
    check: (f) => checkMedia(f, "image"),
    onDone: (m) => {
      setCover(m.url);
      setDirty(true);
    },
  });
  const { error, busy, run } = useSubmit((message) => {
    setDirty(false);
    toast(message);
    router.push(LIST);
  });
  const page = infoPageOf(category);

  // Menutup tab atau memuat ulang halaman; tombol kembali memakai Modal di bawah.
  useEffect(() => {
    if (!dirty) return;
    const warn = (e: BeforeUnloadEvent) => e.preventDefault();
    window.addEventListener("beforeunload", warn);
    return () => window.removeEventListener("beforeunload", warn);
  }, [dirty]);

  function submit(e: FormEvent) {
    e.preventDefault();
    void run(async () => {
      const body = { title, slug, category, content, cover_url: cover, status };
      const { synced } = await api<{ synced: boolean }>(post ? `/admin/blog/posts/${post.id}` : "/admin/blog/posts", { method: post ? "PUT" : "POST", token, body });
      const saved = t(status === "PUBLISHED" ? "savedPublished" : "savedDraft");
      return synced ? saved : `${saved} ${t("notSynced")}`;
    });
  }

  return (
    <div className="mx-auto grid w-full max-w-5xl grid-cols-1 gap-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <Link
          href={LIST}
          className="btn-quiet gap-2 ps-3"
          onClick={(e) => {
            if (!dirty) return;
            e.preventDefault();
            setLeaving(true);
          }}
        >
          <ArrowLeft className="size-5 rtl:-scale-x-100" strokeWidth={1.75} aria-hidden />
          {t("backToList")}
        </Link>
        <button type="button" className="btn-quiet gap-2 ps-3" onClick={() => setPreview(!preview)}>
          {preview ? <PenLine className="size-5" strokeWidth={1.75} aria-hidden /> : <Eye className="size-5" strokeWidth={1.75} aria-hidden />}
          {t(preview ? "backToEdit" : "preview")}
        </button>
      </div>
      {preview && <Preview content={content} cover={cover} title={title} token={token} />}
      {/* Disembunyikan, bukan dilepas, supaya riwayat undo dan upload yang berjalan tidak hilang. */}
      <form onSubmit={submit} onChange={() => setDirty(true)} className={`glass-panel grid grid-cols-1 gap-4 p-4 sm:grid-cols-2 sm:p-8 ${preview ? "hidden" : ""}`}>
        <label className="field sm:col-span-2">
          {common("title")}
          <input
            value={title}
            required
            minLength={3}
            maxLength={150}
            dir="auto"
            onChange={(e) => {
              setTitle(e.target.value);
              if (autoSlug) setSlug(slugify(e.target.value));
            }}
            className="glass-input"
          />
        </label>
        <label className="field">
          {t("slug")}
          <input
            value={slug}
            required
            maxLength={100}
            pattern="[a-z0-9]+(-[a-z0-9]+)*"
            dir="ltr"
            title={t("slugHint")}
            onChange={(e) => {
              setSlug(e.target.value);
              setAutoSlug(e.target.value === "");
            }}
            className="glass-input"
          />
        </label>
        <label className="field">
          {common("category")}
          <select value={category} onChange={(e) => setCategory(e.target.value as BlogCategory)} className="glass-input">
            {BLOG_CATEGORIES.map((c) => (
              <option key={c} value={c}>
                {blog(`category-${c}`)}
              </option>
            ))}
          </select>
        </label>
        {page && (
          <p className="text-sm sm:col-span-2">
            {t.rich("pageNote", {
              page,
              link: (text) => (
                <Link href="/admin/pages" className="font-semibold underline underline-offset-4">
                  {text}
                </Link>
              ),
            })}
          </p>
        )}
        <label className="field sm:col-span-2">
          {t("cover")}
          <input value={cover} onChange={(e) => setCover(e.target.value)} dir="ltr" placeholder="https://" className="glass-input" />
        </label>
        <div className="sm:col-span-2">
          <MediaPicker label={t("coverUpload")} hint={t("coverHint")} accept="image/jpeg,image/png,image/webp" uploads={coverUpload} />
        </div>
        <div className="grid grid-cols-1 gap-1.5 sm:col-span-2">
          <p className="field-label">{t("body")}</p>
          <RichTextEditor
            content={post?.content ?? ""}
            token={token}
            onChange={(html) => {
              setContent(html);
              setDirty(true);
            }}
          />
        </div>
        <label className="field">
          {common("status")}
          <select value={status} onChange={(e) => setStatus(e.target.value as BlogPost["status"])} className="glass-input">
            <option value="DRAFT">{t("statusDRAFT")}</option>
            <option value="PUBLISHED">{t("statusPUBLISHED")}</option>
          </select>
        </label>
        <div className="grid gap-4 sm:col-span-2">
          <FormError error={error} />
          <button className="btn justify-self-start" disabled={busy || coverUpload.busy}>
            {coverUpload.busy ? upload("wait") : common("save")}
          </button>
        </div>
      </form>
      {leaving && (
        <Modal title={t("leaveTitle")} onClose={() => setLeaving(false)}>
          <p>{t("leaveNote")}</p>
          <div className="flex flex-wrap gap-3">
            <button type="button" autoFocus className="btn-quiet px-6" onClick={() => setLeaving(false)}>
              {t("backToEdit")}
            </button>
            <button type="button" className="btn-danger" onClick={() => router.push(LIST)}>
              {t("leave")}
            </button>
          </div>
        </Modal>
      )}
    </div>
  );
}

/** Tampilan artikel seperti di halaman publik. HTML-nya sudah disanitasi backend dengan aturan yang sama seperti saat disimpan. */
function Preview({ content, cover, title, token }: { content: string; cover: string; title: string; token: string }) {
  const t = useTranslations("editor");
  const [html, setHtml] = useState<string | null>(null);
  const [failed, setFailed] = useState(false);
  useEffect(() => {
    const ctrl = new AbortController();
    api<{ html: string }>("/admin/blog/preview", { method: "POST", token, body: { content, format: "HTML" }, signal: ctrl.signal })
      .then((res) => setHtml(res.html))
      .catch(() => {
        if (!ctrl.signal.aborted) setFailed(true);
      });
    return () => ctrl.abort();
  }, [content, token]);

  return (
    <article aria-label={t("preview")} className="mx-auto w-full max-w-3xl">
      <h2 className="text-3xl wrap-anywhere md:text-4xl" dir="auto">
        {title || t("previewTitle")}
      </h2>
      {cover && <img src={cover} alt="" className="mt-6 aspect-video w-full rounded-[24px] object-cover" />}
      <div className="glass-panel mt-6 p-6 sm:p-8">
        {failed && <p>{t("previewFailed")}</p>}
        {html !== null && <div dir="auto" className="rich-text" dangerouslySetInnerHTML={{ __html: html }} />}
      </div>
    </article>
  );
}
