# Agent Instructions

- Do exactly what the developer requests. Do not add extra work, create unnecessary files, or go beyond the scope of the request.
- When asked to refactor or move code, only perform the specific changes requested. Do not create new files (games, content, etc.) unless explicitly asked.
- Verify existing functionality is preserved after changes.
- Always edit source files under `src/css/` and `src/js/` (e.g., `src/css/ht_math.css`, `src/js/ht_yupana.js`) instead of their minified/compiled counterparts in `css/` and `js/`. The compiled versions are generated during the build process.
- No AI is allowed to do direct commits. All AI-generated changes must be submitted via pull request / branch and receive review and approval from human developers before merging. Do not run `git commit`, `git push`, or `gh pr merge` directly.
- All files must use Unix/Linux line endings (LF, `\n`). Never use Windows line endings (CRLF, `\r\n`). When writing or editing files, ensure the content uses LF only. After writing a file, verify with a binary check that no `\r\n` sequences are present.
- Everything added in this project (content HTML/tables, CSS, JS-generated markup, games) must be responsive: it must render without horizontal overflow on small screens (down to ~320px width). Reuse existing responsive classes and patterns (e.g. `tableTen` with its `@media (max-width: 600px)` rules in `src/css/ht_math.css`); put any new CSS in the **source** `src/css/` files, never in the compiled counterparts. Verify by rendering the added markup with headless Chromium using the real site CSS at desktop/tablet/phone widths and checking `scrollWidth <= clientWidth` before finishing.
- Every addition to any area of the project (Families, First Steps, History, Mathematics, Literature, Sciences, games, galleries, smartphone files, etc.) must be written in a didactic way, for readers between 12 and 80 years old. Follow the "Didactic writing" section below.

## Didactic writing

This applies to every text shown to the reader, in the three languages and in every area of the project: lessons, histories of families and people, captions, exercises, game levels, reflections and descriptions in index files. It applies to new texts and to the texts added to existing pages; do not rewrite existing texts unless the developer asks for it.

1. **Write simply**: use short sentences, common words and one idea per sentence. Split long paragraphs.
2. **Explain what the reader may not know** where it first appears: old or technical words, offices, units, places and customs (e.g. "a homem bom (a respected man of the town)"). Translate quotations in Latin or in old languages, and keep the original quotation.
3. **Guide the reader**: say who the person is or what the subject is before the details, follow the order of the events, and use a question to open a difficult point (e.g. "Who was the father of Antão?"), mainly when the sources disagree.
4. **Use lists** for many children, steps or versions. When a `text` ends with a list, set `"PostMention": ""`; otherwise a lonely "." appears below it.
5. **In exercises and games**, explain the words and the context needed to answer, and use examples close to daily life.
6. **Simple does not mean less precise**: keep every citation, `<htciteN>`/`<htdateN>` marker, quotation and degree of certainty ("probably", "hypothesis"). Never add a claim, a feeling or a detail that the source does not give to make the text more lively. Do not use childish language: adults read the same text.
7. **People act, institutions do not**: a council, church, religion, monastery, order, court, government, crown, kingdom, dynasty, city, army, law or custom cannot decide, persecute, protect, use, help or be blamed. When a text states an action, a decision, a merit or a fault, name the people who did it, in the three languages and in every text (histories, captions, boxes, exercises, game questions, answers and explanations).
   - Use the person whom the source names: *"Because the emperor of the south had called people of the Buddhist institutions to act against him"*, not *"Because Buddhist institutions had been used against him"*.
   - When the source names only the institution, write the group of people who acted in it: *"the officials of the Inquisition arrested"*, *"the councillors chose"*, *"the bishops of the council decided"*, *"the monks received"*, *"the soldiers attacked"*, *"the residents gave"*. Never invent a name, and choose the group only when the source or the nature of the institution makes it clear. If it is not clear who acted, tell the developer.
   - Do not hide the people behind a passive sentence (*"the monasteries were closed"*) when the source says who did it.
   - Laws, wars, defeats and beliefs do not act either: write who made the law, who fought, or who rose in revolt (*"After these defeats, many people rose against him"*, not *"These defeats caused revolts"*).
   - An institution can still be named when nothing is attributed to it: its name, place, dates or members (*"the dynasty began in <htdate0>"*, *"a monk of the monastery of Santo Tirso"*). Documents and books can "say" what is written in them. Never change quotations of sources or bibliographic data.
8. **Before finishing**, look for sentences whose subject is an institution, and compare each text with its sources (or with the original text, when rewriting) to find claims that they do not support, and check that the three languages say the same.

Reference: the family pages `bef0d876-1105-4eb7-902c-72129d0baeb0` (Lem/Leme) and `7b66ebed-9fed-4d34-8855-2f833a442b9d` (Baião), and the game `d13c692c-e678-4c06-bf8b-00e23a51ade9`.

## Adding new content (a new UUID group of files)

A "group of files" is identified by a single UUID, e.g. `e0380670-cd02-46e8-abb8-cf950201ddfc`. Each group = one content page (lesson, exercise, or game). Steps to add one:

1. Generate a UUID: `cat /proc/sys/kernel/random/uuid`.
2. Create the app/game JS at `js/<uuid>.js`. It must define `htLoadContent()` (called after the page loads), usually calling `htWriteNavigation()` and returning `false`. Reuse helpers from `src/js/ht_common.js` / `ht_math.js` (e.g. `htGetRandomArbitrary`, `mathKeywords`, `htFillSequenceTable`).
3. Create content JSON in **all three languages**: `lang/en-US/<uuid>.json`, `lang/es-ES/<uuid>.json`, `lang/pt-BR/<uuid>.json`. Use `type: "class"`, `version: 2`, and reference the JS via `"scripts": ["<uuid>"]`. Keep the three files structurally identical (same line count) — the language test enforces this.
4. Add any new CSS to the **source** `src/css/ht_math.css` (do not hand-edit `css/ht_math.css`; it is regenerated by the build).
5. Register the content in the index files for **each language**:
   - `lang/<lang>/first_steps.json`
   - `lang/<lang>/math_games.json` (for games/exercises)
   Add a `group-list` entry object with `id`, `name`, `desc`, `date_time: null`, matching the surrounding entries.
6. Register in the sources DB `lang/sources/history_tracers.db` (do this even if the content JSON was created first):
   1. Add one row to `files` for the new UUID using the **English** `title`:
      - `INSERT OR IGNORE INTO files (fil_id, fil_desc) VALUES ('<uuid>', '<English title>');`
   2. For **every** distinct source cited in the content, add a row to `citation` that links the file (the `fil_id` just added to `files`) with the source (`src_id` as it exists in the `sources` table). `cit_type` must match the JSON `source[].type` used in the content (0 = primary source, 1 = reference):
      - `INSERT OR IGNORE INTO citation (fil_id, src_id, cit_type) VALUES ('<uuid>', '<src-uuid>', 1);`
      - To find the list of cited sources automatically, collect the distinct `source[].uuid` values from `content[].text[].source[]` across `lang/{en-US,es-ES,pt-BR}/<uuid>.json`.
      - If a cited uuid is **not** present in the `sources` table, add it first (same pattern as other History Tracers content rows, e.g. `INSERT OR IGNORE INTO sources (src_id, sfo_id, src_citation, src_date, src_publish_date, src_url) VALUES ('<uuid>', 'a1b2c3d4-0000-4000-8000-000000000001', 'History Tracers Team (<year>). <Title>', '<created>', '<published>', '');`).
   3. Verify every mention is linked with a join against `sources`:
      - `SELECT c.fil_id, f.fil_desc, c.src_id, s.src_citation, c.cit_type FROM citation c LEFT JOIN files f ON f.fil_id = c.fil_id LEFT JOIN sources s ON s.src_id = c.src_id WHERE c.fil_id = '<uuid>';`
7. Validate with the prebuilt publisher (`build/historytracers-publisher`):
   - `build/historytracers-publisher -langtest en-US:<uuid>` — checks JSON and line-count consistency.
   - `build/historytracers-publisher -globalangtest` — checks all UUID files.
   - `build/historytracers-publisher -checksources` — checks citation year/published consistency.
8. Regenerate the compiled outputs: `build/historytracers-publisher -minify`. This updates `css/ht_math.css`, `index.html` (cache-busting version stamps), and `www/`. It may also rewrite unrelated files in the `common` submodule — revert those with `git checkout` in `common` if they are unrelated to the change.

## Adding a new entry to the main menu

A "main menu entry" is an item in the sidebar navigation shown on every page (e.g. the `Documentation` entry added next to `Gallery`). Steps to add one:

