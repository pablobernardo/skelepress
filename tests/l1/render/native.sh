#!/bin/bash
# The native path: which pandoc runs, from where, and what it is given.
# Sourced by tests/run.sh (not run standalone).

run_render_native_test() {
  local sandbox
  sandbox="$(new_test_tmpdir)" || return
  mkdir -p "${sandbox}/bin" "${sandbox}/schemas" "${sandbox}/scripts" "${sandbox}/scripts/runtime" "${sandbox}/chapters" "${sandbox}/templates"

  cp "$CLI" "${sandbox}/bin/skelepress"
  chmod +x "${sandbox}/bin/skelepress"
  cp "${ROOT_DIR}/scripts/runtime/i18n.sh" "${sandbox}/scripts/runtime/i18n.sh"
  cp "${ROOT_DIR}/scripts/runtime/validate-config.py" "${sandbox}/scripts/runtime/validate-config.py"
  cp "${ROOT_DIR}/scripts/runtime/schema_runtime.py" "${sandbox}/scripts/runtime/schema_runtime.py"
  cp "${ROOT_DIR}/scripts/runtime/template_runtime.py" "${sandbox}/scripts/runtime/template_runtime.py"
  cp "${ROOT_DIR}/scripts/runtime/top_level_division_runtime.py" "${sandbox}/scripts/runtime/top_level_division_runtime.py"
  cp "${ROOT_DIR}/scripts/runtime/render-native.py" "${sandbox}/scripts/runtime/render-native.py"
  cp "${ROOT_DIR}/scripts/runtime/prepare-emojis.py" "${sandbox}/scripts/runtime/prepare-emojis.py"
  cp "${ROOT_DIR}/scripts/runtime/image_runtime.py" "${sandbox}/scripts/runtime/image_runtime.py"
  chmod +x "${sandbox}/scripts/runtime/validate-config.py" "${sandbox}/scripts/runtime/render-native.py" "${sandbox}/scripts/runtime/prepare-emojis.py"
  cp "${ROOT_DIR}/schemas/skelepress-config.schema.json" "${sandbox}/schemas/skelepress-config.schema.json"
  cp "${FIXTURES_DIR}/render.config.yaml" "${sandbox}/render.config.yaml"
  # The emoji preparer always includes these ballot icons, even for plain text.
  mkdir -p "${sandbox}/filters/emoji"
  cp "${ROOT_DIR}/filters/emoji/"{2610,2611,2612}.svg "${sandbox}/filters/emoji/"

  cat >"${sandbox}/chapters/title-a.md" <<'EOF'
# Chapter A

Contenido A
EOF

  cat >"${sandbox}/chapters/title-b.md" <<'EOF'
# Chapter B

Contenido B
EOF

  cat >"${sandbox}/templates/default.tex" <<'EOF'
\documentclass{article}
\begin{document}
$body$
\end{document}
EOF

  cat >"${sandbox}/metadata.yaml" <<'EOF'
title: Render Test
EOF

  local tmpbin
  tmpbin="$(new_test_tmpdir)" || return

  cat >"${tmpbin}/pandoc" <<'EOF'
#!/bin/bash
set -euo pipefail
echo "ARGS:$*" > "${TMP_PANDOC_CAPTURE}"
echo "PANDOC_EMOJI_DIR=${PANDOC_EMOJI_DIR:-}" >> "${TMP_PANDOC_CAPTURE}"
echo "PANDOC_MERMAID_OUTPUT_DIR=${PANDOC_MERMAID_OUTPUT_DIR:-}" >> "${TMP_PANDOC_CAPTURE}"
echo "PANDOC_MERMAID_BACKGROUND=${PANDOC_MERMAID_BACKGROUND:-}" >> "${TMP_PANDOC_CAPTURE}"

out=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    -o)
      out="$2"
      shift 2
      ;;
    *)
      shift
      ;;
  esac
done

if [[ -n "$out" ]]; then
  mkdir -p "$(dirname "$out")"
  : > "$out"
