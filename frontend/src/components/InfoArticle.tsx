interface Props {
  title: string;
  /** HTML yang sudah aman: dirender backend dari Markdown, atau disanitasi di lib/wordpress. */
  html: string;
  lang?: string;
  /** Preview memakai h2 karena halaman admin sudah punya h1. */
  heading?: "h1" | "h2";
}

/** Isi halaman /info. Dipakai juga oleh preview di /admin/pages supaya tampilannya sama. */
export function InfoArticle({ title, html, lang, heading: Heading = "h1" }: Props) {
  return (
    <div lang={lang}>
      <Heading dir="auto" className="text-3xl wrap-anywhere md:text-4xl">
        {title}
      </Heading>
      <div className="glass-panel mt-6 p-6 sm:p-8">
        <div dir="auto" className="rich-text" dangerouslySetInnerHTML={{ __html: html }} />
      </div>
    </div>
  );
}
