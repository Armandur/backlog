# Kommentarmallar för backlog-loop

SKILL.md pekar hit. Skriv texten till `$kfil` med skrivverktyget och fyll i `<...>`.

## Väntar på test (testläge, steg 6)

```
Väntar på test. Judge godkände på försök <N>. Gren task-<N>, commit <kort-sha>.

Testa:
1. <vad Rasmus ska se, och var (klickbar länk till vyn)>
2. ...

Säg ok eller beskriv felet. Tasken står i doing med etiketten vantar-test tills dess.
```

## Klar (utan testläge, steg 6)

```
Klar via /backlog-loop. Judge godkände på försök <N>.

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