fi
exit 0
EOF
  cat >"${tmpbin}/curl" <<'EOF'
#!/bin/bash
: > "${0%/*}/unexpected-download"
printf '%s\n' 'Unexpected download in legacy render regression' >&2
exit 1
EOF
  chmod +x "${tmpbin}/pandoc" "${tmpbin}/curl"

  local capture out err code=0 suffix md_file pdf_file
  capture="$(new_test_tmpfile)" || return
  out="$(new_test_tmpfile)" || return
  err="$(new_test_tmpfile)" || return
  suffix="$(date +%Y%m%d)"
  md_file="${sandbox}/custom-output/report-${suffix}.md"
  pdf_file="${sandbox}/custom-output/report-${suffix}.pdf"

  if SKELEPRESS_LANG=es TMP_PANDOC_CAPTURE="$capture" PATH="${tmpbin}:$PATH" "${sandbox}/bin/skelepress" render -c "${sandbox}/render.config.yaml" >"$out" 2>"$err"; then
    pass "native render runs pandoc"
  else
    code=$?
    fail "native render should run pandoc"
  fi

  assert_contains "$out" "Native mode enabled" "render reports native mode"
  assert_contains "$capture" "custom-output/report-${suffix}\.pdf" "native render respects output.dir"
  assert_contains "$capture" "PANDOC_EMOJI_DIR=.*output/emoji" "native render exports emoji dir"
  assert_contains "$capture" "PANDOC_MERMAID_OUTPUT_DIR=.*output/mermaid" "native render exports mermaid dir"
  assert_contains "$capture" "PANDOC_MERMAID_BACKGROUND=transparent" "native render exports background"

  if [[ -f "$md_file" ]]; then
    pass "native render generates merged markdown"
  else
    fail "native render must generate merged markdown"
  fi

  if [[ -f "$pdf_file" ]]; then
    pass "native render generates output pdf"
  else
    fail "native render must generate output pdf"
  fi

  assert_contains "$md_file" "\\\\clearpage" "native render applies clearpage between H1"

  # Keep this minimal runtime preflight-free: disabling headers must not add a
  # runtime dependency or change public streams, pandoc arguments or artifacts.
  if SKELEPRESS_LANG=es TMP_PANDOC_CAPTURE="$capture" PATH="${tmpbin}:$PATH" \
    "$REAL_PYTHON3" - "$sandbox" "$out" "$err" "$code" "$capture" "$md_file" "$pdf_file" <<'PY'
import subprocess
import sys
from pathlib import Path

sandbox, out, err, code, capture, markdown, pdf = sys.argv[1:]
config = Path(sandbox) / "render.config.yaml"
artifacts = [Path(markdown), Path(pdf)]
before = {str(p): p.read_bytes() for p in artifacts if p.is_file()}
argv_before = Path(capture).read_bytes()
config.write_text(config.read_text().replace("pandoc:\n", "pandoc:\n  running_headers: false\n"))
result = subprocess.run([str(Path(sandbox) / "bin/skelepress"), "render", "-c", str(config)],
                        capture_output=True)
assert result.returncode == int(code) == 0, (code, result.returncode, result.stderr)
assert result.stdout == Path(out).read_bytes(), result.stdout
assert result.stderr == Path(err).read_bytes(), result.stderr
assert Path(capture).read_bytes() == argv_before
assert len(before) == 2, "both baseline artifacts must exist"
assert before == {str(p): p.read_bytes() for p in artifacts}
PY
  then
    pass "explicit false matches absent headers: exit, exact streams, pandoc arguments and artifacts without preflight"
  else
    fail "explicit false must preserve preflight-free native rendering"
  fi

  if [[ -e "${tmpbin}/unexpected-download" ]]; then
    fail "native render must not attempt an external download"
  else
    pass "native render uses bundled ballot icons without downloads"
  fi

  rm -rf "$sandbox" "$tmpbin"
  rm -f "$capture" "$out" "$err"
}

