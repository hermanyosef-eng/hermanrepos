"use client";

import { Highlight } from "@tiptap/extension-highlight";
import { Image } from "@tiptap/extension-image";
import { TextAlign } from "@tiptap/extension-text-align";
import { Color, FontFamily, TextStyle } from "@tiptap/extension-text-style";
import { EditorContent, useEditor, useEditorState, type Editor } from "@tiptap/react";
import { StarterKit } from "@tiptap/starter-kit";
import {
  AlignCenter,
  AlignJustify,
  AlignLeft,
  AlignRight,
  Baseline,
  Bold,
  Heading1,
  Heading2,
  Heading3,
  Highlighter,
  ImagePlus,
  Italic,
  Link2,
  List,
  ListOrdered,
  Redo2,
  Strikethrough,
  Underline,
  Undo2,
  type LucideIcon,
} from "lucide-react";
import { useState, type KeyboardEvent, type ReactNode } from "react";
import { useTranslations } from "next-intl";
import type { Media } from "@/lib/types";
import { checkMedia } from "@/lib/upload";
import { useUploads } from "@/lib/useUploads";
import { MediaPicker } from "./MediaPicker";

// Font yang ada di hampir semua perangkat, jadi artikel tidak perlu mengunduh font tambahan. Nama font tidak diterjemahkan.
const FONTS = [
  { label: "Arial", value: "Arial, sans-serif" },
  { label: "Verdana", value: "Verdana, sans-serif" },
  { label: "Trebuchet MS", value: "Trebuchet MS, sans-serif" },
  { label: "Georgia", value: "Georgia, serif" },
  { label: "Times New Roman", value: "Times New Roman, serif" },
  { label: "Courier New", value: "Courier New, monospace" },
];

// Warna teks berada di tengah, supaya terbaca di light mode dan dark mode. Stabilo selalu memakai teks gelap (lihat rich-text).
const COLORS = {
  text: [
    { name: "red", value: "#ea3355" },
    { name: "orange", value: "#d9620b" },
    { name: "green", value: "#059669" },
    { name: "blue", value: "#3b82f6" },
    { name: "violet", value: "#8b5cf6" },
    { name: "gray", value: "#71717a" },
  ],
  highlight: [
    { name: "yellow", value: "#fde68a" },
    { name: "red", value: "#fecdd3" },
    { name: "orange", value: "#fed7aa" },
    { name: "green", value: "#a7f3d0" },
    { name: "blue", value: "#bae6fd" },
    { name: "violet", value: "#ddd6fe" },
  ],
} as const;

const ALIGNMENTS = [
  { value: "left", label: "alignLeft", icon: AlignLeft },
  { value: "center", label: "alignCenter", icon: AlignCenter },
  { value: "right", label: "alignRight", icon: AlignRight },
  { value: "justify", label: "alignJustify", icon: AlignJustify },
] as const;

const HEADINGS = [
  { level: 1, icon: Heading1 },
  { level: 2, icon: Heading2 },
  { level: 3, icon: Heading3 },
] as const;

type Panel = "text" | "highlight" | "link" | "image";

interface Props {
  /** HTML awal. Setelah itu editor menyimpan isinya sendiri dan melaporkan perubahannya. */
  content: string;
  onChange: (html: string) => void;
  token: string;
}

/** Editor artikel WYSIWYG. Hasilnya HTML, yang disanitasi backend saat disimpan. */
export function RichTextEditor({ content, onChange, token }: Props) {
  const t = useTranslations("editor");
  const editor = useEditor({
    immediatelyRender: false, // Halamannya juga dirender di server.
    extensions: [
      // StarterKit sudah memuat Underline, Strike, Link, dan daftar.
      StarterKit.configure({
        heading: { levels: [1, 2, 3, 4] },
        link: { openOnClick: false, defaultProtocol: "https", HTMLAttributes: { target: null, rel: null } },
      }),
      TextStyle,
      Color,
      FontFamily,
      Highlight.configure({ multicolor: true }),
      TextAlign.configure({ types: ["heading", "paragraph"] }),
      Image,
    ],
    content,
    editorProps: { attributes: { class: "rich-text min-h-[24rem] px-5 py-6 outline-none sm:px-8", role: "textbox", "aria-multiline": "true", "aria-label": t("body"), dir: "auto" } },
    onUpdate: ({ editor: e }) => onChange(e.getHTML()),
  });
  return (
    <div className="rounded-[24px] bg-black/[0.03] ring-brand focus-within:ring-2 dark:bg-white/[0.05]">
      {editor ? <Toolbar editor={editor} token={token} /> : <div className="h-15" />}
      <EditorContent editor={editor} />
    </div>
  );
}