1. Edit `index.html`: insert an `<li class="menu">` inside the desired `ul.sidebar-all` block, next to a related entry (e.g. `sbGallery`). The link must point to `?page=<page>` (never `index.html?page=<page>`, which redirects and gives search engines a second URL for the page) with `onclick="htLoadPage('<page>','html', '', false); return false;"` and a unique `id` (e.g. `id="sbDocumentation"`). Reuse the `li.menu` class so the responsive sidebar keeps working.
2. Edit `js/index.js`: in `htParseIndexRequest()`, add `case '<page>':` to the switch branch that ends in `htLoadPage(page, 'html', '', false);` (next to e.g. `case 'gallery':`) so `index.html?page=<page>` loads the page.
3. Register the menu label in **all three languages** in `lang/<lang>/index.json` (en-US, es-ES, pt-BR): add an object `{ "id": "<menu-id>", "value": "<Localized label>" }` matching the `id` from step 1. Keep each file's existing indentation (6 spaces for `{` / `},`, 9 spaces for keys) and the three files structurally identical.
4. Create the page's initial index JSON in **all three languages**: `lang/<lang>/<page>.json`, modeled on `src/json/index_template.json` (`type: "index"`, `version: 2`). Keep the three files structurally identical (same line count) — the language test enforces this. Every `group-list` entry `id` must be a real UUID with a matching content file `lang/<lang>/<uuid>.json`; placeholder IDs (e.g. `"Unique identifier (UUID)..."`) break `-audiofiles` and the page.
5. Create the page shell and its loader (required, otherwise loading the page returns 404):
   - `bodies/<page>.html` — modeled on `bodies/gallery.html`: a `<script>` that injects `js/<page>.js` plus the `#extpaper`, `#htaudio`, `#introduction`, and `#group-map` containers. `htOnlyLoadHtml()` in `ht_common.js` loads `bodies/<page>.html` for every page.
   - `js/<page>.js` — calls `htLoadPage('<page>','json', '', false);` inside `$(document).ready(...)` (see `js/gallery.js`).
6. Edit `src/js/ht_common.js`: add `'<page>'` to the `allowedPages` array in `htFillStringOnPage()` (next to e.g. `"gallery"`, `"shapes"`). Without it the index `group-list` entries are never rendered, because the `<ol id="<target>">` container is only created for pages in that list. Keep the compiled `js/ht_common.js` in sync (regenerate with `-minify`).
7. Register the page in the navigation index infrastructure in `src/js/ht_common.js` so content pages display the index/prev-next block at the top (the "indexes" never load otherwise). Use `ht<Page>Idx` and `<page>` as placeholders (e.g. `htDocumentationIdx` / `"documentation"`):
   - declare `var ht<Page>Idx = new Map();` next to the other index map declarations (e.g. `var htGalleryIdx = new Map();`);
   - add `ht<Page>Idx` to the `indexMaps` array that `htResetAllIndexes()` clears;
   - add `'<page>': ht<Page>Idx` to `htSelectIndexMap()`;
   - add `'<page>': keywords[<N>]` to `htSelectIndexName()`, where `<N>` is the index of a new localized keyword added to the end of `lang/<lang>/common_keywords.json` in **all three languages** (e.g. `keywords[144]` = "Documentation"/"Documentación"/"Documentação");
   - add `'<page>': ht<Page>Idx` to the `pageConfig` map in `htLoadIndex()` — this is what makes `htFillTopIdx()` build the prev/next index and register the page in `loadedIdx`, so `htWriteNavigation()` fills the index block at the top of content pages.
   Keep the compiled `js/ht_common.js` in sync (regenerate with `-minify`).
8. If the page/content has no citation files under `lang/sources/`, set `"sources": null` in the index and content JSON. Otherwise `htLoadSources()` (in `ht_common.js`) fetches `lang/sources/<id>.json` and logs a 404.
9. Validate the JSON files parse correctly (e.g. `ConvertFrom-Json`/`jq`) and, if available, run the prebuilt publisher checks (`build/historytracers-publisher -langtest en-US:<page>` / `-globalangtest`).
10. Regenerate the compiled outputs when ready: `build/historytracers-publisher -minify`. This updates `www/` (including `bodies/<page>.html`, `js/<page>.js`, and `js/ht_common.js`) and cache-busting version stamps in `index.html`.

Note: if the desktop viewer must track navigation to the new page, add it to the `allowedPage` list in `src/viewer/main.go` (e.g. `"documentation"`) and rebuild the viewer.

## Agent-facing discovery files

The repository root contains static files used by search engines, agents and AI clients. They are **source files**, copied to `www/` by `-minify` (see `htAgentFiles` in `src/publisher/minify.go`). Edit the root copies only; never edit `www/`. Keep them in sync with the site content and with each other.

| File | Update when |
| --- | --- |
| `robots.txt` | Crawl policy, `Content-Signal`, domain, or sitemap URL changes. |
| `sitemap.xml` | **Generated automatically** by `-minify` from `lang/en-US/*.json`; do not hand-edit. New UUID content is picked up automatically. If a new page type or index file is added, update `htSitemapInternalPages` / `htSitemapNonUUIDPages` in `src/publisher/minify.go` and regenerate. `htGenerateSitemap` preserves existing `<lastmod>` values, refreshes index entries only when their JSON files were modified in the run, and uses the current date only for new URLs; to refresh every timestamp run `build/historytracers-publisher -timestamp -minify`. |
| `llms.txt` | Project description, primary navigation, license, contact details, email or social profiles change. |
| `index.md` | Same facts as `llms.txt`, plus the Markdown representation of the homepage changes. |
| `index.html` | Meta description, canonical URL, JSON-LD (`Organization`/`WebSite`/`CollectionPage`, `sameAs`, `contactPoint`), Markdown alternate link, the single `<h1>`, footer links or the WebMCP tool registration change. |
| `.well-known/mcp/server-card.json` | The WebMCP tool name, description, `inputSchema`, transport or endpoint changes. Mirror the same change in the inline WebMCP script in `index.html`. |
| `.htaccess` | Markdown content negotiation or `Link`/`Vary` headers change. Keep the homepage rewrite restricted to the bare homepage (`RewriteCond %{QUERY_STRING} ^$`) so content pages are not replaced by `index.md`. |

**Static pages (`www/pages/`)**: `-minify` (and `-minify -uuid`) writes one copy of `index.html` per public page, with its own title, description, canonical and English text (`src/publisher/pages.go`), and `.htaccess` serves it at the public `/?page=...` URL. Without them every URL returns the same HTML and Google reports the pages as duplicates. Never edit them. The publisher stops with an error when the `<title>`, meta description, JSON-LD or `#page_data` tags of `index.html` change: update `pages.go` in the same change. Keep `htStaticDescription` in sync with `htFirstParagraph`/`htUpdateMetaDescription` in `src/js/ht_common.js`.

When updating these files:

1. Keep `index.html` JSON-LD, `llms.txt`, `index.md` and `server-card.json` consistent (same description, contact email, license and profile URLs).
2. Keep exactly one `<h1>` in `index.html`.
3. Verify LF-only line endings for every file.
4. Validate JSON with `python3 -c "import json; json.load(open('<file>'))"` and XML with `python3 -c "import xml.etree.ElementTree as ET; ET.parse('sitemap.xml')"`.
5. Run `build/historytracers-publisher -globalangtest` and `-checksources`.
6. Run `build/historytracers-publisher -minify`, then confirm `robots.txt`, `llms.txt`, `index.md`, `.htaccess`, `.well-known/mcp/server-card.json` and `sitemap.xml` match their `www/` copies.
7. When the sitemap is regenerated, `htGenerateSitemap` keeps the existing `<lastmod>` values and dates only new URLs, refreshing index entries only when their JSON files were modified in the run, so unrelated timestamps do not move. To advance every `<lastmod>` to the current time, run `build/historytracers-publisher -timestamp -minify`; never hand-edit `sitemap.xml`. After regeneration, verify each `<url>` entry includes a `<lastmod>` element.
8. Render the homepage with headless Chromium at ~320px, ~768px and desktop widths and confirm `scrollWidth <= clientWidth`.
9. Do not commit or push; leave the changes for human review.

## Adding new video content (inside `videos/??-??/`)

Video files live under `videos/<locale>/` where `<locale>` is the language code (e.g. `en-US`, `es-ES`, `pt-BR`). Each video file follows the naming pattern `UUID_<locale>` where `<locale>` matches the directory name. Steps to add one:

1. Generate a UUID: `cat /proc/sys/kernel/random/uuid`.
2. Create the video file at `videos/<locale>/<uuid>_<locale>`. Repeat for all three languages, using the same UUID but changing the locale suffix (e.g. `videos/en-US/<uuid>_en-US`, `videos/es-ES/<uuid>_es-ES`, `videos/pt-BR/<uuid>_pt-BR`).
3. Ensure the files are structurally identical across languages (same line count / structure), only the translated content differs.
4. Validate the files are parseable (e.g. `python3 -c "import json; json.load(open('<file>'))"` if JSON, or the appropriate validator for the file format).
5. Register the content in the index files for each language as needed, following the same pattern as other content (see "Adding new content" above).

## Converting class files to smartphone files

Class content (`lang/XX-YY/<class-uuid>.json`) has a smartphone counterpart in `common/src/smartphone/XX-YY/<sm-uuid>.json`. The smartphone version is a condensed, screen-by-screen adaptation. Steps to add or update a smartphone file:

1. **Understand the structure difference**:
   - Class file: `type: "class"`, `version: 2`, sections in `content[].text[]` with HTML, citations (`<htcite0>`), and `<htcite>` tags.
   - Smartphone file: `type: "sm_game"`, `version: 1`, `index: "FirstStepsScreen"`, screens in `content[]` with `id`, `smile`, `source_menu`, `text[]`, `next`/`prev` navigation, `answer`, `score`.

2. **Each class section becomes one smartphone screen**. Screens are linked in a singly-linked list via `next` (and optionally `prev`) UUIDs. Generate UUIDs for new screens: `cat /proc/sys/kernel/random/uuid`.

3. **Convert the text**:
   - Strip all `<htcite0>`, `<htcite1>`, etc. citation tags from the text.
   - Replace HTML with markdown where possible (e.g. `<h3>` → `####`, `<b>` → `**`, `<i>` → `*`).
   - Simplify long paragraphs for mobile readability.
   - Remove `<p class="desc">` wrappers; keep image tags and captions as separate text entries.

4. **Convert images**:
   - Class files use `<img id="imgXyz" onclick="htImageZoom(...)" src="" .../>` (URL loaded dynamically by JS).
   - Smartphone files use direct URLs: `<img src="https://www.historytracers.org/images/..." />`.
   - Find the actual image URL by checking the JS file for `htSetImageSrc("imgXyz", ...)` or by inspecting the built `www/` output.

5. **Populate `source_menu`** for each screen:
   - Move the relevant sources from the class section's `source[]` array.
   - Convert type 0/1 entries as-is, using full URLs for `page` (not relative paths).
   - Add an "Original Text" / "Texto Original" entry linking to the class content:
     ```json
     {
        "type": 1,
        "uuid": "<class-uuid>",
        "text": "Original Text",
        "page": "https://www.historytracers.org/index.html?page=class_content&arg=<class-uuid>",
        "date_time": { "type": "gregory", "year": "", "month": "", "day": "" }
     }
     ```
   - For `pt-BR` use `"Texto Original"`, for `es-ES` use `"Texto Original"`, for `en-US` use `"Original Text"`.

6. **Set `smile` per screen** (visual tone indicator):
   - `"nerd"` for introductory/explanatory screens.
   - `"happy"` for positive/factual screens.
   - `"shocking"` for surprising/mind-blowing content.
   - `"thinking"` for reflection questions.
   - `"inlove"` for beautiful/awe-inspiring content.
   - `"party"` for conclusion/celebration screens.

7. **Wire up navigation**: Set `next` on each screen to the following screen's UUID. The last screen has `next: ""`. Set `prev` to `""` (not used by the app, but kept for symmetry).

8. **Keep all three language files structurally identical** (same number of screens, same UUIDs, same `next`/`prev` chain). The `text[]` content is translated, but structure must match.

9. **Validate**:
   - `python3 -c "import json; json.load(open('<file>'))"` for each language.
   - `wc -l` all three files must match.
   - Verify the `next` chain: each screen's `next` must point to a valid screen UUID (or `""` for the last).

## Content JSON conventions

- `exercise_v2[].yesNoAnswer` must always be the literal string `"Yes"` or `"No"` (English). These values are used by the application algorithm, not displayed to the user. Never translate them to `"Sí"`, `"Sim"`, or any other language.
- Reflections (reflection questions/prompts to the reader) must always be written inside a reflection box (`first_steps_reflection_parent` / `first_steps_reflection` markup, with the brain icon), not as a direct question in plain text. See existing examples in content JSON (e.g. `lang/en-US/9cd69f67-2f4e-43f2-a5b9-355ea760dc8e.json`).
- Whenever a text mentions a document (an inventory, will, register, book, article, process, minutes, etc.), always write the document's name, never a generic reference such as "the documents cited on this page", "the documents", "other sources" or "the sources cited". When the document is available as a source, add its citation: append the entry to the `source` array of the same `text` block and write the matching `(<htciteN>)` marker next to the mention, following the marker rules below. This applies equally to statements of absence: write, e.g., *"Neither the inventory of his mother, Leonor Leme (<htcite1>), nor his testimonies in the processes of José de Anchieta (<htcite2>) name him"*, not *"He does not appear in the documents cited on this page"*. Before writing an absence claim, check that the named document is relevant to it (e.g. a mother's inventory lists her own children, not her father's children). Write a document without a citation only when no source entry for it exists; in that case still give its name and enough detail (archive, volume, date) to find it.
- Never reuse the same `<htciteN>` or `<htdateN>` marker more than once within the same `text` block. Each `text` block has its own `source` and `date_time` arrays, and every marker must reference a valid index in that block's array (`<htciteN>` → `source[N]`, `<htdateN>` → `date_time[N]`). If you need to cite the same source/date again in the same block, either add a separate `text` block (with its own `source`/`date_time`) or restructure the sentence so the citation appears only once. Reused markers can render as broken/empty citations (e.g. `(; )`).
- Never hard-code a date (year, month or day) in any text of this project. Readers can display dates in other calendars (Hispanic era, Hebrew, Islamic, Chinese, etc.), so a hard-coded year shows the wrong value outside the Gregorian calendar. Always write `<htdateN>` in the text and add the matching object to the `date_time` array of the same entry:
  - `<htdate0>` is replaced by `date_time[0]`, `<htdate1>` by `date_time[1]`, and so on (`htOverwriteHTDateWithText` in `src/js/ht_common.js`). Number the markers sequentially from `0`, use each index once, and keep `len(date_time)` equal to the number of distinct markers; set `"date_time": null` only when the text has no `<htdateN>`.
  - Use `{"type": "gregory", "year": "<year>", "month": "-1", "day": "-1"}` for a year only. With `day` `> 0` the full date is shown (`month`/`day` without leading zeros, e.g. `"month": "11", "day": "21"`); with `day` `-1` only the converted year is shown, so write month names in the text only when the full date is given.
  - Example: `"text": "Goto appears as queen in charters dated between <htdate0> and <htdate1>"` with `"date_time": [{"type": "gregory", "year": "927", "month": "-1", "day": "-1"}, {"type": "gregory", "year": "929", "month": "-1", "day": "-1"}]`.
  - This applies to every displayed text where the markers are replaced (`history`, `content[].text[]`, captions, family/person/marriage/child histories) and to the three languages, which must keep the same markers and `date_time` arrays. Dates inside quoted primary-source excerpts (e.g. `"Era 955"`) and bibliographic data (`source[].page`, `source[].date_time`) are not affected.
  - Group-list exception (index files, `value_type` `group-list`/`mixed-group-list`): `htFillGroupList` in `src/js/ht_common.js` replaces the markers in each item's `value[].name` using the `date_time` array of the **enclosing group** (`content[].date_time`), shared by all items of that group, not an array on the item. Number the markers of all item names in the group against that array. `value[].desc` is not substituted, so never write `<htdateN>` in it; rephrase the description without the date, or move the date to the item's `name`.
  - Verify before finishing: no 3–4 digit year remains in the text outside `<i>` quotes and `<htciteN>`/`<htdateN>` tags, and `sorted(int(n) for n in re.findall(r'<htdate(\d+)>', text)) == list(range(len(date_time or [])))`. Treat `date_time: null` as an empty list, so a text without markers passes and a text with markers but no array fails; comparing sorted lists (not sets) also rejects a marker used twice, while two distinct markers may still hold the same date value.
- Always name the calendar when a text mentions a century or a millennium. This project supports multiple calendars, and `<htdateN>` converts years and full dates, but not centuries or millennia, so a century or millennium without its calendar is ambiguous for the reader.
  - Write the calendar right after the century or millennium (after `BCE`/`A.E.C.` when present): `according to the Gregorian calendar` (`en-US`), `según el calendario gregoriano` (`es-ES`), `de acordo com o calendário gregoriano` (`pt-BR`). Example: `"Only the books of lineages, written in the thirteenth and fourteenth centuries, according to the Gregorian calendar, give this relationship"`.
  - This applies to every displayed text in the three languages (histories, captions, "Contradictions" and "Around the World" boxes, exercises and game levels), to centuries and millennia written in words, numbers or Roman numerals, and to relative ones such as "the following century". When one sentence names several, write the calendar once, after the last one.
  - Durations (e.g. "about two centuries later", "for millennia") do not name a century or millennium and need no calendar. Quoted primary-source excerpts and bibliographic data (`source[]`) are not affected.

## Genealogy research: map every person in the sources first

Before building a family tree or writing the history of any person (`type: "genealogy"` / `"family_tree"`), map every person mentioned in the sources, both primary sources and references. The same workflow is explained to readers in the "Artificial Intelligence" section of `lang/<lang>/genealogical_faq.json`; keep the two consistent.

