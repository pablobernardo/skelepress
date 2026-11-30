# Feature: HTML output format with chapter navigation

Single self-contained HTML artifact with section-based navigation (TOC + prev/next + hash links).
Pagination was analyzed and explicitly rejected during scoping; a Kindle format was rejected outright.

## Specs

- S1: `html` becomes a third value of `output.formats` (additive contract change; contract `version` stays 1).
- S2: Navigation is by chapter/section (sidebar TOC, prev/next pager, hash anchors). Pagination is out of scope by decision: the browser is already a reader and the PDF owns the page model.
- S3: One self-contained `.html` artifact per render, matching the toolkit's one-artifact-per-format model; document text is complete in the file (browser search covers the book), images embed as data URIs.
- S4: Images carry `loading="lazy"` and `decoding="async"` in the HTML target; loaded assets stay in the reader's memory.
- S5: The reader shell renders navigation without JS where possible (`<details>` mobile TOC would be wave 2; base wave keeps static sidebar); optional small JS adds active-section highlight and the pager; everything degrades to a fully readable document without JS.
- S6: Own toolkit stylesheet (custom properties, dark mode via `prefers-color-scheme`, print stylesheet); no framework, no CDN, no Node, no build step.
- S7: Layout uses Pandoc `--section-divs`; cross-chapter links keep working as same-document anchors (D19 compatible).
- S8: `output.html.reader` (default `true`) opts out of the reader shell, producing bare Pandoc HTML.
- S9: Kindle format discarded (no writer supported; KDP accepts EPUB; conversion-only path rejected for now).
- S10: User-facing strings come from `i18n/locales/`; never inline in code.
- S11: User restriction recorded for the whole feature: no commits without explicit authorization; each commit proposed before it is made.

## Tasks

| ID | Linked | Route | What | Commit |
| --- | --- | --- | --- | --- |
| T1 | S1,S8,S10 | inline | Contract first: schema enum + `output.html.*` key + validator; catalog updates | (wave-1 commit) |
| T2 | S1,S3,S7 | inline | Renderer HTML job in `build_single_plan` (argv, template resolution, naming, metadata branch, `side_effects.html`) | (wave-1 commit) |
| T3 | S5,S6 | inline | `templates/reader.html` shell + stylesheet + optional JS (wave 1 = template-lite) | (wave-1 commit) |
| T4 | S4 | inline | `filters/lazy-images.lua`, HTML-gated | (wave-1 commit) |
| T5 | S1,S3,S5,S8 | inline | `tests/integration/check-html-format.py` (8 cases) registered; conformance case `html.yaml` + expectation; two test expectations updated with the product change (help description, rerun case count) | (wave-1 commit) |
| T6 | S8,S10 | inline | Docs: `usage.md` HTML section, optional-settings table, `index.md`, CHANGELOG Unreleased, 4 locale catalogs | (wave-1 commit) |

Wave 2 scope (tracked in issues after the wave-1 commit): manual light/dark toggle, local chapter-scoped
search, `content-visibility: auto` polish, visual refinement from artifact feedback, optional `<details>`
mobile TOC. Related CLI follow-up: `render --formats` override (issue filed separately).

## Wave 2

- Scope (issue #253): manual theme toggle (localStorage recall, no first-paint
  flash, storage-failure degradation), chapter search box (~150 lines ceiling,
  results in chapter order, native Ctrl+F unaffected), content-visibility
  render deferral guarded by an @supports query, mobile contents drawer as a
  zero-JS `<details>` duplicate of the TOC.
- Review (ordinary native review, lineage review-72a0ce6f7dac32fc): the
  reviewers confirmed three deterministic defects introduced during wave 2 —
  two dead dark-palette selectors built on a descendant combinator that can
  never match the root element, and a drawer whose only display rule hid it at
  every width. All three were corrected inside the bounded correction budget
  (selectors re-anchored on the root element itself; narrow-screen display
  rule restored), the targeted validator approved, and the acknowledgement
  burned. Advisory findings R3-003 (drawer links shadowing the sidebar in the
  active-chapter highlight) and R2-5 (a comment misdescribing the mechanism
  as a class) were also fixed; the remaining advisories stay recorded as later
  work (R2-6 palette duplication, R2-7/R3-005 substring-only tests, R3-004
  inert controls without JS).
- Evidence: check-html-format.py 9/9 incl. the wave-2 artifact test; full L1
  suite 1065 PASS / 0 FAIL on the wave-2 tree; `reader: false` re-verified as
  bare HTML; example artifact re-rendered for review.

## Fold-toggle alignment (wave 2, eighth iteration, reverted)

