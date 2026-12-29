# Inbox: chat, groups, pujas and calls on the client

Which endpoint each screen calls, which response field it keeps, and where that field goes
next. Base `/api`; every answer is `{success, message, data, error}` and the fields below are
inside `data`. Request and response shapes: `openapi.yaml`.

| Part | Web (`nepali-panchanga-fe/src`) | Android (`nepali-panchanga-apk/lib`) |
|---|---|---|
| HTTP client | `lib/secure/api.ts` | `secure/api.dart` |
| Sign up and in | `lib/secure/account.ts`, `components/connect/sign-in.tsx` | `secure/account.dart`, `screens/connect/sign_in.dart` |
| Encryption, send, receive | `lib/secure/engine.ts`, `protocol.ts` | `secure/engine.dart`, `protocol.dart` |
| Screen state, socket | `components/connect/workspace.tsx` | `connect/controller.dart` |
| Thread, people, search | `thread.tsx`, `people.tsx`, `user-search.tsx` | `screens/connect/` |
| Calls | `lib/secure/call.ts`, `call-panel.tsx` | `secure/call.dart`, `screens/connect/call_screen.dart`, `ringing.dart` |

## 1. Sign up
| Step | Call | Keep | Used by |
|---|---|---|---|
| 1 | `POST /auth/email/start {phone, email}` | `registration_id` | steps 2, 4 |
| 2 | `POST /auth/email/verify {registration_id, email_code}` | | |
| 3 | `POST /auth/username {first_name, last_name}` | `username` | the device signature and step 4 |
| 4 | make keys, then `POST /auth/email/register` | `user.id`, `device.id` | saved with the private keys; no token yet |

Google: `/auth/username`, then `POST /auth/google/register {id_token, ...}`, which returns a `token`.

## 2. Sign in
- **Known device:** `POST /auth/challenge {device_id}` returns `nonce`; sign it and
  `POST /auth/login {identifier, password, device_id, signature}`.
- **New device:** `POST /auth/login {identifier, password, device}`. `device.status` is `pending`.
- Keep `token` (header of everything below), `user.id`, `user.username`, `device.id`.
- `UNAUTHORIZED` for a known device means it was removed: sign in as new.

## 3. Opening the inbox
1. `GET /me` until my entry in `devices` (`id` = `device.id`) has `status: active`, every 4 s while pending.
2. `GET /keys/count`; if `one_time_ec` or `one_time_kem` is under 20, `PUT /keys` with 30 new of each.
3. `PUT /push/token {token}` (app only).
4. Open the WebSocket `/ws`, first frame `{"type":"auth","data":{"token"}}`.
5. `GET /inbox` and process it (section 6).
6. Together: `GET /me`, `/contacts`, `/conversations`, `/groups`, `/pujas`.

| Response | Field | Used for |
|---|---|---|
| `/conversations` | `id`, `kind` | list rows; `direct` ones need `GET /conversations/{id}` for the other person's name |
| `/groups` | `id`, `name`, `initials`, `role` | group rows. `id` is also the conversation id |
| `/pujas` | `id`, `title`, `starts_at`, `status` | puja rows. `id` is also the conversation id |
| `/contacts` | `user_id`, `status` | accept and remove paths; `incoming` adds to the People badge |
| `/me` | `devices[].status` | `pending` ones are offered for approval |

## 4. Finding people and starting a chat
1. `GET /users?q=` (3 letters or more) returns `user_id, username, full_name, initials, status`.
2. `status` empty: `POST /contacts {username}`. `incoming`: `POST /contacts/{user_id}/accept`.
3. Chat icon: `POST /conversations/direct {user: username}`; its `id` is the selected conversation.
4. Delete: `DELETE /contacts/{user_id}` after confirming.

## 5. Sending a message
1. `GET /conversations/{id}` gives `kind`, `epoch`, `members[].identity_key`, `members[].devices[]`.
   Devices whose `identity_signature` does not verify against `identity_key` are ignored.
2. For each other device with no session (or one older than 7 days):
   `POST /users/{members[].user_id}/prekey-bundles`, then start a session from
   `devices[].{device_id, signed_ec, kem, one_time_ec}`.
