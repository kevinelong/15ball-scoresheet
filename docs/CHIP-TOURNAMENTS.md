# Chip tournament options (research, 2026-12-28)

Assumptions for this research:

- The venue has a **public screen** pointed at a read-only tournament URL. The UI can
  rely on that screen as the authoritative "who plays next / which table" display.
- The software can send **transactional SMS** to opted-in players.
- A chip tournament is the fast billiards format: players start with a skill-based
  number of virtual chips; each match is normally one game (race to 1); the winner
  stays at the table, the loser loses a chip and goes to the bottom of the "up next"
  queue; the next player in the queue takes the open chair; players with zero chips
  are eliminated; the last player with chips wins. Near the end, tables are reduced
  and the queue is shuffled.

Sources read for this note are listed at the bottom.

## What the existing market does

| Option | Chip format | Public display / viewer | SMS / notifications | Notes |
|---|---|---|---|---|
| **DigitalPool** | Yes: chip tournaments plus "Play the field chip"; auto-assign tables and up-next queue; manual mode; player chip adjustments | Yes: tournament Viewer and live brackets | Yes, when enabled: assigning a match texts both players the opponent, table, and a live scoring link | Mature hosted platform, phone scoring, table/streaming features. Good turn-key fit; check pricing and export/API before relying on it for club history. |
| **ChipsPool** | Yes, dedicated chip product: Fargo / UPL / APA ratings, custom chip brackets, singles, Scotch doubles, 3-man teams, automated/manual run modes, pending table close, shuffles, side pots and payouts | Yes: public Tournament Viewer and player web access | Player app notifications (match calls, table assignments, updates); FAQ does not document SMS | Deepest chip-specific operations and prize/side-pot support; venue/operator plans. Strongest option if the event needs money and side pots managed in-app. |
| **Billiard Labs "Chip Tournament"** | Yes: chip tournament app; local tournament data; public viewer | Yes: separate read-only online Viewer for players/spectators | Yes, optional: verbal opt-in at registration, TD confirms consent in the app, one-time invite, player must reply YES before any tournament SMS; STOP/HELP | Desktop-oriented app; good if the venue wants local data plus a public viewer and strict double opt-in SMS. Smaller/less visible ecosystem than DigitalPool. |
| **Lightning Chip** | Yes: Fargo-based chip counts, randomized rotation, one-game races, shuffle mode for the final few | Yes: remote display for live tournament results | Yes: automatic texts when it is a player's turn (as marketed) | Windows installer, offline-friendly, long-running niche product; last site update 2023. Good low-dependency fallback, but less active than hosted platforms. |
| **Extend this app (15ball-scoresheet)** | Add a `chip` format beside double/single elimination | Already has same-origin `/pool/` pages and OBS overlays; a large-type public display can be another read-only page | Already has Twilio match-ready SMS, verbal opt-in/STOP text, and per-match live links | Best fit for club branding and existing schema/audit/outbox; needs a queue/chip model, table rotation, shuffle/table-reduction, and display-specific rendering. |

## What the public screen + SMS assumptions imply

- **The screen is the shared source of truth.** A read-only URL should show, in large
  type: now playing by table, player names, chips left, "up next" order, eliminated
  list, and tournament status. It must need no login and survive a phone's battery
  dying or a text being delayed.
- **SMS is a call-to-action, not the board.** Texts should say opponent + table + a
  stable link to the public viewer/live page. Keep the message short; send once when
  a table assignment is made; do not resend on page reloads. Include STOP/HELP and
  opt-in compliance text.
- **Queue state must be explicit.** Chip play is not a bracket: state needs entrant
  chip counts, table assignments, an ordered wait queue, the winner-stays rule, a
  shuffle operation (logged, with remaining tables), and a "player cannot be removed
  after playing" rule.
- **Offline resilience matters in a pool room.** If the venue network drops, the
  screen and scorekeeper UI should keep operating locally and sync when possible, or
  the event should use a local-first option (Billiard Labs / Lightning Chip).

## Practical choices

1. **Run it tomorrow, minimal build:** DigitalPool chip tournament + its Viewer +
   match-assignment texts. It covers queue/table rotation and both players' text
   links without custom work.
2. **Needs prize pools and side pots:** ChipsPool. It is the most chip-specific
   platform, with rating brackets, five side-pot styles, payouts, and a player app.
3. **Local-first + strict SMS consent:** Billiard Labs Chip Tournament, or Lightning
   Chip for a simple offline Windows setup. Neither replaces the club's existing
   `/pool/` data model; they are standalone event tools.
4. **Keep one club system and own the experience:** add chip mode to this app. Reuse
   the `/pool/` URL, existing public display/live links, Twilio SMS/outbox, and audit
   model; add only the chip/queue/rotation domain and a large-type display page.
   This is the most work but the only option that keeps history, player records, and
   SMS consent in one place.

## Sources (read 2026-12-28)

- DigitalPool chip tournament guide:
  https://docs.digitalpool.com/tournament-builder-quick-start-guide/chip-tournament-guide
- DigitalPool documentation index:
  https://docs.digitalpool.com/
- ChipsPool product and FAQ:
  https://chipspool.com/ and https://chipspool.com/faq/
- Billiard Labs Chip Tournament SMS notification policy:
  http://billiardlabs.com/sms-notifications.html
- Billiard Labs downloads / user guide:
  http://billiardlabs.com/downloads.html and
  http://billiardlabs.com/resources/User_Guide.pdf
- Lightning Chip product site:
  https://lightningchip.xyz/
- Chip format overview (background):
  https://billiardactiontime.com/guides/chip-tournaments
