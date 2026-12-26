-- Pertanyaan di /info/faqs, dikelola di /admin/pages. Seluruh blok ini hanya berjalan sekali, saat tabelnya belum ada,
-- supaya pertanyaan yang dihapus admin tidak muncul lagi. Baris 'faqs' di site_pages dibiarkan sebagai arsip.
DO $$
BEGIN
    IF to_regclass('faq_items') IS NOT NULL THEN
        RETURN;
    END IF;

    CREATE TABLE faq_items (
        id            uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
        locale        varchar(8)  NOT NULL DEFAULT 'id',
        category      varchar(64) NOT NULL DEFAULT 'General',
        question      text        NOT NULL,
        answer        text        NOT NULL, -- Markdown
        image_url     text,
        display_order int         NOT NULL DEFAULT 0,
        is_active     boolean     NOT NULL DEFAULT true,
        updated_by    uuid,                 -- user di auth_db, jadi tanpa foreign key; NULL berarti masih isi bawaan
        created_at    timestamptz NOT NULL DEFAULT now(),
        updated_at    timestamptz NOT NULL DEFAULT now()
    );
    CREATE INDEX faq_items_locale_idx ON faq_items (locale, display_order, created_at);

    -- Setiap "## Judul" di FAQ lama menjadi satu pertanyaan. Kalimat pembuka hanya dibawa kalau ditulis admin.
    -- Judul tanpa isi disimpan nonaktif, supaya admin bisa melengkapinya.
    INSERT INTO faq_items (locale, category, question, answer, display_order, is_active, updated_by, updated_at)
    SELECT p.locale,
        CASE WHEN p.updated_by IS NULL
            THEN COALESCE((ARRAY['Payment', 'Booking', 'Booking', 'Cancellation & Refund', 'Booking', 'Space Owner', 'Space Owner', 'Account & KYC'])[s.n - 1], 'General')
            ELSE 'General' END,
        x.question, x.answer, row_number() OVER (PARTITION BY p.locale ORDER BY s.n) - 1, x.answer <> '', p.updated_by, p.updated_at
    FROM site_pages p
    CROSS JOIN LATERAL regexp_split_to_table(E'\n' || replace(p.content, E'\r', ''), E'\n##[ \t]+') WITH ORDINALITY AS s (part, n)
    CROSS JOIN LATERAL (SELECT
        CASE WHEN s.n = 1 THEN p.title ELSE btrim(split_part(s.part, E'\n', 1), E' \t#') END AS question,
        btrim(CASE WHEN s.n = 1 THEN s.part ELSE substr(s.part, length(split_part(s.part, E'\n', 1)) + 1) END, E' \t\n') AS answer) x
    WHERE p.slug = 'faqs' AND x.question <> '' AND (s.n > 1 OR (p.updated_by IS NOT NULL AND x.answer <> ''));
END
$$;