3. **Direct:** `POST /conversations/{id}/messages {client_id, kind:"message", recipients:[{device_id, ciphertext}]}`.
4. **Group or puja:** first send my sender key to devices that lack it (`kind:"key"`, `recipients`),
   then `{client_id, kind:"message", epoch, ciphertext}`.
5. Keep the returned `id` and `created_at` with my own copy of the text; the server cannot give it back.
6. On `EPOCH_MISMATCH` or `DEVICE_LIST_MISMATCH`, repeat from step 1 once.

## 6. Receiving
1. `GET /inbox` returns up to 100 of `message_id, conversation_id, sender_user_id, sender_device_id,
   kind, epoch, ciphertext, created_at`.
2. `GET /conversations/{conversation_id}` for the sender's device keys.
3. Decrypt and **save** each. A `sender-key` or `media-key` is stored as a key, not shown.
4. `POST /inbox/ack {message_ids}` with those `message_id`s. Repeat from 1 until the list is empty.

## 7. WebSocket events
| Event | Data | Client does |
|---|---|---|
| `ready` | `device_id`, `status` | refresh (section 3, steps 5 and 6) |
| `message.new` | `conversation_id`, `message_id` | refresh |
| `contacts.changed`, `puja.changed`, `device.changed` | | refresh |
| `roster.changed` | `conversation_id` | refresh; in a call, make and share a new media key |
| `prekeys.low` | | `PUT /keys` |
| `typing` | `conversation_id`, `user_id`, `active` | show "… is typing"; forget after 5 s |
| `call.ringing` | the call: `id`, `conversation_id`, `video`, `started_by` | ring, unless `started_by` is me |
| `call.ended` | `call_id`, `conversation_id` | stop ringing; hang up |
| `call.declined` | `call_id`, `user_id` | |

Typing is sent as `{"type":"typing","data":{conversation_id, active}}`. The socket is closed when
nobody is looking (web tab hidden for a minute, app in the background) and reopened after.
On close it reconnects after 1 s, doubling up to 30 s.

## 8. Calls
| Step | Call | Keep | Goes to |
|---|---|---|---|
| Start | `POST /conversations/{id}/calls {video}` | `id` | the token request |
| Join | `POST /calls/{id}/token` | `url`, `token`, `can_publish`, `epoch` | LiveKit `connect(url, token)` |
| Keys | `GET /conversations/{id}`, then messages with `kind:"key"` | my 32-byte media key | every other device; theirs arrive through the inbox |
| Decline | `POST /calls/{id}/decline` | | |
| Hang up | `POST /calls/{id}/leave` | | ends a chat or group call left with one person |
| End for all | `POST /calls/{id}/end` | | host, co-host or starter |

The call is not joined on a browser without frame encryption. A participant who joins later is
sent the media key again. `epoch` rising means someone left: a new key is made.

## 9. Ringing when the app is closed
The server sends a Firebase data message with `event: call.ringing`, `call_id`, `conversation_id`,
`video`, `title`, `body` (lives 45 s); the app shows the system call screen. **Answer** opens the app,
calls `GET /conversations/{conversation_id}/calls/active`, then joins with `call.id`. **Decline** calls
`POST /calls/{call_id}/decline`. `call.ended` stops the ringing. `message.new` and
`contacts.requested` show a notification with no content.

## 10. Managing members
Groups: `PATCH /groups/{id}`, `POST /groups/{id}/members {users}`,
`DELETE /groups/{id}/members/{user_id}`, `PUT .../role`. Pujas: the same under `/pujas/{id}`, plus
`POST /pujas/{id}/invites` (`code`, used by `POST /pujas/join {code}`). `user_id` comes from
`GET /conversations/{id}` `members[]`.

## History (all dated 2026-12-29)
1. Accounts, end-to-end encrypted messaging, pujas and calls
2. Contacts by username and user-made groups
3. WebSocket opened to configured web origins
4. Typing indicator
5. Chat and group calls end when one person is left
6. First and last names, generated usernames
7. Search by name or username, initials
8. Firebase notifications for messages, calls and contact requests
9. Ringing while the app is closed

## Not yet checked on real devices
Call audio and video between app and web (LiveKit media does not pass through ngrok), answer and
decline from the ringing screen, message and contact-request notifications, Google sign-in.
