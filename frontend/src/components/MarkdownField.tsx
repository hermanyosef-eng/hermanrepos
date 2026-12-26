"use client";

import { Bold, Heading2, Italic, Link2, List } from "lucide-react";
import { useRef, type ComponentProps } from "react";
import { useTranslations } from "next-intl";

const TOOLS = [
  { label: "heading", icon: Heading2, before: "## ", after: "", line: true, sample: "sampleHeading" },
  { label: "bold", icon: Bold, before: "**", after: "**", line: false, sample: "sampleBold" },
  { label: "italic", icon: Italic, before: "_", after: "_", line: false, sample: "sampleItalic" },
  { label: "bullets", icon: List, before: "- ", after: "", line: true, sample: "sampleBullets" },
  { label: "link", icon: Link2, before: "[", after: "](https://)", line: false, sample: "sampleLink" },
] as const;

interface Props extends Pick<ComponentProps<"textarea">, "rows" | "maxLength" | "lang" | "dir"> {
  value: string;
  onChange: (value: string) => void;
  label?: string;
}

/** Kolom isi Markdown dengan tombol format. Hanya satu per halaman. */
export function MarkdownField({ value, onChange, label, ...rest }: Props) {
  const t = useTranslations("editor");
  const area = useRef<HTMLTextAreaElement>(null);

  function insert({ before, after, line, sample }: (typeof TOOLS)[number]) {
    const el = area.current;
    if (!el) return;
    const { selectionStart: start, selectionEnd: end } = el;
    const selected = value.slice(start, end) || t(sample);
    // Subjudul dan daftar harus mulai di baris baru.
    const lead = line && start > 0 && value[start - 1] !== "\n" ? "\n\n" : "";
    const body = line ? selected.split("\n").map((l) => before + l).join("\n") : before + selected + after;
    onChange(value.slice(0, start) + lead + body + value.slice(end));
    requestAnimationFrame(() => {
      el.focus();
      const at = start + lead.length + before.length;
      el.setSelectionRange(at, line ? start + lead.length + body.length : at + selected.length);
    });
  }

  return (
    <div className="grid gap-1.5">
      <label htmlFor="isi-markdown" className="field-label">
        {label ?? t("content")}
      </label>
      <div role="group" aria-label={t("format")} className="flex flex-wrap gap-1">
        {TOOLS.map((tool) => (
          <button
            key={tool.label}
            type="button"
            aria-label={t(tool.label)}
            title={t(tool.label)}
            onClick={() => insert(tool)}
            className="grid size-11 place-items-center rounded-full transition-all duration-300 hover:bg-zinc-900/[0.07] active:scale-[0.98] dark:hover:bg-white/10"
          >
            <tool.icon className="size-5" strokeWidth={1.5} aria-hidden />
          </button>
        ))}
      </div>
      <textarea id="isi-markdown" ref={area} value={value} required onChange={(e) => onChange(e.target.value)} {...rest} className="glass-input" />
    </div>
  );
}
