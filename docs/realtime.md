# Backend: video calling, real-time messages, WSS

API details: [api/calling.md](api/calling.md). Encryption: [security/e2ee.md](security/e2ee.md).

## Audio and video calls
| Technology | Used for |
|---|---|
| LiveKit server `v1.14.1` (self-hosted, Docker) | Media server (SFU) for audio and video over WebRTC |
| LiveKit RoomService over HTTP (own client, `internal/platform/livekit`) | Create and delete rooms, list and remove participants |
| JWT, HS256 (own signing) | Join tokens, valid 5 minutes to join; data channels off |
| LiveKit webhook, `POST /api/livekit/webhook` | Notices lost connections |
| `internal/modules/call` + PostgreSQL | Call state: start, ring, join, decline, leave, end |
| WebRTC ports 7881/TCP, 7882/UDP | Media transport |

## Real-time message sync
| Technology | Used for |
|---|---|
| WebSocket `GET /api/ws`, `github.com/coder/websocket` | `message.send`, `inbox.ack`, `typing`; server events such as `message.new`, `call.ringing` |
| JSON frames `{type, ref, data}` | Wire format; the first frame carries the session token |
| Ping every 30 s, 64-frame send queue per socket, `WS_MAX_SOCKETS` | Liveness and backpressure; a slow client is dropped |
| In-process hub (`internal/modules/realtime`) | One socket per device; single API instance only |
| PostgreSQL 17, GORM, `inbox` table | Source of truth: ciphertext kept until acknowledged, at most 30 days |
| `client_id` per message | Safe retries, no duplicates |
| Firebase Cloud Messaging HTTP v1 (own client, `internal/platform/fcm`) | Content-free push; data-only for calls, so a closed app can ring |

The server relays ciphertext and public keys only; it encrypts and decrypts nothing.

## WSS and TLS
| Technology | Used for |
|---|---|
| Nginx 1.27 reverse proxy | TLS termination and WebSocket upgrade (`deploy/nginx/`) |
| Let's Encrypt certificate paths | In the sample production config |
| `/api/ws`, `/calling/ws` | App socket (the second is the web client's path) |
| Separate LiveKit host | `wss://` call signalling |
| ngrok + `deploy/tunnel/nginx.conf` (`make tunnel`) | Public HTTPS/WSS address for testing phones |
| `WS_ALLOWED_ORIGINS` | Which web origins may open the socket |

The API itself serves plain HTTP and `ws://`; `wss://` comes from the proxy. WebRTC media does not pass
through Nginx, and real mobile networks still need TURN over TLS.