run_render_native_advanced_paths_test() {
  local sandbox
  sandbox="$(new_test_tmpdir)" || return
  mkdir -p "${sandbox}/bin" "${sandbox}/schemas" "${sandbox}/scripts" "${sandbox}/scripts/runtime" "${sandbox}/chapters" "${sandbox}/filters" "${sandbox}/assets/media" "${sandbox}/templates"

  cp "$CLI" "${sandbox}/bin/skelepress"
  chmod +x "${sandbox}/bin/skelepress"
  cp "${ROOT_DIR}/scripts/runtime/i18n.sh" "${sandbox}/scripts/runtime/i18n.sh"
  cp "${ROOT_DIR}/scripts/runtime/validate-config.py" "${sandbox}/scripts/runtime/validate-config.py"
  cp "${ROOT_DIR}/scripts/runtime/schema_runtime.py" "${sandbox}/scripts/runtime/schema_runtime.py"
  cp "${ROOT_DIR}/scripts/runtime/template_runtime.py" "${sandbox}/scripts/runtime/template_runtime.py"
  cp "${ROOT_DIR}/scripts/runtime/top_level_division_runtime.py" "${sandbox}/scripts/runtime/top_level_division_runtime.py"
  cp "${ROOT_DIR}/scripts/runtime/render-native.py" "${sandbox}/scripts/runtime/render-native.py"
  cp "${ROOT_DIR}/scripts/runtime/prepare-emojis.py" "${sandbox}/scripts/runtime/prepare-emojis.py"
  cp "${ROOT_DIR}/scripts/runtime/image_runtime.py" "${sandbox}/scripts/runtime/image_runtime.py"
  chmod +x "${sandbox}/scripts/runtime/validate-config.py" "${sandbox}/scripts/runtime/render-native.py" "${sandbox}/scripts/runtime/prepare-emojis.py"
  cp "${ROOT_DIR}/schemas/skelepress-config.schema.json" "${sandbox}/schemas/skelepress-config.schema.json"
  cp "${FIXTURES_DIR}/render-extra-filter.config.yaml" "${sandbox}/render-extra-filter.config.yaml"

  cat >"${sandbox}/chapters/01-intro.md" <<'EOF'
# Intro

Contenido avanzado
EOF

  cat >"${sandbox}/templates/default.tex" <<'EOF'
\documentclass{article}
\begin{document}
$body$
\end{document}
EOF

  cat >"${sandbox}/filters/custom.lua" <<'EOF'
function Str(el)
  return el
end
EOF

  local tmpbin
  tmpbin="$(new_test_tmpdir)" || return

  cat >"${tmpbin}/pandoc" <<'EOF'
#!/bin/bash
set -euo pipefail
echo "ARGS:$*" > "${TMP_PANDOC_CAPTURE}"
echo "PANDOC_EMOJI_DIR=${PANDOC_EMOJI_DIR:-}" >> "${TMP_PANDOC_CAPTURE}"
echo "PANDOC_MERMAID_OUTPUT_DIR=${PANDOC_MERMAID_OUTPUT_DIR:-}" >> "${TMP_PANDOC_CAPTURE}"
echo "PANDOC_MERMAID_BACKGROUND=${PANDOC_MERMAID_BACKGROUND:-}" >> "${TMP_PANDOC_CAPTURE}"
exit 0
EOF
  chmod +x "${tmpbin}/pandoc"

  local capture out
  capture="$(new_test_tmpfile)" || return
  out="$(new_test_tmpfile)" || return

  if TMP_PANDOC_CAPTURE="$capture" PATH="${tmpbin}:$PATH" "${sandbox}/bin/skelepress" render -c "${sandbox}/render-extra-filter.config.yaml" >"$out" 2>&1; then
    pass "advanced render runs pandoc"
  else
    fail "advanced render should run pandoc"
  fi

  assert_contains "$capture" "--lua-filter=.*/filters/custom\.lua" "advanced render includes extra_lua_filter"
  assert_contains "$capture" "PANDOC_EMOJI_DIR=.*/dist/assets/emoji" "advanced render respects emoji_dir"
  assert_contains "$capture" "PANDOC_MERMAID_OUTPUT_DIR=.*/dist/assets/mermaid" "advanced render respects mermaid output_dir"
  assert_contains "$capture" "PANDOC_MERMAID_BACKGROUND=white" "advanced render respects mermaid background"
  assert_contains "$capture" "--resource-path=.*/chapters:.*/assets/media" "advanced render composes resource_path"

  # The project base is always the last search entry: a declared resource_path
  # keeps priority, and a relative asset declared against the project resolves
  # even when the command runs from somewhere else.
  local base_path
  base_path="$(cd "${sandbox}" && pwd -P)"
  assert_contains "$capture" "--resource-path=[^ ]*:${base_path}( |$)" "advanced render appends the project base to resource_path"

  if grep -q -- "--metadata-file=" "$capture"; then
    fail "advanced render should not pass metadata-file when empty"
  else
    pass "advanced render omits empty metadata-file"
  fi

  rm -rf "$sandbox" "$tmpbin"
  rm -f "$capture" "$out"
}

