BEGIN;

-- Artikel yang sudah ada ditulis dalam Markdown. Yang baru dan yang disimpan ulang berisi HTML dari editor.
ALTER TABLE blog_posts ADD COLUMN content_format text NOT NULL DEFAULT 'MARKDOWN' CHECK (content_format IN ('MARKDOWN', 'HTML'));

-- Help pernah menjadi halaman sendiri. Isinya dipindah ke bawah FAQ; hasil edit admin ikut terbawa utuh dengan judulnya.
UPDATE site_pages h SET slug = 'faqs' WHERE slug = 'help'
    AND NOT EXISTS (SELECT 1 FROM site_pages f WHERE f.slug = 'faqs' AND f.locale = h.locale);
UPDATE site_pages f SET
    content = f.content || E'\n\n' || CASE WHEN h.updated_by IS NULL THEN substr(h.content, greatest(strpos(h.content, '## '), 1))
                                         ELSE '## ' || h.title || E'\n\n' || h.content END,
    title = CASE WHEN f.updated_by IS NOT NULL THEN f.title ELSE CASE f.locale
        WHEN 'ja' THEN 'よくある質問とヘルプ'
        WHEN 'zh' THEN '常见问题与帮助'
        WHEN 'fr' THEN 'FAQ et aide'
        WHEN 'de' THEN 'FAQ & Hilfe'
        WHEN 'ar' THEN 'الأسئلة الشائعة والمساعدة'
        ELSE 'FAQ & Help' END END,
    updated_at = greatest(f.updated_at, h.updated_at),
    updated_by = COALESCE(f.updated_by, h.updated_by)
FROM site_pages h WHERE f.slug = 'faqs' AND h.slug = 'help' AND h.locale = f.locale;
DELETE FROM site_pages WHERE slug = 'help';
ALTER TABLE site_pages DROP CONSTRAINT IF EXISTS site_pages_slug_check;
ALTER TABLE site_pages ADD CONSTRAINT site_pages_slug_check CHECK (slug IN ('faqs', 'about-us', 'privacy'));

COMMIT;
