BEGIN;

-- Bank per negara, supaya satu codebase bisa dipakai di Indonesia, Australia, dan Jepang.
-- Kode bank di luar Indonesia diawali kode negaranya, karena beberapa bank (ANZ, MUFG, Mizuho) ada di lebih dari satu negara.
ALTER TABLE banks ADD COLUMN IF NOT EXISTS country varchar(8) NOT NULL DEFAULT 'ID';
INSERT INTO banks (code, name, country) VALUES
    ('AU_AMP', 'AMP Bank', 'AU'),
    ('AU_ANZ', 'ANZ', 'AU'),
    ('AU_BANKWEST', 'Bankwest', 'AU'),
    ('AU_BENDIGO', 'Bendigo Bank', 'AU'),
    ('AU_BOM', 'Bank of Melbourne', 'AU'),
    ('AU_BOQ', 'Bank of Queensland', 'AU'),
    ('AU_BSA', 'BankSA', 'AU'),
    ('AU_CBA', 'Commonwealth Bank', 'AU'),
    ('AU_GSB', 'Great Southern Bank', 'AU'),
    ('AU_HSBC', 'HSBC Australia', 'AU'),
    ('AU_ING', 'ING Australia', 'AU'),
    ('AU_MACQUARIE', 'Macquarie Bank', 'AU'),
    ('AU_ME', 'ME Bank', 'AU'),
    ('AU_NAB', 'National Australia Bank (NAB)', 'AU'),
    ('AU_STGEORGE', 'St.George Bank', 'AU'),
    ('AU_SUNCORP', 'Suncorp Bank', 'AU'),
    ('AU_UBANK', 'ubank', 'AU'),
    ('AU_WESTPAC', 'Westpac', 'AU'),
    ('JP_AEON', 'イオン銀行 (AEON Bank)', 'JP'),
    ('JP_AUJIBUN', 'auじぶん銀行 (au Jibun Bank)', 'JP'),
    ('JP_FUKUOKA', '福岡銀行 (Bank of Fukuoka)', 'JP'),
    ('JP_MIZUHO', 'みずほ銀行 (Mizuho Bank)', 'JP'),
    ('JP_MUFG', '三菱UFJ銀行 (MUFG Bank)', 'JP'),
    ('JP_PAYPAY', 'PayPay銀行 (PayPay Bank)', 'JP'),
    ('JP_RAKUTEN', '楽天銀行 (Rakuten Bank)', 'JP'),
    ('JP_RESONA', 'りそな銀行 (Resona Bank)', 'JP'),
    ('JP_SAITAMA', '埼玉りそな銀行 (Saitama Resona Bank)', 'JP'),
    ('JP_SBI', '住信SBIネット銀行 (SBI Sumishin Net Bank)', 'JP'),
    ('JP_SBISHINSEI', 'SBI新生銀行 (SBI Shinsei Bank)', 'JP'),
    ('JP_SEVEN', 'セブン銀行 (Seven Bank)', 'JP'),
    ('JP_SMBC', '三井住友銀行 (SMBC)', 'JP'),
    ('JP_SONY', 'ソニー銀行 (Sony Bank)', 'JP'),
    ('JP_YOKOHAMA', '横浜銀行 (Bank of Yokohama)', 'JP'),
    ('JP_YUCHO', 'ゆうちょ銀行 (Japan Post Bank)', 'JP')
ON CONFLICT (code) DO NOTHING;

COMMIT;
