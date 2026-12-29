-- People are shown by name; the username stays what they are found and signed by.
-- Accounts made before this have no name until they give one.
ALTER TABLE users ADD COLUMN first_name text NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN last_name text NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN full_name text GENERATED ALWAYS AS (btrim(first_name || ' ' || last_name)) STORED;