1. **Transcribe the sources** (OCR text of each volume or article) and build one SQLite index per collection, e.g. one for the *Inventários e Testamentos*, one for the ASBRAP articles, one per nobiliary book (Pedro Taques, Silva Leme, etc.). Each index should have at least:
   - `people` (normalized name and a `name_key` that merges spelling variants) and `name_variants`;
   - `mentions` (person, raw name, volume/article, printed page, `page_exact`, line in the text file);
   - `relationships` (person, relation such as child/spouse/heir/son-in-law, related person, the `snippet` where it is stated, page and line);
   - `pages` (printed page → first line of the text file), plus collection-specific tables (e.g. `documents` for each inventory/will with its principal, `entries` for the numbered entries of a nobiliary book) and an `about` table describing the method and its limits.
2. **Use the indexes to plan the work before editing the JSON**:
   - for every person already in the file, list all their mentions in every collection, and look for documents (inventories, wills) whose principal is that person, a spouse or a child: their heir lists name children and grandchildren who must be added (see rule 8 of the genealogy section below);
   - group mentions by article/volume to find the sources that discuss the family but are not cited yet;
   - separate homonyms (the same name in different generations or places) by dates, spouses and parents before linking anyone;
   - compare the versions of each source (children counts, names, dates, parents) to find the contradictions for the "Contradictions" boxes.
3. **The index is only a pointer, never the evidence.** It is built heuristically: names can be merged or split wrongly, OCR misreads letters and entry codes, and page numbers can be interpolated (several pages off when printed page markers are sparse). Always read the line in the original text, find the nearest printed page marker (`— N —`, running headers) and quote the document itself before citing it; prefer a short page range when the page is still uncertain.
4. **Weigh the sources by reliability**:
   - primary sources (inventories, wills, council minutes, parish and Inquisition records, notarial deeds) establish the relationships;
   - researchers who worked on primary sources (e.g. ASBRAP articles, Américo de Moura) are references: use their conclusions, add the primary documents they cite when they are available, and use the errors they point out in older books for "Contradictions" boxes;
   - nobiliary books that state relationships without documents (e.g. Pedro Taques, Silva Leme) are hypotheses: record them only as versions, in the narrative and in "Contradictions" boxes, never as facts. They can still lead to real documents (e.g. a list of natural children "from the inventory"), so check the document they mention.
5. **Register every new source** in `lang/sources/history_tracers.db` before using it (see "Source evaluation" and step 6 of "Adding new content"): one `sources` row whose citation year matches `src_publish_date` (checked by `-checksources`), and one `citation` row per file with the `cit_type` used in the JSON. Use the same citation pattern as the existing rows of the same collection (e.g. `Author (Year). Title. São Paulo, <i>ASBRAP, nº N, first-last</i>`).
6. Only then write the people, marriages, children and their histories, following the rules below, and finish with the usual checks (`-globalangtest`, `-checksources`, `-gedcom`, marker validation and the render test for new boxes).

## Genealogy files: one family block per continuing lineage

Genealogy content (`lang/<lang>/<uuid>.json` with `type: "genealogy"`) must never put a long list of people in a single entry of `families[]` (one family `id`). Each entry of `families[]` is rendered as its own page, so a single block produces one very long text. When people have children whose lineage continues, split them into separate families (reference: `9cd69f67-2f4e-43f2-a5b9-355ea760dc8e`, Banu Qasi):

1. Every person who has at least one child with its own person entry (`add_link: true`) opens a new family named `Descendants of <name>` / `Descendientes de <name>` / `Descendentes de <name>`, with a new UUID as `id`, and a short `history` introducing the section.
2. That family contains the person, followed by those of their children who have their own entry but no further descendants. Children whose lineage continues open their own family.
3. Keep the original family (and its `id`/`history`) for the root of the lineage and for people without known parents in the file. Order the families by generation.
4. Links: a child or father in the **same** family block uses that block's `id` with `external_family_file: false`; a person in **another** block of the same file uses the file UUID with `external_family_file: true` (child `family_id` / `father_family` and `father_external_family_file`), so the link reloads the page and opens the right block.
5. Never change person IDs when moving people between blocks, and keep the three language files structurally identical. Validate with `build/historytracers-publisher -globalangtest` and regenerate CSV/GEDCOM with `build/historytracers-publisher -gedcom`.
6. Patronymic particles in names (e.g. Arabic `ibn`/`bin` "son of" and `bint` "daughter of"; similar forms such as Hebrew `ben`/`bat`) state a relationship: `Muhammad ibn Lubb ibn Musa` is Muhammad, son of Lubb, son of Musa. When such a name appears, check that every person in the chain exists as a person entry, and create the missing ones (a person entry with `parents`, and a `children` entry with `add_link: true` in the parent) so the relationship is kept in the tree. Only do this when a source supports the person; a person known only from the name chain gets `is_real` according to the sources and the relationship type `theory` or `hypothesis` as the sources allow. Do not create a person for a name that only shares the particle without a stated relationship.
7. A child is listed in the `children[]` of only one parent. When both parents have a person entry in the same file, do not repeat the child under the second parent: the other parent keeps the marriage (`"children": null` if no children remain), and the child's own `parents[]` entry still names both parents. For European families, list the children with the **father**. Before removing the duplicate, check that its `history` text and sources are already in the entry that stays; move anything missing there (reference: Witiza and his sister are listed under Egica, not under Cixilo, in `3c463a57-284b-4f4a-a52e-033124b389d0`).
8. Whenever a source cites a later generation (grandson, granddaughter, great-grandchild, etc.), for example heirs who inherit "in place of" a deceased parent in an inventory, or a person named as "son of X, son of Y", add every generation down to the cited person instead of mentioning the descendant only in a text:
   1. Turn the intermediate parent into a person entry: set `add_link: true` on their existing `children[]` entry and reuse its `id` as the person `id` (never create a new ID for someone who already has one). Fill `parents[]` (father/mother ids and families following rule 4), a `history` with what the source says about them (e.g. already deceased, represented by their children), and a `marriages[]` entry for the other parent (use `Desconhecida` / `Unknown` / `Desconocida` when the source does not name them).
   2. List the cited descendants in the new person's `children[]` with the source that cites them (`type: "theory"` when a primary source states the relationship). Repeat for each further generation that is cited.
   3. Apply rules 1–3 to the result: a person who now has a child with their own person entry opens their own `Descendants of <name>` block (move them out of the block where they were only a leaf, and update the links that pointed to them), while a new person whose children have no further entries stays in their parent's block.
   4. Do not leave the same descendant under two parents (rule 7). When a secondary source (e.g. Silva Leme) attaches the descendant to another generation, keep the descendant under the parent named by the primary source and record the other version in the descendant's `history` and in a "Contradictions" box.
   5. When the documents disagree about the intermediate parent (e.g. the same grandsons called sons of Jorge in one record and of Belchior in another), keep one person entry and record both names in their `history` and in a "Contradictions" box.
   6. Verify that every `children[]` entry with `add_link: true` has a person entry, that every `marriage_id` exists in that parent's `marriages[]`, and that `family_id`/`external_family_file` and `parents[]` families point to the right block (same block: block `id` and `false`; another block: file UUID and `true`). Then run `build/historytracers-publisher -globalangtest` and `-gedcom`.
   Reference: in `bef0d876-1105-4eb7-902c-72129d0baeb0`, Braz Esteves Leme's inventory names his grandsons Jeronymo and Matheus as natural sons of Jorge Esteves, so Jorge became a person in the new `Descendants of Braz Esteves Leme` block with both sons linked to him. Matheus Leme's inventory names Luiz Dias Leme as the orphan son of Antão Leme, so Antão became a person in `Descendants of Matheus Leme` with Luiz as his child.
9. Always fill the `patronymic` field of a person whose name contains a patronymic, in the three languages. In medieval Iberia these names state the name of the father: `Dias`/`Díaz` (Diogo/Diego), `Peres` (Pedro), `Gonçalves` (Gonçalo), `Rodrigues` (Rodrigo), `Lopes` (Lopo), `Martins` (Martim), `Álvares` (Álvaro), `Pais` (Paio), `Afonso` (Afonso), etc.
   1. Write only the patronymic in the field (`"patronymic": "Peres"` for Maria Peres do Monte), and keep `name` and `fullname` unchanged. Do not call it a surname in the texts, and do not put it in `surname`.
   2. The `patronymic` and the father in `parents[]` must agree. When no source names the father, write the name that the patronymic indicates (e.g. `"father_name": "Pedro"`) with `type: "hypothesis"`, and never leave `Unknown` / `Desconocido` / `Desconhecido`. A father shown because of the patronymic with an empty `patronymic` field is also an error. For an adopted person, keep the documented adoptive parents and add a second `parents[]` entry (`hypothesis`) with the birth father that the patronymic indicates.
   3. When a source gives a father whose name does not match the patronymic, keep the `patronymic`, explain the disagreement in the `history`, and add a "Contradictions" box. A nobiliary or lineage book alone is not enough to replace the father that the patronymic indicates. When reliable sources show that the patronymic was inherited from an earlier generation (e.g. Lopo Dias de Sousa, son of Álvaro Dias de Sousa), say so in the `history`.
   4. This applies while patronymics were in use. In later periods, when the name was already passed on unchanged between generations, it is a surname.
   5. Before finishing, check every person entry of the file, and not only the people of the family that gives the page its name.
