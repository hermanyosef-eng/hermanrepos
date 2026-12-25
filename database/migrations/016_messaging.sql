BEGIN;

CREATE TABLE conversations (
    id              uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    space_id        uuid        NOT NULL REFERENCES spaces (id),
    customer_id     uuid        NOT NULL REFERENCES users (id),
    owner_id        uuid        NOT NULL REFERENCES users (id),
    last_message_at timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (space_id, customer_id, owner_id),
    CHECK (customer_id <> owner_id)
);

CREATE INDEX conversations_customer_idx ON conversations (customer_id, last_message_at DESC);
CREATE INDEX conversations_owner_idx ON conversations (owner_id, last_message_at DESC);

CREATE TABLE messages (
    id              uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id uuid        NOT NULL REFERENCES conversations (id) ON DELETE CASCADE,
    sender_id       uuid        NOT NULL REFERENCES users (id),
    body            text        NOT NULL,
    is_read         boolean     NOT NULL DEFAULT false,
    created_at      timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX messages_conversation_idx ON messages (conversation_id, created_at DESC, id DESC);

COMMIT;
