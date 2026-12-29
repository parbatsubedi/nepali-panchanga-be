# Accounts, messaging, puja and call API

On when `DATABASE_URL` is set. Base `/api`, envelope `{success, message, data, error.code}`,
`Authorization: Bearer <token>`. JSON byte fields are base64. Encryption rules: [e2ee.md](../security/e2ee.md).
`device` = `{name, signing_key, dh_key, identity_signature}`.

## Sign up and sign in
| Method and path | Body | Notes |
|---|---|---|
| `POST /auth/phone/start` | `phone` (+977...), `email` | Sends one code to each; returns `registration_id` |
| `POST /auth/phone/register` | `registration_id, phone_code, email_code, username, password, identity_key, device` | 5 tries, 10 minutes |
| `POST /auth/google/register` | `id_token, username, identity_key, device` | Google must have verified the email |
| `POST /auth/challenge` | `device_id` | Returns `nonce` |
| `POST /auth/login` | (`identifier, password`) or `id_token`, plus (`device_id, signature`) or new `device` | A new device is `pending` |
| `POST /auth/reset-identity` | credential, `identity_key, device` | Lost phone: revokes all devices |
| `POST /auth/logout`, `GET /me` | | |
| `POST /devices/{id}/approve` | `identity_signature` | From an active device |
| `DELETE /devices/{id}` | | Forces new keys everywhere |

## Keys and messages
| Method and path | Body | Notes |
|---|---|---|
| `PUT /keys` | `signed_ec, last_resort_kem, one_time_ec[], one_time_kem[]`; each `{key_id, public_key, signature}` | Ids only increase |
| `GET /keys/count` | | Refill when low |
| `POST /users/{id}/prekey-bundles` | | Only for users you share a conversation with |
| `POST /conversations/direct` | `user` (username or phone) | |
| `GET /conversations`, `GET /conversations/{id}` | | Roster with identity and device keys |
| `POST /conversations/{id}/messages` | `client_id, kind` (`message` or `key`), and `recipients[{device_id, ciphertext}]` or `ciphertext, epoch` | Safe to retry; 64 KB per ciphertext |
| `GET /inbox`, `POST /inbox/ack` | `message_ids[]` | Up to 100; kept 30 days |
| `PUT`, `DELETE /users/{id}/block` | | |

Errors to handle: `DEVICE_LIST_MISMATCH` (`details.missing`, `details.extra`), `EPOCH_MISMATCH`
(`details.epoch`), `DEVICE_PENDING`, `KEY_ID_REUSED`, `RATE_LIMITED`.

## Pujas
| Method and path | Body |
|---|---|
| `POST /pujas`, `GET /pujas`, `GET /pujas/{id}`, `PATCH /pujas/{id}` | `title, description, starts_at, status, max_members` (2-1000, default 100), `attendees_can_publish` |
| `POST /pujas/{id}/members` | `users[]` |
| `DELETE /pujas/{id}/members/{userId}` | Remove, or leave |
| `PUT /pujas/{id}/members/{userId}/role` | `role`: `cohost` or `member` |
| `POST /pujas/{id}/invites`, `DELETE /pujas/{id}/invites/{inviteId}` | `max_uses, expires_in_hours` |
| `POST /pujas/join` | `code` |

## Calls
| Method and path | Notes |
|---|---|
| `POST /conversations/{id}/calls` `{video}` | Starts or returns the running call; in a puja, hosts only |
| `GET /conversations/{id}/calls/active` | |
| `POST /calls/{id}/token` | `{url, token, can_publish, epoch}` for the LiveKit SDK |
| `POST /calls/{id}/decline`, `POST /calls/{id}/end` | |
| `POST /livekit/webhook` | Called by LiveKit |

## WebSocket `GET /api/ws`
First frame within 5 s: `{"type":"auth","data":{"token":"..."}}`.
Client: `message.send` (body as above plus `conversation_id`), `inbox.ack`; replies are `result` or `error` with your `ref`.
Server: `ready`, `message.new`, `roster.changed`, `puja.changed`, `call.ringing`, `call.declined`, `call.ended`,
`device.changed`, `prekeys.low`. On reconnect, read `/inbox`: pushes are not stored.

## Configuration
`DATABASE_URL`; `LIVEKIT_URL`, `LIVEKIT_API_URL`, `LIVEKIT_API_KEY`, `LIVEKIT_API_SECRET`; `GOOGLE_CLIENT_IDS`;
`SMTP_ADDR`, `SMTP_USER`, `SMTP_PASSWORD`, `SMTP_FROM`; `SMS_URL`, `SMS_TOKEN`, `SMS_FROM` (form POST
`token, from, to, text`); `TRUSTED_PROXIES`; `APP_ENV`.

Development: without SMTP or SMS settings the codes are printed in the API log. A temporary inbox
(yopmail) receives mail only when SMTP is set.
Production: refuses disposable domains and domains without mail servers, and will not start without SMTP and SMS.

## Not built yet
Push notifications (needed to ring a closed app), attachments, signed membership changes,
more than one API instance.