10. Always identify the sex of every person, in the three languages. The family tree chart uses it to color the boxes of men and women and to show the symbols of the lineages, a letter Y and a circle (the Y chromosome passes only from a father to his sons, and mitochondrial DNA from a mother to all her children), to deduce haplogroups, and the CSV/GEDCOM exporter uses it to separate husbands from wives. A son without `sex` is shown without the Y chromosome of his father.
   1. A person with their own entry has `sex` after `fullname`. A child who is only in the `children[]` list of a parent has `sex` in that list, after `name`. Use `male`/`female` in `en-US`, `masculino`/`femenino` in `es-ES` and `masculino`/`feminino` in `pt-BR`. The field of the children needs a publisher built with the current `common` submodule: an older one deletes it when `-gedcom` rewrites the files.
   2. Spouses and parents without their own entry need no field: the tree takes their sex from the other spouse, or from `father_id`/`mother_id`. For this reason, the father and the mother must never share the same ID, also when both are `Unknown`, and `father_id` must never have the ID of a woman or `mother_id` the ID of a man.
   3. Take the sex from what the source says ("son", "daughter", "wife of", "nun", *filius*, *filia*), and then from the name when it is not ambiguous. Do not trust the last letter of the name: Fruela, Oppa, Geila, Vela and Musa are men; Baddo, Elo, Unisco and Argilo are women. For an unnamed person, the placeholder must agree with the field (`Desconhecido`/`Desconocido` for a man, `Desconhecida`/`Desconocida` for a woman).
   4. Never guess. When the source does not tell the sex (e.g. "had children", without names), omit the field: the chart shows a light yellow box without the letter Y, which is correct, while a wrong sex shows a false lineage. Tell the developer who was left without `sex`.
   5. Set `"adopted_child": true` in the `children[]` entry of an adoptive parent: adoption does not pass the Y chromosome, mitochondrial DNA or haplogroups.
   6. Only relationships with `"type": "theory"` pass colors and haplogroups. A supposed parent (`hypothesis`) never shares the color of the supposed child, so use `theory` only when a primary source or reliable reference supports the relationship.
   7. Before finishing, list the people of the file without `sex` (person entries, and `children[]` entries whose `id` has no person entry in any file), and compare the values in the three languages. Then open the tree of a person of each changed family: sons with a proved relationship must have the letter Y in the color of their father, and children the circle in the color of their mother.
11. Always add the date events of every person (birth, baptism, death and marriages) when a reliable source gives them, in the three languages. Do it when creating a person and also when reviewing an existing one: a date that is only in the `history` text is missing from the family tree and from the CSV/GEDCOM files.
   1. `birth`, `baptism` and `death` of a person entry are lists of events (`null` when there is no date). `date_time` of a `marriages[]` entry is a single event. Each event has this structure, with its own `sources` (without them, the date of a marriage is not shown):
      ```json
      {"date": [{"type": "gregory", "year": "862", "month": "9", "day": "26"}], "address": "", "city_id": "L74f1dc3e-8b18-46e3", "city": "Tudela", "state_id": "", "state": "", "pc": "", "country_id": "", "country": "", "sources": [{"type": 0, "uuid": "<src_id>", "text": "<author>", "page": "<page>", "date_time": {"type": "gregory", "year": "1967", "month": "", "day": ""}}]}
      ```
      Use `"month": "-1", "day": "-1"` when only the year is known, and fill the city only when a source names it, reusing the `city_id` of the existing events.
   2. When the sources give different dates for a birth, baptism or death, add one event for each date (the page joins them with "or"), and explain the disagreement in the `history` and in a "Contradictions" box. Never reduce them to one date. When one source gives only the year and another the full date of the same year, use one event with the full date and both sources.
   3. Take dates only from primary sources and from researchers who worked on them. Never use nobiliary or lineage books (e.g. Gaio, Morais, Count Pedro) for a date event.
   4. Do not add as an event an estimated date: dates between brackets in Medieval Lands, "around", "probably", "before", "after", or the first or last year in which a person is documented. The page shows no mark of uncertainty, so write them only in the `history`. A burial, a deposition or an abdication is not a death. Check the original source when Medieval Lands gives a date without a footnote.
   5. Always calculate the birth year when a primary source states an age, mainly the lists of children (*título dos filhos*) in the inventories of the parents, and update the person in the three languages. This also applies to approximate ages (*"pouco mais ou menos"*); rule 4 does not exclude them.
      1. Read the age and the opening date of the inventory in the original text, not only in our page or in the index. Use the date when the age was declared, not the date of the death or of the will.
      2. The birthday is unknown, so two years are possible: `year - age - 1` and `year - age` (e.g. thirty-two years old in 1605: 1572 or 1573). For an age in months, count back from the date of the inventory: usually only one year is possible.
      3. A person with their own entry gets one `birth` event for each possible year, with the inventory as source (`type: 0`), and a `history` block that explains the calculation. The CSV/GEDCOM exporter uses only the first event: when the person already has one of the two years, keep it first.
      4. A child who is only in a `children[]` list has no birth field: add a `history` block after the one that gives the age, with the date of the inventory, the calculated years and the citation. Example: `"When was she born? The inventory that gives this age was opened on <htdate0>. So she was born around <htdate1> or <htdate2> (<htcite0>)"`. When the page does not give the age yet, write it in the same block.
      5. Always write "around" (`hacia`, `por volta de`) in the text when the age is in years, because the ages were declared by relatives.
      6. Do not calculate when the age or the name is illegible, when the list does not show whose age it is, or when the dates of the documents make the age impossible (e.g. a baby of three months in an inventory dated one year after the death of the mother). Tell the developer who was left out and why.
      7. When another source gives a birth year that does not agree with the calculation, keep both versions, explain them in the `history` and add a "Contradictions" box.
   6. Children who are only in a `children[]` list, and spouses without their own entry, have no fields for birth and death: write these dates in the `history` of the child or of the marriage, with `<htdateN>` and the citation.
   7. Before finishing, list the people of the file without date events, look for their dates in the sources and indexes, and tell the developer which dates were left out and why. Then run `build/historytracers-publisher -globalangtest` and `-gedcom`. `-checksources` can add citations of unrelated files to `lang/sources/history_tracers.db`: check `git status` after it.

## "Around the World" and "Contradictions" boxes

Genealogy and family tree content (`type: "genealogy"` / `"family_tree"`) uses two boxed blocks inside the `history` arrays (of a family, person, marriage or child). Both are a `history` entry with `"format": "html"` and `"PostMention": ""`, written in **all three languages** with the same structure, the same `source` entries and the same `date_time` arrays. Their styles are in `src/css/ht_common.css` (light and `.design-dark` rules, and the 95% width rule of the small-screen media query); never put inline styles in the JSON.

### "Around the World"

Connects the person or family with events that happened at the same time in other regions (e.g. China, *Abya Yala*, Africa), each linked to another History Tracers page.

- Markup (titles: `Around the World` / `Alrededor del mundo` / `Ao redor do mundo`):
  ```html
  <div class="ht_around_world"><div class="ht_around_world_title"><span class="ht_around_world_icon">🌍</span> <b>Around the World</b></div><div class="ht_around_world_text"><p>... (<htcite0>).</p><p>... (<htcite1>).</p></div></div>
  ```
- Always the **last** entry of its `history` array.
- One `<p>` per event, ending with its `(<htciteN>)`. Each `source[]` entry is the cited History Tracers page: `{"type": 1, "uuid": "<src_id>", "text": "History Tracers Team", "page": "<title of the page in the same language>", "date_time": {...}}`, where `<src_id>` is the `sources` row whose `src_url` is `index.html?page=...&arg=<page-uuid>`. Register it in `citation` with `cit_type` 1 (see "Source evaluation").
- Dates follow the `<htdateN>` rules in "Content JSON conventions"; check the dates against the cited page (e.g. reigns, accessions, abdications), and describe separate events with separate dates instead of merging them.
- The box is context, not evidence about the person: the CSV/GEDCOM exporter skips it when selecting a source (`htIsContextText` in `src/publisher/csv_gedcom.go`). Keep the `ht_around_world` class so that this keeps working.

### "Contradictions"

Summarises, as a list, the versions of different sources that contradict each other (e.g. Gaio, Count Pedro de Barcelos, Bernardo de Brito or Alão de Morais against primary sources or each other).

