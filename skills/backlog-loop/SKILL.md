---
name: backlog-loop
description: Pick up one task from a backlog project and iterate on it until a Judge sub-agent verifies it is genuinely done, then exit. The "loop" is internal to a single task - implement, verify, judge, fix, re-judge - not across multiple tasks. Invoke as `/backlog-loop <project>` to pull the next highest-priority `todo` task, or `/backlog-loop <project> <ref>` to target a specific task. Use when the user wants the agent to clear one item off the backlog with a built-in verification gate.
---

# backlog-loop

One task in. Iterate until a skeptical Judge says it's actually done. Exit.

The name is a callback to the Ralph loop: the loop is on a single task - implement → verify → judge → fix → re-judge - bounded by a max iteration count. This skill never picks up a second task.

## Requires: the `backlog` skill

Load `skills/backlog/SKILL.md` first. It is the canonical reference for every CLI flag, command, ID format (`TASK-N` / bare integer / ULID), JSON shape, and enum value. This skill assumes you know how to drive the CLI.

Passera alltid `--profile default` och `--as "ai:<modell>"` (den körande modellens exakta ID) på varje skrivning.

## Invocation

```
/backlog-loop <project>          # pull next todo task from <project>, iterate to done, exit
/backlog-loop <project> <ref>    # work a specific task (TASK-N, bare integer, or ULID)
/backlog-loop <project> [<ref>] --vantar-test   # testläge: Rasmus testar före done (se steg 6)
/backlog-loop help               # print the headless-execution help and exit
```

**Testläge** gäller när `--vantar-test` anges, och även utan flaggan när
tasken ändrar synligt beteende: UI, en route, text eller utdata som en
användare ser. Då går tasken till `done` först efter Rasmus ok, inte direkt
efter Judge PASS. Är du osäker på om beteendet är synligt: kör testläge.

