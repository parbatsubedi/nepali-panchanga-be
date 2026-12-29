# Scaling

Aim: about 10,000 users on limited hardware. **Nothing here has been load tested**, so no
capacity is promised. Measure before moving to the next level.

## Level 1: one server, in place
| Risk | Measure |
|---|---|
| Too many database connections | One pool per process, `DB_MAX_CONNS` (20). PostgreSQL allows 100 |
| Dead or stuck connections | Pool retires them (30 min, 5 min idle); PostgreSQL ends queries and idle transactions after 30 s and probes silent peers |
| Sockets left open | Ping every 30 s, closed if unanswered within 10 s; unsigned ones closed after 5 s; a slow reader is dropped |
| Sockets nobody is using | Web closes them for hidden tabs, the app in the background |
| Memory from sockets | `WS_MAX_SOCKETS` (20000); more get 503 and the client retries with growing delays |
| Database load from idle sockets | Session looked up every 5 minutes, not every ping |
| Memory from a rush of sign-ins | Password hashes (19 MiB each) run at most one per CPU |
| Tables growing for ever | Hourly purge of expired sessions and old messages, with indexes for it |
| Abuse | Per-address and per-user rate limits, 1 MiB body and frame limit |

## Level 2: measure, then tune
1. Load test sign-in, send, inbox and idle sockets (for example with k6) on the real server size.
2. Watch `docker stats`, `pg_stat_activity`, `pg_stat_statements`, and `duration_ms` in the logs.
3. Tune the slow queries shown, then `shared_buffers` (about a quarter of the memory) and `work_mem`.
4. Raise the file descriptor limit to above `WS_MAX_SOCKETS`, and give the API a memory limit.
5. Serve public patro responses from an Nginx cache; they do not change.
6. Replace the free ngrok tunnel with a real server and domain; it is not for this load.

## Level 3: more machines, still one database writer
1. A bigger database machine, then the database on its own machine.
2. PgBouncer, once several API processes share the database.
3. **Before a second API instance:** WebSocket delivery and rate limits are in memory. They need a
   shared channel (PostgreSQL `LISTEN/NOTIFY` or Redis) and shared counters.
4. LiveKit on its own machine or LiveKit Cloud: calls use far more bandwidth than the API.

## Level 4: read replica, the last step
One primary takes every write; a streaming replica takes reads and is the standby for failover.
- A replica lags. Sessions, inbox, rosters and keys must be read from the primary, or a user
  just signed in or just sent a message sees nothing.
- Safe on the replica: places, user search, reports and backups.
- It does not help write load, which is what messaging is made of.
- Do it when the primary's reads are measured to be the limit, or when downtime for a failed
  database is not acceptable.
