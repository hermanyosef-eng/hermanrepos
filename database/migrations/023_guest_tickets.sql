BEGIN;

-- Tiket dari tamu: tanpa akun, jadi user_id NULL dan ketiga kontaknya wajib terisi. Pesan pertamanya tidak punya sender_id.
ALTER TABLE support_tickets ALTER COLUMN user_id DROP NOT NULL;
ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS guest_name  varchar(120);
ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS guest_email varchar(160);
ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS guest_phone varchar(40);
ALTER TABLE support_tickets ADD COLUMN IF NOT EXISTS is_guest    boolean NOT NULL DEFAULT false;
ALTER TABLE support_tickets DROP CONSTRAINT IF EXISTS support_tickets_sender_check;
ALTER TABLE support_tickets ADD CONSTRAINT support_tickets_sender_check CHECK (
    CASE WHEN is_guest THEN user_id IS NULL AND guest_name IS NOT NULL AND guest_email IS NOT NULL AND guest_phone IS NOT NULL
         ELSE user_id IS NOT NULL END);
ALTER TABLE ticket_messages ALTER COLUMN sender_id DROP NOT NULL;

COMMIT;