- Markup (titles: `Contradictions` / `Contradicciones` / `Contradições`; intro: `The sources give versions that contradict each other:` / `Las fuentes presentan versiones que se contradicen:` / `As fontes apresentam versões que se contradizem:`):
  ```html
  <div class="ht_contradictions"><div class="ht_contradictions_title"><span class="ht_contradictions_icon">⚠</span> <b>Contradictions</b></div><div class="ht_contradictions_text"><p>The sources give versions that contradict each other:</p><ul><li><b>Gaio, title Barbosas</b>: claim (<htcite0>)</li><li><b>Inventory of Pero Leme</b>: claim (<htcite1>)</li></ul></div></div>
  ```
  The title (caution sign `⚠`, U+26A0, plus the localized word) is centred by `.ht_contradictions_title`; the list below it stays left-aligned.
- The box is **mandatory**: whenever a `history` array explains that two sources disagree about a person or family (parents, spouses, children, names, dates, offices, or which book a claim comes from), the same edit must add the box to that array, however small the disagreement seems. This also applies when an author contradicts another version of the same book, rejects a claim made by others, or cites a book that does not contain the claim, and when the patronymic of a person contradicts the parent that a source gives (e.g. an Álvaro Dias, whose patronymic indicates a father named Diogo, called son of João Afonso): use the document or author that records the name as the label and citation of that item. The only exception is a contradiction that already has its box in another entry of the same file (see the rule below about not repeating boxes).
- Before finishing, reread every `history` array that was added or changed (family, person, marriage and child) and look for texts that compare versions (e.g. "however", "but", "does not agree", "contradicts", "rejects", "names only"). Every one that describes a disagreement between sources must have a box.
- Add it only where the narrative text of the same `history` array already explains the contradiction; the box summarises it and adds no new claims. Place it at the end of that array, **before** an "Around the World" box. Use one box per array; when the array already has one, add the new `<li>` items to it instead of creating a second box.
- Prefer the relationship entry (a `children[]` or `marriages[]` item) or the person's own history where the contradiction is discussed; do not repeat the same box in several places.
- Each `<li>` has the source name in **bold** before the colon (e.g. `<b>Morais, title Tavoras</b>`, `<b>Notes by Juan Bautista Lavanha</b>`, `<b>Bernardo de Brito, following Count Pedro</b>`), then a short claim, then its citation at the end. The bold label is always the name of the document or author (e.g. `<b>Inventory of Pedro Dias</b>`, `<b>Will and inventory of Pero Leme</b>`, `<b>Minutes of the São Paulo Town Council</b>`); never use generic labels such as `Documents cited on this page` or `Other sources cited on this page`. Every item cites its document: copy the source entry into the box's `source` array (repeating it if it already supports another item) and end the item with its marker. An item may go without a marker only when no source entry exists for the document, and its label must still name the document.
- The box has its own `source` array: copy the entries from the narrative blocks of the same language. Every `<htciteN>` is used once and indexes `source[N]`; when the same source supports two items, repeat the entry in `source`. Dates use `<htdateN>` with the box's own `date_time` array (`null` when there are none).
- Verify after editing: in every box, `sorted(<htciteN>) == list(range(len(source)))` and `sorted(<htdateN>) == list(range(len(date_time or [])))`; the three language files keep the same line count; `build/historytracers-publisher -globalangtest` passes; `-gedcom` leaves the CSV/GEDCOM files unchanged (no HTML from the boxes reaches them); render a page with the box in headless Chromium at ~320px, ~768px and desktop widths and check `scrollWidth <= clientWidth`.

## Citation style in lists

When a text lists recommended content (for example in `SECTION_prerequisites`), use one bullet per citation with the cited title in **bold** (not italic), a colon, a short description of what the reader will find in it, and the `(<htciteN>)` marker at the **end of the line**:

```markdown
- **Title of the cited content**: what the reader will find in it (<htcite0>)
```

- Do not write the title in italics, and do not place `(<htciteN>)` in the middle of the sentence.
- Keep the `source` array in the same order as the `<htciteN>` indices (`0..N-1`). When adding a new citation, append it to the end of the array and use the next index.
- This is the pattern to use for every new citation list.

## Source evaluation

- Always evaluate `sources` using the database `lang/sources/history_tracers.db` (tables `files`, `sources`, `citation`) as the single source of truth. Do not infer or validate `sources` from `lang/<lang>/<uuid>.json` `sources` arrays, `lang/<lang>/gallery*.json` group lists, or generated `lang/sources/*.json`.
- When a citation appears broken (e.g., `js/ht_common.js:refSourceMap` missing entry or nested citation not resolving), fix the DB so that regeneration recreates the correct state. Use `INSERT OR IGNORE INTO files (fil_id, fil_desc) VALUES (...)`, `INSERT OR IGNORE INTO sources (src_id, ...) VALUES (...)`, `INSERT OR IGNORE INTO citation (fil_id, src_id, cit_type) VALUES (...)` and `UPDATE files SET fil_desc='Title' WHERE fil_desc=''` as needed; then regenerate with `build/historytracers-publisher -minify`. Do not patch the JSON `sources` array to work around a missing DB row.

## Fixing gallery pages (`index: ["gallery"]`, e.g. `6487ffc3-0a2d-44f4-b377-37ad553750e2` British Museum)

Gallery JSON (`lang/XX-YY/<uuid>.json` with `index: ["gallery"]`) lists images from one source (e.g. British Museum, ANTT, Bing Zhao). Reference pattern is `fe5d0b8a-5782-41ee-b6a8-cde4808044a7.json` (ANTT) and `ac5f2361-7824-466e-954c-2adfe798975e.json` (Bing Zhao) — each `htSlide` has caption with single `Trustees ... (<htciteN>)` and `htSlideRefs` with `Page Name - Description (<htciteM>)` per related file. Fixes below were applied to British Museum (`6487ffc3...` 25/26 slides) and `e3215ef1...` (Our Week) and must be repeated for other galleries:

1. **Identify missing related content via JS image reuse and game `imagePath` vector** (user-visible “Related content” list):
   - `grep -r "images/<Gallery>/" js/*.js` → map `htSetImageSrc("imgX","images/...")` per `js/<uuid>.js`.
   - `grep -r "images/<Gallery>/" lang/en-US/*.json` (or `lang/*/*.json`) → map `"imagePath": "images/..."` per `game_v2[]` in `lang/<lang>/<uuid>.json` (e.g., `052e06b9`, `4f0474ba`, `5f349c3b`, `fb9dca2c` for `GuatemalaAntropologia/EstelaAntropologiaGuatemala.jpg` in `3ff47bc4...`).
   - Union both maps: for each image in `js/<gallery>.js` (e.g. `mid_00032581_001.jpg`), `image_to_uuids[image] = [other js files containing that path] ∪ [other JSON files where `game_v2[].imagePath` equals that path]`. Every such `other` file must appear as `htSlideRefs` for that slide.
   - `mid_00034725_001.jpg` and `mid_C_161.jpg` had 0 others → correctly no `htSlideRefs`; all others must have ≥1.

2. **Fix `htCite` duplicates — each citation needs unique index** (otherwise some links show no `enlace` on right side):
   - `content[1].text[1].text` contains `(<htciteN>)` in captions and related. `content[1].text[1].source` must have one entry per occurrence, even if same `uuid` repeats (Bing Zhao has `75d612d6` at 1,2,3). For `6487...` `38` `<li>` + `25` captions = `63` total `htCite` occurrences, `45` unique before dedup → `18` extra, `3` uncited (empty `Trustees ()` captions) → rebuilt `source` in appearance order and renumbered `txt` sequentially `0..N-1` so `len(source)==len(cites)` (`63`) and `Counter(cites)` has no duplicates, `uncited==0`. Validate `python3 -c "import re; cites=re.findall(r'<htcite\d+>', txt); print(len(cites), len(set(cites)), len(src), len(src)-len(set(int(re.search(r'\d+',c).group(0)) for c in cites)))"`.

3. **Image removal and counting**:
   - If `images/<Gallery>/X.jpg` deleted (e.g. `mid_00034725`), remove `htSetImageSrc("imgBritishMuseum0",...)` from `js/<uuid>.js` and the entire `<div class="htSlide">...imgBritishMuseum0...</div>` from all three `lang/*/<uuid>.json`, then renumber `htSlideCounter` to `1 / 25 … 25 / 25` (was `1 / 26`).

4. **Arrow position** (`fa-chevron-left/right htSlidePrev/Next`):
   - Must be inside `htSlides` after last `htSlide`: `...<div class="htSlide">...</div></div><i class="fa-solid...Prev..."></i><i class="fa-solid...Next..."></i></div></p>` (refs `</div>` + slide `</div>` + arrows + `</div></p>`). Extra `</div>` before arrows (e.g. `</div></div></div><i`) moves arrows outside container → fix by ensuring `prefix="<p><div class=\"htSlides\">"` + `slides*"</div>"` + `suffix="<i...></i><i...></i></div></p>"` and `closeCount==1+25+25+25+refs`.