If the user omits `<project>` (and didn't pass `help`), list available projects and ask which one - do not guess:

```sh
backlog --profile default project list --json
```

If the user passes `help`, point to the headless doc (see **Headless execution** below) and exit. Do not pick up a task.

## Hard rules

- **One task only.** The skill never moves to a second task. The user invokes it again if they want more.
- **Mandatory Judge gate.** The task only moves to `done` after a `[JUDGE RECEIPT]` says PASS. The implementing agent never self-marks `done`.
- **Testläge: Rasmus ok före done.** I testläge räcker inte Judge PASS. Tasken står kvar i `doing` med etiketten `vantar-test` tills Rasmus testat (steg 6 och 6b).
- **Main får bara testat.** Committa på taskens gren, aldrig direkt på main i testläge. Aldrig `git add -A`, bara taskens filer (se **Worktree, gren och arbetar**).
- **Max 5 attempts.** Implement → verify → judge counts as one attempt. After 5 failed Judge verdicts, stop and mark the task blocked with a full diagnosis.
- **Never expand scope silently.** Work discovered mid-execution that's outside the task → new task, not silent expansion of this one.
- **Always attribute writes.** `--as "ai:<modell>"` on every write.
- **Always `--profile default`**.
- **The Judge never calls advisor.** The Judge sub-agent already *is* the critical-review step - advisor-ing the advisor just adds latency for no independent signal. See the Judge prompt template's hard rules.

## Texter till backlog: inga heredocs

Orcas regler förbjuder heredocs. Skriv varje kommentar- eller plantext med
skrivverktyget till en fil i scratchpad-katalogen (`$kfil`, `$planfil`) och
läs in den med en filflagga. `plan add` har `--from-file`. `comment add`
saknar filflagga, så där blir filen kroppsargument: `"$(cat "$kfil")"`.
Kommandoexemplen nedan visar vilken text filen ska innehålla.

## Worktree, gren och arbetar

Flera paneler kan köra `/backlog-loop` samtidigt i samma repo. Utan de här
reglerna skriver de i varandras filer och committar varandras halvfärdiga
arbete.

- **En gren per task:** `task-<N>`. Alla commits för tasken hamnar där.
- **En worktree per task när flera paneler kör** i samma repo. Skapa den
  bredvid repot, inte i det:

  ```sh
  git -C <repo_path> worktree add ../<repo>-t<N> -b task-<N>
  ```

  Kör ensam panel räcker det med grenen i huvudcheckouten. Står den redan på
  en annan tasks gren: ta en worktree.
- **En ny worktree saknar det git ignorerar**, till exempel `.venv`,
  `node_modules` och `.env`. Peka verifieringskommandot på huvudcheckoutens
  miljö med absolut sökväg (`<repo_path>/.venv/bin/pytest`), eller bygg en
  egen i worktreen. Skriv i rapporten vilken du använde.
- **Bara taskens filer i commiten.** `git add <fil> ...`, aldrig `git add -A`
  eller `git add .`. Visar `git status` filer som inte hör till tasken: rör
  dem inte och ta inte med dem.
- **`arbetar`-anspråk före försök 1.** Kör från huvudcheckouten
  (projektets `repo_path`) med repo-relativa sökvägar, även när arbetet sker
  i en worktree. Då jämför krockkontrollen samma sökvägar oavsett worktree:

  ```sh
  cd <repo_path> && arbetar TASK-N <fil> <fil> ... --agent "ai:<modell>"
  ```

  Krockar anspråket: starta inte. Rapportera krocken och avsluta, eller
  vänta tills den andra tasken lämnat `doing`. Växer fillistan under arbetet:
  kör `arbetar` igen med hela listan.
- **Anspråket lever så länge tasken står i `doing`**, även under väntan på
  test. Det upphör av sig självt när tasken går till `done` eller `todo`.
  Kommandona i övrigt står i delegera-skillen.
- **Städa worktreen** (`git worktree remove ../<repo>-t<N>`) när grenen är
  mergad efter Rasmus ok, eller när tasken går tillbaka till `todo`. Grenen
  får stå kvar tills Rasmus säger annat.

## Workflow

### 1. Select the task

If a ref was provided:

```sh
backlog --profile default task show <ref> --json
```

Otherwise:

```sh
backlog --profile default task list --project <project> --ready --sort priority --json
```

`--ready` ger bara todo-tasks vars beroenden alla är `done`, så loopen tar aldrig ett paket före det som det bygger på. Pick the **first** task. Sort `priority` orders P1 → P5; within priority, lower `seq` first. Är listan tom: kör samma kommando med `--status todo` i stället för `--ready`. Finns det todo-tasks som väntar på beroenden: visa dem med `depends_on` och avsluta. Finns inga todo-tasks alls: säg "no todo tasks in `<project>`", visa vad som står i `doing` och avsluta. Do not invent work.

Capture from the JSON: `id` (ULID), `seq` (`TASK-N`), `title`, `description`, `type`, `priority`, `labels`, any attached `plans`.

**Väntar tasken på test?** Står den i `doing` med etiketten `vantar-test`:
börja inte om. Hoppa över steg 2-5 och gå direkt till 6b, på den befintliga
grenen `task-<N>` och med det anspråk som redan finns.

### 2. Check the description is judgeable

The Judge needs verifiable acceptance criteria to do its job. Read the description fully and decide whether it contains them.

**Sufficient:** explicit acceptance criteria (a checklist, or sentences naming the observable outcome) AND at least one verification approach (a command, a check, or "manual: <what to inspect>"). The structured shape produced by `backlog-enhance-tasks` (Context / Acceptance criteria / Implementation hints / Verification) is the ideal.

**Insufficient:** empty description, one-line title-only, or vague language with no observable signal of done.

If insufficient, **stop**. Post a comment and exit without picking up:

```sh
backlog --profile default comment add \
  "Kan inte plockas upp via /backlog-loop: beskrivningen saknar judgeable acceptanskriterier. Saknas: <kriterier | verifieringskommandon | båda>. Kör /backlog-enhance-tasks TASK-N först." \
  --task TASK-N --as "ai:<modell>"
```

This is non-negotiable. A loop without a Judge gate is the failure mode this skill exists to prevent; a Judge without criteria is theater.

### 3. Ta anspråk och flytta till doing

Lista filerna tasken rör, ur beskrivningen och en snabb läsning av koden.
`arbetar` gör anspråket och sätter tasken till `doing` i samma steg (se
**Worktree, gren och arbetar**). Skapa grenen, och worktreen om flera
paneler kör, innan försök 1.

```sh
cd <repo_path> && arbetar TASK-N <fil> ... --agent "ai:<modell>"
git -C <repo_path> worktree add ../<repo>-t<N> -b task-<N>   # eller: git switch -c task-<N>
backlog --profile default comment add \
  "Upplockad via /backlog-loop<, testläge>. Gren task-<N>. Startar försök 1 av max 5." \
  --task TASK-N --as "ai:<modell>"
```

### 4. Attach a plan if non-trivial

A task is non-trivial if any of: touches more than one file, mixes concerns, has more than two acceptance criteria, or requires reasoning that a future reader would want to see.

```sh
backlog --profile default plan add \
  --task TASK-N --title "Implementation plan" \
  --from-file "$planfil" --as "ai:<modell>" --json
```

Skriv planen med skrivverktyget till `$planfil` (scratchpad) först, i den här formen:

```
## Steps
1. <first concrete action - file, function, what to change>
2. <next action>

## Testing
- <how to verify against each acceptance criterion>

## Risks
- <risk + mitigation>
```

Skip the plan for trivial single-file edits.

### 5. The iterate-until-judged loop

Run up to **5 attempts**. Each attempt is one full pass through implement → verify → judge.

```
for attempt in 1..5:
  implement (or refine based on the prior Judge receipt)
  run verification commands
  dispatch Judge sub-agent
  if Judge says PASS: break, go to step 6
  if Judge says FAIL: read the failure, plan the fix, continue
after 5 failures: go to step 7 (blocked)
```

**5a. Implement (attempt N)**

If `N == 1`: implement from scratch against the description and any attached plan.

If `N > 1`: read the prior `[JUDGE RECEIPT]` from the task's comments. The Judge's `criteria` list (each marked PASS or FAIL) and `verification_commands` output tell you exactly what to fix. Don't rebuild what already passes. Don't argue with the Judge - fix the failing criterion.

For larger work, delegate to a sub-agent via the `Agent` tool (`general-purpose` for implementation, `Explore` for research). Pass the task description, the failing criteria from the last Judge receipt (if any), and the verification command. The sub-agent must not move the board.

Drop progress comments at meaningful milestones:

```sh
backlog --profile default comment add \
  "Försök N: ändrade <fil:rad>, la till test i <fil:rad>." \
  --task TASK-N --as "ai:<modell>"
```

**5b. Run verification**

Run every verification command listed in the description. Capture stdout/stderr and exit codes. If a command fails, attempt a fix (up to 2 tries) before handing the result to the Judge. If verification is "manual: <inspect X>", note that and let the Judge handle it.

**5c. Dispatch the Judge**

Ber du Judge visa att ett prov faller utan ändringen: skriv inte "kopiera
worktreen med `cp -r`" i briefen. I en worktree är `.git` en fil som pekar in
i huvudrepot, så kopian delar grenar och HEAD med originalet. En `checkout`
där flyttar riktiga grenar. 2026-11-21 hamnade en commit så direkt på main
(friction TASK-3859). Regeln i mallen nedan anger rätt väg.

Judge-mallen ligger i `judge-mall.md` bredvid den här filen (installerad
som `~/.claude/skills/backlog-loop/judge-mall.md`, motsvarande under
`~/.codex/skills`). Läs den och klistra in den ordagrant med substitutioner.
Mallen innehåller redan hårda regler: skrivskyddad, ingen advisor, klona i
stället för `cp -r`.

**Claude-session:** använd `Agent`-verktyget med `subagent_type: "general-purpose"`
och en fullt självbärande brief. Judgen har inget minne av sessionen.

**Orca-worker:** en worker har inte `Agent`-verktyget som oberoende Judge.
Koordinatorn startar då en separat Judge-worker (Codex) på en frusen commit,
och kvittot sparas som task-kommentar enligt 5d. Byggaren committar
verifierat läge på taskens gren, lämnar projekt, task, försök, worktree,
gren och fullständigt HEAD-id till koordinatorn och låter koden ligga still
under Judge. Mekaniken (briefens innehåll, skrivskyddad start, `worker-start`
och kontroll av läget före och efter) står i delegera-skillen, avsnittet
"Ordna en separat Codex-Judge när Claude bygger". Kopiera inte den hit.

**5d. Post the Judge receipt**

Post the full Judge output as a comment, prefixed exactly so the next iteration can parse it:

```sh
backlog --profile default comment add "$(cat "$kfil")" --task TASK-N --as "ai:<modell>"
```

Texten i `$kfil`:

```
<paste the Judge's full output verbatim, including the [JUDGE RECEIPT] header>
```

**5e. Branch on the verdict**

- **PASS:** break out of the loop. Go to step 6.
- **FAIL:** record the iteration and continue the loop with attempt N+1. Read `next_fix_hint` and the failing criteria - those drive the next attempt's implementation.

### 6. Complete

När Judge säger PASS: committa först på taskens gren, bara taskens filer.

```sh
git -C <worktree eller repo_path> add <taskens filer>
git -C <worktree eller repo_path> commit -m "<svensk imperativ>"
```

**Testläge (se Invocation): tasken går inte till done här.** Sätt
etiketten, skriv vad Rasmus ska testa och lämna tasken i `doing`.
Anspråket och grenen står kvar.

```sh
backlog --profile default label attach vantar-test --task TASK-N --as "ai:<modell>"
backlog --profile default comment add "$(cat "$kfil")" --task TASK-N --as "ai:<modell>"
```

Texten i `$kfil`:

```
Väntar på test. Judge godkände på försök <N>. Gren task-<N>, commit <kort-sha>.

Testa:
1. <vad Rasmus ska se, och var (klickbar länk till vyn)>
2. ...

Säg ok eller beskriv felet. Tasken står i doing med etiketten vantar-test tills dess.
```

Högst 3-4 testpunkter, var och en som vad Rasmus ska se. Fler än så: lägg
dem i portalen med testlista-skillen och länka sessionen i kommentaren.
Skriv sedan till användaren och **stoppa**:

```
TASK-N (<titel>) väntar på test. Judge godkände på försök <N>. Gren task-<N>.
```

Gå vidare till 6b först när Rasmus svarat.

**Utan testläge:** merga grenen till main lokalt och städa worktreen, med
git-kommandona från ok-vägen i 6b. Etiketten och ok-kommentaren därifrån
hör inte hit. Kommentera i stället enligt mallen nedan och flytta till done.

```sh
backlog --profile default comment add "$(cat "$kfil")" --task TASK-N --as "ai:<modell>"

backlog --profile default task move TASK-N --status done --as "ai:<modell>"
```

Texten i `$kfil`:

```
Klar via /backlog-loop. Judge godkände på försök <N>.

Ändrat:
- <fil:rad-sammanfattning>

Verifierat:
- `<verifieringskommando>` → exit 0

Följduppgifter:
- TASK-M (<titel>) - om några
```

Print a one-line summary to the user and **stop**:

```
TASK-N (<titel>) klar. Judge godkände på försök <N>. Verifierat: <kommando> exit 0.
```

### 6b. Efter Rasmus test (bara testläge)

Rasmus svarar i panelen, eller med `/backlog-loop <projekt> TASK-N
--vantar-test`. Läs svaret och välj väg.

**Ok:** merga grenen till main lokalt, städa och flytta till done.
Var mergen sker beror på var main kan stå utcheckad:

- **Huvudcheckouten står på main:** merga där.
- **Huvudcheckouten står på `task-<N>`** (ensam panel): byt till main
  först och merga där.
- **Tasken har en worktree och huvudcheckouten står på en annan gren**
  (till exempel `pm` eller en annan tasks gren): byt inte i
  huvudcheckouten. Byt till main i worktreen, merga där och ta sedan bort
  worktreen. Den får inte stå kvar på main, för då vägrar nästa
  `git checkout main` i huvudcheckouten, även i `bygg-backlog.sh`.
- **Ingen worktree och huvudcheckouten står på en annan tasks gren:** byt
  inte, fråga Rasmus.

Ligger flera tasks som staplade grenar i samma worktree (`task-<M>` byggd
på `task-<N>`): merga den översta grenen. Den bär alla under sig. Ta bort
etiketten på varje task som följer med.

Ocommittade filer som inte hör till tasken, till exempel en speglad
`backlog.md`, får följa med vid bytet. Vägrar `git switch` för att lokala
ändringar skulle skrivas över: tvinga inte, fråga Rasmus. Ta bort
etiketten först när mergen gått igenom.

```sh
git -C <repo_path> branch --show-current      # main, task-<N> eller annan gren
git -C <repo_path> switch main                 # om den står på task-<N>
git -C <repo_path> merge --no-ff task-<N>      # lokalt, ingen push
git -C <repo_path> worktree remove <worktree>  # om en worktree fanns

# Worktree och annan gren i huvudcheckouten:
git -C <worktree> switch main
git -C <worktree> merge --no-ff task-<N>       # översta grenen vid stapling
git -C <repo_path> worktree remove <worktree>

backlog --profile default label detach vantar-test --task TASK-N --as "ai:<modell>"
backlog --profile default comment add \
  "Rasmus testade och gav ok <datum>. Grenen task-<N> mergad till main." \
  --task TASK-N --as "ai:<modell>"
backlog --profile default task move TASK-N --status done --as "ai:<modell>"
```

Kräver mergen konfliktlösning: lös inte gissningsvis. Fråga Rasmus.

**Fel:** ta bort etiketten, skriv ner felet och kör en ny loop på samma gren.

```sh
backlog --profile default label detach vantar-test --task TASK-N --as "ai:<modell>"
backlog --profile default comment add \
  "Rasmus test fallerade: <vad han såg>. Ny loop på task-<N>, försök 1 av max 5." \
  --task TASK-N --as "ai:<modell>"
```

Den nya loopen börjar om på försök 1 och går genom steg 5 igen. Rasmus fel
blir det första som ska rättas, som en failande punkt i ett Judge-kvitto.
Judge kontrollerar att felet är borta, utöver taskens kriterier. Tasken står
kvar i `doing`, och anspråket lever vidare.

### 7. Blocked (max attempts reached or hard blocker)

If the Judge has rejected 5 consecutive attempts, or you hit a real blocker (needs credentials, a product decision, a destructive op, a criterion that is unverifiable as written and the user must clarify), do **not** mark `done`. Move back to `todo` with a full diagnosis:

```sh
backlog --profile default comment add "$(cat "$kfil")" --task TASK-N --as "ai:<modell>"

backlog --profile default task move TASK-N --status todo --as "ai:<modell>"
```

Texten i `$kfil`:

```
Blockerad efter <N> försök via /backlog-loop.

Varför blockerad:
<ett stycke - vad som fortsatte faila, eller vad som behövs utifrån>

Failande kriterier efter senaste Judge-passet:
- <kriterium> - <belägg Judge angav>

Vad som provats:
- Försök 1: <en rad>
- Försök 2: <en rad>

Vad som behövs för att komma loss:
- <konkret åtgärd av Rasmus eller annan task>

Föreslaget nästa steg:
- Skärp acceptanskriterierna (/backlog-enhance-tasks TASK-N)
- ELLER dela i en mindre task med snävare scope
- ELLER tillhandahåll <credential | beslut | referens> och kör /backlog-loop igen
```

Print:

```
TASK-N (<titel>) blockerad efter <N> försök. Diagnosen står i kommentaren.
```

Stop.

### 8. Discovery during execution

If during any attempt you find related work outside the task's scope - a missing test elsewhere, a refactor that would help, a broken adjacent function - **create a new task** rather than expanding this one:

```sh
backlog --profile default task add --project <project> \
  --title "<imperative + specific>" \
  --description "Avknoppad från TASK-N. <kontext>" \
  --type <task|bug|chore> --priority <P1-P5> \
  --as "ai:<modell>" --json
```

Comment on TASK-N linking the new TASK-M. The Judge does not consider spawned tasks part of TASK-N's completion criteria.

## Why a Judge for a single task

Without the Judge, this skill is just "do one task and exit" - the agent self-marks `done` and the same laziness failure mode from the Codex Goal lessons applies (tests pass ≠ feature works; files changed ≠ behavior changed). The Judge enforces that completion is observable, not asserted.

The Judge is light: one task, one set of criteria, no cross-checkpoint state. The contract: read-only, evidence-based, skeptical default, reject proxy signals, never picks the next active task.

## Headless execution

Referensen för headless-, cron- och CI-körning (`claude -p`, drain-skript,
GitHub Actions, miljövariabler, observability) ligger som backlog doc i
projektet infra: kör `backlog doc list --project infra --profile default`
och öppna dokumentet "backlog-loop headless-drift". Vid `/backlog-loop help`:
hänvisa dit och avsluta.

Obs: kommentarsmallarna ovan är försvenskade - blockerade tasks känns igen
på "Blockerad efter", inte "Blocked after".

## Quick command reference

```sh
backlog --profile default project list --json
backlog --profile default task list --project <project> --ready --sort priority --json
backlog --profile default task show TASK-N --json
backlog --profile default task move TASK-N --status doing --as "ai:<modell>"
backlog --profile default task move TASK-N --status done  --as "ai:<modell>"
backlog --profile default task move TASK-N --status todo  --as "ai:<modell>"
backlog --profile default label attach vantar-test --task TASK-N --as "ai:<modell>"
backlog --profile default label detach vantar-test --task TASK-N --as "ai:<modell>"
backlog --profile default plan add --task TASK-N --title "..." --content "..." --as "ai:<modell>" --json
backlog --profile default comment add "..." --task TASK-N --as "ai:<modell>"
backlog --profile default task add --project <project> --title "..." --description "..." --as "ai:<modell>" --json
```

See `skills/backlog/SKILL.md` for the full CLI surface.
