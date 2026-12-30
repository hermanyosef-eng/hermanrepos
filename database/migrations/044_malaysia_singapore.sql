-- Malaysia dan Singapura: perlebar daftar di CHECK yang sudah ada. Aman diulang.
DO $$
DECLARE
    c record;
    def text;
BEGIN
    FOR c IN SELECT conrelid::regclass AS tbl, conname, pg_get_constraintdef(oid) AS def FROM pg_constraint
             WHERE contype = 'c' AND connamespace = current_schema()::regnamespace LOOP
        def := c.def;
        IF def LIKE '%''JPY''%' AND def NOT LIKE '%''SGD''%' THEN
            def := regexp_replace(def, ', ''JPY''::(text|character varying)', ', ''JPY''::\1, ''MYR''::\1, ''SGD''::\1');
        END IF;
        IF def LIKE '%''JP''%' AND def NOT LIKE '%''SG''%' THEN
            def := regexp_replace(def, ', ''JP''::(text|character varying)', ', ''JP''::\1, ''MY''::\1, ''SG''::\1');
        END IF;
        IF def LIKE '%''RESIDENCE_CARD''%' AND def NOT LIKE '%''MYKAD''%' THEN
            def := regexp_replace(def, ', ''RESIDENCE_CARD''::(text|character varying)', ', ''RESIDENCE_CARD''::\1, ''MYKAD''::\1, ''NRIC''::\1');
        END IF;
        IF def <> c.def THEN
            EXECUTE format('ALTER TABLE %s DROP CONSTRAINT %I, ADD CONSTRAINT %I %s', c.tbl, c.conname, c.conname, def);
        END IF;
    END LOOP;
END $$;

INSERT INTO banks (code, name, country) VALUES
    ('MY_AFFIN', 'Affin Bank', 'MY'), ('MY_ALLIANCE', 'Alliance Bank', 'MY'), ('MY_AMBANK', 'AmBank', 'MY'),
    ('MY_BANKISLAM', 'Bank Islam', 'MY'), ('MY_BANKRAKYAT', 'Bank Rakyat', 'MY'), ('MY_BSN', 'Bank Simpanan Nasional', 'MY'),
    ('MY_CIMB', 'CIMB Bank', 'MY'), ('MY_HLB', 'Hong Leong Bank', 'MY'), ('MY_HSBC', 'HSBC Malaysia', 'MY'), ('MY_MAYBANK', 'Maybank', 'MY'),
    ('MY_PUBLIC', 'Public Bank', 'MY'), ('MY_RHB', 'RHB Bank', 'MY'), ('MY_UOB', 'UOB Malaysia', 'MY'),
    ('SG_CIMB', 'CIMB Singapore', 'SG'), ('SG_CITI', 'Citibank Singapore', 'SG'), ('SG_DBS', 'DBS / POSB', 'SG'), ('SG_HSBC', 'HSBC Singapore', 'SG'),
    ('SG_MAYBANK', 'Maybank Singapore', 'SG'), ('SG_OCBC', 'OCBC Bank', 'SG'), ('SG_SC', 'Standard Chartered Singapore', 'SG'), ('SG_UOB', 'UOB', 'SG')
ON CONFLICT (code) DO NOTHING;

INSERT INTO commission_tiers (currency, min_monthly_revenue, max_monthly_revenue, commission_rate)
SELECT v.* FROM (VALUES
    ('MYR', 0::bigint, 3000::bigint, 25.00), ('MYR', 3000, 15000, 20.00), ('MYR', 15000, 30000, 15.00), ('MYR', 30000, NULL, 10.00),
    ('SGD', 0, 1000, 25.00), ('SGD', 1000, 5000, 20.00), ('SGD', 5000, 10000, 15.00), ('SGD', 10000, NULL, 10.00)
) AS v (currency, min_monthly_revenue, max_monthly_revenue, commission_rate)
WHERE NOT EXISTS (SELECT 1 FROM commission_tiers t WHERE t.currency = v.currency);