5. **Image loading via JS** (e.g. `e3215ef1` Figure 2 `mid_C_161.jpg`):
   - JSON must be `<img src="" id="imgH" onclick="htImageZoom('imgH','0%')" .../>` (empty `src` or no `src`), not `src="images/..."`. `js/<uuid>.js` `htLoadContent()` must contain `htSetImageSrc("imgH","images/BritishMuseum/mid_C_161.jpg");` after `htWriteNavigation();`. This makes `grep -r mid_C_161 js/*.js` find `e3215` as related for `BritishMuseum1` slide, which then gets `Our Week` in its `htSlideRefs`.

6. **Missing description between page name and link**:
   - `htSlideRefs` `li` must be `Name - Desc (<htciteN>)` where `Desc` is from the index that lists the page (e.g. `literature.json`, `families.json`), not from `myths_believes.json` (content page). For `2c7a1281`/`6808a4de`/`baa7e16f`/`cde96120`/`f899e6cf` the gallery had `Has there never been a flood?` etc. from `myths_believes`, correct is `Texts with Sciences (Conclusion)` etc. from `literature.json`. Use `find_other()` excluding `myths_believes` and replace `src[].text` and `li` inner.

7. **Second image in `Related content`** (`3 / 25`):
   - `baa7e16f` desc from index contains embedded `:</p><p class="desc"><img src="images/BritishMuseum/mid_00107404_001.jpg" id="imgGilgamesh"...><b>Figure 1</b>...</p>` causing a second visible image when arrowing. Strip `:</p><p class="desc"><img src="images/BritishMuseum/mid_00107404_001.jpg"[^>]*>.*?</p>`→`)` before `(<htcite` for that `li` in all three langs. Only main `imgAtra` should remain visible.

8. **Two links per line in `5 / 25`** (`Is it possible...` and `Sumerians - The Dynasties...`):
   - `desc` from index contains embedded `<a href="#" onclick="htCleanSources...">...</a>` (e.g. `History Tracers Team, Atlas` and `Mark, J.J., Gilgamesh`). Gallery `li` should have only the final `(<htciteN>)` for the page name, so remove any `(<a href="#"[^>]*>.*?</a>)` (and trailing `).`) inside `li` before `(<htcite`. Verified `len(re.findall(r'<a href', li))==0` for all `38` lis.

9. **Empty `Trustees British Museum ()` captions** (`4 / 25` Flood Tablet, `18 / 25` Clovis, `20 / 25` Prism):
   - Add distinct `type0` British Museum `primary_sources` entries (not generic duplicate `5f4ae6cf`) and matching `(<htciteN>)` in caption:
     - `4 / 25` `bab0a6a1-d2a4-46b3-8d86-f33e3ad035d6` `The Flood Tablet. <i>The British Museum</i>` `W_K-3375`
     - `18 / 25` `8e3c4eca-abc0-4178-b097-ea1740b73d2d` `clovis point; projectile point. Am1983,39.1797...` `E_Am1983-39-1797`
     - `20 / 25` `185c4ec2-7d57-4a74-b0a1-e748795beb2f` `Prism (Museum number 121006). The British Museum` `W_1929-1012-2`
   - Insert at `60,61,62` so `len(source)==len(cites)==63` (later `60` after `e3215` addition) and `top` updated.

10. **DB `citation` missing links** (`lang/sources/history_tracers.db` is source of truth; `lang/sources/*.json` are generated via `historytracers-installer.sh` → `build/historytracers-publisher -minify`, so fix DB directly):
    - For each `lang/XX-YY/<uuid>.json` `content[].text[].source[]` `(uuid,type)`, ensure `SELECT 1 FROM citation WHERE fil_id='<uuid>' AND src_id='<src_uuid>' AND cit_type=<type>` exists; otherwise `INSERT OR IGNORE INTO citation (fil_id,src_id,cit_type) VALUES (...)` and `UPDATE files SET fil_desc='Title' WHERE fil_desc=''`.
    - Example missing: `e3215` `9222b3a4(0)`, `ac5f2361` `ac5f2361(0)`, `fdb0a7ff` `4d0b579d(0)`, etc. After fix `SELECT COUNT(*) FROM citation` `5018`, `globalangtest` still PASS. Do not hand-edit `lang/sources/*.json`; they are rebuilt.

11. **Internal `History Tracers Team` sources have `text`/`page` swapped** (`fe5d0b8a` ANTT, `ea34a7b6` Archive, `fdb0a7ff` Ashmolean, `71c1c1b7` BND, `ac5f2361` Bing Zhao, `6487ffc3` British Museum – 165 entries):
    - In gallery JSON (`index: ["gallery"]`) `content[1].text[1].source[]` entries with `type: 1` that reference internal History Tracers content are identified by `sources.src_url` containing `index.html?page=` (see `lang/sources/history_tracers.db:246`). They must be `{"text":"History Tracers Team","page":"<title>","date_time":{...}}` where `page` is the title of the referenced file in the **same language** (`lang/<lang>/<fid>.json:2` `title`, fallback `files.fil_desc`). Bug was `{"text":"<title>","page":""}` – titles copied from the `UUID.json` `title` into `text`.
    - Detect: iterate `lang/<lang>/<gallery-uuid>.json` `content[1].text[1].source[]`; for each `s` with `s.type==1 and s.page=="" and s.text!="History Tracers Team"`, run `SELECT src_url FROM sources WHERE src_id=s.uuid`; if `index.html?page=` in url, extract `fid = re.search(r'arg=([a-f0-9-]+)', url).group(1)` and compare `s.text` vs `json.load(open(f"lang/{lang}/{fid}.json"))["title"]`. In `6487ffc3` all 45 per lang were swapped; `ea34a7b6` 2, `fe5d0b8a` 4→ `12` across langs, etc.
    - Fix: for each hit set `s.text = "History Tracers Team"` and `s.page = title` (language-specific – e.g. `b1dc538f` page `Playing with Consonants and Vowels` in `en-US` vs `Jogando com Consoantes e Vogais` in `pt-BR`). Re-serialize all three `lang/*/<gallery-uuid>.json` with `json.dump(..., ensure_ascii=False, indent=3)` + LF (`newline='\n'`), preserving `len(source)==len(cites)` and `wc -l` identity. Validate `python3 -c "import json; json.load(open(...))"` and `build/historytracers-publisher -langtest en-US:<gallery-uuid>` / `-globalangtest` PASS (285). Do not translate `History Tracers Team`.

12. **`<htdateN>` sequential vector** (`767d85cd-bd1c-43af-9d86-9f5f14bf7de1` Copan – 13 slides, previously limited to 2 values):
    - Gallery `content[1].text[1].text` uses `<htdateN>` placeholders replaced via `content[1].text[1].date_time` vector (`htOverwriteHTDateWithText` in `src/js/ht_common.js:2426` loops `0..len-1`). Vector was `[{"year":"2015","month":"04","day":"26"}×2]` reused as `<htdate0>` (slide 1) and `<htdate1>` (slides 2-13) plus `12` hidden occurrences in `Related content` `Indigenous (Copan) (<htdate0> - <htdate1>)` → `25` occurrences but only `2` distinct, `N=2` not sequential beyond `2`.
    - Algorithm expects sequential `0..N-1` with `N>2` (one entry per `<htdateN>` distinct). Fix: assign each `htSlideCaption` a distinct `<htdate{i}>` (`0..12` for 13 slides, `13× {"type":"gregory","year":"2015","month":"04","day":"26"}`), and for each `Indigenous (Copan)` `htSlideRefs` `li` keep distinct ` (<htdate13> - <htdate14>)`, ` (<htdate15> - <htdate16>)`, ` (<htdate17> - <htdate18>)`, ` (<htdate19> - <htdate20>)`, ` (<htdate21> - <htdate22>)`, ` (<htdate23> - <htdate24>)` with period dates `{"type":"gregory","year":"378","month":"-1","day":"-1"}` and `{"type":"gregory","year":"810","month":"-1","day":"-1"}` alternating. Final vector `25×` = `13× 2015-04-26` + `12× 378/810`, distinct `25` (`0..24`), total occurrences `25` (`13` captions + `6×2` related), no reuse. Validate `python3 -c "import re,json; txt=json.load(open('lang/en-US/<uuid>.json'))['content'][1]['text'][1]['text']; dts=json.load(open('lang/en-US/<uuid>.json'))['content'][1]['text'][1]['date_time']; cites=set(re.findall(r'<htdate\\d+>',txt)); print(len(dts), len(cites), sorted(cites), len(dts)==len(cites) and cites==set(f'<htdate{i}>' for i in range(len(dts))))"` → `25 25 True`, and `wc -l` identity across `en-US/es-ES/pt-BR` (now `1013` lines).

