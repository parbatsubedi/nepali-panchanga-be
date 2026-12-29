CREATE TABLE users (
    id text PRIMARY KEY,
    username text NOT NULL UNIQUE,
    phone text UNIQUE,
    email text NOT NULL UNIQUE,
    google_sub text UNIQUE,
    password_hash text,
    identity_key bytea NOT NULL,
    identity_version integer NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE verifications (
    id text PRIMARY KEY,
    phone text NOT NULL,
    email text NOT NULL,
    phone_code bytea NOT NULL,
    email_code bytea NOT NULL,
    attempts integer NOT NULL DEFAULT 0,
    expires_at timestamptz NOT NULL
);

CREATE TABLE devices (
    id text PRIMARY KEY,
    user_id text NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name text NOT NULL,
    signing_key bytea NOT NULL,
    dh_key bytea NOT NULL,
    identity_signature bytea,
    status text NOT NULL CHECK (status IN ('pending', 'active', 'revoked')),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX devices_user ON devices (user_id);

CREATE TABLE sessions (
    token_hash bytea PRIMARY KEY,
    device_id text NOT NULL REFERENCES devices (id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL
);

CREATE TABLE login_challenges (
    device_id text PRIMARY KEY REFERENCES devices (id) ON DELETE CASCADE,
    nonce bytea NOT NULL,
    expires_at timestamptz NOT NULL
);

-- kind: 'ec' or 'kem'. The signed tables hold the current signed EC key and the last-resort KEM key.
CREATE TABLE signed_prekeys (
    device_id text NOT NULL REFERENCES devices (id) ON DELETE CASCADE,
    kind text NOT NULL,
    key_id bigint NOT NULL,
    public_key bytea NOT NULL,
    signature bytea NOT NULL,
    PRIMARY KEY (device_id, kind)
);

CREATE TABLE one_time_prekeys (
    device_id text NOT NULL REFERENCES devices (id) ON DELETE CASCADE,
    kind text NOT NULL,
    key_id bigint NOT NULL,
    public_key bytea NOT NULL,
    signature bytea,
    PRIMARY KEY (device_id, kind, key_id)
);

CREATE TABLE prekey_counters (
    device_id text NOT NULL REFERENCES devices (id) ON DELETE CASCADE,
    kind text NOT NULL,
    highest bigint NOT NULL,
    PRIMARY KEY (device_id, kind)
);

CREATE TABLE blocks (
    blocker_id text NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    blocked_id text NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    PRIMARY KEY (blocker_id, blocked_id)
);

CREATE TABLE conversations (
    id text PRIMARY KEY,
    kind text NOT NULL CHECK (kind IN ('direct', 'puja')),
    direct_key text UNIQUE,
    epoch bigint NOT NULL DEFAULT 1,
    roster_version bigint NOT NULL DEFAULT 1
);

CREATE TABLE members (
    conversation_id text NOT NULL REFERENCES conversations (id) ON DELETE CASCADE,
    user_id text NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role text NOT NULL CHECK (role IN ('host', 'cohost', 'member')),
    removed_at timestamptz,
    banned boolean NOT NULL DEFAULT false,
    PRIMARY KEY (conversation_id, user_id)
);
CREATE INDEX members_user ON members (user_id);

CREATE TABLE messages (
    id text PRIMARY KEY,
    seq bigserial NOT NULL,
    conversation_id text NOT NULL REFERENCES conversations (id) ON DELETE CASCADE,
    sender_user_id text NOT NULL,
    sender_device_id text NOT NULL,
    client_id text NOT NULL,
    kind text NOT NULL CHECK (kind IN ('message', 'key')),
    epoch bigint NOT NULL,
    ciphertext bytea,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (sender_device_id, client_id)
);

CREATE TABLE inbox (
    device_id text NOT NULL REFERENCES devices (id) ON DELETE CASCADE,
    message_id text NOT NULL REFERENCES messages (id) ON DELETE CASCADE,
    ciphertext bytea,
    PRIMARY KEY (device_id, message_id)
);
CREATE INDEX inbox_message ON inbox (message_id);

CREATE TABLE pujas (
    id text PRIMARY KEY REFERENCES conversations (id) ON DELETE CASCADE,
    title text NOT NULL,
    description text NOT NULL,
    starts_at timestamptz NOT NULL,
    status text NOT NULL CHECK (status IN ('scheduled', 'live', 'ended')),
    max_members integer NOT NULL,
    attendees_can_publish boolean NOT NULL
);

CREATE TABLE invites (
    id text PRIMARY KEY,
    puja_id text NOT NULL REFERENCES pujas (id) ON DELETE CASCADE,
    code_hash bytea NOT NULL UNIQUE,
    max_uses integer NOT NULL,
    uses integer NOT NULL DEFAULT 0,
    expires_at timestamptz NOT NULL
);

CREATE TABLE calls (
    id text PRIMARY KEY,
    conversation_id text NOT NULL REFERENCES conversations (id) ON DELETE CASCADE,
    video boolean NOT NULL,
    status text NOT NULL CHECK (status IN ('active', 'ended')),
    started_by text NOT NULL,
    started_at timestamptz NOT NULL DEFAULT now(),
    ended_at timestamptz
);
CREATE UNIQUE INDEX calls_one_active ON calls (conversation_id) WHERE status = 'active';
