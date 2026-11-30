# Reader themes and custom CSS (issue #265)

Implement GitHub issue #265: selectable HTML reader themes plus
consumer-owned custom CSS, additive and backward compatible, on top of the
3.8.0 reader (main at 9171ff3). The issue body is the specification; the
specs below quote it verbatim where it defines observable behavior.

## Specs

### S1 — proposed user-facing contract (excerpt from the issue, proposed syntax)

```yaml
output:
  formats: [html]
  html:
    reader: true
    theme: technical-compact
    custom_css:
      - styles/brand.css
      - styles/publication.css
```

### S2 — theme catalog (verbatim from the issue)

| Identifier | Purpose |
| --- | --- |
| `default` | The existing reader, with its current appearance and behavior. |
| `technical-compact` | Denser documentation: efficient spacing, useful code/table presentation and a wider but readable content area. |
| `reading-comfortable` | Longer reading sessions: restrained typography, comfortable line length and more generous spacing. |

- Omitted `theme` means `default`; omitted `custom_css` means an empty list.
- Start with these three presets, not a plugin registry or a large theme catalog.
- A preset must be a coherent, visibly distinct presentation, not merely a different accent color.
- Every preset must work in both light and dark modes. Visual theme and color mode are independent axes.
- Select the visual preset at generation time. A new runtime theme-picker UI is out of scope; preserve the existing light/dark control and its stored preferences.

### S3 — custom CSS rules (verbatim from the issue)

- `custom_css` is an ordered list of local UTF-8 CSS files; an empty list is valid. Reject other value types.
- Resolve each relative file against the effective `project.base_dir`, using the same config-relative base-directory convention as other project resources, **not the invoking shell's working directory**.
- Define deterministic cascade order: **reader base styles -> selected preset -> custom files in declaration order**. Normal CSS specificity and `!important` still apply.
- Embed styles in the generated HTML. The distributed artifact must not need the original CSS files beside it.

### S4 — invalid configuration and reader opt-out (verbatim from the issue)

- Unknown theme identifiers, missing/unreadable CSS files, invalid UTF-8, and wrong value types must fail with actionable diagnostics that identify the option and offending value/path.
- Validate inputs during the existing validation/planning/preflight flow **before render output is created or existing output is replaced**. A rejected configuration must not partly render another requested format first.
- With `reader: false`, preserve the current ordinary-HTML route when theme settings are omitted, or when only the no-op `default`/empty-list settings are present.
- With `reader: false`, reject a non-default theme or nonempty `custom_css` with a clear message rather than silently ignoring a user's requested styling.

### S5 — embedding and safety constraints (verbatim selections from the issue)

- Preserve the existing embedded-resource pipeline and single-file distribution promise. Opening the finished HTML through `file://` must not need a server or contact a CDN.
- Resolve relative `url()` resources from the directory of the **originating CSS file**, not from the config directory, temporary render directory or current working directory.
- Bound the first implementation: reject CSS `@import` and network resource URLs with actionable messages. Data URLs and document-local fragment references may remain supported.
- Insert CSS safely into HTML. For example, a literal case-insensitive `</style>` sequence in a CSS string/comment must not terminate the stylesheet and create markup/script nodes. Safely encode it without changing CSS semantics, or reject it explicitly; test the chosen behavior.
- Preserve the reader DOM/IDs and the hooks used by navigation, search, chapter mode, theme switching and printing. Prefer a shared reader template with theme/token overrides, not three copied HTML templates that drift independently.

### S6 — acceptance (from the issue's test-first plan, observed through the public CLI and the browser)

- Existing configuration with neither new field: same current reader presentation and controls; no new runtime dependency or extra distributed asset.
- Each built-in theme: selected preset appears in the HTML plan and produces its intended, visibly distinct layout in both color modes.
- One CSS file / two ordered files: a representative computed style changes; two equal-specificity overrides prove declaration order.
- Missing/unreadable/malformed input and unknown theme: nonzero exit, exact localized actionable error, no new output, existing output sentinels unchanged.
- Relative local resource in custom CSS: asset embedded relative to its source stylesheet and usable after original files are unavailable.
- Unsupported imports/network references: fail with the documented diagnostic; no silent fetch.
- `reader: false`: existing no-op route works; conflicting reader-only customization fails as specified.
- Generated artifact offline: no new network requests. Browser acceptance through `tests/integration/reader-browser.sh` extended for themes/CSS.

