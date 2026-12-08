# nabakan: plan aplikacji

## Kontekst

Prosty, samodzielnie hostowany kanban, który łączy agenta AI (np. Claude Code) z człowiekiem. Agent przez MCP porządkuje swoją pracę (tworzy zadania, prowadzi checklisty, zgłasza efekty do akceptacji). Człowiek w przeglądarce śledzi postęp, zatwierdza zadania do realizacji i robi review w stylu GitHuba (Comment / Request changes / Accept). Inspiracja: borgius/kanban-lite, ale celowo prościej: stałe 5 stanów, Go, jeden kontener, bez auth (serwer stoi za VPN w prywatnej sieci).

Ustalenia z rozmowy:
- Integracja przez **MCP (Streamable HTTP) + REST**. REST obsługuje UI, MCP agenta. Pod spodem jest ta sama warstwa serwisowa.
- **Wiele tablic**, jedna tablica na repo/projekt. Agent łączy się przez URL MCP przypisany do tablicy.
- **SQLite** jako źródło prawdy, treść kart w Markdown. **Eksport do `.nabakan/` w repo** jako snapshot do commitu.
- Frontend **Svelte 5 + Vite (SPA)**, zwykły nowoczesny CSS, UI po angielsku, motyw jasny/ciemny wg systemu z przełącznikiem.
- Live update przez **SSE**. Powiadomienia w UI (badge, dźwięk, licznik w tytule zakładki) i **powiadomienia przeglądarki**.
- Obrazki wszędzie: w opisie zadania (np. mocki), jako dowód w review, w odpowiedziach agenta. Agent dostaje je jako MCP image content.
- **Sprinty**: nazwany etap tablicy ze wspólnym backlogiem, żeby jedna tablica nie puchła od zadań. Agent ma do nich tylko odczyt.
- **Panel powiadomień** pod ikoną dzwonka. Karty wymagające uwagi są oznaczone kolorem bezpośrednio na tablicy, bez osobnego paska.
- Karta otwiera się w **podzielonym ekranie** obok tablicy. Kliknięcie innej karty podmienia treść panelu.

---

## 1. Model pracy (workflow)

```
backlog ──(user)──▶ todo ──(agent/user)──▶ in-progress ──(agent/user)──▶ accepting ──(ONLY user: Accept)──▶ finished
                                                ▲                                  │
                                                └─(user: Request changes  LUB  agent: gdy są otwarte wątki)─┘
```

| Przejście | Agent | Użytkownik |
|---|---|---|
| utworzenie karty | tak, zawsze w `backlog` | tak, w dowolnym stanie |
| backlog → todo („zatwierdzone, możesz brać”) | **nie** | tak |
| todo → in-progress (start) | tak | tak |
| in-progress → todo (porzucenie) | tak | tak |
| in-progress → accepting (submit) | tak, z podsumowaniem | tak |
| accepting → finished (Accept) | **nie** | tak, tylko gdy nie ma otwartych wątków |
| accepting → in-progress | tak, **tylko gdy karta ma otwarte wątki review** (`take_back_for_changes`) | tak (Request changes, wymagany min. 1 komentarz) |
| dowolne inne (np. finished → backlog) | nie | tak (drag & drop) |

Reguły egzekwuje serwer w jednym miejscu (`internal/workflow`). MCP i REST przekazują aktora (`agent` / `user`).