run_render_missing_explicit_file_test() {
  local sandbox
  sandbox="$(new_test_tmpdir)" || return
  mkdir -p "${sandbox}/bin" "${sandbox}/schemas" "${sandbox}/scripts" "${sandbox}/scripts/runtime" "${sandbox}/chapters" "${sandbox}/templates"

  cp "$CLI" "${sandbox}/bin/skelepress"
  chmod +x "${sandbox}/bin/skelepress"
  cp "${ROOT_DIR}/scripts/runtime/i18n.sh" "${sandbox}/scripts/runtime/i18n.sh"
  cp "${ROOT_DIR}/scripts/runtime/validate-config.py" "${sandbox}/scripts/runtime/validate-config.py"
  cp "${ROOT_DIR}/scripts/runtime/schema_runtime.py" "${sandbox}/scripts/runtime/schema_runtime.py"
  cp "${ROOT_DIR}/scripts/runtime/template_runtime.py" "${sandbox}/scripts/runtime/template_runtime.py"
  cp "${ROOT_DIR}/scripts/runtime/top_level_division_runtime.py" "${sandbox}/scripts/runtime/top_level_division_runtime.py"
  cp "${ROOT_DIR}/scripts/runtime/render-native.py" "${sandbox}/scripts/runtime/render-native.py"
  cp "${ROOT_DIR}/scripts/runtime/prepare-emojis.py" "${sandbox}/scripts/runtime/prepare-emojis.py"
  cp "${ROOT_DIR}/scripts/runtime/image_runtime.py" "${sandbox}/scripts/runtime/image_runtime.py"
  chmod +x "${sandbox}/scripts/runtime/validate-config.py" "${sandbox}/scripts/runtime/render-native.py" "${sandbox}/scripts/runtime/prepare-emojis.py"
  cp "${ROOT_DIR}/schemas/skelepress-config.schema.json" "${sandbox}/schemas/skelepress-config.schema.json"
  cp "${FIXTURES_DIR}/render-missing-explicit.config.yaml" "${sandbox}/render-missing-explicit.config.yaml"

  cat >"${sandbox}/chapters/01-intro.md" <<'EOF'
# Intro

Only one file present
EOF

  cat >"${sandbox}/templates/default.tex" <<'EOF'
\documentclass{article}
\begin{document}
$body$
\end{document}
EOF

  cat >"${sandbox}/metadata.yaml" <<'EOF'
title: Missing explicit
EOF

  local out
  out="$(new_test_tmpfile)" || return

  set +e
  SKELEPRESS_LANG=es "${sandbox}/bin/skelepress" render -c "${sandbox}/render-missing-explicit.config.yaml" >"$out" 2>&1
  local code=$?
  set -e

  assert_exit_code "1" "$code" "render fails when explicit_files references missing file"
  assert_contains "$out" "Explicit file not found" "render reports missing file"

  rm -rf "$sandbox"
  rm -f "$out"
}

