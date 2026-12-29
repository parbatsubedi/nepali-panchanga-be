-- One row per pair: who asked, who was asked, and whether it was accepted.
CREATE TABLE contacts (
    requester_id text NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    addressee_id text NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    accepted boolean NOT NULL DEFAULT false,
    PRIMARY KEY (requester_id, addressee_id)
);
CREATE UNIQUE INDEX contacts_pair ON contacts (least(requester_id, addressee_id), greatest(requester_id, addressee_id));
CREATE INDEX contacts_addressee ON contacts (addressee_id);

ALTER TABLE conversations DROP CONSTRAINT conversations_kind_check;
ALTER TABLE conversations ADD CONSTRAINT conversations_kind_check CHECK (kind IN ('direct', 'puja', 'group'));

CREATE TABLE groups (
    id text PRIMARY KEY REFERENCES conversations (id) ON DELETE CASCADE,
    name text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
