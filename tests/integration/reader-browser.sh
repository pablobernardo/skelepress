#!/usr/bin/env bash
# Browser-level verification of the reader shell (advisories R2-7/R3-005).
#
# Unlike the L1 template assertions, this file drives the rendered artifact
# in a real Chrome: the checks below observe computed styles and live DOM
# behavior, not template substrings. The bash wrapper resolves the Chrome
# executable and the mermaid-cli puppeteer installation, renders the fixture
# through the public CLI, and passes both paths in.
#
# This script is OPTIONAL and is not part of `make gate`: it needs a real
# Chrome or Chromium plus the puppeteer package that ships with mermaid-cli.
# It renders through the public CLI (`bin/skelepress render`) into a scratch
# directory outside the repository, so nothing test-made can enter a diff.
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
# This file lives in tests/integration/, one level deeper than the other
# runners; the toolkit root is two levels up.
ROOT_DIR="$(cd -- "${SCRIPT_DIR}/../.." && pwd)"
CLI="${ROOT_DIR}/bin/skelepress"

resolve_chrome() {
  if [[ -n "${PUPPETEER_EXECUTABLE_PATH:-}" && -x "${PUPPETEER_EXECUTABLE_PATH}" ]]; then
    printf '%s\n' "${PUPPETEER_EXECUTABLE_PATH}"
    return 0
  fi
  local candidate
  for candidate in \
    "$(command -v google-chrome 2>/dev/null || true)" \
    "$(command -v chromium 2>/dev/null || true)" \
    "$(command -v chromium-browser 2>/dev/null || true)" \
    "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"; do
    if [[ -n "$candidate" && -x "$candidate" ]]; then
      printf '%s\n' "$candidate"
      return 0
    fi
  done
  return 1
}

resolve_puppeteer_base() {
  local npm_root candidate
  if npm_root="$(npm root -g 2>/dev/null)" && [[ -d "$npm_root/@mermaid-js/mermaid-cli/node_modules/puppeteer" ]]; then
    printf '%s\n' "$npm_root/@mermaid-js/mermaid-cli/node_modules"
    return 0
  fi
  if command -v mmdc >/dev/null 2>&1; then
    candidate="$(dirname "$(dirname "$(readlink -f "$(command -v mmdc)")")")/node_modules"
    if [[ -d "$candidate/puppeteer" ]]; then
      printf '%s\n' "$candidate"
      return 0
    fi
  fi
  return 1
}