An edge-aligned fold toggle (fixed spacer slot) with a capped search box was
implemented and passed native review review-f6060114216e82b5 (three layout
advisories recorded as future work), but the result mis-weighted the header:
the toggle drifted toward the middle and the search box lost its reach. The
user reverted the alignment; the reader keeps the toggle at the bar start
with the search box stretching to the view/theme/credit controls. The
review lineage stays closed; implementation notes remain in this record.

## Highlight-as-state (wave 2, seventh iteration)

The view switch settled: one fixed stacked-sheets icon, and the button's
highlight carries the mode — unlit while reading chapter by chapter, accent
while the whole book is one view. aria-pressed now semantics the full view;
two SVG-platform traps were found on the way: the UA [hidden] rule does not
reach SVG-namespace elements, and .hidden as a property is a silent expando
on SVG (the attribute is the only interface CSS reacts to, so swaps must go
through toggleAttribute). Records: skeptic probes in headless Chrome with
fresh browser contexts.

## WYSIWYG icon state (wave 2, sixth iteration)

The two-icon offer design was replaced after review with one in-state icon:
chapter mode shows the single page, full view shows the stacked sheets, and
the click swaps view and icon together (like a play/pause control). The
sidebar default (expanded) was confirmed; the fold is a persisted reader
choice, never a default.

## View switch as a two-state icon (wave 2, fifth iteration)

The Chapter/Full button replaced its changing text with two drawn states: a
single outlined page for the chapter view and three stacked, offset pages for
the full view; the pressed state and the hidden attribute decide which shows,
JS swaps them, and without script the chapter-state icon leads. The label
traffic ("names the view it offers next") stays in the accessible name and
tooltip. Verified in headless Chrome across the full toggle cycle.

## Header layout (wave 2, fourth iteration, user direction)

The reading bar became a full-width header above sidebar and content
(user-directed layout): icon-only ☰ panel toggle first (mobile drives the
contents drawer; desktop folds the column), the document title next to it,
then the search box, then the chapter-mode and theme switches. The mobile
drawer starts closed and remembers nothing; without script it opens through
its own summary. The sidebar masthead keeps subtitle/author/date; the title
lives in the header to answer "where am I". Browser-verified in headless
Chrome at both widths (1100px title + fold 820->1100; 700px toggle opens the
drawer with synced aria-pressed).

## Browser-level verification (wave 2, third iteration)

Two user-reported defects after the reading-bar rework were fixed and then
proved in a real browser (Chrome via the mermaid-cli puppeteer installation,
not a repo dependency):

1. Chapter mode started blank when the URL carried a hash: the tangled
   conditional passed an undefined id to showChapter, marking no chapter
   current. Fixed with chapterForHash() (closest chapter section, null fallback)
   plus a stale-id guard that can never leave the reader empty.
2. Sidebar/drawer/search clicks navigated to hidden chapters: anchor handling
   was wired only for pager and search. Fixed with one delegated document-level
   click handler for every in-page anchor plus a hashchange listener (back and
   forward restore the chapter the hash names).
3. Browser run also caught the per-chapter pager install loop missing after a
   prior edit, and a leftover updatePager reference that threw a page-level
   ReferenceError killing later wiring. Both removed/restored.