**Review (jak PR na GitHubie):**
- Użytkownik wysyła review z werdyktem: `comment` (sam komentarz, status bez zmian), `request_changes` (karta wraca do `in-progress` z flagą `changes_requested`) albo `accept` (karta przechodzi do `finished`).
- Każdy komentarz review zaczyna **wątek**. Agent odpowiada w wątku (tekst i obrazki), np. „Fixed in …”.
- **Tylko użytkownik** oznacza wątek jako `resolved`. Rozwiązanego wątku nie da się ponownie otworzyć. Kolejna uwaga to nowy komentarz, czyli nowy wątek.
- Typowy przepływ użytkownika: zostawia komentarze (werdykt `comment`), potem w CLI mówi agentowi „popraw”. Agent sam przenosi kartę `accepting → in-progress` (`take_back_for_changes`), co ustawia `changes_requested`. Bez otwartych wątków serwer odrzuca to przejście z czytelnym błędem. Agent nie może też zamknąć karty ani rozwiązywać wątków.
- Accept jest zablokowany, dopóki są otwarte wątki. UI pokazuje „Resolve all threads to accept”.
- Po poprawkach agent wywołuje znowu `submit_for_review` (karta wraca do `accepting`, flaga `changes_requested` się czyści, `review_round++`).
- Wątki są dwojakie: **komentarze review** (każdy komentarz w review zaczyna wątek) oraz **pytania** poza review, które każda strona może zadać na karcie w dowolnym stanie poza `finished` (agent: `ask_question`). Nie ma ogólnego czatu na karcie. Otwarte pytania też blokują Accept, ale nie pozwalają agentowi cofnąć karty z `accepting`.

**„Agent czeka na Ciebie w CLI” (attention):**
- Agent przed zadaniem pytania w terminalu wywołuje `request_attention(card, message)`.
- Karta dostaje pulsujący badge „Waiting for you in CLI”. Pojawia się powiadomienie przeglądarki, dźwięk i licznik w tytule zakładki.
- Flaga czyści się automatycznie przy następnej mutacji tej karty przez agenta, przez `clear_attention` albo przyciskiem „Dismiss” w UI.
- Opcjonalnie (faza 2): gotowy snippet **hooków Claude Code** (`Notification` → `POST /api/boards/{slug}/attention`, `UserPromptSubmit` → clear). Działa wtedy nawet bez pamiętania o tym przez agenta. Serwer przypina attention do aktywnej karty `in-progress` tej tablicy.
- Wejście karty do `accepting` też wysyła powiadomienie („Ready for review”).

**Sprinty:**
- Sprint to nazwany etap tablicy: nazwa, cel i opcjonalne daty początku i końca. W jednej tablicy może być aktywny najwyżej jeden sprint. Sprinty są opcjonalne; tablica bez nich działa jak dotąd.
- **Backlog jest wspólny dla całej tablicy.** Pozostałe kolumny (todo, in-progress, accepting, finished) pokazują karty aktywnego sprintu.
- Karta dołącza do aktywnego sprintu, gdy opuszcza backlog. Powrót do backlogu odpina ją od sprintu.
- Rozpoczęcie pierwszego sprintu dołącza do niego karty, które już są poza backlogiem i nie są zakończone.
- **Zamknięcie sprintu** (tylko użytkownik): dialog pokazuje niedokończone karty i dla każdej pozwala wybrać „następny sprint” (status zostaje bez zmian) albo „backlog”. Można od razu rozpocząć kolejny sprint. Zakończone karty zostają w zamkniętym sprincie i da się je przejrzeć w widoku historii (tylko do odczytu).
- **Agent ma tylko odczyt**: `board_overview` zwraca aktywny sprint z celem i datami, `list_cards` domyślnie obejmuje backlog i aktywny sprint. Agent nie tworzy, nie edytuje i nie zamyka sprintów.

**Powiadomienia:**
- Zapisywane na serwerze (tabela `notifications`) i wysyłane przez SSE. Rodzaje: agent czeka w CLI, karta gotowa do review, agent odpowiedział na komentarz, agent cofnął kartę do poprawek, agent zaproponował nową kartę.
- Dzwonek w górnym pasku pokazuje liczbę nieprzeczytanych. Panel zbiera zdarzenia ze wszystkich tablic. Kliknięcie otwiera kartę i oznacza powiadomienie jako przeczytane. Jest też „Mark all as read” i filtr „Unread only”.
- Dźwięk i powiadomienie przeglądarki dotyczą tylko „czeka w CLI” i „gotowa do review”.

---

## 2. Model danych (SQLite)