main() {
  # workdir is deliberately global: the EXIT trap expands it after main
  # has returned, when locals are already out of scope.
  local chrome puppeteer_base
  workdir=""
  if ! chrome="$(resolve_chrome)"; then
    printf 'SKIP reader-browser: no Chrome/Chromium executable found (set PUPPETEER_EXECUTABLE_PATH)\n'
    exit 0
  fi
  if ! puppeteer_base="$(resolve_puppeteer_base)"; then
    printf 'SKIP reader-browser: no puppeteer package found (install mermaid-cli globally, or point PUPPETEER_BASE)\n'
    exit 0
  fi
  if [[ -n "${PUPPETEER_BASE:-}" && -d "${PUPPETEER_BASE}/puppeteer" ]]; then
    puppeteer_base="${PUPPETEER_BASE}"
  fi

  workdir="$(mktemp -d)"
  trap 'rm -rf "$workdir"' EXIT
  mkdir -p "${workdir}/chapters" "${workdir}/styles/nested"
  cat > "${workdir}/styles/nested/picture.svg" <<'SVG'
<svg xmlns="http://www.w3.org/2000/svg" width="17" height="13">
  <rect width="17" height="13" fill="#8cb4f0"/>
</svg>
SVG
  cat > "${workdir}/styles/nested/first.css" <<'CSS'
main { --reader-width: 50rem; background-image: url(picture.svg); }
html[data-theme="dark"] { --accent: #c8dff8; }
CSS
  cat > "${workdir}/styles/second.css" <<'CSS'
main { --reader-width: 47rem; }
html[data-theme="dark"] { --accent: #e9c5a1; }
CSS

  cat > "${workdir}/chapters/01-getting-started.md" <<'MD'
# Getting started

Install the toolkit and render your first book. The reader keeps the
whole publication in one self-contained file, so the browser only loads
what the chapter carries. See [Configuration](#configuration) for the
`runtime` settings.

```sh
skelepress render --formats html
```

| Format | Purpose |
|--------|---------|
| HTML   | Reading |
MD
  cat > "${workdir}/chapters/02-configuration.md" <<'MD'
# Configuration

Every consuming repository describes its book in a single
`configuration file`, and the schema validates it before anything
reaches the renderer. Return to [Getting started](#getting-started).

| Signal | Region | Priority | Synchronized | Lag ms | State | Detail | Provenance | Audit | Retention |
| ------ | ------ | -------- | ------------ | ------ | ----- | ------ | ---------- | ----- | --------- |
| `clock-drift` | eu-west | 2 | yes | 145 | healthy | upstream-aligned | operator | audit-90 | 30d |
| `queue-backlog` | ap-south | 3 | no | 1200 | degraded | retrying | scheduler | audit-14 | 7d |

: Peer *health* readings

```json
{"connected": true, "drift_ms": 142, "columns": ["peer", "region", "priority", "synchronized", "lag", "state", "detail", "provenance", "audit", "retention"]}
```

Follow the render checklist in order:

1. Save the configuration beside the chapters.
2. Validate it with `skelepress validate-config`.
3. Render and check the artifact opens standalone.

    - A failing validation never reaches the renderer.
    - A rewritten configuration needs the same three steps again.
MD

  cat > "${workdir}/base.yaml" <<YAML
version: 1
project:
  name: reader-browser
  base_dir: ${workdir}
document:
  title: Browser Check Book
  language: en
pandoc:
  pdf_engine: xelatex
  toc: true
  toc_depth: 3
  number_sections: true
  resource_path:
    - "chapters"
filters:
  emoji:
    enabled: false
    emoji_dir: ".output/emoji"
  mermaid:
    enabled: false
    output_dir: ".output/mermaid"
  extra_lua_filters: []
input:
  chapters_dir: "chapters"
  glob: "*.md"
  order: natural
  explicit_files:
    - "01-getting-started.md"
    - "02-configuration.md"
runtime:
  required_commands:
    - pandoc
    - python3
  strict: true
output:
  dir: ".output/reader-browser"
  keep_merged_markdown: false
YAML

  local variant config artifact render_log
  local artifacts=()
  for variant in omitted default technical-compact reading-comfortable field-guide css-one css-two; do
    config="${workdir}/config-${variant}.yaml"
    cp "${workdir}/base.yaml" "$config"
    printf '  suffix: "%s"\n' "$variant" >> "$config"
    case "$variant" in
      omitted) ;;
      css-one|css-two)
        printf '  html:\n    theme: technical-compact\n    custom_css:\n      - styles/nested/first.css\n' >> "$config"
        if [[ "$variant" == css-two ]]; then
          printf '      - styles/second.css\n' >> "$config"
        fi
        ;;
      *) printf '  html:\n    theme: %s\n' "$variant" >> "$config" ;;
    esac
    if ! render_log="$("${CLI}" render -c "$config" --formats html 2>&1)"; then
      printf '%s\n' "$render_log" >&2
      printf '❌ reader-browser: could not render fixture for %s\n' "$variant" >&2
      exit 1
    fi
    artifact="${workdir}/.output/reader-browser/browser-check-book-${variant}.html"
    if [[ ! -f "$artifact" ]]; then
      printf '❌ reader-browser: the render produced no HTML artifact for %s\n' "$variant" >&2
      exit 1
    fi
    artifacts+=("$artifact")
  done

  # Test the generated artifact independently of the authors' assets.
  mv "${workdir}/styles" "${workdir}/styles-away"
  printf '== Reader browser verification (Chrome: %s) ==\n' "$(basename "$chrome")"
  READER_ARTIFACT="${artifacts[0]}" \
  READER_CHROME="$chrome" \
  PUPPETEER_BASE="$puppeteer_base" \
    node "${SCRIPT_DIR}/reader-browser.mjs" "${artifacts[@]:1}"
}

main "$@"
