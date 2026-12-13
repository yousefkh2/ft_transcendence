*This project has been created as part of the 42 curriculum by gzovkic, dreule, mimalek, ykhattab, apregitz*

# LingoDash

## Description

**LingoDash** is a real-time multiplayer game for learning languages by speaking them. Two players
join a lobby, pick a language (English, German, Polish or Turkish) and get **different halves of
the same puzzle**:

- **Mission Control** sees written clues like *"The lamp is left of the sofa"* – in the language
  being learned.
- **On Site** sees the living room and can move the furniture, but has no clues.

The only way to win is to **talk**: Mission Control describes the target room out loud over the
built-in voice chat, On Site rearranges it, and Mission Control checks the result. Every round
earns XP, levels and achievements, and players can add friends, chat with them and compare
themselves on a leaderboard.

### Key features

- Live 2-player game made in **Godot 4**, exported to WebAssembly and embedded in the website
- Lobbies with join codes, roles, ready-up and countdown
- **Peer-to-peer voice chat** (WebRTC) between the two players of a lobby
- **Live transcript** of the conversation during a round, and **AI corrections** of your own
  mistakes after it
- Accounts with email + password, profile editing, profile pictures, online status
- Friends, **live text chat** between friends, public profiles
- Match history, XP, **levels, 13 achievements and a leaderboard**
- Whole interface in **4 languages** (en / de / pl / tr), accessible (WCAG AA contrast, keyboard,
  screen-reader labels)
- One HTTPS entry point (nginx), reachable from other computers on the same network

## Instructions

### Prerequisites

| Tool | Version | Notes |
|---|---|---|
| Docker + Docker Compose | Docker 24+ / Compose v2 | Docker Desktop must be running |
| make, openssl | any | preinstalled on macOS / most Linux |
| Google Chrome, Firefox or Microsoft Edge | latest stable | supported browsers |
| Godot | 4.x | **only** to change the game; the exported build is already in `frontend/public/` |
| Go | 1.26 | only to run the backend tests outside Docker |

### Run

```sh
git clone <this repository>
cd ft_transcendence
cp .env.example .env      # then set JWT_SECRET (long random string) and POSTGRES_PASSWORD
make up                   # builds, starts, applies migrations, prints the URLs
```

Open **https://localhost:8443** and accept the self-signed certificate once.
`make up` also prints the address for a second computer on the same network
(`https://<host-ip>:8443`), so two people can play on two machines.
A step-by-step guide for two-PC testing and troubleshooting is in [SETUP.md](SETUP.md).

### Configuration (`.env`)

| Variable | Purpose |
|---|---|
| `JWT_SECRET` | **required** – signs the login tokens |
| `POSTGRES_PASSWORD` | **required** – database password |
| `POSTGRES_USER` / `POSTGRES_DB` | database user and name (default `transcendence`) |
| `HTTPS_PORT` / `HTTP_PORT` | nginx ports (8443 / 8000; above 1024 for rootless Docker) |
| `VITE_API_URL` | leave **empty** – the site talks to the address it was opened from |
| `VOICE_REQUIRED` | `false` lets you ready up without a microphone (testing from the Godot editor) |
| `VITE_STUN_URLS` | optional STUN servers for voice chat across different networks |
| `COMPOSE_PROFILES=turn`, `TURN_*`, `VITE_TURN_URLS` | own STUN/TURN server (coturn) for networks that block voice connections, see `.env.example` |
| `SONIOX_API_KEY` / `SONIOX_MODEL` | optional – live transcript (speech to text, model `stt-rt-v6`) |
| `OPENAI_API_KEY` / `OPENAI_REVIEW_MODEL` | optional – AI corrections after a round (`gpt-4o-mini`) |

Without both keys the transcript and the corrections are switched off; the game itself works the same.

### Useful commands

```sh
make up        # build and start everything (+ migrations)
make down      # stop everything
make restart   # after changing .env
make logs      # follow all logs
make url       # print the addresses to open
make test      # backend tests without the database (go test ./...)
make test-db   # all backend tests, including the database tests
make health    # check the backend and the database through HTTPS
make migrate   # re-apply the SQL migrations (they are idempotent)
```

`make test-db` runs all backend tests **including the database tests** against the running
Postgres (after `make up`). Postgres is not published to the host, so the tests run in a Go
container on the project's internal Docker network.

---

## Team Information