function Toolbar({ editor, token }: { editor: Editor; token: string }) {
  const t = useTranslations("editor");
  const [panel, setPanel] = useState<Panel | null>(null);
  const state = useEditorState({
    editor,
    selector: ({ editor: e }) => ({
      bold: e.isActive("bold"),
      italic: e.isActive("italic"),
      underline: e.isActive("underline"),
      strike: e.isActive("strike"),
      bullets: e.isActive("bulletList"),
      numbered: e.isActive("orderedList"),
      link: e.isActive("link"),
      heading: HEADINGS.find((h) => e.isActive("heading", { level: h.level }))?.level,
      align: ALIGNMENTS.find((a) => e.isActive({ textAlign: a.value }))?.value,
      font: (e.getAttributes("textStyle").fontFamily as string | undefined) ?? "",
      color: (e.getAttributes("textStyle").color as string | undefined) ?? "",
      highlight: (e.getAttributes("highlight").color as string | undefined) ?? "",
      canUndo: e.can().undo(),
      canRedo: e.can().redo(),
    }),
  });
  const run = () => editor.chain().focus();
  const toggle = (next: Panel) => setPanel((open) => (open === next ? null : next));
  const opens = (name: Panel) => ({ expanded: panel === name, onClick: () => toggle(name) });

  return (
    <div className="glass-panel sticky top-21 z-20 rounded-[24px] bg-white/90 p-2 sm:top-24 dark:bg-zinc-900/90">
      <div role="toolbar" aria-label={t("format")} className="flex flex-wrap items-center gap-1">
        <Tool label={t("undo")} icon={Undo2} disabled={!state.canUndo} onClick={() => run().undo().run()} flip />
        <Tool label={t("redo")} icon={Redo2} disabled={!state.canRedo} onClick={() => run().redo().run()} flip />
        <Divider />
        {HEADINGS.map(({ level, icon }) => (
          <Tool key={level} label={t("headingLevel", { level })} icon={icon} pressed={state.heading === level} onClick={() => run().toggleHeading({ level }).run()} />
        ))}
        <select
          aria-label={t("font")}
          value={state.font}
          onChange={(e) => (e.target.value ? run().setFontFamily(e.target.value).run() : run().unsetFontFamily().run())}
          className="glass-input h-11 w-auto max-w-44 py-0"
        >
          <option value="">{t("fontDefault")}</option>
          {FONTS.map((f) => (
            <option key={f.value} value={f.value} style={{ fontFamily: f.value }}>
              {f.label}
            </option>
          ))}
          {/* Font dari artikel yang ditempel tetap terbaca namanya. */}
          {state.font && !FONTS.some((f) => f.value === state.font) && <option value={state.font}>{state.font}</option>}
        </select>
        <Divider />
        <Tool label={t("bold")} icon={Bold} pressed={state.bold} onClick={() => run().toggleBold().run()} />
        <Tool label={t("italic")} icon={Italic} pressed={state.italic} onClick={() => run().toggleItalic().run()} />
        <Tool label={t("underline")} icon={Underline} pressed={state.underline} onClick={() => run().toggleUnderline().run()} />
        <Tool label={t("strike")} icon={Strikethrough} pressed={state.strike} onClick={() => run().toggleStrike().run()} />
        <Tool label={t("textColor")} icon={Baseline} swatch={state.color} {...opens("text")} />
        <Tool label={t("highlight")} icon={Highlighter} swatch={state.highlight} {...opens("highlight")} />
        <Divider />
        <Tool label={t("bullets")} icon={List} pressed={state.bullets} onClick={() => run().toggleBulletList().run()} />
        <Tool label={t("numbered")} icon={ListOrdered} pressed={state.numbered} onClick={() => run().toggleOrderedList().run()} />
        {ALIGNMENTS.map(({ value, label, icon }) => (
          <Tool
            key={value}
            label={t(label)}
            icon={icon}
            pressed={state.align === value}
            onClick={() => (state.align === value ? run().unsetTextAlign().run() : run().setTextAlign(value).run())}
          />
        ))}
        <Divider />
        <Tool label={t("link")} icon={Link2} pressed={state.link} {...opens("link")} />
        <Tool label={t("image")} icon={ImagePlus} {...opens("image")} />
      </div>
      {panel === "text" && (
        <Swatches
          label={t("textColor")}
          colors={COLORS.text}
          value={state.color}
          onPick={(c) => run().setColor(c).run()}
          onClear={() => run().unsetColor().run()}
        />
      )}
      {panel === "highlight" && (
        <Swatches
          label={t("highlight")}
          colors={COLORS.highlight}
          value={state.highlight}
          onPick={(color) => run().setHighlight({ color }).run()}
          onClear={() => run().unsetHighlight().run()}
        />
      )}
      {panel === "link" && <LinkPanel editor={editor} onDone={() => setPanel(null)} />}
      {panel === "image" && <ImagePanel editor={editor} token={token} onDone={() => setPanel(null)} />}
    </div>
  );
}

