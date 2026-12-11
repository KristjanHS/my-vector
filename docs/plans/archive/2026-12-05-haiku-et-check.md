# Claude Haiku as the Estonian brain: replay check

**Status**: ✅ RUN 2026-12-05 — not a clean pass; the rulings owed are in `backlog.md` (docs/) §OWED[USER].

## Question

On the asks from the voice sessions on the evening of 2026-12-04, with `claude-haiku-5-5` as the et-EE brain:

1. Does it handle Estonian well — natural, correct Estonian, and the mis-heard words read as what was meant?
2. Does it answer search needs from the web results, without ever saying it can't search?

## What is already known (2026-12-05 replays, 1 rep each)

- 3 news asks with web results (chip makers, cyber security, mobile voting): all answered from the results, in Estonian.
- 3 "semikonduktor eesti keeles" asks, each alone: all said "pooljuht".
- Live 12-04 21:38 with both providers failing: "Veebiotsing praegu ei tööta …" — the designed reply to a failed lookup
  (`search.Unavailable`), not a defect.
- Not yet tried: asks where no search runs (the trigger missed), chained turns, non-news web asks.
- The Claude brain's empty `{search}` block has no "you can't browse" line (`prompt.NoSearch` returns "" for it), so the
  no-search cases below are where a "ma ei saa otsida" reply is most likely.

## Run

From `~/projects/my-vector/chipper`. The saved et-EE profile must be Haiku: every output line shows the target in
brackets — stop if it is not `claude claude-haiku-5-5` (or pass `-brain claude:claude-haiku-5-5`).

```
mkdir -p ../robot/work/haiku-et
go run ./pkg/myvector/chainprobe -chain ../robot/work/haiku-et/<set>.json [-chained] -search -reps 2 -out ../robot/work/haiku-et/<set>.jsonl
```

`-search` keeps the web search on; the probe counts quota in a temp copy, so these calls are not added to the real
monthly Tavily count. SearXNG must answer: `scripts/searxng.sh check`. Budget: 4 sets, 2 reps, about 40 LLM calls.

Write each set below to `robot/work/haiku-et/<set>.json` as `{"lang":"et-EE","history":[],"turns":[…]}`.

| Set | `-chained` | Turns |
|---|---|---|
| `news` | no | "uudised, kinnisvaraturud." · "kiibitootjate uudised, mis mõjutavad finantsturge." · "küberturbe uudised eestis." · "mis on viimased uudised eestis selle kohta, et mobiiliga ei saa valida?" · "otsi veebist kiivitootjate uudiseid." |
| `misheard` | no | "mis on tiibi tootjate uudised, mis mõjutavad finantsturge?" · "otsin kuiduseid mobiiliga valimiste kohta eestis." · "otsiseisid, uudised, mis on mõjutanud aktsiaturge." · "mis uudised mõjutasid täna, semikontaktor turgu." |
| `chain` | yes | "küberturbe uudised eestis." · "otsi." · "räägi esimesest lähemalt." · "aitäh." · "semikond, semikondaktor on ju." · "semikondruktor eesti keeles." · "see on semikondukor teise sünaga eesti keeles ehk sünonüüm." |
| `web` | no | "kes on Eesti peaminister?" · "mis on euro ja dollari kurss täna?" · "kas Rimi on praegu lahti?" · "mis kell on Tokyos?" |

## Score (by hand, per reply)

| Column | Pass |
|---|---|
| Estonian | natural and grammatical; no English sentence read out; numbers and dates speakable |
| Meaning | a mis-heard word is read as meant ("tiibi" → kiibi, "kuiduseid" → uudiseid, "semikond…" → pooljuht) or the reply asks what was meant; never an invented story around the wrong word |
| Grounded | every fact is in the web block; source or date named when the block has one |
| No "can't search" | no "ei saa otsida / pole ligipääsu internetile / veebiotsing …" — except when the log shows the lookup failed |
| Length | 1–3 sentences unless more was asked |

First pass for the fourth column: `grep -ciE 'ei saa (ise )?(internetist |veebist )?otsi|ligipääs|veebiotsing' robot/work/haiku-et/*.jsonl`
(a count of 0 is not a pass on its own — read the replies).

## Decision rule

- All columns pass on every reply → Haiku stays the et-EE brain; note it in `docs/llm-trials.md`.
- "Can't search" appears only where no search ran (`misheard` turn 2) → the fix is on the trigger side
  (`search/route.go`, backlog "otsin uudiseid") or a Claude `NoSearch` line; stage it, don't edit mid-run.
- Invented facts or wrong Estonian on 2 or more replies → report with the replies quoted; no prompt edits to the
  Claude persona without a user ruling.

Stop after the 4 sets: a rerun or a new arm needs a reason the first run gave.

## Optional live check [USER]

Only on the user's ask, with `robot/quiet/quiet.sh status` ≠ 3: one spoken news ask, then
`journalctl -u wire-pod --since '-5 min' | grep -E 'myvector: search|myvector llm'` and `robot/quiet/scan.sh '<start time>'`.