# The renderer runs without the validator (and the schema itself is only a
# contract for validated configurations), so a malformed explicit_files object
# entry must die naming its missing 'file' field instead of surfacing as a
# confusing "Explicit file not found: .../None".
run_render_malformed_explicit_entry_test() {
  local sandbox out cfg
  sandbox="$(new_test_tmpdir)" || return
  mkdir -p "${sandbox}/bin" "${sandbox}/schemas" "${sandbox}/scripts" "${sandbox}/scripts/runtime" "${sandbox}/chapters" "${sandbox}/templates"

  cp "$CLI" "${sandbox}/bin/skelepress"
  chmod +x "${sandbox}/bin/skelepress"
  cp "${ROOT_DIR}/scripts/runtime/i18n.sh" "${sandbox}/scripts/runtime/i18n.sh"
  cp "${ROOT_DIR}/scripts/runtime/validate-config.py" "${sandbox}/scripts/runtime/validate-config.py"
  cp "${ROOT_DIR}/scripts/runtime/schema_runtime.py" "${sandbox}/scripts/runtime/schema_runtime.py"
  cp "${ROOT_DIR}/scripts/runtime/template_runtime.py" "${sandbox}/scripts/runtime/template_runtime.py"
  cp "${ROOT_DIR}/scripts/runtime/top_level_division_runtime.py" "${sandbox}/scripts/runtime/top_level_division_runtime.py"
  cp "${ROOT_DIR}/scripts/runtime/render-native.py" "${sandbox}/scripts/runtime/render-native.py"
  cp "${ROOT_DIR}/scripts/runtime/prepare-emojis.py" "${sandbox}/scripts/runtime/prepare-emojis.py"
  cp "${ROOT_DIR}/scripts/runtime/image_runtime.py" "${sandbox}/scripts/runtime/image_runtime.py"
  chmod +x "${sandbox}/scripts/runtime/validate-config.py" "${sandbox}/scripts/runtime/render-native.py" "${sandbox}/scripts/runtime/prepare-emojis.py"
  cp "${ROOT_DIR}/schemas/skelepress-config.schema.json" "${sandbox}/schemas/skelepress-config.schema.json"

  cat >"${sandbox}/chapters/01-intro.md" <<'EOF'
# Intro

Only one file present
EOF

  cat >"${sandbox}/templates/default.tex" <<'EOF'
\documentclass{article}
\begin{document}
$body$
\end{document}
EOF

  cat >"${sandbox}/metadata.yaml" <<'EOF'
title: Malformed explicit
EOF

  # The schema demands a 'file' per object entry; this one only carries the
  # formats gate, so the renderer itself must name the missing field.
  sed 's/- "99-missing.md"/- formats: [pdf]/' \
    "${FIXTURES_DIR}/render-missing-explicit.config.yaml" >"${sandbox}/malformed.config.yaml"

  out="$(new_test_tmpfile)" || return

  set +e
  SKELEPRESS_LANG=en "${REAL_PYTHON3}" "${sandbox}/scripts/runtime/render-native.py" \
    "${sandbox}/malformed.config.yaml" "${sandbox}" >"$out" 2>&1
  local code=$?
  set -e

  assert_exit_code "1" "$code" "render fails when an explicit_files entry lacks its file value"
  assert_contains "$out" "missing its 'file' value" "render names the missing file field"

  rm -rf "$sandbox"
  rm -f "$out"
}

