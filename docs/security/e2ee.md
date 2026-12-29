# End-to-end encryption: what the app must do

The backend stores public keys and relays ciphertext. It encrypts and decrypts nothing, so
**the guarantee exists only once the app does the steps below**. Endpoints: [calling.md](../api/calling.md).

## Keys (made on the device, private halves never leave it)
| Key | Type | Use |
|---|---|---|
| Identity | Ed25519, one per account | Signs device records. Compare as a "safety number". |
| Device signing | Ed25519 | Signs prekeys and login challenges |
| Device DH | X25519 | Long-term half of the key agreement |
| Signed EC prekey | X25519 | Rotate weekly |
| One-time EC prekeys | X25519 | Used once |
| KEM prekeys (one-time and last resort) | ML-KEM-768 (1184-byte public key) | Post-quantum half |

Byte fields in JSON are standard base64.

## What is signed
`"puja-e2ee-v1\0" + label + "\0"`, then each field as a 4-byte big-endian length followed by the bytes.

| Signature | Signer | label | Fields |
|---|---|---|---|
| Device record | identity | `device` | username (lower case), signing_key, dh_key |
| Login | device signing | `login` | device_id, nonce |
| Prekey | device signing | `prekey` | suite, class, kind, key_id (8 bytes BE), public_key |

suite = `pqxdh-x25519-mlkem768-v1`; class = `signed` or `one-time`; kind = `ec` or `kem`.
One-time EC prekeys carry no signature; every KEM prekey does.

## One-to-one messages
1. Claim bundles (`POST /api/users/{id}/prekey-bundles`). Verify each device record with the identity
   key, and the signed EC and KEM prekeys with the device signing key. Reject on any failure.
2. PQXDH: X25519 agreements plus an ML-KEM-768 encapsulation, combined with a KDF. Breaking a session
   then needs both X25519 and ML-KEM broken.
3. Continue with a ratchet, and send one ciphertext per recipient device (your other devices included).
4. Use an audited library. Do not write the protocol yourself. PQXDH protects session setup only; for
   post-quantum recovery during a session the library needs a post-quantum ratchet. libsignal is
   AGPL and uses a 1024-size KEM, so it is not wire-compatible with this suite as it stands.

## Group messages (user groups and pujas)
- Each sender makes a sender key and hands it to every member device as a `key` message over the
  pairwise sessions, then sends one `ciphertext` with the current `epoch`.
- `EPOCH_MISMATCH` (someone was removed, or a device revoked): make a new sender key, share it, resend.
- Join: the epoch stays. Give the newcomer your current ratchet state only, never earlier states.

## Calls
- Audio and video go through LiveKit. Turn on the LiveKit SDK's end-to-end frame encryption with
  **per-participant keys**. Without it the media server can see the media.
- Make a random frame key per call, send it as a `key` message (with call id and epoch), and replace it
  when the epoch changes. Transport encryption (DTLS) is not post-quantum; the frame key is what is.

## The web client
`nepali-panchanga-fe/src/lib/secure` implements this with `@noble/curves`, `@noble/post-quantum` and WebCrypto AES-GCM.
The composition is its own code and has not been reviewed. Differences and limits:
- One-to-one: a PQXDH-style session per sending device and recipient device, then a symmetric ratchet. There is no
  Diffie-Hellman ratchet; a session is replaced after 7 days.
- Groups: a sender chain per epoch, handed out over the pairwise sessions; each message is signed by the sending device.
- Private keys and history are in IndexedDB, readable by any script on the site and kept after logging out.
- Whoever serves the web page can change its code, so a browser gives a weaker guarantee than an installed app.

## Limits of the guarantee
- The server sees who talks to whom, when, message sizes, IP addresses, and puja titles and times.
- Signatures are Ed25519 (classical). Secrecy is post-quantum; authentication is not yet.
- **The server controls membership.** A dishonest server could add a member or swap an identity key.
  The app must show joins and key changes and let users compare safety numbers. Signed membership
  changes are not built yet.
- Password (or Google) sign-in can reset an account's identity. Old messages stay unreadable, but the
  new owner of the account receives new ones; contacts see `identity_version` rise.
- No server-side recording or transcription is possible.
- Get an independent security review before advertising end-to-end encryption.

## Before real phones
TLS in front of the API and LiveKit, a public `LIVEKIT_URL`, TURN over TLS for mobile networks, open
UDP ports, and `APP_ENV=production` with real SMTP and SMS settings.