13. **`SECTION_prerequisites` minimal content** (e.g. `3ff47bc4-4eac-4667-8a79-380ea1687bd0` Guatemala Antropologia):
   - Gallery `content[0]` (`SECTION_prerequisites`) must be exactly:
     ```json
     {
        "id": "SECTION_prerequisites",
        "text": [
           {
              "text": "<p><span id=\"htZoomImageMsg\"></span></p>",
              "source": null,
              "date_time": null,
              "isTable": false,
              "imgdesc": "",
              "format": "html",
              "PostMention": ""
           }
        ]
     }
     ```
     with `source:null` and `date_time:null` (single entry, no citations). This is the correct state for all galleries **unless** the gallery text explicitly mentions all three regions — China (`htChinaZhongguo`), Japan (`htJapanNipponNihonKoku`) and Abya Yala (`htAmericaAbyaYalaMsg`/`htAgeMsg`) — in that case the full block with those spans and its citation (e.g. British Museum `6487ffc3` retains `<p><span id=\"htZoomImageMsg\"></span></p><p><span id=\"htAgeMsg\"></span></p><p><span id=\"htAmericaAbyaYalaMsg\"></span> (<htcite0>).</p><p style=\"font-style: italic;\" id=\"htChinaZhongguo\"></p><p style=\"font-style: italic;\" id=\"htJapanNipponNihonKoku\"></p>`) must be kept. Full block is required only when all three are mentioned, not when only one or two appear. For `3ff47bc4` the cleanup to the minimal block is correct and must not be restored.

## Rebasing/merging the sources DB (binary conflicts)

`lang/sources/history_tracers.db` is a SQLite file and cannot be auto-merged. During `git merge`/`rebase` it appears as `both modified` (or deleted/modified). To resolve, union the two datasets:

1. Extract both versions to temp files:
   - `git show <ours>:lang/sources/history_tracers.db > /tmp/ours.db` (during rebase, ours = upstream/base; during merge, ours = `HEAD`)
   - `git show <theirs>:lang/sources/history_tracers.db > /tmp/theirs.db` (e.g. `origin/main`)
2. Diff the tables row-by-row to find what each side adds. Export sorted rows with `sqlite3 <db> "SELECT * FROM <table> ORDER BY 1;"` for `files`, `sources`, `citation`, `source_format` and `diff` them. Each table has its own columns, so compare per table (a flat row diff across tables is meaningless).
3. Build the union: start from one version and `INSERT OR IGNORE` the other side's unique rows:
   - `sqlite3 /tmp/merged.db "ATTACH '/tmp/theirs.db' AS mdb; INSERT OR IGNORE INTO files ... SELECT ... FROM mdb.files; ..."`
   - Note: `main` is a reserved schema name in SQLite — use a different attach alias like `mdb`.
   - Check for unexpected changes too: rows the merge would drop (e.g. a file/citation present in ours but not in theirs) are deliberate branch content and must be kept.
4. Verify the union: re-diff each table against both original versions; the merged DB should be a strict superset of each side (no rows lost from either).
5. `cp /tmp/merged.db lang/sources/history_tracers.db && git add lang/sources/history_tracers.db` — **stop here for AI**. A human maintainer must review `git status`/`git diff --stat` and commit the staged changes.
6. The `common` submodule pointer is also often updated by the merge — stage it (`git add common`); a human maintainer must commit it (working tree should be clean and detached).

### Windows-specific steps

On Windows, `sqlite3` CLI is typically not installed and PowerShell corrupts binary data when piping `git show` output. Use Python instead (Python's `sqlite3` module is built-in).

**Step 1 — Extract both DB versions** (PowerShell cannot pipe binary from `git show`; use a Python helper):

```python
# extract_db.py
import subprocess, tempfile, os

work_dir = tempfile.mkdtemp(prefix="ht_merge_")

def extract_git_blob(ref_path, output_path):
    result = subprocess.run(['git', 'show', ref_path], capture_output=True)
    if result.returncode != 0:
        stderr = result.stderr.decode(errors='replace')
        if 'does not exist in' not in stderr and 'exists at' not in stderr:
            raise RuntimeError(f"git show failed for {ref_path}: {stderr}")
        # File was deleted in this ref — create an empty schema-compatible DB
        import sqlite3 as _sqlite3
        conn = _sqlite3.connect(output_path)
        conn.executescript("""
            CREATE TABLE source_format (sfo_id TEXT NOT NULL PRIMARY KEY, sfo_name TEXT NOT NULL, sfo_description TEXT NOT NULL);
            CREATE TABLE sources (src_id TEXT NOT NULL PRIMARY KEY, sfo_id TEXT NOT NULL, src_citation TEXT NOT NULL, src_date TEXT NOT NULL, src_publish_date TEXT NOT NULL, src_url TEXT NOT NULL);
            CREATE TABLE files (fil_id TEXT NOT NULL PRIMARY KEY, fil_desc TEXT NOT NULL);
            CREATE TABLE citation (fil_id TEXT NOT NULL, src_id TEXT NOT NULL, cit_type TINYINT NOT NULL, PRIMARY KEY (fil_id, src_id, cit_type));
            CREATE INDEX idx_sources_src_citation ON sources (src_citation);
        """)
        conn.close()
        print(f"Warning: {ref_path} not found (deleted); created empty DB at {output_path}")
        return
    with open(output_path, 'wb') as f:
        f.write(result.stdout)
    print(f"Extracted {ref_path} -> {output_path} ({len(result.stdout)} bytes)")

# ours_ref: HEAD during merge, upstream/base during rebase
# theirs_ref: the incoming branch (e.g. origin/main)
ours_ref = "HEAD"
theirs_ref = "origin/main"
db_path = "lang/sources/history_tracers.db"

extract_git_blob(f"{ours_ref}:{db_path}", os.path.join(work_dir, "ours.db"))
extract_git_blob(f"{theirs_ref}:{db_path}", os.path.join(work_dir, "theirs.db"))
print(f"Work directory: {work_dir}")
```

Run: `python extract_db.py`

**Step 2 — Diff, merge, and verify** (use Python's `sqlite3` module):

```python
# merge_db.py
import sqlite3, shutil, sys, os

# Pass work_dir as argument, or set it here from extract_db.py output
work_dir = sys.argv[1] if len(sys.argv) > 1 else input("Work directory from extract_db.py: ").strip()

def get_tables(db_path):
    conn = sqlite3.connect(db_path)
    tables = [t[0] for t in conn.execute("SELECT name FROM sqlite_master WHERE type='table'").fetchall()]
    conn.close()
    return tables

def dump_table(db_path, table):
    conn = sqlite3.connect(db_path)
    rows = conn.execute(f"SELECT * FROM [{table}] ORDER BY 1").fetchall()
    conn.close()
    return rows

ours = os.path.join(work_dir, "ours.db")
theirs = os.path.join(work_dir, "theirs.db")
merged = os.path.join(work_dir, "merged.db")

# Diff each table
for t in get_tables(ours):
    ours_set = set(dump_table(ours, t))
    theirs_set = set(dump_table(theirs, t))
    only_ours = ours_set - theirs_set
    only_theirs = theirs_set - ours_set
    if only_ours or only_theirs:
        print(f"{t}: only-in-ours={len(only_ours)}, only-in-theirs={len(only_theirs)}")
        for r in only_ours: print(f"  ours:   {r}")
        for r in only_theirs: print(f"  theirs: {r}")

# Build union: copy ours, INSERT OR IGNORE from theirs
shutil.copy2(ours, merged)
conn = sqlite3.connect(merged)
for t in get_tables(theirs):
    cols = len(conn.execute(f"PRAGMA table_info([{t}])").fetchall())
    theirs_rows = sqlite3.connect(theirs).execute(f"SELECT * FROM [{t}]").fetchall()
    ours_rows = set(conn.execute(f"SELECT * FROM [{t}]").fetchall())
    inserted = sum(1 for r in theirs_rows if r not in ours_rows
                   and conn.execute(f"INSERT OR IGNORE INTO [{t}] VALUES ({','.join('?'*cols)})", r))
    if inserted: print(f"{t}: inserted {inserted} rows from theirs")
conn.commit(); conn.close()

# Verify superset
for t in get_tables(merged):
    merged_set = set(dump_table(merged, t))
    missing_ours = set(dump_table(ours, t)) - merged_set
    missing_theirs = set(dump_table(theirs, t)) - merged_set
    if missing_ours:
        raise RuntimeError(f"{t}: missing {len(missing_ours)} rows from ours")
    if missing_theirs:
        raise RuntimeError(f"{t}: missing {len(missing_theirs)} rows from theirs")
    print(f"{t}: OK")
```

Run: `python merge_db.py`

**Step 3 — Copy and stage** (PowerShell, replace `$workDir` with the path printed by extract_db.py):

```powershell
$ErrorActionPreference = "Stop"
$workDir = "C:\Users\<user>\AppData\Local\Temp\ht_merge_<random>"
Copy-Item -Path "$workDir\merged.db" -Destination "lang\sources\history_tracers.db" -Force
git add lang/sources/history_tracers.db
if ($LASTEXITCODE -ne 0) { throw "git add failed with exit code $LASTEXITCODE" }
# Stop here for AI — human maintainer must review git status/diff, create the commit, and then run Step 4
```

**Step 4 — Clean up (human, after commit)** temp scripts and work directory:

```powershell
Remove-Item extract_db.py, merge_db.py
Remove-Item -Recurse -Force $workDir
```
