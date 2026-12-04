# Kommentarmallar för backlog-loop

SKILL.md pekar hit. Skriv texten till `$kfil` med skrivverktyget och fyll i `<...>`.

## Ledaren granskar ett litet paket (steg 5d)

```
Ledaren granskade commit <fullständigt commit-id> i försök <N>. Utfall <PASS eller FAIL>.
- Diff och acceptanskriterier <iakttagelse>.
- Testfel som Rasmus rapporterade, om något <felet, PASS om du verifierade rättelsen, annars FAIL, och belägg>.
- git merge-tree <resultat>.
- Provsvit <kommando och slutkod>.
- Vid FAIL <vad byggaren behöver rätta>.
```

## Väntar på test (testläge, steg 6)

```
Väntar på test. <Judge eller ledaren> godkände försök <N>. Gren task-<N>, commit <kort-sha>.

Testa:
1. <vad Rasmus ska se, och var (klickbar länk till vyn)>
2. ...

Säg ok eller beskriv felet. Tasken står i doing med etiketten vantar-test tills dess.
```

## Klar (utan testläge, steg 6)

```
Klar via /backlog-loop. <Judge eller ledaren> godkände försök <N>.

Ändrat:
- <fil:rad-sammanfattning>

Verifierat:
- `<verifieringskommando>` → exit 0

Följduppgifter:
- TASK-M (<titel>) - om några
```

## Blockerad (steg 7)

```
Blockerad efter <N> försök via /backlog-loop.

Varför blockerad:
<ett stycke - vad som fortsatte faila, eller vad som behövs utifrån>

Kriterier som granskaren underkände:
- <kriterium> - <granskarens belägg>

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