| Member | Role(s) | Responsibilities |
|---|---|---|
| **gzovkic** | Product Owner, Developer | Godot game, game networking, voice chat, HTTPS/LAN hosting, match history & XP, chat, levels & achievements |
| **dreule** (Daniel) | Technical Lead, Developer | Backend core: Echo API, authentication, lobbies & matchmaking, role resolution, Docker/DB setup, WebRTC signalling |
| **mimalek** (Miguel) | Project Manager, Developer | Frontend: landing page, dashboard, design system, accessibility, interface translations, profiles, avatars, friends UI, legal pages |
| **ykhattab** (Yousef) | Developer, game concept | Original game idea, project foundation (Docker setup, CI), first version of the realtime WebSocket hub, server-side round state (object positions, objectives, round timer), live transcript & AI corrections |
| **apregitz** (Anakin) | Developer | Two-factor login (TOTP), reconnect after a dropped connection, monitoring (Prometheus, Grafana, Alertmanager), Adminer |

## Project Management

- **Organisation:** we did not use an issue board. Tasks were discussed, split and agreed on
  directly in our team chat; each member took ownership of their area (see *Team Information*)
  and reported progress there.
- **Tools:** GitHub (repository `ft_transcendence`), feature branches + pull requests
  (`feature/*`, `frontend/*`, `godot/*`), GitHub Actions CI.
- **Communication:** a WhatsApp group chat for daily coordination, decisions and code-review
  requests.
- **Quality:** every pull request runs CI: Go tests, a production build of the frontend
  (`vue-tsc` type check + `vite build`) and `docker compose config` validation
  (`.github/workflows/ci.yml`).

## Technical Stack

| Layer | Technology | Why |
|---|---|---|
| Frontend | **Vue 3** + Vue Router, TypeScript, Vite | component framework with a small API; TypeScript catches i18n key and API type mistakes at build time |
| Styling | Own design system (CSS custom properties + 12 `Base*` components) | consistent colours/typography without a heavy UI kit |
| Game | **Godot 4** (GDScript), Web export (WASM) | a real game engine for the interactive room; runs in an `<iframe>` inside the site |
| Backend | **Go** + **Echo** | fast, simple concurrency (goroutines) for many WebSocket connections |
| Realtime | WebSockets (`coder/websocket`) | lobby updates, game messages, chat delivery, voice signalling |
| Voice | **WebRTC** (browser to browser) | audio never goes through our server – low latency, no media server needed |
| Database | **PostgreSQL 17** with `pgx` | relational data (users, friendships, rounds) with real constraints and transactions |
| Auth | bcrypt + JWT (HS256, 24 h) | standard, salted password hashing; stateless sessions |
| Entry point | **nginx** (TLS) | one HTTPS address for site, API and WebSockets – browsers only allow the microphone on HTTPS |
| Runtime | Docker Compose, Makefile | one command to start everything |

---

## Database Schema

PostgreSQL 17. All tables are created by the SQL files in `backend/sql/migrations/` (applied in
order by `make migrate`; every file is safe to run again). Every foreign key to `users` uses
`ON DELETE CASCADE`.

```mermaid
erDiagram
    users ||--o{ friendships : "requester / addressee"
    users ||--o| user_avatars : has
    users ||--o{ session_participants : plays
    game_sessions ||--o{ session_participants : has
    users ||--o{ game_sessions : hosts
    users ||--o{ direct_messages : "sends / receives"
    users ||--o{ user_achievements : unlocks
    users ||--o{ flashcards : owns
    game_sessions ||--o{ flashcards : "from round"

    users {
        uuid id PK
        varchar username UK "3-20 chars, unique ignoring case"
        varchar email UK "unique ignoring case"
        varchar password_hash "bcrypt"
        text totp_secret "NULL = 2FA off"
        int xp
        varchar learning_lang "en / de / pl / tr"
        timestamptz last_seen_at "heartbeat"
        timestamptz created_at
    }
    friendships {
        uuid id PK
        uuid requester_id FK
        uuid addressee_id FK
        varchar status "pending / accepted"
        timestamptz created_at
    }
    user_avatars {
        uuid user_id PK, FK
        bytea image
        varchar content_type "image/png / image/jpeg"
        timestamptz updated_at
    }
    game_sessions {
        uuid id PK
        varchar code UK "lobby join code"
        uuid host_user_id FK
        varchar game_mode
        varchar status "waiting / active / completed"
        varchar lang
        timestamptz started_at
        timestamptz ended_at
        varchar end_reason "solved / time_up / out_of_checks"
        int failed_checks
    }
    session_participants {
        uuid id PK
        uuid session_id FK
        uuid user_id FK
        varchar role "mission_control / on_site / NULL"
        boolean is_winner
        int score_delta "XP earned"
    }
    direct_messages {
        uuid id PK
        uuid sender_id FK
        uuid recipient_id FK
        text body "1-1000 chars"
        timestamptz created_at
        timestamptz read_at
    }
    user_achievements {
        uuid user_id PK, FK
        varchar achievement_id PK
        timestamptz unlocked_at
        timestamptz seen_at
    }
    flashcards {
        uuid id PK
        uuid user_id FK
        uuid session_id FK
        text original_phrase
        text corrected_phrase
        text explanation
        int mastery_level
    }
```

