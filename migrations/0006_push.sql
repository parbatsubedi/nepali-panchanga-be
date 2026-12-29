-- Where a phone can be reached when nobody is looking at the app.
CREATE TABLE push_tokens (
    device_id text PRIMARY KEY REFERENCES devices (id) ON DELETE CASCADE,
    token text NOT NULL,
    lang text NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX push_tokens_token ON push_tokens (token);