# A blank explicit_files object entry declares its 'file' key but gives it no
# value; that defect differs from omitting the key, so the error must name the
# empty value instead of claiming the field is missing.
run_render_blank_explicit_file_test() {
  local sandbox out
  sandbox="$(new_test_tmpdir)" || return
  mkdir -p "${sandbox}/bin" "${sandbox}/schemas" "${sandbox}/scripts" "${sandbox}/scripts/runtime" "${sandbox}/chapters" "${sandbox}/templates"

  cp "$CLI" "${sandbox}/bin/skelepress"
  chmod +x "${sandbox}/bin/skelepress"
  cp "${ROOT_DIR}/scripts/runtime/i18n.sh" "${sandbox}/scripts/runtime/i18n.sh"
  cp "${ROOT_DIR}/scripts/runtime/validate-config.py" "${sandbox}/scripts/runtime/validate-config.py"
  cp "${ROOT_DIR}/scripts/runtime/schema_runtime.py" "${sandbox}/scripts/runtime/schema_runtime.py"
  cp "${ROOT_DIR}/scripts/runtime/template_runtime.py" "${sandbox}/scripts/runtime/template_runtime.py"
  cp "${ROOT_DIR}/scripts/runtime/top_level_division_runtime.py" "${sandbox}/scripts/runtime/top_level_division_runtime.py"
  cp "${ROOT_DIR}/scripts/runtime/render-native.py" "${sandbox}/scripts/runtime/render-native.py"
  cp "${ROOT_DIR}/scripts/runtime/prepare-emojis.py" "${sandbox}/scripts/runtime/prepare-emojis.py"
  cp "${ROOT_DIR}/scripts/runtime/image_runtime.py" "${sandbox}/scripts/runtime/image_runtime.py"
  chmod +x "${sandbox}/scripts/runtime/validate-config.py" "${sandbox}/scripts/runtime/render-native.py" "${sandbox}/scripts/runtime/prepare-emojis.py"
  cp "${ROOT_DIR}/schemas/skelepress-config.schema.json" "${sandbox}/schemas/skelepress-config.schema.json"

  cat >"${sandbox}/chapters/01-intro.md" <<'EOF'
# Intro

Only one file present
EOF

  cat >"${sandbox}/templates/default.tex" <<'EOF'
\documentclass{article}
\begin{document}
$body$
\end{document}
EOF

  cat >"${sandbox}/metadata.yaml" <<'EOF'
title: Blank explicit
EOF

  out="$(new_test_tmpfile)" || return

  set +e
  SKELEPRESS_LANG=en "${REAL_PYTHON3}" "${sandbox}/scripts/runtime/render-native.py" \
    "${FIXTURES_DIR}/render-blank-explicit.config.yaml" "${sandbox}" >"$out" 2>&1
  local code=$?
  set -e

  assert_exit_code "1" "$code" "render fails when an explicit_files entry declares a blank file value"
  assert_contains "$out" "empty 'file' value" "render names the blank file value"
  assert_not_contains "$out" "missing its 'file' value" "blank entry does not reuse the missing-field message"

  rm -rf "$sandbox"
  rm -f "$out"
}

# ---------------------------------------------------------------------------
# S1 — config contract alignment
#   input.order / output.keep_merged_markdown / document.* template vars /
#   filters.emoji.include_ballot_icons / runtime.strict
# ---------------------------------------------------------------------------

# ---------------------------------------------------------------------------
# pandoc.top_level_division — the contract addition that lets a book template
# receive \chapter for top-level headings instead of relying on a \let shift.
# ---------------------------------------------------------------------------