```
boards        id, slug (unique, [a-z0-9-]), name, description, key (np. "AK"), next_number,
              created_at, archived_at
sprints       id, board_id, name, goal, starts_on, ends_on, status (active|closed),
              started_at, closed_at            -- unique: one active sprint per board
cards         id, board_id, sprint_id (NULL = backlog / board without sprints),
              number (per-board → "AK-12"), title, description_md,
              status (backlog|todo|in-progress|accepting|finished), position (REAL, fractional),
              created_by (user|agent), review_state (none|pending|changes_requested|accepted),
              review_round, attention_message, attention_since,
              created_at, updated_at, started_at, submitted_at, finished_at
checklist     id, card_id, text, done, position, updated_by, updated_at
reviews       id, card_id, kind (submission|review|taken-back), author (user|agent),
              verdict (comment|request_changes|accept, tylko review), body_md, round, created_at
comments      id, card_id, review_id (NULL dla odpowiedzi i pytań), thread_id (root id; root: = id),
              author (user|agent), body_md, resolved_at (tylko root), created_at
attachments   id, card_id, owner_kind (card|comment|review), owner_id, filename, mime,
              size, sha256, width, height, caption, created_by, created_at
events        id (autoinc = SSE id), board_id, card_id, type, actor, payload_json, created_at
notifications id, board_id, card_id, kind (attention|review|reply|taken-back|created), text,
              created_at, read_at
```

- Pliki obrazków leżą na dysku: `/data/attachments/<sha256[:2]>/<sha256>.<ext>`. Deduplikacja po hashu. Akceptowane typy: png/jpeg/webp/gif, limit np. 10 MB.
- W Markdown obrazek wstawia się jako `![caption](/files/<attachment-id>)`. Wklejenie ze schowka w UI robi upload i wstawia link.
- `events` zasila SSE (z obsługą `Last-Event-ID` przy reconnect) i daje prosty audyt. Retencja np. 30 dni.
- Migracje to pliki SQL embedowane w binarce i odpalane przy starcie. Tryb WAL, `busy_timeout`.

---

## 3. Backend (Go)

- **Go 1.26+** (wymaga tego `modernc.org/sqlite`), stdlib `net/http` (`ServeMux` z wzorcami `GET /api/boards/{slug}`), `log/slog`.
- **SQLite**: `modernc.org/sqlite` (czysty Go, bez CGO, więc statyczna binarka), `database/sql` i ręczne zapytania (ewentualnie `sqlc`).
- **MCP**: oficjalny `github.com/modelcontextprotocol/go-sdk`, transport Streamable HTTP.
- **Frontend** embedowany przez `go:embed` (`web/dist`), z fallbackiem SPA na `index.html`.
- Jedna binarka `nabakan` (`nabakan serve`, opcjonalnie `nabakan export --board x --out dir`).

### Struktura

```
cmd/nabakan/main.go
internal/config        env: NABAKAN_ADDR, NABAKAN_DATA_DIR, NABAKAN_PUBLIC_URL, NABAKAN_MAX_UPLOAD_MB
internal/store         SQLite, migracje, repozytoria (boards, cards, checklist, reviews, comments, attachments, events)
internal/workflow      maszyna stanów + reguły aktor/przejście (czysta logika, dobrze testowalna)
internal/service       operacje domenowe (CreateCard, Move, SubmitReview, Reply, Resolve, Attention…), emitują eventy
internal/events        hub pub/sub dla SSE
internal/api           handlery REST + SSE + /files
internal/mcpserver     narzędzia MCP → service (actor=agent)
internal/export        generowanie drzewa .nabakan/ (md + frontmatter) oraz zip
web/                   Svelte app
migrations/*.sql
Dockerfile, compose.yaml
```

### REST API (dla UI, JSON)