| Table | Key fields and rules | What it stores |
|---|---|---|
| `users` | `id UUID PK`, `username VARCHAR(50)`, `email VARCHAR(255)` – both **unique ignoring case** (unique indexes on `LOWER(...)`, so `Anna` and `anna` are the same user), `password_hash` (bcrypt), `totp_secret TEXT` (NULL = two-factor login off), `xp INT`, `learning_lang VARCHAR(5)` (default `de`), `last_seen_at`, `created_at` | accounts, total XP, online status (last heartbeat) |
| `friendships` | `requester_id`, `addressee_id` → users, `status` (`pending` / `accepted`), `created_at`; CHECK: not yourself; a unique index on the *unordered* pair (`LEAST`/`GREATEST`) allows only one row per two users | friend requests and friendships; a declined request is deleted, so it can be sent again |
| `user_avatars` | `user_id PK` → users, `image BYTEA`, `content_type`, `updated_at` | profile pictures (re-encoded by the backend, no metadata); `updated_at` changes the picture URL so browsers reload it |
| `game_sessions` | `id UUID PK`, `code VARCHAR(8) UNIQUE`, `host_user_id` → users, `game_mode`, `status` (`waiting` → `active` → `completed`), `lang`, `started_at`, `ended_at`, `end_reason` (`solved` / `time_up` / `out_of_checks`), `failed_checks` | one lobby = one round |
| `session_participants` | `session_id` → game_sessions, `user_id` → users, UNIQUE (`session_id`, `user_id`); `role` (`mission_control` / `on_site`, NULL until chosen), `is_winner`, `score_delta` (XP earned) | who played which round in which role; each role can be taken only once per round – checked inside a transaction that locks the lobby row (`FOR UPDATE`) |
| `direct_messages` | `sender_id`, `recipient_id` → users, `body TEXT` (CHECK 1–1000 chars), `created_at`, `read_at`; CHECK: not to yourself | friend chat; indexed per conversation and on unread messages |
| `user_achievements` | PK (`user_id`, `achievement_id`), `unlocked_at`, `seen_at` | unlocked achievements; `seen_at` drives the "unlocked!" pop-up |
| `flashcards` | `user_id` → users, `session_id` → game_sessions, `original_phrase`, `corrected_phrase`, `explanation`, `mastery_level` | the AI corrections a player got after a round (`mastery_level` is not used yet) |

Deleting an account cascades to friendships, messages, avatars, achievements and participations.
Finished rounds the user hosted are kept: the backend clears `host_user_id` first, so the rounds
stay in the other player's match history (shown as "with a deleted player").

---

## How it works

### Request flow

```
Browser ──HTTPS/WSS──► nginx :8443 ──► /api, /ws/*  ──► Go backend :8080 ──► PostgreSQL
                                  └──► everything else ► Vue site (+ Godot game in an iframe)
Browser ◄────────────── WebRTC audio (direct, peer-to-peer) ──────────────► Browser
```

The Godot game runs inside the website. It gets the login token from the page through
`postMessage` (origin-checked), so players never log in twice, and uses the same REST API and
WebSockets as the site.

### Lobby → round

1. A player creates a lobby (`POST /api/lobbies`) and gets a code from an unambiguous alphabet
   (no `0/O`, `1/I`). The second player joins with it. A lobby holds exactly 2 players.
2. Both connect to `/ws/lobby`, pick a role (each role only once – checked in a database
   transaction that locks the lobby) and press
   **Ready**. With `VOICE_REQUIRED`, ready-up is blocked until the player's microphone is connected.
3. When both are ready the server counts down 5…0 (cancelled if someone un-readies) and sends
   `lobby.started`. Both games switch to the round scene and join the room on `/ws`. The server
   resolves each player's role from the database, not from what the client claims.

### How the puzzle and the solution are calculated

The living-room puzzle (`game/games/livingroom/scripts/livingroom_puzzle.gd`) is generated
**deterministically from the lobby code**: both clients seed a random number generator with
`"livingroom:<code>:<purpose>"`, so they build the *same* puzzle without sending it over the network.