const Divider = () => <span aria-hidden className="mx-1 hidden h-6 w-px bg-zinc-900/10 sm:block dark:bg-white/15" />;

interface ToolProps {
  label: string;
  icon: LucideIcon;
  onClick: () => void;
  pressed?: boolean;
  expanded?: boolean;
  disabled?: boolean;
  /** Garis warna di bawah ikon, menunjukkan warna di posisi kursor. */
  swatch?: string;
  flip?: boolean;
}

function Tool({ label, icon: Icon, onClick, pressed, expanded, disabled, swatch, flip }: ToolProps) {
  return (
    <button
      type="button"
      aria-label={label}
      title={label}
      aria-pressed={pressed}
      aria-expanded={expanded}
      disabled={disabled}
      // Tanpa ini, menekan tombol memindahkan fokus dan pilihan teks hilang di Safari.
      onMouseDown={(e) => e.preventDefault()}
      onClick={onClick}
      className="relative grid size-11 place-items-center rounded-full transition-all duration-300 hover:bg-zinc-900/[0.07] active:scale-[0.98] disabled:opacity-40 aria-expanded:bg-zinc-900/10 aria-pressed:bg-brand aria-pressed:text-on-brand dark:hover:bg-white/10 dark:aria-expanded:bg-white/15 dark:aria-pressed:bg-brand"
    >
      <Icon className={`size-5 ${flip ? "rtl:-scale-x-100" : ""}`} strokeWidth={1.75} aria-hidden />
      {swatch && <span aria-hidden className="absolute bottom-1.5 h-1 w-5 rounded-full" style={{ backgroundColor: swatch }} />}
    </button>
  );
}

const PANEL = "mt-2 border-t border-zinc-900/10 p-2 pt-3 dark:border-white/10";

interface SwatchesProps {
  label: string;
  colors: readonly { name: "red" | "orange" | "yellow" | "green" | "blue" | "violet" | "gray"; value: string }[];
  value: string;
  onPick: (color: string) => void;
  onClear: () => void;
}

