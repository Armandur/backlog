---
name: backlog-loop
description: Kör en Backlog-uppgift genom implementation, prov och oberoende granskning. Anropa /backlog-loop PROJECT för nästa todo eller /backlog-loop PROJECT REF för en viss uppgift. Ledaren granskar små paket. En separat Judge granskar övriga paket.
---

# backlog-loop

Arbeta med en task. Implementera, verifiera och rätta tills granskaren godkänner resultatet.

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
efter godkänd granskning. Kör testläge om du är osäker på om beteendet är synligt.

If the user omits `<project>` (and didn't pass `help`), list available projects and ask which one - do not guess:

```sh
backlog --profile default project list --json
```

If the user passes `help`, point to the headless doc (see **Headless execution** below) and exit. Do not pick up a task.

## Hard rules

- **One task only.** The skill never moves to a second task. The user invokes it again if they want more.
- **Oberoende granskning.** Kräv ett godkänt kvitto från Judge eller ledaren enligt steg 5c och 5d. Byggaren får aldrig godkänna sitt eget arbete.
- **Testläge kräver Rasmus ok.** Tasken står kvar i `doing` med etiketten `vantar-test` inför test. Se steg 5c och 6 för när du sätter etiketten.
- **Main får bara testat.** Committa på taskens gren, aldrig direkt på main i testläge. Aldrig `git add -A`, bara taskens filer (se **Worktree, gren och arbetar**).
- **Högst fem försök.** Implementation, prov och granskning utgör ett försök. Efter fem avslag går du till steg 7.
- **Never expand scope silently.** Work discovered mid-execution that's outside the task → new task, not silent expansion of this one.
- **Always attribute writes.** `--as "ai:<modell>"` on every write.
- **Always `--profile default`**.
- **The Judge never calls advisor.** The Judge sub-agent already *is* the critical-review step - advisor-ing the advisor just adds latency for no independent signal. See the hard rules in `judge-mall.md`.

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

**Väntar tasken på test?** Kontrollera att tasken står i `doing` med
etiketten `vantar-test` och att kvittot godkänner den aktuella commiten.
Gå då till 6b på den befintliga grenen med samma anspråk.
Ett litet paket kan ha etiketten medan ledaren fortfarande granskar.
Följ då ledarens besked innan du går vidare.

### 2. Check the description is judgeable

Granskaren behöver kriterier som går att verifiera. Läs hela uppgiften och kontrollera att den innehåller dem.

**Sufficient:** explicit acceptance criteria (a checklist, or sentences naming the observable outcome) AND at least one verification approach (a command, a check, or "manual: <what to inspect>"). The structured shape produced by `backlog-enhance-tasks` (Context / Acceptance criteria / Implementation hints / Verification) is the ideal.

**Insufficient:** empty description, one-line title-only, or vague language with no observable signal of done.

If insufficient, **stop**. Post a comment and exit without picking up:

```sh
backlog --profile default comment add \
  "Kan inte plockas upp via /backlog-loop: beskrivningen saknar judgeable acceptanskriterier. Saknas: <kriterier | verifieringskommandon | båda>. Kör /backlog-enhance-tasks TASK-N först." \
  --task TASK-N --as "ai:<modell>"
```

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

### 5. Upprepa tills granskaren godkänner

Gör högst fem försök. Varje försök går genom steg 5a till 5e.

**5a. Implement (attempt N)**

If `N == 1`: implement from scratch against the description and any attached plan.

Från försök 2 läser du föregående kvitto i taskens kommentarer. Rätta det som granskaren underkände.

For larger work, delegate to a sub-agent via the `Agent` tool (`general-purpose` for implementation, `Explore` for research). Pass the task description, the failing criteria from the last Judge receipt (if any), and the verification command. The sub-agent must not move the board.

Drop progress comments at meaningful milestones:

```sh
backlog --profile default comment add \
  "Försök N: ändrade <fil:rad>, la till test i <fil:rad>." \
  --task TASK-N --as "ai:<modell>"
```

**5b. Run verification**

Kör alla verifieringskommandon i uppgiften. Spara kommandonas utdata och slutkoder.
Försök rätta fel högst två gånger före granskningen. Anteckna vad granskaren behöver kontrollera för hand.

Kör pytest med `-n auto` när projektets provmiljö har pytest-xdist.
Använd `tmp_path` för provfiler och hämta lediga portar med `svc port`.
Ge varje prov som behöver en databas en egen databas. Dela ingen global databas mellan prov.

**5c. Välj granskare**

Följ Rasmus beslut om granskning efter paketets storlek.
Gränsen för ett litet paket finns i fabrik-skillen, avsnittet ”Granskning efter paketets storlek”.
Räkna tveksamma paket som större.

- **Litet paket med ledare eller koordinator.** Byggaren kör proven, committar verifierat läge och låter commiten ligga still.
  I testläge sätter byggaren `vantar-test` efter egna gröna prov och lämnar tasken i `doing`.
  Använd etikettkommandot i steg 6. I Orca skickar byggaren sedan `worker_done` med gren och fullständigt commit-id.
  Utanför Orca lämnar byggaren samma uppgifter direkt till ledaren.
  Följ `fabrik-paket` för rapporten när du arbetar i en fabrik.
  Ledaren granskar efter överlämningen. Ledaren läser diffen, kör `git merge-tree` och kör provsviten.
  Ledaren skriver ett kort kvitto på tasken enligt steg 5d. Följ steg 5e när kvittot finns.
  Paketet får ingen separat Judge eller diffgranskare.
- **Övriga paket.** Ordna en separat Judge enligt instruktionerna nedan.
  En ensam session utan ledare eller koordinator behåller Judge även för små ändringar.
  Judge behövs där eftersom ingen annan läser diffen.

**När paketet behöver en separat Judge**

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

**Codex-session utanför Orca.** Starta en separat subagent och ge den hela Judge-mallen.

**Orca-worker:** en worker har inte `Agent`-verktyget som oberoende Judge.
Koordinatorn startar då en separat Judge-worker på en frusen commit och
väljer Judges leverantör enligt delegera-skillen, avsnittet "Välj leverantör
för Judge". Kvittot sparas som task-kommentar enligt 5d. Byggaren committar
verifierat läge på taskens gren, lämnar projekt, task, försök, worktree,
gren och fullständigt HEAD-id till koordinatorn och låter koden ligga still
under Judge. Mekaniken (briefens innehåll, skrivskyddad start, `worker-start`
och kontroll av läget före och efter) står i delegera-skillen, avsnittet
"Ordna en separat Judge". Kopiera inte den hit.

**5d. Skriv kvittot på tasken**

När Judge granskar, lägg hela svaret i `$kfil` med rubriken `[JUDGE RECEIPT]`.
När ledaren granskar, skriver ledaren ett kort kvitto enligt ”Ledaren granskar ett litet paket” i `kommentarmallar.md`.

```sh
backlog --profile default comment add "$(cat "$kfil")" --task TASK-N --as "ai:<modell>"
```

**5e. Följ granskningens utfall**

- **PASS.** Gå till steg 6. I en fabrik tar ledaren vid för ett litet paket som redan har `vantar-test`.
- **FAIL.** Rätta de underkända kriterierna i nästa försök. Om byggaren satte `vantar-test` i steg 5c, ta bort etiketten före rättelsen.
  Gå till steg 7 efter fem avslag.

### 6. Complete

När granskaren ger PASS, committa de godkända ändringarna om de ännu saknar en commit.
Ta bara med taskens filer.

```sh
git -C <worktree eller repo_path> add <taskens filer>
git -C <worktree eller repo_path> commit -m "<svensk imperativ>"
```

**Testläge.** För paket som behöver Judge sätter du `vantar-test` först efter Judge PASS.
Det gäller även små ändringar i en ensam session. Små paket med ledare får etiketten redan i steg 5c.
Skriv vad Rasmus ska testa och lämna tasken i `doing`. Anspråket och grenen står kvar.

```sh
backlog --profile default label attach vantar-test --task TASK-N --as "ai:<modell>"
backlog --profile default comment add "$(cat "$kfil")" --task TASK-N --as "ai:<modell>"
```

Texten i `$kfil`: se "Väntar på test (testläge, steg 6)" i `kommentarmallar.md`.

Högst 3-4 testpunkter, var och en som vad Rasmus ska se. Fler än så: lägg
dem i portalen med testlista-skillen och länka sessionen i kommentaren.
Skriv sedan till användaren och **stoppa**:

```
TASK-N (<titel>) väntar på test. Granskaren godkände försök <N>. Gren task-<N>.
```

Gå vidare till 6b först när Rasmus svarat.

**Utan testläge.** Merga grenen till main lokalt enligt git-stegen i 6b.
Hoppa över Backlog-kommandona i 6b. Den här vägen har ingen `vantar-test`-etikett eller kommentar om Rasmus merge-OK.
Kör hela provsviten på main efter lyckad merge.
Städa worktreen och flytta tasken till `done` först när mergen har lyckats och proven på main är gröna.
Använd mallen nedan för slutkommentaren.

```sh
backlog --profile default comment add "$(cat "$kfil")" --task TASK-N --as "ai:<modell>"

backlog --profile default task move TASK-N --status done --as "ai:<modell>"
```

Texten i `$kfil`: se "Klar (utan testläge, steg 6)" i `kommentarmallar.md`.

Print a one-line summary to the user and **stop**:

```
TASK-N (<titel>) klar. Granskaren godkände försök <N>. Verifierat: <kommando> exit 0.
```

### 6b. Efter Rasmus test (bara testläge)

Kontrollera att granskaren har godkänt commiten innan du går vidare.
Rasmus svarar i panelen, eller med `/backlog-loop <projekt> TASK-N
--vantar-test`. Läs svaret och välj väg.

**Ok.** Lägg grenen i mergekön. Den som mergar samlar begärandena
och tar alla paket med merge-OK i ett varv. Kör `git merge-tree` mot
aktuella main före varje merge. Merga ett paket i taget.

Kör sedan hela provsviten en gång per berörd app på main, efter hela varvet.
Om en svit faller, prova paketen var för sig för att hitta felet.
Städa och flytta taskarna till `done` först efter gröna prov på main.

Var du mergar beror på var du kan checka ut main.

- **Huvudcheckouten står på main:** merga där.
- **Huvudcheckouten står på `task-<N>`** (ensam panel): byt till main
  först och merga där.
- **Tasken har en worktree och huvudcheckouten står på en annan gren**
  (till exempel `pm` eller en annan tasks gren): byt inte i
  huvudcheckouten. Byt till main i en av worktree-katalogerna och kör
  hela varvet där. Städa efter gröna prov så att worktreen släpper main.
  Så länge worktreen står på main vägrar nästa `git checkout main` i
  huvudcheckouten. Det gäller även i `bygg-backlog.sh`.
- **Ingen worktree och huvudcheckouten står på en annan tasks gren:** byt
  inte, fråga Rasmus.

Ligger flera tasks som staplade grenar i samma worktree, merga den översta godkända grenen.
Kontrollera att alla grenar som följer med också har merge-OK.
Ta bort etiketten på varje task som följde med efter gröna prov på main.

Ocommittade filer som inte hör till tasken, till exempel en speglad
`backlog.md`, får följa med vid bytet. Vägrar `git switch` för att lokala
ändringar skulle skrivas över: tvinga inte, fråga Rasmus.

```sh
git -C <repo_path> branch --show-current      # main, task-<N> eller annan gren
git -C <repo_path> switch main                 # om den står på task-<N>
git -C <repo_path> merge-tree --write-tree main task-<N> &&
  git -C <repo_path> merge --no-ff task-<N>    # lokalt, ingen push

# Worktree och annan gren i huvudcheckouten:
git -C <worktree> switch main                 # en gång före varvet
git -C <worktree> merge-tree --write-tree main task-<N> &&
  git -C <worktree> merge --no-ff task-<N>     # översta grenen vid stapling

# Efter hela varvet: kör hela provsviten en gång per berörd app på main.
# Efter gröna prov:
git -C <repo_path> worktree remove <worktree>  # om en worktree fanns

backlog --profile default label detach vantar-test --task TASK-N --as "ai:<modell>"
backlog --profile default comment add \
  "Rasmus gav merge-OK <datum>. Grenen task-<N> ligger på main. Provsviten gick igenom på main." \
  --task TASK-N --as "ai:<modell>"
backlog --profile default task move TASK-N --status done --as "ai:<modell>"
```

Om `git merge-tree` visar en konflikt, hoppa över den grenen och fråga Rasmus.
Om en merge kräver att du löser en konflikt, fråga Rasmus. Gissa inte hur du ska lösa den.

**Fel:** ta bort etiketten, skriv ner felet och kör en ny loop på samma gren.

```sh
backlog --profile default label detach vantar-test --task TASK-N --as "ai:<modell>"
backlog --profile default comment add \
  "Rasmus test fallerade: <vad han såg>. Ny loop på task-<N>, försök 1 av max 5." \
  --task TASK-N --as "ai:<modell>"
```

Den nya loopen börjar om på försök 1 och går genom steg 5 igen.
Rätta felet som Rasmus hittade först.

Granskaren kontrollerar att felet är borta och tar upp det som en egen punkt i kvittot.
Granskaren ger punkten PASS om felet är borta. Annars ger granskaren den FAIL.
Granskaren kontrollerar även taskens övriga kriterier.
Tasken står kvar i `doing` och anspråket lever vidare.

### 7. Blocked (max attempts reached or hard blocker)

Efter fem avslag i rad flyttar du tasken till `todo` och skriver vad som blockerar den.
Gör samma sak om arbetet kräver behörighet, inloggning, ett produktbeslut eller en destruktiv åtgärd.
Det gäller också om ett kriterium inte går att verifiera och Rasmus behöver förtydliga det.

```sh
backlog --profile default comment add "$(cat "$kfil")" --task TASK-N --as "ai:<modell>"

backlog --profile default task move TASK-N --status todo --as "ai:<modell>"
```

Texten i `$kfil`: se "Blockerad (steg 7)" i `kommentarmallar.md`.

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

Länka TASK-M i en kommentar på TASK-N. Granskaren bedömer TASK-N utifrån dess egna kriterier.

## Varför en oberoende granskare

Granskaren kontrollerar att ändringen uppfyller taskens kriterier och att proven täcker ändringen.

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