- The room is a **4 × 2 grid** (spots 0–7) with 4 items: lamp, plant, couch, table.
- **Target layout:** a seeded shuffle puts the 4 items on 4 of the 8 spots.
- **Start layout** (On Site): another shuffle, repeated until **no item starts on its target spot**.
- **Clues** (Mission Control): items are processed in a random order. For each item the generator
  prefers a *relative* clue to an item that is already placed ("left of / right of / above /
  below", only for direct neighbours), and falls back to an exact spot ("top row, place 2") when
  there is none. Because every clue is anchored on something already known, **the solution is
  always unique**. The clues are shuffled again before they are shown, and translated per
  language (with separate grammatical forms, e.g. Polish cases).
- **Checking:** On Site sends its layout (`game.layout`) after every move. When Mission Control
  presses *Check*, its client compares the layout with the target **item by item** (`correct`
  = items on the right spot). All 4 correct → solved; otherwise one of the **5 checks** is used up.
- The result goes to the server as `game.check_result`. The server **counts the wrong checks
  itself** (it does not trust the client's "attempts left") and ends the round on: solved, 5
  wrong checks, or the **5-minute timer** (+5 s grace, enforced by a server timer).

### Scoring, levels and achievements

- **XP per round** (`backend/internal/game/xp.go`), same for both players:
  solved = **50 + up to 50 speed bonus** (linear: full bonus for an instant solve, none at 5:00);
  lost = **10**.
- Saving a round (`db.FinishMatch`) happens in **one transaction** and only once per lobby
  (`FOR UPDATE` + `status <> 'completed'`), so a solved round cannot later turn into a timeout.
- **Levels** (`backend/internal/game/level.go`): each level needs 100 XP more than the previous
  one – level 2 at 100 XP, 3 at 300, 5 at 1000, 10 at 4500 (`100 · (L−1) · L / 2`).
- **Achievements** (`backend/internal/game/achievements.go`) are computed from the player's
  completed rounds with one SQL query (`db.GetPlayerStats`): rounds, wins, losses, fastest solve,
  flawless solve, best win streak (gaps-and-islands with a window function), languages played,
  played with a friend. Newly reached ones are inserted into `user_achievements`; once unlocked,
  they stay unlocked.

| Achievement | Rule | Achievement | Rule |
|---|---|---|---|
| First steps | finish 1 round | On a roll | 3 solves in a row |
| Room ready! | solve 1 round | Regular | finish 10 rounds |
| Learning curve | lose 1 round | Interior designer | solve 10 rounds |
| Quick thinker | solve in ≤ 2 min | Rising star | reach level 5 |
| Lightning fast | solve in ≤ 1 min | Expert | reach level 10 |
| Flawless | solve with 0 wrong checks | Polyglot | rounds in 2 languages |
| Team player | finish a round with a friend | | |

- **Leaderboard** (`GET /api/leaderboard?scope=global|friends`): `RANK()` over XP, then wins;
  returns the top 50 plus the caller's own row.

### Friends, presence and chat

- **Online status:** the open site sends a heartbeat every 30 s; a user counts as online if the
  last one is younger than 90 s.
- **Chat:** messages are **sent** with `POST /api/chat/:friendId/messages` (auth, validation,
  friends-only check, stored in `direct_messages`) and **delivered** over `/ws/chat`, which keeps
  a set of open connections per user (one per browser tab) and pushes each new message to both
  people. The socket reconnects with exponential backoff and reloads what was missed.

### Voice chat

The backend only relays the WebRTC setup messages (offer / answer / ICE candidates) between the
two players of a lobby on `/ws/voice`; the audio goes **directly between the browsers**. The
voice connection is separate from the game connection, so the call continues while the game
switches from the lobby to the round.

### Security

- Passwords: **bcrypt** (salted); the 72-byte bcrypt limit is checked on both sides.
- Sessions: JWT in the `Authorization` header; WebSockets authenticate with the token in their
  first message.
- All traffic goes through **HTTPS/WSS** (nginx, TLS): nginx is the **only published port**.
  The backend, the frontend dev server and Postgres are reachable only on the internal Docker
  network, and the plain-HTTP port (8000) only redirects to HTTPS.
- Every form is validated in the **frontend and the backend** with the same rules and messages
  (`frontend/src/validation/rules.ts` ↔ `backend/internal/validate`); the database adds CHECK and
  UNIQUE constraints on top.
- Uploaded pictures are decoded and re-encoded (PNG/JPEG only, ≤ 2 MB, ≤ 1024 px), which also
  removes metadata like GPS location.
- Credentials live in `.env` (git-ignored); `.env.example` documents them.

---

### Live transcript and corrections

1. When the countdown ends, the hub sends `round.started` on the voice socket. Each browser asks
   `POST /api/lobbies/:code/transcription-session` for a **single-use Soniox key** (valid 60 s, the
   real key stays on the server) and streams **its own microphone** to Soniox.
2. Every finished sentence goes back over the voice socket (`voice.transcript`). The hub takes the
   speaker from the login token, keeps the line in memory and shows it to both players.
3. When the round is saved, the hub sends `round.finished`. Each browser asks
   `POST /api/lobbies/:code/review`: the backend sends the conversation to OpenAI and **streams**
   the answer back, up to 3 lines `what you said ||| better ||| why`, which appear one by one.
   They are saved in `flashcards`. The conversation itself is never written to the database and
   is deleted from memory 30 minutes after the round.

Rate limits per player: one review per round, 10 reviews and 20 transcription sessions per hour.

## Features List

| Feature | Description | Who |
|---|---|---|
| Landing page, login / register modal | marketing page, accessible dialog | Miguel |
| Accounts & authentication | register, login, JWT, validation, change password, delete account | Daniel, Miguel |
| Profile & avatars | edit profile, upload/remove picture with default initial | Miguel |
| Friends & online status | requests, accept/decline, remove, presence | Daniel, Miguel |
| Public profiles | other users' stats, level, achievements | Miguel, gzovkic |
| Lobbies & matchmaking | codes, join/leave, roles, ready, countdown, language per lobby | Daniel, gzovkic |
| The game (Godot) | menu, lobby, living-room puzzle, timer, checks, end screens, translations | gzovkic |
| Voice chat | WebRTC signalling and browser audio | gzovkic, Daniel |
| Live transcript & AI corrections | Soniox speech to text during the round, streamed OpenAI corrections after it | ykhattab |
| Text chat | friends-only live messages, unread counters | gzovkic |
| Match history & XP | saved rounds, XP formula, history list | gzovkic, Daniel |
| Levels, achievements, leaderboard | see "Scoring" above | gzovkic |
| Design system | tokens, 12 base components, own icon set | Miguel |
| Accessibility | skip link, focus handling, contrast, live announcements | Miguel |
| Translations | en / de / pl / tr for the site and the game | Miguel, gzovkic |
| Privacy Policy & Terms of Service | linked in every footer | Miguel |
| HTTPS & LAN play | nginx TLS, `make url` | gzovkic, Daniel |
| Docker, migrations, CI | one-command start, GitHub Actions | Daniel, gzovkic, ykhattab |
| Two-factor login | optional authenticator-app codes (TOTP), enabled/disabled in the profile, asked for at login | Anakin |
| Reconnect | a dropped player's role is kept for 30 s; the game rejoins the round automatically | Anakin |
| Monitoring | Prometheus (nginx exporter, alert rules), Alertmanager, Grafana dashboard; Adminer for the database | Anakin |

---

## Modules

**Total implemented: 25 points** – counted: **19** (14 required + 5 bonus; the subject caps the bonus at 5 points).

| # | Module | Type | Pts | Who |
|---|---|---|---|---|
| 1 | Web – Frontend + backend framework | Major | 2 | Miguel, Daniel |
| 2 | Web – Real-time features with WebSockets | Major | 2 | Daniel, gzovkic, ykhattab |
| 3 | Web – Users interact with other users (chat, profiles, friends) | Major | 2 | Miguel, Daniel, gzovkic |
| 4 | User Management – Standard user management | Major | 2 | Miguel, Daniel |
| 5 | Gaming – Complete web-based game | Major | 2 | gzovkic, ykhattab |
| 6 | Accessibility – Multiple languages (4) | Minor | 1 | Miguel, gzovkic |
| 7 | Web – Custom design system | Minor | 1 | Miguel |
| 8 | User Management – Game statistics & match history | Minor | 1 | gzovkic |
| 9 | Gaming – Gamification system | Minor | 1 | gzovkic |
| 10 | Module of choice – Peer-to-peer voice chat (WebRTC) | Major | 2 | gzovkic, Daniel |
| 11 | Artificial Intelligence – Complete LLM system interface | Major | 2 | ykhattab |
| 12 | Artificial Intelligence – Voice/speech integration | Minor | 1 | ykhattab |
| 13 | User Management – Complete 2FA system | Minor | 1 | Anakin |
| 14 | Gaming – Remote players | Major | 2 | Anakin, ykhattab |
| 15 | Devops – Monitoring with Prometheus and Grafana | Major | 2 | Anakin |
| 16 | Accessibility – Support for additional browsers | Minor | 1 | gzovkic |
| | **Total** | | **25** | |

### 1. Frontend + backend framework (Major, 2)
**Why:** a framework on both sides gives structure (routing, components, middleware) for a team of three.
**How:** Vue 3 single-page app with Vue Router (lazy-loaded routes, auth guards) in `frontend/`;
Go **Echo** in `backend/` with route groups, auth middleware and recovery middleware (`backend/cmd/api/main.go`).

### 2. Real-time features with WebSockets (Major, 2)
**Why:** lobbies, the game and chat must update instantly for both players.
**How:** `backend/internal/hub` keeps all live lobbies, rooms and chat connections in memory
behind a mutex. Lobby updates are broadcast to every watcher; game messages are relayed
between the two roles; disconnects remove the player and notify the other one
(`player.disconnected`); the chat socket reconnects automatically with backoff.

### 3. Users interact with other users (Major, 2)
**Why:** the game is social – you play with friends.
**How:** **chat** (Chat tab, friends-only, stored + delivered live), **profiles** (own and public
`/dashboard/profile/:username` with stats, level and achievements), **friends** (send / accept /
decline / remove, friends list with online status).

### 4. Standard user management (Major, 2)
**How:** users update username, email, learning language and password; upload a profile picture
(default: initial on a gradient); add friends and see their online status (heartbeat, see above);
a profile page shows all of it.

### 5. Complete web-based game (Major, 2)
**Why:** the core of the project – a game that needs real conversation in the target language.
**How:** the Godot living-room puzzle described in *How it works*: live 2-player matches,
clear rules (5 minutes, 5 checks, all 4 items on their spot) and clear win/loss conditions
(`solved` vs. `time_up` / `out_of_checks`). It is **cooperative**: both players win or lose together.

### 6. Multiple languages (Minor, 1)
**How:** own small i18n system (`frontend/src/i18n`): English, German, Polish, Turkish with plural
rules (`Intl.PluralRules`), a language switcher in every header, saved choice, and **type-checked
keys** – a missing translation in any language fails the build. Backend error messages are mapped
to translations. The Godot game has its own translation tables and its own language selector in
the main menu.

### 7. Custom design system (Minor, 1)
**How:** colour, typography, radius and shadow **tokens** in `frontend/src/style.css`, an own line
**icon set** (`BaseIcon`), and reusable components: `BaseButton`, `BaseInput`, `BaseSelect`,
`BaseCard`, `BaseModal`, `BaseAlert`, `BaseBadge`, `BaseAvatar`, `BaseIcon`, `BaseSkeleton`,
`BaseEyebrow`, `BrandBolt`.

### 8. Game statistics & match history (Minor, 1)
**How:** wins, losses, win rate, XP and **level** per player, **rank** on the leaderboard; match history with date,
language, role, duration, result, XP and **who you played with** (the teammate, linked to their
profile – the game is cooperative, so the other player is a teammate, not an opponent);
**achievements with progress**; **leaderboard**
(global / friends).

### 9. Gamification (Minor, 1)
**How:** three connected systems, all **stored in the database**: **XP/levels**,
**13 achievements**, **leaderboards**. Visual feedback: level progress bar, achievement progress
bars, an "Achievement unlocked" pop-up after a round. Rules are listed in the table above and
shown in the app.

### 10. Module of choice – Peer-to-peer voice chat (Major, 2)
**Why we chose it:** LingoDash is about *speaking* a language. Without voice the game cannot be
played – Mission Control has to describe the room out loud.

**Technical challenges:**
- WebRTC needs a **signalling channel**: we built one on our own WebSocket hub (`/ws/voice`)
  that relays offers, answers and ICE candidates only between members of the same lobby
  (membership is checked against the database).
- Browsers only allow the **microphone on HTTPS** → we added nginx with TLS and made the whole
  app (site, API, game, WebSockets) work through one HTTPS address, also from other computers
  on the LAN.
- The call must **survive scene changes**: voice runs on its own connection, independent of the
  lobby and game sockets, and the Godot game learns the voice status from the website via
  `postMessage`.
- **Game rule integration:** a player can only ready up once their microphone is connected,
  tracked on the server (`voice.status`).
- Optional STUN configuration for players on different networks.

**Why Major:** it touches every layer (Go signalling server, browser WebRTC/media APIs, nginx/TLS,
the Godot ↔ website bridge, lobby rules) and is the feature the whole game depends on – it is far
more than a "use a library" task.

### 11. Complete LLM system interface (Major, 2)
**Why:** the point of the game is to get better at speaking, so after each round every player gets
feedback on what *they* said.
**How:** `backend/internal/handler/speech.go`. The backend builds the prompt (the round's
conversation and the rules: only the caller's lines, at most 3 corrections, a fixed
`said ||| better ||| why` format, low temperature), calls OpenAI with `stream: true` and passes
every piece on to the browser as it arrives (`X-Accel-Buffering: no` so nginx does not hold it
back). The browser shows each correction as soon as its line is complete.
**Error handling:** no key → feature off; OpenAI down → 502; stream breaks → the browser shows an
error; lines in the wrong format are skipped. **Rate limiting:** `ratelimit.go` (see above).

### 12. Voice/speech integration (Minor, 1)
**Why:** the corrections need to know what was said, and seeing your own words while you speak
helps. Different from module 10: that one carries audio between the players, this one turns
speech into text.
**How:** each browser streams its own microphone to Soniox over a WebSocket with a single-use key
from our backend. Soniox gets the round's language only as a *hint*, so mistakes and words in
another language are written down as spoken. Sentences Soniox was unsure about (coughs, noise)
are dropped. We first used OpenAI's transcription, but it sometimes guessed whole sentences in
other languages from short noises.

### 13. Complete 2FA system (Minor, 1)
**Why:** a stolen password alone should not be enough to take over an account.
**How:** optional authenticator-app codes (TOTP, `pquerna/otp`) in
`backend/internal/handler/twofactor.go`: create a secret (QR code), enable it by confirming a code,
disable it again; the secret is stored in `users.totp_secret`. Login asks for the code when 2FA is
on, with a lockout after repeated wrong codes. Managed in the profile (`TwoFactorCard`), translated
into all 4 languages.

### 14. Remote players (Major, 2)
**Why:** the two players sit at different computers and must play the same round in real time.
**How:** both players connect to the game room over WebSockets (module 2) and the round state lives
on the server. **Disconnections:** the hub keeps a dropped player's role for 30 s
(`ReconnectGrace`) and tells the partner (`player.disconnected` / `player.reconnected`) instead of
ending the round. **Reconnection logic:** the Godot game rejoins the round automatically after a
connection drop, so a short network hiccup does not cost the match.

### 15. Monitoring with Prometheus and Grafana (Major, 2)
**Why:** to see if the site is up and how much traffic nginx handles, and to get alerted when a
service goes down.
**How:** **Prometheus** (`prometheus/prometheus.yml`) collects metrics; **exporter:**
`nginx-prometheus-exporter` turns nginx's `stub_status` into metrics; **alerting:** an
`InstanceDown` rule (`prometheus/alerts.rules.yml`) sent to **Alertmanager**; **Grafana** with a
provisioned data source and custom dashboard (`grafana/provisioning`), protected by an admin
password from the env file (`GF_SECURITY_ADMIN_PASSWORD`). Adminer is added for looking into the
database.

### 16. Support for additional browsers (Minor, 1)
**Why:** players should not be forced to install Chrome just to play a round with a friend.
**How:** besides Chrome, the whole site and the game were tested and fixed in **Firefox** and
**Microsoft Edge**: login and 2FA, profile and avatar upload, friends and chat, lobbies, the Godot
game (WebAssembly export), WebRTC voice chat, the live transcript and the corrections. The UI uses
the same design system and standard web APIs everywhere, so it looks and behaves the same in every
supported browser.
**Browser-specific limitations:** see [Known Limitations](#known-limitations) (Firefox
WebAssembly warning, self-signed certificate warning).

---

## Individual Contributions

### gzovkic
- The complete **Godot game**: main menu, lobby and pre-game lobby scenes, the living-room puzzle
  (generation, clues, checks, timer, end screens), game translations, web export, the bridge to the
  website (login token, voice status).
- **WebRTC voice chat** (browser side and voice hub), **HTTPS/LAN hosting** with nginx.
- Match history, XP, round saving; **chat**, **levels, achievements and leaderboard**.

### dreule (Daniel)
- **Backend core:** migration to Echo, register/login with validation, JWT, CORS.
- **Lobbies & matchmaking:** create / list / join / leave, join codes, role selection and
  server-side **role resolution**, lobby language.
- WebRTC **signalling** in the hub, TLS setup, Docker database readiness and migration startup.
- *Challenges:* never trusting the client's role → roles are read from the database on room join.

### mimalek (Miguel)
- **Frontend:** landing page, dashboard (overview, friends, profile, public profiles), play page.
- **Design system**, **accessibility** (skip link, focus trap in dialogs, WCAG AA contrast,
  page-change announcements), **loading states**.
- **Interface translations** (en/de/pl/tr) and the language switcher.
- **Profile pictures** (upload, re-encoding in the backend), **online status**, friends UI,
  account deletion, **Privacy Policy and Terms of Service**.
- *Challenges:* longer German/Polish texts broke layouts → layouts reworked for every language.

### ykhattab (Yousef)
- **Game concept:** started the project and proposed the idea it is built on, a cooperative game
  for language learners, inspired by *Keep Talking and Nobody Explodes*: one player has the
  information, the other has the controls, so the only way to win is to talk in the language they
  are learning.
- **Project foundation:** dockerized project setup (backend + frontend containers, Makefile) and
  the first **GitHub Actions CI** checks.
- **Realtime foundation:** the first version of the WebSocket hub – room join with acknowledgement,
  in-memory rooms, assigning the two roles and releasing a role when its player disconnects.
- **Server-side round state:** object positions stored per room, objectives modelled as data and
  evaluated on the server, round completion broadcast to both players, and the **round timer**
  (deadline stored when the room fills, expiry on the server).
- **Live transcript and AI corrections** (modules 11 and 12): transcription sessions with
  Soniox, the transcript in the hub, the streamed OpenAI review with rate limiting, the
  conversation panel and the corrections card, and the privacy policy section about it.
- *Challenges:* a transcription that writes down learners' mistakes instead of fixing them, and
  noise turning into invented sentences → compared speech-to-text services and switched to Soniox,
  dropping low-confidence sentences.

### apregitz (Anakin)
- **Two-factor login (TOTP):** migration (`users.totp_secret`), backend routes to create a secret
  and enable / disable it (`backend/internal/handler/twofactor.go`, `pquerna/otp`), lockout after
  repeated wrong codes, the login flow, the `TwoFactorCard` in the profile and translations.
- **Reconnect:** the hub keeps a dropped player's role for 30 s (`ReconnectGrace`) and tells the
  partner (`player.reconnected`); the Godot game rejoins the round after a connection drop.
- **Monitoring:** Prometheus with the nginx exporter and an `InstanceDown` alert rule,
  Alertmanager, a provisioned Grafana dashboard; an Adminer container for the database.

---

## Resources

- Vue 3 – https://vuejs.org/guide/ · Vue Router – https://router.vuejs.org/
- Vite – https://vite.dev/guide/
- Echo – https://echo.labstack.com/docs
- pgx – https://github.com/jackc/pgx · PostgreSQL – https://www.postgresql.org/docs/17/
- coder/websocket – https://github.com/coder/websocket
- WebRTC – https://developer.mozilla.org/en-US/docs/Web/API/WebRTC_API
- Godot 4 docs, Web export – https://docs.godotengine.org/en/stable/tutorials/export/exporting_for_web.html
- WCAG 2.1 – https://www.w3.org/TR/WCAG21/
- nginx WebSocket proxying – https://nginx.org/en/docs/http/websocket.html
- JWT – https://jwt.io/introduction · bcrypt – https://pkg.go.dev/golang.org/x/crypto/bcrypt
- Soniox real-time transcription, temporary API keys – https://soniox.com/docs/stt/rt/real-time-transcription
- OpenAI Chat Completions streaming – https://platform.openai.com/docs/api-reference/chat-streaming
- MediaRecorder – https://developer.mozilla.org/en-US/docs/Web/API/MediaRecorder
- Streaming fetch responses – https://developer.mozilla.org/en-US/docs/Web/API/Streams_API/Using_readable_streams

### How AI was used

<!-- TODO: every member should check and complete this part honestly for their own work. -->

- **Claude Code (Anthropic)** was used by gzovkic to:
  - review the project against the subject and the evaluation sheet and list missing or
    half-done modules.

- **Claude Cowork** was used by dreule as a reviewer and explainer.
  Every code change was typed and tested by dreule himself. Claude was used to:
  - clarify backend architecture concepts before building them (structure of the Echo API
    with handlers / middleware / db layers, the in-memory WebSocket hub with rooms and roles,
    why roles are resolved from the database instead of trusting the client)
  - explain concepts before implementing them (WebRTC signalling: offer / answer / ICE,
    TLS termination with nginx, WebSocket origin checks)
  - review pull requests, e.g. the session role resolution (#21), and point out bugs
    (missing `game_sessions` update in `FinishMatch`, wrong JSON tag)
  - help debug problems, e.g. a teammate's failing register request (multi-line `curl`
    sent no body) and an invalid `docker-compose.yml` (service at the wrong level)
  - suggest test cases for the WebSocket room lifecycle and how to make the hub testable
    (injectable allowed origins instead of a hardcoded `localhost:5173`)
  - check the module list and mandatory requirements against the subject

- **Claude Code (Anthropic)** was used by ykhattab as a pair programmer for the live transcript and
  the AI corrections. Claude was used to:
  - research and compare speech-to-text services (OpenAI, Soniox, ElevenLabs, Deepgram) for
    learners' speech, before choosing Soniox after testing it
  - write code from his design in small, reviewable commits (Go handlers, hub changes, Vue
    composable)
  - explain concepts along the way (temporary API keys, streaming responses, server-sent events,
    WebSocket audio streaming)
  - check the module against the subject and the evaluation sheet

  He tested and reviewed the code file by file, and simplified it before submitting (removed
  unused code and outdated comments).

- **Claude (Anthropic)** was used by mimalek as a development assistant and reviewer.
  Claude was used to:
- improve and refactor repetitive CSS styling to keep the design consistent and maintainable
- review Vue components and suggest improvements to code structure and reusability
- identify potential accessibility issues and suggest improvements
- explain concepts and help troubleshoot frontend bugs during development

- **Claude (Anthropic)** was used by apregitz to verify his work and to explain concepts
  before implementing them.


## Known Limitations

- The game currently has one scenario (living room); `tag_the_price` and `walk_and_talk` are
  placeholders.
- Voice chat between different networks may need a STUN/TURN server (`VITE_STUN_URLS`); school
  networks often block peer-to-peer traffic.
- The certificate is self-signed, so each browser shows a warning once.
- **Firefox** sometimes shows a warning when the game loads, because the browser's WebAssembly
  support is older than what the Godot web export expects. The warning can be dismissed and the
  game still runs; updating Firefox to the latest version usually removes it.