function Swatches({ label, colors, value, onPick, onClear }: SwatchesProps) {
  const t = useTranslations("editor");
  return (
    <div role="group" aria-label={label} className={`${PANEL} flex flex-wrap items-center gap-2`}>
      {colors.map((c) => (
        <button
          key={c.name}
          type="button"
          aria-label={t(`color-${c.name}`)}
          title={t(`color-${c.name}`)}
          aria-pressed={value.toLowerCase() === c.value}
          onMouseDown={(e) => e.preventDefault()}
          onClick={() => onPick(c.value)}
          className="size-10 rounded-full ring-brand ring-offset-2 ring-offset-white transition-all duration-300 active:scale-[0.98] aria-pressed:ring-2 dark:ring-offset-zinc-900"
          style={{ backgroundColor: c.value }}
        />
      ))}
      <label className="flex min-h-10 items-center gap-2 px-2 text-sm font-semibold">
        <input
          type="color"
          value={/^#[0-9a-f]{6}$/i.test(value) ? value : colors[0].value}
          onChange={(e) => onPick(e.target.value)}
          className="size-10 cursor-pointer rounded-full border-0 bg-transparent p-0"
        />
        {t("customColor")}
      </label>
      <button type="button" className="btn-quiet" disabled={!value} onMouseDown={(e) => e.preventDefault()} onClick={onClear}>
        {t("clearColor")}
      </button>
    </div>
  );
}

/** Panel ini ada di dalam formulir artikel, jadi Enter harus menjalankan aksinya sendiri, bukan menyimpan artikel. */
function PanelForm({ onSubmit, children }: { onSubmit: () => void; children: ReactNode }) {
  function key(e: KeyboardEvent) {
    if (e.key !== "Enter" || !(e.target instanceof HTMLInputElement)) return;
    e.preventDefault();
    onSubmit();
  }
  return (
    <div className={`${PANEL} grid gap-3`} onKeyDown={key}>
      {children}
    </div>
  );
}

/** Alamat tanpa skema dianggap https. Path di situs ini, email, dan nomor telepon dibiarkan. */
export const toHref = (raw: string) => {
  const url = raw.trim();
  return !url || /^(https?:|mailto:|tel:|\/|#)/i.test(url) ? url : `https://${url}`;
};

function LinkPanel({ editor, onDone }: { editor: Editor; onDone: () => void }) {
  const t = useTranslations("editor");
  const [url, setUrl] = useState((editor.getAttributes("link").href as string | undefined) ?? "");
  function apply() {
    const href = toHref(url);
    if (!href) return;
    const chain = editor.chain().focus();
    if (editor.state.selection.empty && !editor.isActive("link")) {
      chain.insertContent({ type: "text", text: url.trim(), marks: [{ type: "link", attrs: { href } }] }).run();
    } else {
      chain.extendMarkRange("link").setLink({ href }).run();
    }
    onDone();
  }
  return (
    <PanelForm onSubmit={apply}>
      <label className="field">
        {t("linkUrl")}
        <input value={url} autoFocus dir="ltr" placeholder="https://" onChange={(e) => setUrl(e.target.value)} className="glass-input" />
      </label>
      <div className="flex flex-wrap gap-2">
        <button type="button" className="btn-quiet" disabled={!url.trim()} onClick={apply}>
          {t("applyLink")}
        </button>
        {editor.isActive("link") && (
          <button
            type="button"
            className="btn-quiet"
            onClick={() => {
              editor.chain().focus().extendMarkRange("link").unsetLink().run();
              onDone();
            }}
          >
            {t("removeLink")}
          </button>
        )}
      </div>
    </PanelForm>
  );
}

function ImagePanel({ editor, token, onDone }: { editor: Editor; token: string; onDone: () => void }) {
  const t = useTranslations("editor");
  const [src, setSrc] = useState("");
  const [alt, setAlt] = useState("");
  const uploads = useUploads<Media>("/provider/media", token, { check: (f) => checkMedia(f, "image"), onDone: (m) => setSrc(m.url) });
  function insert() {
    if (!src.trim()) return;
    editor.chain().focus().setImage({ src: src.trim(), alt: alt.trim() }).run();
    onDone();
  }
  return (
    <PanelForm onSubmit={insert}>
      <MediaPicker label={t("imageUpload")} hint={t("imageHint")} accept="image/jpeg,image/png,image/webp" uploads={uploads} />
      <div className="grid gap-3 sm:grid-cols-2">
        <label className="field">
          {t("imageUrl")}
          <input value={src} dir="ltr" placeholder="https://" onChange={(e) => setSrc(e.target.value)} className="glass-input" />
        </label>
        <label className="field">
          {t("imageAlt")}
          <input value={alt} maxLength={200} onChange={(e) => setAlt(e.target.value)} className="glass-input" />
        </label>
      </div>
      <button type="button" className="btn-quiet justify-self-start" disabled={!src.trim() || uploads.busy} onClick={insert}>
        {t("insertImage")}
      </button>
    </PanelForm>
  );
}
