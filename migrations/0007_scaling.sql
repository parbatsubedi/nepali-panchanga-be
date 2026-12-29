-- Sending a notification and removing a device look sessions up by device; cleanup by age.
CREATE INDEX sessions_device ON sessions (device_id);
CREATE INDEX sessions_expiry ON sessions (expires_at);
-- The hourly purge only needs the messages that still hold text.
CREATE INDEX messages_kept ON messages (created_at) WHERE ciphertext IS NOT NULL;