```
GET    /api/boards                                  lista + liczniki per status + attention count
POST   /api/boards                                  {name, slug, key}
GET    /api/boards/{slug}?sprint={id}               tablica + backlog + karty sprintu (domyślnie aktywnego)
PATCH  /api/boards/{slug}   DELETE /api/boards/{slug} (archiwizacja)
GET    /api/boards/{slug}/export.zip
POST   /api/boards/{slug}/cards
GET    /api/boards/{slug}/sprints                   lista sprintów (aktywny + historia)
POST   /api/boards/{slug}/sprints                   {name, goal, starts_on?, ends_on?}  start sprintu
PATCH  /api/sprints/{id}                            nazwa, cel, daty
POST   /api/sprints/{id}/close                      {decisions: {cardId: next|backlog}, next?: {name, goal, ends_on?}}
GET    /api/notifications?unread=1                  wszystkie tablice, najnowsze pierwsze
POST   /api/notifications/{id}/read   POST /api/notifications/read-all
GET    /api/cards/{id}                              pełna karta: opis, checklist, reviews, wątki, załączniki
PATCH  /api/cards/{id}                              title, description_md
POST   /api/cards/{id}/move                         {status, before_id?, after_id?}  (drag & drop)
DELETE /api/cards/{id}
POST   /api/cards/{id}/checklist   PATCH/DELETE /api/checklist/{id}   POST /api/cards/{id}/checklist/reorder
POST   /api/cards/{id}/reviews                      {verdict, body, comments:[string]}
POST   /api/cards/{ref}/questions                   {body} pytanie poza review (stan inny niż finished)
POST   /api/threads/{id}/replies                    {body} (user też może dopisać w wątku)
POST   /api/threads/{id}/resolve
DELETE /api/cards/{id}/attention
POST   /api/boards/{slug}/attention                 (hook Notification; JSON hooka na stdin, flaguje ostatnio zmienianą kartę in-progress)
DELETE /api/boards/{slug}/attention                 (hook UserPromptSubmit; zdejmuje flagi na tablicy)
POST   /api/cards/{id}/attachments  (multipart, pole `file`)   GET /files/{id}
GET    /api/events?board={slug}                     SSE; bez parametru = wszystkie tablice (powiadomienia globalne)
GET    /healthz
```

Eventy SSE: `card.created|updated|moved|deleted`, `checklist.changed`, `review.submitted`, `comment.added`, `thread.resolved`, `attention.set|cleared`, `sprint.started|updated|closed`, `notification.created|read`, `board.*`. Payload zawiera zmienioną kartę w lekkiej formie, żeby UI patchowało store bez refetchu.

### MCP: endpoint per tablica `POST /mcp/b/{slug}`

Konfiguracja w repo: `claude mcp add --transport http nabakan http://kanban.lan:8080/mcp/b/nabakan` (albo wpis w `.mcp.json`). Serwer MCP ustawia `instructions` z krótkim opisem workflow, który agent dostaje automatycznie.

| Narzędzie | Opis |
|---|---|
| `board_overview` | podsumowanie: aktywny sprint (nazwa, cel, daty; tylko odczyt), liczniki, karty `todo`, karty `in-progress` (z `changes_requested` na górze), czekające w `accepting` |
| `list_cards(status?)` | backlog + aktywny sprint: id, tytuł, status, postęp checklisty, flagi |
| `get_card(id)` | Markdown + checklist + otwarte wątki review z odpowiedziami. **Obrazki jako MCP `ImageContent`** (opis + komentarze, z limitem rozmiaru/liczby i miniaturami) |
| `create_card(title, description_md, checklist[])` | zawsze w `backlog`, `created_by=agent` |
| `update_card(id, title?, description_md?)` | |
| `next_card()` | proponuje kolejną kartę: najpierw `changes_requested`, potem najwyższa w `todo` |
| `start_card(id)` | todo → in-progress |
| `release_card(id)` | in-progress → todo |
| `take_back_for_changes(id)` | accepting → in-progress, tylko gdy są otwarte wątki review; zwraca te wątki |
| `checklist_add(card, items[])`, `checklist_update(item, done?, text?)` | |
| `attach_image(card, data_base64, name?)` | typ rozpoznawany z zawartości; zwraca markdown do wklejenia w opis, podsumowanie albo odpowiedź |
| `submit_for_review(card, summary)` | → accepting, podsumowanie trafia do osi review jako zgłoszenie rundy |
| `reply_to_thread(thread, body)` | odpowiedź w wątku: komentarz review albo pytanie |
| `ask_question(card, question)` | pytanie do użytkownika na karcie w dowolnym stanie poza finished |
| `request_attention(card, message)` / `clear_attention(card)` | flaga „czekam w CLI” |
| `export_board(include_finished?)` | zwraca listę `{path, content}` dla `.nabakan/<slug>/…` do zapisania w repo przez agenta |