## Tasks

- T1 (S1,S4): wave 1 — schema fields `output.html.theme` (string) and `output.html.custom_css` (array of strings), additive; semantic validation (unknown theme, wrong types, missing files) with catalog diagnostics; `reader:false` cross-field rejection; plan-shape carries theme + resolved CSS list in the HTML dry-run; L1 tests for accepted and rejected configurations. Commit.
- T2 (S2,S6): wave 2 — presets `default`/`technical-compact`/`reading-comfortable` as token overrides over the shared reader shell (no copied templates), embedded in the artifact, both color modes; browser test extended per preset. Commit.
- T3 (S3,S5): wave 3 — custom_css resolution against `project.base_dir`, safe embedding (style-close injection guarded, `@import`/network rejected with catalog diagnostics), deterministic cascade, packaging of preset assets. Commit.
- T4 (S6): wave 4 — docs (`docs/user/usage.md`, examples), CHANGELOG; release 3.9.0. Commit.

## Log

- L1: User request: "por ahora solo me interesa atacar la #265" — implement GitHub issue #265 (selectable reader themes and custom CSS) following the issue body as specification; waves 1-4 as tasks T1-T4; commits only with explicit user authorization; PRs against main.
- L2: T1 (wave 1) implemented by delegated writer and verified by the parent: gate 1073/0, i18n 12x224, docs 96, conformance 5/5, check-html 9/9. Committed as 057a422 covering S1 and S4. Decisions taken: unknown-theme diagnostic reuses the catalog's not_in_enum shape with a dynamic allowed list; validation accepts exactly {"default"} until wave 2 adds presets; the HTML plan reports theme and resolved custom_css paths without stylesheet contents.
- L3: T2 (wave 2) implemented by delegated writer and verified by the parent: gate 1073/0, reader-browser 40/40 (Chrome measured reading-column widths 896/1024/688px for default/technical-compact/reading-comfortable in both color modes), L1 1073/0. Committed covering S2 and the preset parts of S6. Decision: presets are conditional style blocks over the shared shell using reader-level custom properties whose fallbacks equal today's values, so default is a computed-style no-op; no packaging change needed because the shell ships the presets.
- L4: T3 (wave 3) implemented by delegated writer, verified by the parent including manual end-to-end security probes (style-close rejection creates no output; missing url() resource rejected; relative resource embedded as data URI). Committed covering S3, S5 and the custom-CSS cases of S6. Architecture: shared reader_css_runtime.py consumed by both validation and rendering; embedding via staged asset stubs + --embed-resources, so consumer CSS stays out of template source, metadata and argv. Browser test now 44 checks.
- L5: T4 documents preset selection and independent colour modes, CSS path resolution and precedence, offline resources, validation diagnostics, and reader opt-out in the usage guide. A copy-ready accent-token stylesheet and an opt-in HTML example leave the manual's shared PDF/EPUB configuration unchanged. The documentation index and installation guide point to the feature, and the changelog records it under Unreleased for the next minor release.
- L6: T4 (wave 4) implemented by delegated writer and verified by the parent: gate 1073/0, i18n 12x230, docs 96 no broken references, conformance 5/5. Committed covering S6 documentation. The branding example is opt-in (examples/manual/styles/brand.css) so the shared PDF/EPUB fixture stays unchanged; CHANGELOG carries the feature under [Unreleased] for 3.9.0. All four waves complete; the branch holds the full feature for PR and native review.
- L7: Native review of the complete #265 implementation closed approved: linage `review-544f0c8fd03229c5`, risk high (29 files, 1251 lines), consent granted by the user, four lenses captured in provider order with zero findings and zero advisories, acknowledgement burned (authority: burned). The branch holds all four waves plus the ODD trail, ready for maintainer merge; release 3.9.0 follows per CHANGELOG [Unreleased].