Smoke evidence (headless Chrome, file:// artifact): scroll mode 8/8 visible;
toggle -> exactly one visible chapter; last sidebar link reveals its chapter;
pager next advances overview -> installation; drawer present; zero page errors.

## Log

- L15: After the base commit, the user proposed a desktop arrangement probe: a full-viewport-height sidebar and complete collapse leaving only an expand icon, captured as interactive artboard `04-full-height-sidebar.html` in the `design/reader-tone/` study. The user approved the desktop behavior via a canvas comment (y28hybiw) but rejected it at phone width; the artboard scopes the arrangement to >860px and keeps the current mobile reader behavior (no sidebar, full-width bar, TOC drawer) below that width. Implementation decision pending: it would retire the full-width-header constraint on desktop.- L16: Canvas comments resolved on the probe artboard: drawer links fell to the browser-default blue in dark because the artboard lacked the reader's generic `a { color: var(--accent); }` rule (template itself was already correct), and the bar-start slot was reviewed — recommendation recorded: keep it clean (book title, breadcrumb and a second collapse control would all duplicate existing elements).
- L17: User approved commit + push + PR to main. Before opening the PR the repository policy was applied: `make gate` all green (suite 1073/0, i18n 12x221, docs 95, conformance 5/5) and `assess` over the full committed range returned medium risk with `reviewDue: false` (no native review due). The feature work was then moved into the mandated sibling worktree `../skelepress-feat-html-visual-patch` and the primary checkout returned to `main`. Branch pushed and PR #264 opened against `main` with the evidence body; CI L1 ubuntu pending at open, security scans passing, manual-gate jobs skipping as designed.
- L18: User then said “Implement the design artboard 04” (canvas handoff) — the desktop full-height sidebar probe was promoted to implementation on branch `feat/reader-full-height-sidebar` in the sibling worktree `../skelepress-feat-reader-full-height-sidebar`. `templates/reader.html` restructured: `.layout` is full-viewport with the sidebar sticky from `top: 0` and its own fold button (`.sidebar-fold`, inside the sidebar, before the masthead); the reading bar moved inside `.content` (no longer full-width on desktop); the expand icon (`.expand-sidebar`) lives in the bar with script-owned `[hidden]`; a narrow-only hamburger (`.sidebar-toggle`) drives the mobile drawer exactly as before; `.layout.no-sidebar` folds to `1fr` so the content reclaims the full width (66rem cap). `check-html-format.py` extended with the new structural assertions (9/9). Dedicated E2E in headless Chrome 24/24: sidebar from viewport top, bar inside the column, fold/expand cycle, stored choice surviving reload, dark tones intact, mobile drawer/hamburger untouched, zero page errors. Two implementation defects found and fixed during E2E: the expand icon's CSS `display: none` fought the `hidden` attribute (un-hidable otherwise) and the missing `.no-sidebar` grid rule left the content squeezed into the dead 280px tract. Preview served for the canvas compare.

- L1: Additional output formats beyond PDF and EPUB were requested for evaluation (Kindle, HTML with simulated page-turning or a compiled docs site).
- L2: Kindle was discarded after the pros/cons analysis.
- L3: Section navigation replaced simulated pagination by decision.
- L4: Loading follow-up decided: full text in one file, lazy images; per-chapter fetching rejected as complexity attacking the wrong weight.
- L5: The consolidated proposal was accepted (single self-contained file, section navigation, own stylesheet, minimal optional JS).
- L6: Launch authorized with the S11 restriction and a plan summary delivered; two-wave plan accepted.
- L7: Wave 1 implemented on `feat/html-output`. Evidence: `check-html-format.py` 8/8 (plan shape, reader-off, template note, format gating, real-pandoc artifact structure); conformance 5/5 cases; `check-docs` OK; help tests 15/15 after expectation update; full L1 suite 1058 PASS / 0 FAIL. Example artifact rendered from `examples/manual` for review.
- L8: User authorized the wave-1 commit and asked for issues to track the pending work (wave 2 scope, `--formats` override).
- L9: Tonal separation between sidebar and central content was proposed for the visual polish patch and a design study was written at `design/reader-tone/` with three artboards: `01-baseline-flat.html` (current single-surface state), `02-tinted-page.html` (option A: tinted desk/sidebar, content keeps paper) and `03-tinted-content.html` (option B: tinted content column). Option A is the recommended direction; a decision is pending.
- L10: User approved Option A (tinted desk) at tint 35% with fixed token values as the patch 3.6.1 spec: light `--page-bg: #f6f6ef` / `--toc-hover: #eaeadd`; dark `--page-bg: #101418` / `--toc-hover: #1f262c`; content column keeps `--paper`; TOC hover/active move from `--code-bg` to the dedicated `--toc-hover` token. `02-tinted-page.html` now shows the approved decision. Implementation lands in `templates/reader.html` when the patch launches.
- L11: The gentle-design canvas handoff for `design/reader-tone/02-tinted-page.html` was executed on branch `feat/html-visual-patch`: `templates/reader.html` gained the `--page-bg` and `--toc-hover` tokens in all three palette blocks, body/reader-bar moved to `--page-bg`, `.content` carries `--paper` (so the mobile drawer view stays on the sheet), and the two `#TOC` hover/active rules use `--toc-hover`. Evidence: example artifact rendered from `examples/manual` (`--formats html`), `check-html-format.py` 9/9 OK, artifact contains 10 occurrences of the new tokens. Not yet committed and neither E2E-browser nor full L1 verification has run yet; those precede any commit per the patch protocol.
- L12: User asked for a cooler, blue-leaning gray in the light theme; the approved light values were updated to `--page-bg: #f3f5f8` / `--toc-hover: #e7ecf2` (same luminance, cool hue) in both `templates/reader.html` and the `02-tinted-page.html` artboard. Dark values unchanged. The `examples/manual` artifact was re-rendered to show the new light tone.
- L13: User asked to trim the full-width reading bar search box, whose `flex: 1` had no width cap: `.search` gained `max-width: 30rem; margin-left: auto`, so the box caps at 30rem and floats next to the view/theme/credit controls with the free space on its left. Artboard `02` mirrors the rule and the `examples/manual` artifact was re-rendered; `check-html-format.py` still 9/9 OK.
- L14: User authorized the base commit. Before committing: full L1 suite 1073/0 PASS, dedicated E2E in headless Chrome (puppeteer 25.16.0 from the mermaid-cli cellar tree, `executablePath` `/Applications/Google Chrome.app/Contents/MacOS/Google Chrome`) 21/21 covering light and dark measured tones, explicit and toggled themes, the 30rem search cap, sidebar collapse, chapter mode, the mobile drawer and the print view. Committed as `1f72edc` on `feat/html-visual-patch` (template, task log and the `design/reader-tone/` study); not pushed. The first E2E run reported 9/20: every failure traced to the script itself (about:blank read, headless default dark, px-vs-rem comparison), fixed by forcing `data-theme` and correcting the assertions.
- L18: The canvas handoff for artboard 04 promoted to implementation on branch `feat/reader-full-height-sidebar` (sibling worktree): `templates/reader.html` restructured so the sidebar spans the viewport from the top with its own fold button, the reading bar lives inside the content column with a script-owned expand icon, and the narrow hamburger drives the mobile drawer exactly as v3.6.0 did. `check-html-format.py` extended with the new structural assertions (9/9 stable across repeats); dedicated headless-Chrome E2E 24/24 (fold/expand cycle, stored choice across reload, both themes, 66rem reclaimed width, mobile drawer parity, zero page errors). Two implementation defects caught during E2E and fixed: the expand icon's CSS `display:none` fought the `hidden` attribute, and the missing `.no-sidebar` grid rule left content squeezed into a dead 280px track.
- L19: During the native review the candidate was cleaned of two comment defects (debris note above the layout comment and a duplicated narrow-window comment) in commits 0412b3b and f779ee2. The first lineage (review-b33bfd4e78f1c53b) was invalidated by the mid-review candidate drift; the provider issued a fresh lineage `review-16e7ede83aa500eb`, relayed the provider consent exactly once, and the user granted it with ask_user_choice. The four lenses captured in provider order: risk, resilience, readability (one informational SUGGESTION R2-reader-tone-1: search-results hover still uses --code-bg vs the sidebar's --toc-hover), reliability. Native admission closed `approved`; the exact acknowledgement consumed the authority (ack token bound, consumed revision 3c11bb64201a7d3093f599010bc8ebe47370cab96949da594f3a5bbb63b9d48d). The advisory SUGGESTION is recorded as later work, not as a correction.
- L20: User review of the mobile preview flagged the narrow-screen bar hamburger as a duplicate of the drawer's own summary (the drawer sits directly under the fixed title); the hamburger was removed (commit ee1f058), leaving one control per panel on every viewport: the sidebar fold pair on wide screens, the native drawer summary on narrow ones. That commit reset the reviewed candidate, so a fresh native review ran: linage `review-685bbe641ae41bba`, consent granted by the user, four lenses captured in provider order, closure approved with the same informational SUGGESTION R2-reader-tone-1 (search-results hover token), acknowledgement burned (authority: burned). E2E updated: 24/24 with the no-hamburger assertion and summary-driven drawer interaction.
- L21: Advisory sweep on branch `feat/reader-advisory-sweep` (sibling worktree): R2-reader-tone-1 resolved by clarification, not unification — the search-results dropdown floats over the paper sheet while sidebar TOC rows sit on the tinted desk, so the same hover role legitimately uses different tones per base surface; the rule now carries a comment stating exactly that. R2-6 closed with an inventory: zero hardcoded hex outside the three palette blocks, `--page-bg` has a single usage (body; the sidebar inherits the desk transparently), and the only remaining duplication is the dark palette written twice (media query + data-theme selector), inherent to the no-flash theme mechanism. R3-004 resolved with maintainer decision (option A): a one-line bootstrap marks `<html class="js">` and `html:not(.js)` rules hide the reading bar and fold button, so a script-less reader shows no inert controls and remains a complete navigable book. R2-7/R3-005 resolved with a permanent browser test: `tests/integration/reader-browser.sh` + `reader-browser.mjs` (optional, not part of `make gate`, same contract as unicode-symbols.sh) renders a fixture through the public CLI into a scratch directory outside the repository and drives the artifact in real Chrome — 27 checks covering the desktop arrangement, fold/expand cycle, stored choice, both palettes, the narrow drawer, the no-JS arrangement and zero page errors; runs 27/27 locally. CONTRIBUTING.md documents both optional runners.
- L22: Native review of the sweep closed approved on the first pass: linage `review-af77c473bcdd446d`, risk high, consent granted by the user, four lenses captured in provider order with zero findings at every lens, acknowledgement burned (authority: burned). The batch is complete: the four open reader advisories from the 3.7.0 trail are closed in one candidate (commit 11bcd47).