run_render_top_level_division_test() {
  local sandbox tmpbin capture out cfg

  sandbox="$(new_test_tmpdir)" || return
  mkdir -p "${sandbox}/bin" "${sandbox}/schemas" "${sandbox}/scripts" "${sandbox}/scripts/runtime" "${sandbox}/chapters" "${sandbox}/templates"

  cp "$CLI" "${sandbox}/bin/skelepress"
  chmod +x "${sandbox}/bin/skelepress"
  cp "${ROOT_DIR}/scripts/runtime/i18n.sh" "${sandbox}/scripts/runtime/i18n.sh"
  cp "${ROOT_DIR}/scripts/runtime/validate-config.py" "${sandbox}/scripts/runtime/validate-config.py"
  cp "${ROOT_DIR}/scripts/runtime/schema_runtime.py" "${sandbox}/scripts/runtime/schema_runtime.py"
  cp "${ROOT_DIR}/scripts/runtime/template_runtime.py" "${sandbox}/scripts/runtime/template_runtime.py"
  cp "${ROOT_DIR}/scripts/runtime/top_level_division_runtime.py" "${sandbox}/scripts/runtime/top_level_division_runtime.py"
  cp "${ROOT_DIR}/scripts/runtime/render-native.py" "${sandbox}/scripts/runtime/render-native.py"
  cp "${ROOT_DIR}/scripts/runtime/prepare-emojis.py" "${sandbox}/scripts/runtime/prepare-emojis.py"
  cp "${ROOT_DIR}/scripts/runtime/image_runtime.py" "${sandbox}/scripts/runtime/image_runtime.py"
  chmod +x "${sandbox}/scripts/runtime/validate-config.py" "${sandbox}/scripts/runtime/render-native.py" "${sandbox}/scripts/runtime/prepare-emojis.py"
  cp "${ROOT_DIR}/schemas/skelepress-config.schema.json" "${sandbox}/schemas/skelepress-config.schema.json"
  cp "${FIXTURES_DIR}/render-top-level-division.config.yaml" "${sandbox}/render-top-level-division.config.yaml"

  cat >"${sandbox}/chapters/title-a.md" <<'EOF2'
# Chapter A

Content A
EOF2

  cat >"${sandbox}/chapters/title-b.md" <<'EOF2'
# Chapter B

Content B
EOF2

  cat >"${sandbox}/templates/default.tex" <<'EOF2'
\documentclass{article}
\begin{document}
$body$
\end{document}
EOF2

  cat >"${sandbox}/metadata.yaml" <<'EOF2'
title: Render Test
EOF2

  tmpbin="$(new_test_tmpdir)" || return
  write_pandoc_capture_mock "$tmpbin"

  capture="$(new_test_tmpfile)" || return
  out="$(new_test_tmpfile)" || return

  # (a) A valid value reaches pandoc's argv as the exact CLI flag.
  cfg="${sandbox}/render-top-level-division.config.yaml"
  if TMP_PANDOC_CAPTURE="$capture" PATH="${tmpbin}:$PATH" "${sandbox}/bin/skelepress" render -c "$cfg" >"$out" 2>&1; then
    pass "a render with top_level_division runs pandoc"
  else
    fail "a render with top_level_division should run pandoc ($(cat "$out"))"
  fi
  assert_contains "$capture" "--top-level-division=chapter" "a valid value reaches pandoc as --top-level-division=chapter"

  # (c) Absence of the field changes nothing: no flag is passed at all.
  cfg="${sandbox}/render-absent.config.yaml"
  sed '/top_level_division:/d' "${sandbox}/render-top-level-division.config.yaml" >"$cfg"
  : >"$capture"
  if TMP_PANDOC_CAPTURE="$capture" PATH="${tmpbin}:$PATH" "${sandbox}/bin/skelepress" render -c "$cfg" >"$out" 2>&1; then
    pass "a render without top_level_division runs pandoc"
  else
    fail "a render without top_level_division should run pandoc ($(cat "$out"))"
  fi
  assert_not_contains "$capture" "top-level-division" "an absent field passes no top-level-division flag"
  assert_contains "$capture" "--number-sections" "an absent field leaves the rest of the command unchanged"

  # (b) An invalid value fails clearly, naming the valid ones.
  cfg="${sandbox}/render-invalid.config.yaml"
  sed 's/top_level_division: chapter/top_level_division: bogus/' "${sandbox}/render-top-level-division.config.yaml" >"$cfg"
  : >"$out"
  set +e
  TMP_PANDOC_CAPTURE="$capture" PATH="${tmpbin}:$PATH" "${sandbox}/bin/skelepress" render -c "$cfg" >"$out" 2>&1
  local code=$?
  set -e
  assert_exit_code "1" "$code" "an invalid top_level_division fails the render"
  assert_contains "$out" "pandoc\\.top_level_division" "the failure names the field"
  assert_contains "$out" "section" "the failure names the valid values"
  assert_not_contains "$out" "Traceback" "the failure is a message, not a crash"

  rm -rf "$sandbox" "$tmpbin"
  rm -f "$capture" "$out"
}

