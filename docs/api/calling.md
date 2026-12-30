# Accounts, messaging, puja and call API

On when `DATABASE_URL` is set. Base `/api`, envelope `{success, message, data, error.code}`,
`Authorization: Bearer <token>`. JSON byte fields are base64. Encryption rules: [e2ee.md](../security/e2ee.md).
`device` = `{name, signing_key, dh_key, identity_signature}`.

## Sign up and sign in
| Method and path | Body | Notes |
|---|---|---|
| `GET /country-codes` | | `[{dial_code, iso, name}]`, Nepal first, for the number field |
| `POST /auth/email/start` | `phone` (+977...), `email` | Sends a code to the email; returns `registration_id`. SMS codes are off for now |
| `POST /auth/email/verify` | `registration_id, email_code` | Checks the code before the rest is asked for |
| `POST /auth/username` | `first_name, last_name` | returns a free `username`; ask before registering, the device is signed over it. `PUT /me` renames |
| `POST /auth/email/register` | `registration_id, email_code, first_name, last_name, username, password, identity_key, device` | 5 wrong tries, 10 minutes. Returns no token: sign in next, with the same device. The username is emailed; `user.country_code` is kept beside `user.phone` |
| `POST /auth/google/register` | `id_token, first_name, last_name, username, identity_key, device` | Google must have verified the email |
| `POST /auth/challenge` | `device_id` | Returns `nonce` |
| `POST /auth/login` | (`identifier, password`) or `id_token`, plus (`device_id, signature`) or new `device` | A new device is `pending` |
| `POST /auth/reset-identity` | credential, `identity_key, device` | Lost phone: revokes all devices |
| `POST /auth/logout`, `GET /me` | | `me` has `user.role` and `permissions` |
| `GET /admin/admins` | | administrators only |
| `PUT /admin/users/:username/role` | `role`: `user` or `admin` | administrators only, not on yourself |
| `GET /me/activity?before=` | | Your own sign-ins and account changes, 100 a page, kept one year |
| `GET /admin/activity?username=&before=` | | The same for every account; administrators only |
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

## Contacts and groups
| Method and path | Body | Notes |
|---|---|---|
| `PUT /push/token` | `token` from Firebase | notifications for this device: "new message", "incoming call", "new contact request", never content. `DELETE` stops them |
| `GET /users?q=` | 3 to 60 letters of a username or name | up to 20, with `full_name`, `initials` and contact `status` (empty for a stranger); 30 a minute |
| `POST /contacts` | `username` | Sends a request; accepts if they had asked you |
| `GET /contacts` | | `status`: `accepted`, `incoming`, `outgoing` |
| `POST /contacts/{userId}/accept`, `DELETE /contacts/{userId}` | | Delete also refuses or withdraws; blocking deletes too |
| `POST /groups` | `name, users[]` (usernames) | Only your accepted contacts; up to 256 members |
| `GET /groups`, `PATCH /groups/{id}` | `name` | |
| `POST /groups/{id}/members` | `users[]` | Admins, adding their own contacts |
| `DELETE /groups/{id}/members/{userId}` | | Remove, or leave; if the creator leaves, another member takes over |
| `PUT /groups/{id}/members/{userId}/role` | `role`: `cohost` (admin) or `member` | |

Group messages, rosters and calls use the conversation endpoints with the group id. Any member can
start a call and be on camera.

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
| `POST /calls/{id}/decline`, `POST /calls/{id}/leave`, `POST /calls/{id}/end` | call `leave` after hanging up: a chat or group call with fewer than two people left ends for all, as does a declined direct call. LiveKit's `participant_left` webhook covers lost connections |
| `POST /livekit/webhook` | Called by LiveKit |

## WebSocket `GET /api/ws`
First frame within 5 s: `{"type":"auth","data":{"token":"..."}}`.
Client: `message.send` (body as above plus `conversation_id`), `inbox.ack`, `typing` (`conversation_id, active`; direct and
group only, 40 a minute); replies are `result` or `error` with your `ref`.
Server: `ready`, `message.new`, `roster.changed`, `contacts.changed`, `puja.changed`, `call.ringing`, `call.declined`, `call.ended`,
`device.changed`, `prekeys.low`, `typing` (`conversation_id, user_id, active`; forget it after 5 seconds).
On reconnect, read `/inbox`: pushes are not stored. Clients close the socket when nobody is looking (the app in the
background, a web tab hidden for a minute), so a call rings only while one is open.

## Configuration
`DATABASE_URL`; `LIVEKIT_URL`, `LIVEKIT_API_URL`, `LIVEKIT_API_KEY`, `LIVEKIT_API_SECRET`; `GOOGLE_CLIENT_IDS`;
`SMTP_ADDR`, `SMTP_USER`, `SMTP_PASSWORD`, `SMTP_FROM`; `SMS_URL`, `SMS_TOKEN`, `SMS_FROM` (form POST
`token, from, to, text`); `TRUSTED_PROXIES`; `APP_ENV`;
`WS_ALLOWED_ORIGINS` (web hosts allowed to open the WebSocket, such as `localhost:3000`).

Development: without SMTP or SMS settings the codes are printed in the API log. A temporary inbox
(yopmail) receives mail only when SMTP is set.
Production: refuses disposable domains and domains without mail servers, and will not start without SMTP and SMS.

## Not built yet
Push notifications (needed to ring a closed app), attachments, signed membership changes,
more than one API instance.

## Push notifications
In the Firebase console make a service account key and save it as
`secrets/firebase.json` (gitignored, mode 640), then `docker compose up -d --build`.
Without the file they are off. If your group id is not 1000, set `SECRETS_GID`.
Notifications say only that something arrived.
