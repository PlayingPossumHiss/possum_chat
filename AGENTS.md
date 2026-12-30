# AGENTS.md

Desktop app for Linux (Fyne GUI) + a local HTTP widget server (gin). It scrapes live chat from several streaming/donation sources and serves the merged stream as an OBS browser-source overlay. The desktop window is the operator console; the web page is what viewers/streamer see.

Module path: `github.com/PlayingPossumHiss/possum_chat` (Go 1.27).

## What the app does (runtime behavior)

1. On start it loads `./config.json` (creates it with defaults if absent), initializes the logger, starts a `gocron` scheduler, runs the gin HTTP server in a goroutine, then opens the Fyne desktop window (`ShowAndRun`, blocking).
2. The operator (streamer) opens the GUI, enters a key per source (channel name / token), and toggles each source on/off. Toggling a source calls `Scraper.Run(ctx)` / `Scraper.Stop()`.
3. Each scraper connects to its source, buffers incoming chat messages, and (where supported) tracks the current viewer count.
4. A background job (`ask_watchers_for_messages`) drains every scraper's buffer every 30 ms and pushes the messages into a single in-memory `message_queue`.
5. The widget page polls `/api/v1/messages` and renders the merged chat plus per-source online counts.
6. The streamer can run a chat poll (`--vote variant1;variant2`); viewers vote by number and the results render on a separate `/widget.html` page (see [Voting](#voting)).
7. The streamer can show arbitrary text on the same widget page with `--message` (see [Text](#text)).
8. Donations become auction lots: the streamer runs the auction from `/auction_app.html` and spins the wheel on `/auction_wheel.html`; while an auction has variants, the widget shows a rotating `Аук (MM:SS): (NN%) name` line (see [Auction](#auction)).
9. Optionally, per-source chat statistics (online / comments / unique authors) are appended to a CSV file every N minutes (see [Statistic](#statistic)).

## Commands

Use the Makefile targets; they encode non-obvious flags.

- `make test` — `go test ./...`
- `make lint` — downloads golangci-lint `v2.13.2` into `./bin/` then runs `./bin/golangci-lint run --fix` (writes fixes; run before committing)
- `make cover` — `go test -timeout 240s -short -count=1 -coverpkg=./... -coverprofile=coverage.out ./...`, opens the HTML coverage report, then removes `coverage.out`
- `make build-app` — `go build -o ./possum_chat ./cmd/main.go` then tars `possum_chat` + `static/`
- `make install-deps` — installs `minimock` into `./bin/` (once per checkout)
- `make mock-generate` — regenerates mocks from interfaces (see below)

Single test: `go test ./internal/use_case/list_messages/... -run TestUseCase_ListMessages`

Entrypoint is `cmd/main.go`. Run via `go run ./cmd/main.go` or the built binary.

## Architecture

Manual DI composition root in `internal/container/` (`Container` with lazy singleton getters — `getXxx()` methods). Wire new services/use-cases there.

- `internal/entity` — shared structs & enums (message, config, scraper state, auction variant, statistic element, language constants)
- `internal/service` — business services (settings, message_queue, logger, language_provider, app_updater, scrapers, hooks, hooks/vote, hooks/text, election, screen_title, auction, timer, statistic, csv_saver)
- `internal/use_case` — use cases (list_messages, get_online, get_style, run_watch_scrapers, send_test_messages, widget_bottom_text)
- `internal/api` — gin HTTP handlers (self API + widget)
- `internal/ui` — Fyne desktop UI
- `internal/infra/clients/<source>` — external API/WS clients (one per source: youtube, twitch, kick, vk_play_live, donation_alerts, github)
- `internal/service/scrapers/<source>` — scrapers wrapping the clients
- `internal/utils/time` — `Clock` interface (`Now() time.Time`) injected for deterministic tests

Settings live in `internal/service/settings`; config is loaded/validated/migrated there. All settings can be changed from the UI (except logging level/path, which are edited in `config.json`).

## Data flow & message lifecycle

```
source (YouTube/Twitch/Kick/VK Play Live/Donation Alerts)
   └─ infra client  ──►  scraper (buffers messages + online count)
                              │  GetMessages() drains buffer every 30 ms
                              ▼
                     run_watch_scrapers.UseCase
                              ▼
                     message_queue.Service  (single in-memory queue)
                              │
   ┌──────────────────┬───────────────────┬──────────────────┐
   ▼                  ▼                   ▼                  ▼
 list_messages      get_online         send_test_messages  hooks.Service
 UseCase            UseCase            UseCase (GUI test)      │
       │               │                              ┌───────┼────────┬─────────────┬───────────────┐
       ▼               ▼                              ▼       ▼        ▼             ▼               ▼
      GET /api/v1/messages (gin)  ──►  static/messages.html   vote hook  text hook  auction hook  statistic hook
                                        + messages.js (widget)      │          │           │              │
                                                                    ▼          ▼           ▼              ▼
                                                        election.Service  screen_title  auction.Service  statistic.Service
                                                                    │          │           │              (CSV every N min)
                                                                    └────┬─────┘           │
                                                                         ▼                 │
                                               widget_bottom_text.UseCase ◄────────────────┘ (+ timer.Service)
                                                                         ▼
                                                          GET /api/v1/widget_content

(commands pages) GET/POST /api/v1/command/{message,start_election,stop_election}
      └─►  screen_title.Service / election.Service (напрямую, минуя hooks)
```

- Scrapers keep an internal `messages []entity.Message` buffer. `GetMessages()` returns a clone and resets the buffer to nil (drain semantics).
- `message_queue.PushMessages()` **overwrites `CreatedAt` with `clock.Now()`** so messages never appear mid-list when several scrapers produce at once.
- `message_queue.ListMessages(forLast)` returns messages younger than `View.TimeToHideMessage` by default, or younger than `forLast` when the query param is passed. It does NOT sort.
- `list_messages.UseCase.ListMessages()` sorts ascending by `CreatedAt` before returning (this is what the API serves).
- `message_queue.CleanOldMessages()` deletes messages older than `View.TimeToDeleteMessage` (no-op when it is `0`).
- Online count: `get_online.UseCase.GetOnline()` returns `map[entity.Source]int64`, but only when `View.ShowUserCount` is true and the scraper `Status() == ScraperStateActive`.
- `message_queue.PushMessages()` also passes every pushed message to the registered `entity.Hook` (the `hooks.Service`), asynchronously — one goroutine per message, the call wrapped in a 1 s timeout context; errors are logged. Hooks are wired in `container.getMessageQueueService()`.
- `internal/service/hooks.Service` (`hooks/hooks.go`) is the aggregate hook: it holds a list of `entity.Hook`s and its `Handle(ctx, message)` runs **all** of them, joining errors with `errors.Join`. It is built once in `container.getHookService()` from `[]entity.Hook{voter, texter, auctionService, statisticService}` (in that order) and is wired into `message_queue`. Because `getHookService` builds the statistic service, the CSV file is created lazily on the first `getMessageQueueService()` call.
- The vote hook (`internal/service/hooks/vote.Service`) implements `entity.Hook` and intercepts `--vote` commands, delegating vote state to `internal/service/election.Service` (see [Voting](#voting)).
- The text hook (`internal/service/hooks/text.Service`) implements `entity.Hook` and intercepts `--message` commands, delegating the text to `internal/service/screen_title.Service` (see [Text](#text)).
- The auction hook (`internal/service/auction.Service.Handle`) turns messages that carry a donation `Sum` into incoming variants or bids (see [Auction](#auction)).
- The statistic hook (`internal/service/statistic.Service.Handle`) counts comments and unique authors per source (see [Statistic](#statistic)).
- Hooks receive the message **as pushed** — `Sum` and `metainfo` items are available to them; `/api/v1/messages` serialises `metainfo` as plain `text`.

### Message model

`entity.Message` has `ID`, `Source`, `User`, `Content []MessageContentItem`, `CreatedAt`, `Sum *int64`. `Sum` is `nil` for ordinary chat messages and is set only by donation sources (Donation Alerts) to the **whole** amount in the donation currency (the fractional part is truncated) — `auction.Service.Handle` keys off it. `MessageContentItem` is `{Type (text|image|metainfo), Value}` — each source normalizes its native message (emotes/smiles become `image` items with absolute URLs) into this unified shape. `metainfo` is a text item that is *about* the message rather than the message itself (the `(100 ₽) ` donation prefix): it is rendered as text but excluded from the auction lot name. `entity.Source` order: `Youtube=1, Twitch, Kick, VkPlayLive, DonationAlerts, Internal`; `Source.String()` gives a human name (`youtube`, `twitch`, `kick`, `vk play`, `donation alerts`) used in the statistic CSV. `SourceInternal` is not a real chat source — it is no longer produced by any code path (the `do_command` use case that built it was removed); `common.IsMessageFromAdmin` still returns `true` for it.

## HTTP API

All served by gin in `internal/api/api.go` (release mode). Routes:

| Route | Handler | Notes |
|---|---|---|
| `GET /messages.html` | static | OBS widget page |
| `GET /messages_app.html` | static | mobile viewing page (scroll + error/warn badges) |
| `GET /commands_message_app.html` | static | mobile page to set the `--message` overlay text |
| `GET /commands_vote_app.html` | static | mobile page to start/stop a poll |
| `GET /js/messages.js` | static | messages JS (shared by `messages.html` and `messages_app.html`) |
| `GET /js/common.js` | static | shared XHR helper (`callApi`) for the commands pages |
| `GET /js/commands_message_app.js` | static | message-overlay page JS |
| `GET /js/commands_vote_app.js` | static | poll page JS |
| `GET /css/mobile_app.css` | static | mobile pages style (menu, disables the rotate trick) |
| `GET /auction_app.html` | static | auction operator page (variants + incoming donations, see [Auction](#auction)) |
| `GET /js/auction_app.js` | static | auction page JS (Vue 2 + Bootstrap 5 grid, HTML5 drag-and-drop) |
| `GET /css/auction_app.css` | static | auction page style (column widths, drop-target highlight) |
| `GET /auction_wheel.html` | static | auction wheel page (variants with chances, wheel, controls — see [Auction](#auction)) |
| `GET /js/auction_wheel.js` | static | wheel page JS (SVG wheel, spin animation) |
| `GET /css/auction_wheel.css` | static | wheel page style (30/50/20 grid, rotor transform) |
| `GET /widget.html` | static | poll widget page |
| `GET /js/widget.js` | static | poll widget JS |
| `GET /css/widget.css` | static | poll widget style |
| `GET /img/*` | static | source icons |
| `GET /css/messages.css` | `cssMainStyleCss` | main style, read from `./static/css/simple_block.css` or `simple_no_bg.css` |
| `GET /css/custom_style.css` | `cssCustomStyleCss` | custom CSS from `View.CssStyle` |
| `GET /api/v1/messages` | `apiV1Messages` | messages + online counts |
| `GET /api/v1/logging_status` | `apiV1LoggingStatus` | `{error_count, warn_count}` |
| `GET /api/v1/widget_content` | `apiV1WidgetContent` | current poll results + bottom text: the `--message` text or the auction line (see [Voting](#voting), [Text](#text) and [Auction line in the widget](#auction-line-in-the-widget-widget_bottom_text)) |
| `POST /api/v1/command/message` | `apiV1CommandMessage` | set the `--message` overlay text from `{"text": "..."}` (see [Commands](#commands)) |
| `GET /api/v1/command/message` | `apiV1CommandMessageGet` | current `--message` text as `{"text": "..."}` — only the user text, never the auction line (prefills `commands_message_app.html`) |
| `POST /api/v1/command/start_election` | `apiV1CommandStartElection` | start a poll from `{"candidates": ["a","b"]}` |
| `POST /api/v1/command/stop_election` | `apiV1CommandStopElection` | clear/stop the poll |
| `GET /api/v1/auction/variants` | `apiV1AuctionVariants` | auction variants as an array (see [Auction](#auction)) |
| `GET /api/v1/auction/incoming_variants` | `apiV1AuctionIncomingVariants` | incoming variants as an array |
| `POST /api/v1/auction/variant` | `apiV1AuctionVariant` | add a variant from `{"name": "...", "sum": 123}` |
| `POST /api/v1/auction/incoming_variant` | `apiV1AuctionIncomingVariant` | add an incoming variant from `{"name": "...", "sum": 123}`, returns `{"id": "<uuid>"}` |
| `DELETE /api/v1/auction/variant/:id` | `apiV1AuctionDeleteVariant` | delete a variant by `int` id |
| `DELETE /api/v1/auction/incoming_variant/:id` | `apiV1AuctionDeleteIncomingVariant` | delete an incoming variant by uuid |
| `POST /api/v1/auction/incoming_to_variant` | `apiV1AuctionIncomingToVariant` | merge incoming into a variant from `{"incoming_id": "<uuid>", "to_variant": 2}` |
| `POST /api/v1/auction/variant/:id/add_sum` | `apiV1AuctionAddSum` | add `{"delta": N}` (may be negative) to a variant's sum, returns `{"sum": N}`; `400` if it would go below zero, `404` if the variant does not exist |
| `POST /api/v1/auction/variant/:id/rename` | `apiV1AuctionRename` | rename a variant from `{"name": "..."}` (trimmed, non-empty); `400` on empty name / bad id, `404` if the variant does not exist |
| `POST /api/v1/auction/out_one_variant` | `apiV1AuctionOutOneVariant` | knock out one random variant, returns `{"id": N}` |
| `POST /api/v1/auction/choose_winner` | `apiV1AuctionChooseWinner` | pick a winner, returns `{"id": N}` |
| `POST /api/v1/auction/reset_outs` | `apiV1AuctionResetOuts` | clear the `is_out` flag on every variant |
| `POST /api/v1/auction/reset` | `apiV1AuctionReset` | clear the auction: all variants and incoming variants, `maxID` back to `0`; the timer is **not** touched. Returns `null` |
| `GET /api/v1/auction/timer` | `apiV1AuctionTimer` | auction countdown state: `{"seconds_left": N, "is_running": bool}` |
| `POST /api/v1/auction/timer/start` | `apiV1AuctionTimerStart` | start the countdown, returns `null` |
| `POST /api/v1/auction/timer/stop` | `apiV1AuctionTimerStop` | pause the countdown (remaining is kept), returns `null` |
| `POST /api/v1/auction/timer/set` | `apiV1AuctionTimerSet` | set the remaining time from `{"seconds": N}`; `400` if negative; `0` resets |
| `POST /api/v1/auction/timer/add_seconds` | `apiV1AuctionTimerAddSeconds` | add `{"delta": N}` (may be negative) to the remaining time, returns `null` |

`gin.Logger` skips the high-frequency polled routes: `/api/v1/messages`, `/api/v1/logging_status`, `/api/v1/widget_content`, `/api/v1/auction/variants`, `/api/v1/auction/incoming_variants`, `/api/v1/auction/timer`.

`GET /api/v1/messages` query param: `for_last` — a Go duration string (`time.ParseDuration`); overrides the hide window so the panel can show older messages.

Response shape:

```json
{
  "messages": [
    {
      "id": "youtube_...",
      "source": "youtube",                 // youtube|twitch|kick|vk_play_live|donation_alerts
      "user": "some_user",
      "message_content": [
        {"type": "text",  "value": "hello "},
        {"type": "image", "value": "https://.../emoji.png"}
      ],
      "created_at": "2026-01-01T12:00:00Z" // RFC3339
    }
  ],
  "online": [
    {"count": 123, "source": "twitch"}
  ]
}
```

`GET /api/v1/widget_content` response — `vote` is `[]` while no poll is active, `text` is `""` while neither a `--message` text nor an auction line is available:

```json
{
  "vote": [
    {"text": "variant1", "count": 3},
    {"text": "variant2", "count": 1}
  ],
  "text": "some text"        // or "Аук (04:59): (37%) вариант 2" while an auction runs
}
```

### Widget

- `http://127.0.0.1:8081/messages.html` — OBS overlay (default). Newest message at the bottom; when space runs out only recent ones remain. Online count block at the bottom. No error/warn badges.
- `http://127.0.0.1:8081/messages.html?for_last=1h` — show all messages from the last hour.
- `http://127.0.0.1:8081/messages_app.html?for_last=1h` — mobile viewing page. Scrollable list (the `rotate(180deg)` trick is disabled via `/css/mobile_app.css`), shows error/warn badges from `/api/v1/logging_status`, and has a nav menu (`Сообщения` / `Команды`).
- `http://127.0.0.1:8081/commands_message_app.html` — mobile page to set the `--message` overlay text (a text field + button that `POST`s `{"text": ...}` to `/api/v1/command/message`).
- `http://127.0.0.1:8081/commands_vote_app.html` — mobile page to start/stop a poll (add variants, `POST`s to `/api/v1/command/start_election` / `stop_election`).
- `http://127.0.0.1:8081/widget.html` — poll widget: renders the current `--vote` results (hidden while no poll is active, top-right) and the bottom text (hidden while empty) in the bottom-left corner (`class="text no_bg_text bottom_text"`, `font-size: 3rem`, stroked white text without a background). The bottom text is the `--message` text or, when there is none, the auction line. Polls `/api/v1/widget_content` every 250 ms.
- `http://127.0.0.1:8081/auction_app.html` — auction operator page; `http://127.0.0.1:8081/auction_wheel.html` — the wheel (see [Auction](#auction)).

`static/js/messages.js` is shared by `messages.html` and `messages_app.html`. It polls `/api/v1/messages` every **50 ms** (reverses the array in JS, updates a Vue 2 app) and `/api/v1/logging_status` every **1 s**. The "newest at bottom" behavior comes from the CSS `transform: rotate(180deg)` trick plus the JS `.reverse()`.

Both pages load Vue 2 from a CDN (`cdn.jsdelivr.net/npm/vue@2.7.16`), so they need internet access (unless cached).

## Voting (`--vote`)

Chat-driven polls. The streamer starts/ends them from their own chat, viewers vote by number, and the results render on `/widget.html`.

- **Start**: the streamer posts `--vote variant1;variant2` — variants are split on `;`.
- **Vote**: a viewer posts a message that is a single number (`1`, `2`, …); an optional leading `#` or `№` and surrounding spaces are trimmed.
- **End**: the streamer posts `--vote` (no arguments) — clears the poll.
- Only the streamer's own messages can start/end a poll. `vote.Service.isValidElectionRequest` matches `message.User` case-insensitively (`EqualFold`) against the configured `channel_name` per source; supported for Kick, Twitch, YouTube and VK Play Live (Donation Alerts returns `false`).
- Each user votes once per poll: `election.Service` dedupes by `(User, Source)` in the `voted` map.
- State lives in `internal/service/election.Service` (`candidates []entity.VoteResult`, `voted` map), mutex-protected (`sync.RWMutex`); `ElectionResult()` returns a copy under the lock, `StartElection`/`StopElection`/`Vote` mutate under the lock.
- The vote hook (`hooks/vote.Service`) is wired as an `entity.Hook` in `container.getHookService()`; the `election.Service` is the shared storage, injected into `api.New` as the `Voter` interface for `/api/v1/widget_content`.

## Text (`--message`)

Chat-driven text overlay. The streamer shows a line of text on `/widget.html` from their own chat; it renders in the bottom-left corner and takes priority over the auction line.

- **Set**: the streamer posts `--message some text` — everything after `--message ` is displayed.
- **Clear**: the streamer posts `--message` (no arguments) — the text is removed.
- Only the streamer's own messages can set/clear it: `text.Service.isValidTextRequest` matches `message.User` case-insensitively (`EqualFold`) against the configured `channel_name` per source; supported for Kick, Twitch, YouTube and VK Play Live (Donation Alerts returns `false`).
- State lives in `internal/service/screen_title.Service` (`message string`), mutex-protected (`sync.RWMutex`); `hooks/text.Service` delegates via `SetMessage` and `GetMessage` returns it.
- The text hook (`hooks/text.Service`) is wired as an `entity.Hook` in `container.getHookService()`; the `screen_title.Service` is the shared storage. `/api/v1/widget_content` no longer reads it directly — `widget_bottom_text.UseCase.Text()` returns the `--message` text first and falls back to the auction line (see [Auction line in the widget](#auction-line-in-the-widget-widget_bottom_text)).

## Commands

The mobile pages let the streamer control the overlay from a phone instead of typing `--` in chat. Two pages and four endpoints replace the old single `/api/v1/command` + `do_command` pipeline.

- `commands_message_app.html` → `POST /api/v1/command/message` with `{"text": "..."}` — sets the `--message` overlay text (`""` clears it). Handler `apiV1CommandMessage` binds the JSON and calls `screen_title.Service.SetMessage` directly.
- `commands_message_app.js` first calls `GET /api/v1/command/message` to prefill the field with the current text. It deliberately does **not** use `/api/v1/widget_content` for that: the widget's `text` can be the auto-generated auction line, and the editor must only show the real `--message` text.
- `commands_vote_app.html` → `POST /api/v1/command/start_election` with `{"candidates": ["a","b"]}` and `POST /api/v1/command/stop_election` — start/clear the poll. Handlers call `election.Service.StartElection` / `StopElection` directly.
- These endpoints write to `screen_title.Service` / `election.Service` **directly**, bypassing the chat hooks (`hooks.Service`); there is no per-user admin check on this path — the server is localhost-only.
- Errors return `400` with `{"message": "..."}` (`responseError`); success returns `200` with `null`.
- Wired in `container.getSelfApi()`: `api.New(config.Port, styleGetter, c.getTimer(), messageLister, bottomTextUC, onlineScrapers, texter, voter, c.getAuctionService())` — the same singletons the chat hooks use, so chat-driven and page-driven updates share state.

## Auction

Donation-driven auction: incoming donations become *incoming variants* (`auction.Service.Handle`, wired as an `entity.Hook` in `container.getHookService()`), the streamer merges them into *variants*, then knocks variants out one by one until a winner remains.

- State lives in `internal/service/auction.Service` (two mutex-protected maps: `variants map[int]entity.AuctionVariant`, `incomingVariants map[uuid.UUID]entity.AuctionVariant`). The service is injected into `api.New` as the `AuctionService` interface (`internal/api/interface.go`).
- The project uses a single uuid package everywhere: `github.com/google/uuid` (both `auction.Service` and `AuctionService`). Do not import the Go 1.27 stdlib `"uuid"` — its `uuid.UUID` type is not interchangeable.
- `entity.AuctionVariant` is `{Name, Sum, IsOut}` (`Sum` is in kopecks); the API serialises it as `{"name", "sum", "is_out"}`.
- **How a donation enters the auction** (`Service.Handle`): messages without `Sum` are ignored. If the **first** `text` content item, after trimming `#№` and spaces, is a number of an existing variant (`tryHandleAsVoteForExisted`), the donation is a bid for that variant — the incoming list is not touched. Otherwise it becomes a new incoming variant with a random uuid, `Name` = all `text` items joined by a space (the amount prefix is a `metainfo` item and is skipped) and `Sum = Sum × 100` (whole rubles → kopecks). The message is still a regular `entity.Message`, so the statistic hook counts it too.
- **Known quirks (left as is):** the bid-for-existing path adds `*message.Sum` **without** the `× 100`, so a donation sent as `2` adds 100× less than the same donation sent as a new lot; `AddIncomingToVariant` with `to_variant = 0` assigns `id = len(variants) + 1` and does not bump `maxID`, so after deletions the next `AddVariant` can overwrite a merged lot.
- `ListVariants` / `ListIncomingVariants` return maps, but the HTTP response is an **array** where the map key is added as the `id` field — `id` is an `int` for variants and a uuid string for incoming variants. Arrays are sorted by `id` for deterministic output.
- Endpoints under `/api/v1/auction/...` (see the route table). Handler files follow the `api_v1_auction_<name>.go` + `_datastruct.go` convention; shared DTOs are in `api_v1_auction_datastruct.go`, validation errors in `api_v1_auction_variant_errors.go`.
- Validation (`400` + `responseError`): `name` must be non-empty and `sum >= 0` for both add endpoints; `:id` must be a positive `int` (`variant`) or a valid uuid (`incoming_variant`); `incoming_id` must be a non-nil uuid; `to_variant` must be `>= 0` (`0` means "add as a new variant").
- `OutOneVariant` / `ChooseWinner` return the chosen variant `id` as `{"id": N}`; `AddIncomingVariant` returns the created incoming `id` as `{"id": "<uuid>"}` (needed to merge it right away); all other mutating endpoints return `200` with `null`, same as the command endpoints.
- There is no admin check on this path either — the server is localhost-only.

### Auction line in the widget (`widget_bottom_text`)

- `internal/use_case/widget_bottom_text.UseCase.Text()` is what `GET /api/v1/widget_content` returns as `text` (injected into `api.New` as `BottomTextWidgetUC`; dependencies are interfaces in `interface.go`: `ConfigStorage`, `Timer`, `ScreenTitle`, `AuctionService`). Priority:
  1. the `--message` text, when set;
  2. otherwise, when `Auction.ShowAuctionInWidget` is on and there are variants with a total `Sum > 0` — `Аук (MM:SS): (NN%) <name>`, where the time is the auction timer (`HH:MM` when more than an hour is left), `NN% = 100 × variant.Sum / Σsum` and the name is cut to 40 runes with `…`;
  3. otherwise `""`.
- The variant on display rotates: it is kept for `Auction.SecondsToSwitchVariantsInWidget` seconds, then the smallest id greater than the current one is taken (`chooseVariant`, mutex-protected). There is no background job — the switch happens on the widget's 250 ms poll, so the first poll after the interval returns the new variant. Out variants are not excluded.
- Quirk: the wrap-around picks id `1`, not the smallest existing id; if variant `1` was deleted, the zero `AuctionVariant` (`(0%) ` with an empty name) is shown until the next switch.
- The two settings live on the Settings tab (`Аукцион: в виджете`, `Аукцион: секунд на смену`) and apply immediately — no restart.

### Auction operator page (`/auction_app.html`)

Vue 2 + Bootstrap 5 (both from jsdelivr, so the page needs internet) + plain XHR via `js/common.js`. A small `nav-pills` bar at the top links the two auction pages (`Донаты` ⇄ `Колесо`), outside the Vue root. Two columns: variants (≈70 %) and incoming donations (≈30 %).

- Money is stored in **kopecks**; the page shows/accepts rubles with kopecks (`500.00 ₽`), parsed from the string without floats (`parseSum`, `formatSum`).
- **Variants** table is **sorted by sum descending** (ties by `id` ascending) in `sortVariants`, both after a refresh and after an in-place `add_sum` update; rows are keyed by `id`, so Vue moves the existing DOM nodes and drafts in other rows survive. Columns: `id`, `name` inline input (Enter/blur → `applyName` → `POST /variant/:id/rename`, trimmed; empty → error + revert), `sum` inline input (Enter/blur), a `+` input for an increment, and a delete button. Both the inline sum and the increment go through `addToVariant` → `POST /variant/:id/add_sum` with `{delta}` (`delta < 0` when the new sum is smaller). The **server** (`Service.AddToVariant`) is the only guard: the sum never goes below zero (`auction.ErrSumBelowZero` → `400`), an unknown id → `404`. On success the row is updated in place from the response `{"sum"}` (no list refresh, so drafts in other rows survive); on error the input reverts and the server message is shown. No transient incoming is created for edits.
- Variants are not polled — the list is re-fetched after each mutation (only the API changes it; the `Handle` hook touches incoming only).
- **Incoming** table is polled every **200 ms** (`ListIncomingVariants`): `name`, `sum`, "✓" (→ `AddIncomingToVariant` with `to_variant = 0`, i.e. a new variant) and "✕" (→ `DeleteIncomingVariant`). Rows are `draggable`; dropping on a variant row calls `AddIncomingToVariant` with that variant `id`.
- **Countdown timer** above the incoming table lives on the **server** (`internal/service/timer.Service`, injected into `api.New` as the `Timer` interface, see the `/api/v1/auction/timer...` routes). It counts down once per second; reaching zero stops it by itself, and a stopped timer keeps its remaining seconds. `+N` only adds time (stopped or running) and never starts. `SetTimerInSeconds` / `AddSeconds` do not guard against negative values — `GetTimerInSeconds` clamps them to `0`.
  - The page polls `GET /timer` every **200 ms** (`refreshTimer`) and applies `{seconds_left, is_running}` in `applyTimerState`; so the timer survives a page refresh and is shared with any other client. `Запуск` → `start`, `■ Стоп` → `stop`, `+1` / `+5` / `+10` → `add_seconds` with `{delta}`, and every valid edit of the `<input type="time" step="1">` (shown while stopped) → `set` with `{seconds}`.
  - While a mutating request is in flight (`timerPending`) poll answers are dropped, and while the time input has focus a stopped timer is not overwritten by a poll, so typing is not interrupted.
  - The display is `ЧЧ:ММ:СС`. Between polls the countdown is recomputed on each 200 ms tick from an absolute `endsAt = Date.now() + seconds_left` (`ceil`), which is reset on every poll; so the shown value follows the server and a throttled background tab does not drift.
- **`Сброс аукциона`** button sits in the nav bar at the right (`ms-auto`, outside the Vue root, handled by a plain `addEventListener` in `auction_app.js` → `resetAuction`). It asks `«Аукцион будет сброшен. Вы уверены?»` and on confirm calls `POST /reset`, then refreshes both lists. It is distinct from the wheel page's `Сброс`, which only calls `reset_outs`.
- Files: `static/auction_app.html`, `static/js/auction_app.js`, `static/css/auction_app.css`.

### Probability model and the wheel page (`/auction_wheel.html`)

- `internal/service/auction/variants_scale.go` is the single source of truth for the roll. Each non-out variant with `Sum > 0` gets a cumulative `chanceLevel`; `chooseWinner` draws `rand.Float64()` and picks the segment.
  - **Simple** (`variantsInRunWithChance`, used by `ChooseWinner`): weight `sum_i / Σsum` — the more money, the higher the chance to win.
  - **Knockout** (`variantsInRunWithReversedChance`, used by `OutOneVariant`): weight `(1 − sum_i/Σsum) / (n − 1)` — the less money, the higher the chance to be knocked out.
- `Service.Chances` does **not** exist and there is no `/chances` endpoint (it was removed as display-only). The wheel page computes chances on the frontend in `calculateChances` (`static/js/auction_wheel.js`) by **mirroring these formulas exactly** — Simple: `sum_i / Σsum` over `sum > 0`; Knockout: `(1 − sum_i/Σsum) / (n − 1)` over `sum > 0 && !is_out`, with `n == 1 → 1`. If you change `variants_scale.go`, update `calculateChances` in lockstep, otherwise the wheel will silently diverge from the roll.
- **Known quirk (intentionally left as is):** `variantsInRunWithChance` filters only `Sum == 0`, not `IsOut`, so in Simple mode an out variant could still be drawn. The UI avoids this by calling `ResetOuts` whenever the wheel mode is switched while any variant is out — so in Simple mode there are never out variants. Do not rely on `ChooseWinner` skipping outs if you use it outside the wheel page.
- The wheel page is browser-only (Vue 2 + Bootstrap 5 from CDN, no server state besides the auction itself). It shares the `Донаты` ⇄ `Колесо` nav bar with `/auction_app.html`; `body` is a flex column so the grid takes the height left under the nav. CSS grid `30% / 50% / 20%`:
  - **Left:** variants table `name | sum | chance`; `is_out` rows are struck through. Chance column follows the current mode.
  - **Center:** SVG wheel. Sectors are ordered by `id` clockwise from 12 o'clock, width = `chance × 360°`; only variants with `chance > 0` are drawn (so out variants disappear in Knockout mode); a single variant is a full `<circle>`. Labels (name along the radius, flipped on the left half) only for sectors `> 5 %`. The wheel lives in a `.wheel-box` with two stacked SVGs of the same `viewBox="-115 -115 230 230"`: the **rotor `<svg>`** (sectors) is rotated via the CSS `transform` property, and a static **overlay `<svg>`** holds the needle and hub. **Rotate the `<svg>` element, never an inner `<g>`**: for an `<svg>` in HTML `transform-origin: 50% 50%` is unambiguously the box center, whereas Chromium resolves the same `50% 50%` on a `<g>` with `transform-box: view-box` as `115px 115px` from the local origin (the bottom-right of the wheel), so the wheel pivoted off-center (measured: 124 px shift at 45°).
  - **Right:** mode toggle, `seconds` input (default 5, clamped 1–60), `Вращать`, `Сброс` (`ResetOuts`). Result text under the wheel. **Space** also spins (`onSpace`, same `canSpin` check): ignored when focus is in an input (space is typed) or on a **keyboard-focused** button (`:focus-visible`, i.e. reached via Tab — the browser activates the button itself, which avoids a double spin). A button that was merely **clicked with the mouse** (e.g. the mode toggle) does not match `:focus-visible`, so Space still spins — without this distinction Space silently stopped working after clicking "На выбывание". Held-key `repeat` is ignored, and `preventDefault` stops the page from scrolling. Browsers without `:focus-visible` fall back to "treat as keyboard focus".
- **Spin flow:** controls lock → the API is called immediately (`ChooseWinner` in Simple, `OutOneVariant` in Knockout) but the returned `id` is withheld → the rotor gets `rotation += 5 × 360° + δ`, where `δ` puts the sector's mid-angle (± 40 % of its half-width, random jitter) under the needle, animated with `transition: transform Ns cubic-bezier(0.15,0.7,0.1,1)` → after `N` seconds (`setTimeout`, not `transitionend`) the result is revealed, the highlight is set, and the lists/wheel are rebuilt. Variants are polled every 500 ms (chances are recomputed locally from them), but polling is **skipped while spinning** so an out variant is not struck through before the wheel stops.
- Files: `static/auction_wheel.html`, `static/js/auction_wheel.js`, `static/css/auction_wheel.css`.

## Statistic

Per-source chat statistics dumped to a CSV file: `internal/service/statistic` (the hook + flush loop) and `internal/service/csv_saver` (plain `encoding/csv` file helper). Enabled by default via the `1.4 → 1.5` migration.

- `statistic.Service` implements `entity.Hook` and is the **last** hook in `container.getHookService()` (`getStaticticService` — the "statictic" typo is in the getter, the entity fields and the JSON key, keep it). Dependencies are interfaces in `statistic/interface.go`: `CsvSaver` (`csv_saver.New()`), `OnlineGetter` (the `get_online` use case, so it honours `View.ShowUserCount` and the active-scraper check) and `ConfigStorage` (`settings.Service`).
- **Collect** (`Handle`): no-op while `Statistic.UseStatictic` is false. Otherwise, under a mutex, it increments `Comments` and adds `message.User` to the `ChatMembers` set of `currentData[message.Source]` (`map[entity.Source]entity.StatisticElement`, `entity/statistic.go`). The source row is created lazily on its first message.
- **Flush** (`checkAndSaveStatictic`): `New` spawns `init()` in a goroutine, which **deletes and re-creates** the CSV with the header (`created at,source,online,comments,chat members`) and starts its own `time.Ticker` with the `Statistic.MinutesToWrite` interval. Every tick it takes and resets `currentData`, asks `GetOnline()` and writes one row per source: `time.DateTime` (flush time truncated to the interval), `Source.String()`, `online`, `comments`, `len(ChatMembers)`. Sources that had no messages but `online > 0` still get a row with zero comments. A tick with nothing to report writes nothing. Flush errors are logged; the `init()` error (e.g. an unwritable path) is discarded by the goroutine.
- **Snapshot on start**: `pathToSave`, `isEnabled` and the ticker interval are read once in `New` / `init` — hence the "require restart" labels in the UI. `MinutesToWrite` is re-read from the config for every truncation, but the running ticker keeps the old period.
- No tests and no mocks exist for `statistic`, `csv_saver`, `timer` or `widget_bottom_text` yet — add their interfaces to `mock-generate` before writing them. `statistic.New` starts goroutines and reads `time.Now` directly (not `utils_time.Clock`), so it is not unit-testable as is.

## Sources

Per-source connection key (stored in `config.json` under `connections`) and transport:

| Source | Key | Transport / how chat & online are obtained |
|---|---|---|
| YouTube | `channel_name` — channel name **without @** OR a stream/video ID | `epjane/youtube-live-chat-downloader` (scrapes `ytInitialData`, continuation tokens). Online from the watch page `ytInitialData`. |
| Twitch | `channel_name` — without @ | Chat via `go-twitch-irc/v4` anonymous client (WebSocket). Online by scraping the channel page HTML for `clientId="..."`, then a GraphQL POST (`gqlURL`) with that client id. |
| Kick | `channel_name` | REST `https://kick.com/api/v2/channels/<name>` for room id + online; chat via WebSocket Pusher subscribe `chatrooms.<id>.v2`. |
| VK Play Live | `channel_name` | REST `https://api.live.vkvideo.ru/v1/channel/<name>` (user id) and `/v1/ws/connect` (ws token); chat + online via WebSocket `wss://pubsub.live.vkvideo.ru/...` subscribing to `channel-chat:<id>` and `channel-info:<id>`. |
| Donation Alerts | `token` (secret — masked in UI) | Socket.IO to `socket.donationalerts.ru:443`, emit `add-user`, listen on `donation`. No online count. The only source that fills `Message.Sum` (`int64(amount)`, whole currency units) and splits the message into a `metainfo` item `(<amount_formatted> <currency>) ` + a `text` item — this is what feeds the auction. |

Online counts are polled once per minute by each scraper's `watchOnline` loop, except VK Play Live (pushed over WS) and Donation Alerts (none). Several sources add small `time.Sleep` delays between reconnect attempts "чтобы не словить бан" (to avoid being rate-limited/banned).

## Background jobs (gocron scheduler)

Registered in `internal/container/container.go`:

| Job name | Interval | Function |
|---|---|---|
| `ask_watchers_for_messages` | 30 ms | `run_watch_scrapers.Run` — drain scrapers → push to queue |
| `clean_old_messages` | 30 ms | `message_queue.CleanOldMessages` — drop expired messages |

Job errors are logged via `AfterJobRunsWithError` listener.

Not on the scheduler: `timer.Service` (its own 1 s `time.Ticker`, started in `New`) and `statistic.Service` (its own `time.Ticker` with the `Statistic.MinutesToWrite` interval, started in `init`).

## Configuration

- File: `./config.json` (relative to the working directory). JSON key for logging is misspelled `"loging"` (kept intentionally).
- `internal/service/settings/datastruct.go` holds the wire `config` struct (JSON tags), `currentVersion`, `configPath`, `appVerssion` (hardcoded app version, see [App update](#app-update-self-update)), and `defaultConfig`.
- `internal/service/settings/conversion.go` maps JSON ⇄ `entity.Config` and validates (returns `app_errors.ErrInvalidConfig` on bad values).
- `settings.Service.UpdateConfig([]entity.ConfigUpdateOption)` applies functional options, persists to disk, then updates the in-memory copy (mutex-protected). The UI edits config through this path.

Schema (current version `1.5`):

```json
{
  "connections": {
    "youtube":        {"channel_name": "..."},
    "twitch":         {"channel_name": "..."},
    "kick":           {"channel_name": "..."},
    "vk_play_live":   {"channel_name": "..."},
    "donation_alerts":{"token": "..."}
  },
  "loging": {"log_path": "./log.log", "level": "INFO"},
  "view": {
    "css_style": "",
    "main_style": "simple_block",     // simple_block | simple_no_bg
    "time_to_hide_message": "3m0s",   // widget visibility window (Go duration)
    "time_to_delete_message": "1h0m0s", // queue retention (Go duration)
    "show_user_count": true
  },
  "auction": {
    "show_auction_in_widget": true,                  // "Аук (MM:SS): (NN%) …" line in /widget.html
    "seconds_to_switch_variants_in_widget": 60       // how long one variant stays on that line
  },
  "statistic": {
    "use_statictic": true,                           // misspelled key, kept as is
    "path": "./statistic.csv",
    "minutes_to_write": 1
  },
  "ui": {"lang": "en"},              // en | ru
  "port": 8081,
  "version": "1.5"
}
```

Defaults: `port 8081`, `time_to_hide_message 3m`, `time_to_delete_message 1h`, `lang en`, log level `INFO`. `show_user_count`, `main_style`, `auction.*` and `statistic.*` are **not** in `defaultConfig` — they get their values from the migration chain (a fresh `config.json` is saved with an empty `version` and then run through `upgradeConfig()`, so every step applies to it).

### Config migration

`internal/service/settings/settings.go` `upgradeConfig()` bumps `version` when adding fields. The chain so far:

- `1.0 → 1.1`: add `ui.lang` (en)
- `1.1 → 1.2`: add `view.main_style` (`simple_block`)
- `1.2 → 1.3`: add `view.show_user_count` (true)
- `1.3 → 1.4`: add `auction.seconds_to_switch_variants_in_widget` (60) and `auction.show_auction_in_widget` (true)
- `1.4 → 1.5`: add `statistic` (`use_statictic` true, `path` `./statistic.csv`, `minutes_to_write` 1)

When adding a field: add it to `entity.Config*` **and** to the `config` struct in `datastruct.go`, plus `configFromJson`/`configToJson` in `conversion.go`, then add a migration step (this is where the default lives) and bump `currentVersion`.

## UI (Fyne)

Four tabs in `internal/ui/`:

1. **Connections** (`main_window_connections.go`) — per-source toggle button + key entry (Donation Alerts key is a password field via `Source.KeyIsSecret()`), plus links to the OBS widget (`messages.html`), the mobile message panel (`messages_app.html?for_last=1h`), the poll widget, the auction page (`auction_app.html`), and the repo.
2. **CSS** (`main_window_css.go`) — custom CSS editor (`View.CssStyle`), main-style picker (`simple_block` / `simple_no_bg`), and a "send test message" button (injects one fake message per source via `send_test_messages.UseCase`).
3. **Settings** (`main_window_settings.go`) — time-to-hide (seconds), time-to-delete (minutes), port, language, show-online checkbox, the two auction-in-widget fields (checkbox + seconds entry), and app version + update button.
4. **Statistic** (`getSettingsStaticticTabContent` in `main_window_settings.go`) — "Писать статистику" checkbox, "Путь к статистике" entry and "Период статистики (мин.)" entry. The first two take effect only after a restart (see [Statistic](#statistic)); an invalid number in the minutes field is logged as a warning and the field reverts.

Numeric entries on Settings/Statistic persist on every `OnChanged` keystroke via `configStorage.UpdateConfig`; tab captions and labels come from `language_provider` (new constants: `SETTINGS_STATISTIC_TAB`, `AUCTION`, `AUCTION_SHOW_IN_BOTTOM`, `AUCTION_SECOND_TO_CHANGE`, `SETTINGS_STATISTIC_USE`, `SETTINGS_STATISTIC_PATH`, `SETTINGS_STATISTIC_MINUTES_TO_WRITE`).

The version display and the check-for-updates / update flow are described in [App update](#app-update-self-update).

## App update (self-update)

- Current version is the hardcoded const `appVerssion` in `internal/service/settings/datastruct.go`. For release builds (the only path that uses the GitHub self-update) it is a tag-like version, currently `v1.3.2` — bump it when tagging a release, otherwise the self-update offers the same version; a commit hash is used only as a placeholder for intermediate/unreleased builds. `configFromJson` in `conversion.go` copies it into `entity.Config.AppVersion`, so it is **not** persisted in `config.json` and not written back by `configToJson`.
- `internal/infra/clients/github.Client.LatestVersion(ctx)` does `GET https://api.github.com/repos/PlayingPossumHiss/possum_chat/releases` (1 s timeout) and returns the newest release as `entity.SourceVersion{Version: tag_name, DownloadURL: browser_download_url}`, where `DownloadURL` is the `possum_chat.tar.gz` asset. Returns `(nil, nil)` when there are no releases or no `possum_chat.tar.gz` asset.
- `internal/service/app_updater.Service` wraps a `GithubClient` interface (`interfaces.go`):
  - `LatestVersion(ctx)` → delegates to the client.
  - `Update(ctx, version)` (mutex-protected) downloads the archive to `./possum_chat.tar.gz`, untars it into `./tmp`, then `swapRelease` deletes same-named files in the working directory and copies the new `possum_chat` binary + `static/` over them (`os.CopyFS`), then removes `./tmp`.
- The Settings tab (`main_window_settings.go`) reads `configStorage.Config().AppVersion`, calls `appUpdater.LatestVersion(ctx)` on open, and when the GitHub version differs (plain string `!=`, not semver) shows a "Latest version" label plus an "Update" button. Clicking Update runs `appUpdater.Update`, hides the label/button and pops a modal "Update is done. Restart the app".
- Wired in `internal/container/container.go`: `getAppUpdater()` → `app_updater.New(github.New())`, passed into `ui.New(...)` (interface `AppUpdater` in `internal/ui/interface.go`).
- New language constants `APP_LATEST_VERSION`, `UPDATE_APP_BUTTON`, `UPDATE_DONE` (`entity/language.go`, `language_provider/translations.go`).

## Gotchas

- **GUI requires a display.** Fyne apps cannot run headless. Unit tests are pure and run fine in CI/headless.
- **Relative paths.** The app reads `./config.json`, `./static/css/*.css`, `./static/img/favicon.ico`, and writes `./log.log` relative to the working directory — run it from the repo root / the directory containing `static/` (the `build-app` tarball preserves this layout).
- **`config.json` is gitignored** and auto-generated on first run with defaults; edits in the repo copy are not tracked. The JSON key for logging is misspelled `"loging"` (kept intentionally).
- **Config migration**: new fields go through `upgradeConfig()` (see above), not just `entity`.
- **Port & language changes require an app restart**; after a CSS/style change, refresh the browser tab.
- **Statistic settings require an app restart** (`path`, `use_statictic` and the ticker period are read once in `statistic.New`). `minutes_to_write = 0` with statistics enabled panics on `time.NewTicker(0)` at startup, and the statistic CSV is **wiped on every start** — copy it before restarting if you need the history.
- **Widget needs internet** for Vue 2 (loaded from jsdelivr CDN).
- **Self-update needs internet** (GitHub API + archive download) and overwrites the running `possum_chat` binary and `static/` in place; the operator must restart the app afterwards.
- **Strict lint**: `.golangci.yml` (v2) enables a large linter set, including `mnd` (magic numbers). Magic numbers need a `//nolint` comment (see `internal/service/settings/datastruct.go`). `testpackage` requires external test packages; `paralleltest`/`tparallel` require `t.Parallel()`.
- **Comments and test descriptions are in Russian** — follow that convention. The product README (`README.md`) is also in Russian.

## Tests

- Use `minimock/v3` + `testify/assert`. Mocks live in `*/mocks/` and are generated from interfaces by `make mock-generate`. When you change an interface, regenerate the mock.
- Do not hand-write stub structs implementing interfaces in tests — add the interface to the `mock-generate` target in the `Makefile` and run `make mock-generate` instead. Example: `entity.Hook` → `internal/entity/mocks/hook_mock.go`, used as `m_entity.NewHookMock(mc)`. For a hook that is called asynchronously and zero-or-more times, set it up with `.Optional().Set(...)`.
- Test files must use external package (`package foo_test`), tests should call `t.Parallel()`.
- Inject `utils_time.Clock` instead of `time.Now()` for deterministic time assertions (see `list_messages_test.go`).
- The `logger` is a package-level singleton — tests that trigger logging must call `logger.Init(configStorage)` first (see `run_watch_scrapers_test.go`).