run_render_python39_test() {
  # macOS ships /usr/bin/python3 (3.9.6) and bin/skelepress starts the renderer
  # with `python3` from PATH. Rendering must work on that interpreter, so this
  # test pins the 3.9 path explicitly and skips wherever it does not exist.
  if [[ ! -x /usr/bin/python3 ]]; then
    echo "SKIP python 3.9 render (/usr/bin/python3 does not exist here)"
    return 0
  fi
  local ver
  ver="$(/usr/bin/python3 --version 2>&1)"
  if [[ "$ver" != "Python 3.9."* ]]; then
    echo "SKIP python 3.9 render (/usr/bin/python3 is ${ver}, not 3.9)"
    return 0
  fi

  local sandbox
  sandbox="$(new_test_tmpdir)" || return
  mkdir -p "${sandbox}/bin" "${sandbox}/schemas" "${sandbox}/scripts/runtime" "${sandbox}/chapters" "${sandbox}/templates"

  cp "$CLI" "${sandbox}/bin/skelepress"
  chmod +x "${sandbox}/bin/skelepress"
  for f in i18n.sh validate-config.py schema_runtime.py template_runtime.py top_level_division_runtime.py render-native.py prepare-emojis.py image_runtime.py; do
    cp "${ROOT_DIR}/scripts/runtime/${f}" "${sandbox}/scripts/runtime/${f}"
  done
  cp "${ROOT_DIR}/schemas/skelepress-config.schema.json" "${sandbox}/schemas/skelepress-config.schema.json"
  cp "${FIXTURES_DIR}/render.config.yaml" "${sandbox}/render.config.yaml"

  printf '# Chapter A\n\nContenido A\n' >"${sandbox}/chapters/title-a.md"
  printf '# Chapter B\n\nContenido B\n' >"${sandbox}/chapters/title-b.md"
  cat >"${sandbox}/templates/default.tex" <<'EOF'
\documentclass{article}
\begin{document}
$body$
\end{document}
EOF
  printf 'title: Render Test\n' >"${sandbox}/metadata.yaml"

  # python3 on PATH is the macOS system interpreter; pandoc is a stub that
  # produces the output artifact without typesetting anything.
  local tmpbin
  tmpbin="$(new_test_tmpdir)" || return
  ln -s /usr/bin/python3 "${tmpbin}/python3"
  cat >"${tmpbin}/pandoc" <<'EOF'
#!/bin/bash
set -euo pipefail
out=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    -o)
      out="$2"
      shift 2
      ;;
    *)
      shift
      ;;
  esac
done
if [[ -n "$out" ]]; then
  mkdir -p "$(dirname "$out")"
  : > "$out"
fi
exit 0
EOF
  chmod +x "${tmpbin}/pandoc"

  local out pdf_file
  out="$(new_test_tmpfile)" || return
  pdf_file="${sandbox}/custom-output/report-$(date +%Y%m%d).pdf"

  if PATH="${tmpbin}:$PATH" "${sandbox}/bin/skelepress" render -c "${sandbox}/render.config.yaml" >"$out" 2>&1; then
    pass "render completes under /usr/bin/python3 (3.9.6)"
  else
    fail "render should complete under /usr/bin/python3 (3.9.6)"
  fi
  if [[ -f "$pdf_file" ]]; then
    pass "render under python 3.9 produces the output pdf"
  else
    fail "render under python 3.9 must produce the output pdf"
  fi

  rm -rf "$sandbox" "$tmpbin"
  rm -f "$out"
}