Błędy reguł workflow („agents cannot move cards to finished”) wracają jako czytelne `isError` tool results, żeby agent zrozumiał, co ma zrobić.

### Format eksportu (snapshot do repo)

```
.nabakan/nabakan/
  README.md                     # przegląd tablicy: tabela kart per status
  todo/AK-12-login-page.md
  finished/AK-03-setup-docker.md
```
```markdown
---
id: AK-12
title: Login page
status: in-progress
review_state: changes_requested
created_by: user
created_at: 2026-12-06T18:00:00Z
---
# Login page
<opis>

## Checklist
- [x] Form layout
- [ ] Validation

## Review (round 2)
> **Request changes** (user, 2026-12-06): …
> - [open] Button misaligned → agent: "Fixed in …"
```
Obrazki w eksporcie są linkami absolutnymi (`NABAKAN_PUBLIC_URL/files/…`). Opcja zip z UI dołącza je do `assets/`. Import nie wchodzi do MVP.

---

## 4. Frontend (Svelte 5 + Vite)

- SPA, własny router na hashu (~30 linii). Trasy: `#/`, `#/b/{slug}`, `#/b/{slug}/c/{id}`. Otwarta karta to panel w **podzielonym ekranie** obok tablicy; link do niej da się skopiować. Poniżej 60rem panel zakrywa tablicę.
- Czcionka **JetBrains Mono** (zmienna, licencja OFL) hostowana lokalnie z `web/src/assets/fonts/`, bez zewnętrznych CDN. Kolory: Catppuccin Latte (jasny) i Macchiato (ciemny).
- Menu (preferencje, powiadomienia, sprinty) to `<dialog>` z przezroczystym tłem: klik obok tylko je zamyka i nie trafia w kartę pod spodem.
- Stan: runes (`$state`) w modułach `.svelte.js` (`boards`, `board`, `notifications`), zasilany REST, a potem patchowany eventami SSE (`EventSource`, auto-reconnect, wskaźnik połączenia).
- Markdown: `marked` + `DOMPurify`. Edytor to `<textarea>` z zakładkami Write/Preview (jak na GitHubie), wklejanie i przeciąganie obrazków robi upload i wstawia `![](...)`.
- Drag & drop: natywne HTML5 DnD (bez biblioteki) z pozycjonowaniem frakcyjnym. Dostępna alternatywa to menu „Move to…” na karcie i skróty klawiszowe.
  - Upuszczenie z `accepting` na `finished` otwiera dialog Accept (blokada przy otwartych wątkach).
  - Upuszczenie z `accepting` na `in-progress` otwiera dialog Request changes.
- Powiadomienia: `Notification` API (prośba o zgodę z poziomu ustawień, działa po HTTPS), dźwięk przez krótki `AudioContext` beep albo plik, licznik `(n) nabakan` w `document.title`, favicon z kropką.
- **CSS bez frameworka**, nowoczesne standardy:
  - `@layer reset, tokens, base, components, utilities`
  - custom properties + `color-scheme: light dark` + `light-dark()`, kolory w `oklch()`
  - natywne zagnieżdżanie CSS, `:has()` (np. kolumna z kartą attention), container queries dla kafli kart
  - `<dialog>` dla modali i menu
  - siatka kolumn: `grid` z `minmax()`, na wąskich ekranach poziomy scroll ze `scroll-snap`
  - style komponentów w `<style>` Svelte (scoped), tokeny globalnie w `tokens.css`

---

## 5. Ekrany do zamockowania

