# API documentation

| File | What it is |
|---|---|
| `openapi.yaml` | Every endpoint, for Swagger UI, Swagger Editor or any OpenAPI tool |
| `nepali-panchanga.postman_collection.json` | Every endpoint as a Postman request |
| `nepali-panchanga.postman_environment.json` | The variables those requests use |
| `calling.md` | Accounts, messaging, pujas and calls: rules and limits |
| `inbox-flow.md` | How the web and app use the chat, group and call endpoints, step by step |

`tests/unit/apidocs` fails when a route is missing from the OpenAPI file or the collection.

## Using Postman
Import the collection and the environment, select the environment, and set `baseUrl`
(`http://127.0.0.1:8081/api`, or your ngrok address followed by `/api`). Requests save
`token`, `conversation_id`, `call_id` and the other ids from their responses.

Use a **test account**: the keys below are not the ones your phone or browser holds.

**Register**
1. Set `first_name`, `last_name`, `phone`, `email`, `password` (10 characters or more).
2. Run `/auth/username`.
3. `go run ./cmd/devkeys device <username>`, and copy each value into the variable of the same name.
4. Run `/auth/email/start`, put the emailed code in `email_code` (without mail settings it
   is in `storage/logs/api.log`), then `/auth/email/verify` and `/auth/email/register`.

**Sign in**
1. Run `/auth/challenge`.
2. `go run ./cmd/devkeys login <signing_seed> <device_id> <nonce>` and set `login_signature`.
3. Run `/auth/login`.

`/auth/reset-identity` signs in without step 1 and 2, but removes every other device.

**Approve a new device** (`/devices/{id}/approve`): `go run ./cmd/devkeys approve <identity_seed>
<username> <its signing_key> <its dh_key>`, and set `approval_signature`.

Message `ciphertext` in the collection is placeholder text. The server does not read it, but
the web and app cannot decrypt it, so they show such a message as unreadable.

## Keys and secrets

**Held by each user's device; the server sees only public halves**

| Key | Type | Used for |
|---|---|---|
| Identity key | Ed25519 | Signs each device of the account. Only the first (or reset) device has it |
| Device signing key | Ed25519 | Signs logins, prekeys and group messages |
| Device DH key and prekeys | X25519 | Starting message sessions |
| KEM prekeys | ML-KEM-768 (post-quantum) | The same sessions, mixed with X25519 |
| Sender keys and call media keys | random 32 bytes | Group messages and call frames; sent encrypted to each device |

Exact signed bytes: `identity.SignedBytes` and [e2ee.md](../security/e2ee.md).

**Tokens**
- Session token (`Authorization: Bearer`): random, not a JWT, so there is no token signing secret.
  The server stores only its hash.
- LiveKit token (from `/calls/{id}/token`): short-lived, signed with `LIVEKIT_API_SECRET`.

**Server secrets, in `.env`** (names only; never write values in documents)

| Variable | For |
|---|---|
| `POSTGRES_PASSWORD`, `PGADMIN_PASSWORD` | Database and pgAdmin |
| `LIVEKIT_API_KEY`, `LIVEKIT_API_SECRET` | Call tokens and the LiveKit webhook |
| `SMTP_PASSWORD`, `SMS_TOKEN` | Sending codes |
| `NGROK_AUTHTOKEN` | Public address |
| `secrets/firebase.json` (a file) | Push notifications |

They are encrypted at rest with ML-KEM-768 and AES-256-GCM; see "Secrets in `.env`" in the
project README. The key is `~/.config/nepali-panchanga/master.key`.