1. **Boards (home)**: lista tablic (klucz, nazwa, aktywny sprint, cel sprintu lub opis zawijany do 3 linii, liczniki 5 stanów jako pasek, „N waiting for you” / „N to review”, czas aktualizacji w prawym górnym rogu), przycisk „New board”, pusty stan.
2. **New board dialog**: name, slug, key. Po utworzeniu pokazuje gotowy snippet `claude mcp add …` / `.mcp.json` do skopiowania.
3. **Board view**: górny pasek (nazwa, filtr, ustawienia tablicy, wskaźnik SSE, dzwonek, preferencje), obok nazwy tablicy rozwijane menu sprintu (przycisk z nazwą i liczbą dni do końca; w menu cel, daty, postęp, Edit / Close sprint i lista sprintów z historią), bez osobnego paska zabierającego wysokość, 5 kolumn z delikatnym tłem w kolorze stanu. `finished` pokazuje ostatnie N kart z „Show all”. Szybkie dodawanie karty w `backlog`/`todo`. Widok zamkniętego sprintu jest tylko do odczytu.
4. **Card tile**: cienka ramka i jeden mały cień; `AK-12`, tytuł, pasek postępu checklisty (3/5), ikonka autora (agent/user), miniatura pierwszego obrazka lub licznik obrazków. Kolor oznacza, co wymaga Ciebie: żółty pasek „Waiting for you in the CLI”, żółta ramka i chip „Ready for review”; do tego `Changes requested`, `2 open comments`. Otwarta karta ma ramkę w kolorze agenta.
5. **Card detail (podzielony ekran; pełny ekran na mobile)**:
   - nagłówek: id, edytowalny tytuł, status (select), daty
   - baner attention z treścią pytania agenta i „Dismiss”
   - opis (Write/Preview, wklejanie obrazków)
   - checklista (dodawanie, odhaczanie, przeciąganie kolejności)
   - galeria załączników (lightbox)
   - **Review**: oś rund (summary agenta → review użytkownika → wątki z odpowiedziami agenta, przycisk Resolve) i na dole box „Submit review” z radiami **Comment / Request changes / Accept** (jak na GitHubie), z możliwością dodania kilku komentarzy-wątków i obrazków
6. **Dialogi z drag & drop**: Accept confirm (lub blokada) i Request changes (wymagany komentarz).
7. **Image lightbox**.
8. **Board settings**: nazwa/opis, snippet MCP, snippet hooków Claude Code, eksport zip, archiwizacja.
9. **Preferencje (menu)**: motyw (system/jasny/ciemny), dźwięk on/off, włącz powiadomienia przeglądarki (z info o HTTPS, gdy `!isSecureContext`).
10. **Toasty**: „AK-12 ready for review”, „Agent waiting on AK-7”, utracone połączenie.
11. **Panel powiadomień** (dzwonek z licznikiem): lista ze wszystkich tablic, nieprzeczytane wyróżnione, „Mark all as read”, „Unread only”; kliknięcie otwiera kartę.
12. **Sprinty**: dialog startu/edycji (nazwa, cel, daty), dialog zamknięcia (niedokończone karty: następny sprint albo backlog; start kolejnego sprintu), menu sprintów z historią.

Mocki najlepiej robić od razu jako komponenty Svelte na danych z pliku `mock-data.js` (tablica z kartami we wszystkich stanach i flagach). Potem podmienia się tylko źródło danych.

---

## 6. Konteneryzacja i deployment

- **Dockerfile multi-stage**: `node:22-alpine` (build `web/`) → `golang:1.27-alpine` (`CGO_ENABLED=0 go build -trimpath -ldflags "-s -w"`) → `gcr.io/distroless/static:nonroot`. Wynik to obraz rzędu ~20 MB.
- Wolumen `/data` (`nabakan.db` + `attachments/`), port 8080, `HEALTHCHECK` przez `/healthz` (binarka ma subkomendę `nabakan healthcheck`, bo distroless nie ma curla).
- `compose.yaml` tylko z usługą `nabakan`. HTTPS (potrzebny do powiadomień przeglądarki) zapewnia własny reverse proxy użytkownika, np. Caddy w homelabie; README opisuje wymagania (bez buforowania SSE).
- SSE za reverse proxy: nagłówek `X-Accel-Buffering: no`, flush po każdym evencie, keep-alive comment co 25 s.
- Backup: `sqlite3 .backup` / kopiowanie wolumenu, opisane w README.
- Dev: `make dev` uruchamia `go run` z flagą proxy do Vite dev servera (HMR) oraz `vite`.

---

## 7. AGENTS.md (w repo nabakan)

Pierwszy plik tworzony w projekcie. Opisuje, jak agenci (Claude Code i inni) pracują nad **kodem nabakan**. `CLAUDE.md` zawiera tylko `@AGENTS.md`, żeby Claude Code go wczytywał. Zawartość:

- **O projekcie**: jedno zdanie celu oraz stos (Go 1.26+ stdlib + modernc SQLite + MCP go-sdk, Svelte 5 + Vite SPA embedowane w binarce, czysty nowoczesny CSS, Docker distroless).
- **Reguły domenowe (źródło prawdy, nie łamać)**: 5 stałych stanów, tabela przejść aktor × stan z sekcji 1 (w tym: agent bierze tylko z `todo`, nigdy nie przenosi do `finished`, `accepting → in-progress` tylko przy otwartych wątkach, resolve wątków tylko użytkownik, Accept zablokowany przy otwartych wątkach, wątki tylko w review albo jako pytania na karcie). Reguły żyją wyłącznie w `internal/workflow`.
- **Architektura**: podział pakietów, MCP i REST jako cienkie warstwy nad `service`, każda mutacja emituje event, aktor przekazywany jawnie.
- **Styl pracy**:
  - małe kroki zgodne z etapami planu, każdy kończy się działającym buildem i testami
  - zmiana reguły workflow wymaga zmiany testu tabelarycznego w tym samym kroku
  - bez nowych zależności (Go/npm) bez uzgodnienia z użytkownikiem
  - CSS bez frameworków i preprocesorów (`@layer`, nesting, `light-dark()`, `oklch()`), UI po angielsku
  - komunikacja z użytkownikiem po polsku, kod, komentarze i commity po angielsku
  - przed zakończeniem zadania: `go test ./...`, `go vet`, `svelte-check`, `vite build`
- **Komendy**: `make dev`, `make test`, `make build`, `docker compose up --build`.
- **Sekcja „Zasady od użytkownika”**: agent **dopisuje tu każdą nową regułę lub preferencję**, którą użytkownik poda w trakcie pracy (z datą i krótkim „dlaczego”) i aktualizuje sprzeczne punkty wyżej, zamiast je dublować. Ta sama reguła („nowe zasady użytkownika → AGENTS.md”) jest zapisana na górze pliku.

## 8. Etapy realizacji

Stan na 2026-12-08: wszystkie etapy 0–7 zrobione.

0. **AGENTS.md + CLAUDE.md** (sekcja 7).
1. **Mocki UI** (Svelte + mock data, wszystkie ekrany z sekcji 5, oba motywy).
2. **Szkielet backendu**: config, SQLite + migracje, boards/cards CRUD, workflow + testy, REST, embed frontu, Dockerfile.
3. **SSE + podłączenie UI** do API, drag & drop, edycja, checklista, załączniki.
4. **Review**: reviews, wątki, resolve, blokada Accept, dialogi.
5. **MCP server**: wszystkie narzędzia, image content, instrukcje dla agenta.
6. **Attention + powiadomienia** (UI, Notification API, snippet hooków Claude Code).
7. **Eksport** (MCP + zip + `nabakan export`), README, compose (bez Caddy: HTTPS daje reverse proxy użytkownika).

---

## 9. Weryfikacja

- `go test ./...`: tabela przejść workflow (aktor × stan źródłowy × docelowy), reguły review (Accept zablokowany przy otwartych wątkach, Request changes bez komentarza odrzucone), fractional positioning, eksport (golden files).
- Test integracyjny MCP: klient z `go-sdk` przeciw `httptest.Server` przechodzi pełny scenariusz (create → user moves to todo → start → checklist → attach_image → submit → user comment → agent take_back_for_changes → reply → submit → user resolve + accept). Mają się nie udać: przeniesienie do `finished` przez agenta oraz `take_back_for_changes` bez otwartych wątków.
- Frontend: `vite build` bez błędów, `svelte-check`. Ręcznie: dwie karty przeglądarki plus agent pokazują zmiany na żywo przez SSE.
- `docker compose up --build`, `curl /healthz`, potem w realnym repo `claude mcp add --transport http nabakan http://<host>:8080/mcp/b/<slug>` i poproszenie Claude Code o zaplanowanie i zrealizowanie małego zadania przez tablicę. Restart kontenera nie gubi danych ani obrazków.
- Powiadomienia: za reverse proxy z HTTPS `request_attention` ma dawać powiadomienie systemowe przy zakładce w tle.
