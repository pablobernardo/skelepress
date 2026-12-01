#!/bin/bash
# locale area tests. Sourced by tests/run.sh (not run standalone).

assert_locale_result() {
  local sandbox="$1" expected_code="$2" stdout="$3" stderr="$4" label="$5" code=0
  shift 5
  "$@" >"$sandbox/stdout" 2>"$sandbox/stderr" || code=$?
  assert_exit_code "$expected_code" "$code" "$label: exit status"
  if diff -u <(printf '%s' "$stdout") "$sandbox/stdout"; then
    pass "$label: stdout"
  else
    fail "$label: stdout"
  fi
  if diff -u <(printf '%s' "$stderr") "$sandbox/stderr"; then
    pass "$label: stderr"
  else
    fail "$label: stderr"
  fi
}

run_locale_regional_exact_test() {
  local sandbox raw diagnostic
  sandbox="$(new_test_tmpdir)"
  diagnostic="❌ Arquivo de configuração não encontrado: $sandbox/missing.yaml"
  for raw in pt-BR pt_BR PT-bR pT_bR.UTF-8@variant; do
    assert_locale_result "$sandbox" 0 $'idioma: pt-br\norigem: SKELEPRESS_LANG\n' '' \
      "regional CLI lookup for $raw" env SKELEPRESS_LANG="$raw" "$CLI" locale show
    assert_locale_result "$sandbox" 1 "$diagnostic"$'\n' '' \
      "regional Python lookup for $raw" env SKELEPRESS_LANG="$raw" "$REAL_PYTHON3" \
      "$ROOT_DIR/scripts/runtime/validate-config.py" "$sandbox/missing.yaml" \
      "$ROOT_DIR/schemas/skelepress-config.schema.json"
  done

  diagnostic="❌ Ficheiro de configuração não encontrado: $sandbox/missing.yaml"
  for raw in pt-PT pt_PT PT-pT pT_pT.UTF-8@variant; do
    assert_locale_result "$sandbox" 0 $'idioma: pt-pt\norigem: SKELEPRESS_LANG\n' '' \
      "regional CLI lookup for $raw" env SKELEPRESS_LANG="$raw" "$CLI" locale show
    assert_locale_result "$sandbox" 1 "$diagnostic"$'\n' '' \
      "regional Python lookup for $raw" env SKELEPRESS_LANG="$raw" "$REAL_PYTHON3" \
      "$ROOT_DIR/scripts/runtime/validate-config.py" "$sandbox/missing.yaml" \
      "$ROOT_DIR/schemas/skelepress-config.schema.json"
    assert_locale_result "$sandbox" 1 '' "❌ Ficheiro não encontrado: $sandbox/missing.md"$'\n' \
      "European Portuguese CLI file diagnostic for $raw" env SKELEPRESS_LANG="$raw" "$CLI" draft "$sandbox/missing.md"
  done

  local -a isolated=(env HOME="$sandbox" XDG_CONFIG_HOME="$sandbox/config"
    SKELEPRESS_PROJECT_ENV="$sandbox/project.env")
  assert_locale_result "$sandbox" 0 "Global locale saved to: $sandbox/config/skelepress/config.env"$'\n' '' \
    "save a regional locale" "${isolated[@]}" SKELEPRESS_LANG=en "$CLI" locale set pt_BR
  assert_locale_result "$sandbox" 0 $'idioma: pt-br\norigem: global_config\n' '' \
    "load the saved regional locale" env -u SKELEPRESS_LANG "${isolated[@]}" "$CLI" locale show

  rm -rf "$sandbox"
}

run_locale_regional_fallback_test() {
  local sandbox raw base language source diagnostic
  sandbox="$(new_test_tmpdir)"
  while IFS='|' read -r raw base language source diagnostic; do
    assert_locale_result "$sandbox" 0 "$language: $base"$'\n'"$source: SKELEPRESS_LANG"$'\n' '' \
      "CLI fallback for $raw" env SKELEPRESS_LANG="$raw" "$CLI" locale show
    assert_locale_result "$sandbox" 1 "❌ $diagnostic: $sandbox/missing.yaml"$'\n' '' \
      "Python fallback for $raw" env SKELEPRESS_LANG="$raw" "$REAL_PYTHON3" \
      "$ROOT_DIR/scripts/runtime/validate-config.py" "$sandbox/missing.yaml" \
      "$ROOT_DIR/schemas/skelepress-config.schema.json"
  done <<'EOF'
pt-AO|pt|idioma|origem|Configuração não encontrada
es-AR|es|idioma|fuente|Config no encontrada
en-US|en|language|source|Config not found
xx|en|language|source|Config not found
EOF

  local -a isolated=(env HOME="$sandbox" XDG_CONFIG_HOME="$sandbox/config"
    SKELEPRESS_PROJECT_ENV="$sandbox/project.env")
  assert_locale_result "$sandbox" 0 "Global locale saved to: $sandbox/config/skelepress/config.env"$'\n' '' \
    "save the base Portuguese locale" "${isolated[@]}" SKELEPRESS_LANG=en "$CLI" locale set pt
  assert_locale_result "$sandbox" 0 $'idioma: pt\norigem: global_config\n' '' \
    "load the saved base Portuguese locale" env -u SKELEPRESS_LANG "${isolated[@]}" "$CLI" locale show
  assert_locale_result "$sandbox" 0 $'language: en\nsource: SKELEPRESS_LANG\n' '' \
    "explicit English overrides the saved locale" "${isolated[@]}" SKELEPRESS_LANG=en "$CLI" locale show

  rm -rf "$sandbox"
}

run_locale_command_tests() {
  local out
  local tmp_home original_dir="$PWD"
  out="$(mktemp)"
  tmp_home="$(mktemp -d)"
  cd "$tmp_home"

  if HOME="$tmp_home" XDG_CONFIG_HOME="$tmp_home/.config" env -u SKELEPRESS_LANG -u LC_ALL -u LANG "$CLI" locale show >"$out" 2>&1; then
    pass "locale show returns exit 0"
  else
    fail "locale show should return exit 0"
  fi
  assert_contains "$out" "language: en" "locale show uses default fallback en"
  assert_contains "$out" "source: default" "locale show reports default source"

  if HOME="$tmp_home" XDG_CONFIG_HOME="$tmp_home/.config" SKELEPRESS_LANG=es "$CLI" locale show >"$out" 2>&1; then
    pass "locale show respects SKELEPRESS_LANG"
  else
    fail "locale show should respect SKELEPRESS_LANG"
  fi
  assert_contains "$out" "(language|idioma): es" "locale show reflects Spanish locale"
  assert_contains "$out" "(source|fuente): SKELEPRESS_LANG" "locale show reports SKELEPRESS_LANG source"

  if HOME="$tmp_home" XDG_CONFIG_HOME="$tmp_home/.config" "$CLI" locale set pt >"$out" 2>&1; then
    pass "locale set pt saves global configuration"
  else
    fail "locale set pt should save global configuration"
  fi
  assert_contains "$out" "Global locale saved to: .*config\.env" "locale set reports global path"
  assert_contains "$tmp_home/.config/skelepress/config.env" "^export SKELEPRESS_LANG=pt$" "locale set writes global config"

  if HOME="$tmp_home" XDG_CONFIG_HOME="$tmp_home/.config" env -u SKELEPRESS_LANG -u LC_ALL -u LANG "$CLI" locale show >"$out" 2>&1; then
    pass "locale show uses global config"
  else
    fail "locale show should use global config"
  fi
  assert_contains "$out" "(language|idioma): pt" "locale show reflects global locale"
  assert_contains "$out" "(source|fuente|origem|orixe): global_config" "locale show reports global source"

  if HOME="$tmp_home" XDG_CONFIG_HOME="$tmp_home/.config" "$CLI" locale set --project es >"$out" 2>&1; then
    pass "locale set --project es saves project configuration"
  else
    fail "locale set --project es should return exit 0"
  fi
  assert_contains "$out" "Project locale saved to: .*\.skelepress\.env" "locale set --project reports file"
  assert_contains "$tmp_home/.skelepress.env" "^export SKELEPRESS_LANG=es$" "locale set --project writes export to file"

  if HOME="$tmp_home" XDG_CONFIG_HOME="$tmp_home/.config" env -u SKELEPRESS_LANG -u LC_ALL -u LANG "$CLI" locale show >"$out" 2>&1; then
    pass "locale show prioritizes project config"
  else
    fail "locale show should prioritize project config"
  fi
  assert_contains "$out" "(language|idioma): es" "locale show reflects project locale"
  assert_contains "$out" "(source|fuente|origem|orixe): project_config" "locale show reports project source"

  set +e
  # fr became a supported locale: the rejection case needs a code no catalog
  # ships, and one that stays outside the document.language enum too.
  HOME="$tmp_home" XDG_CONFIG_HOME="$tmp_home/.config" "$CLI" locale set xx >"$out" 2>&1
  local code=$?
  set -e
  assert_exit_code "1" "$code" "locale set fails with unsupported locale"
  assert_contains "$out" "Unsupported locale" "locale set reports unsupported locale"

  cd "$original_dir"
  rm -f "$out"
  rm -rf "$tmp_home"
}

run_locale_missing_target_message_test() {
  local out code
  out="$(mktemp)"
  set +e
  SKELEPRESS_LANG=en "$CLI" locale set >"$out" 2>&1
  code=$?
  set -e
  assert_exit_code "1" "$code" "locale set without target fails"
  assert_contains "$out" "--project" "locale set error names the real --project option"
  assert_not_contains "$out" "--team" "locale set error does not mention the removed --team option"
  rm -f "$out"
}

run_locale_project_file_location_test() {
  local sandbox out
  sandbox="$(mktemp -d)"
  out="$(mktemp)"

  ( cd "$sandbox" && SKELEPRESS_LANG=en "$CLI" locale set --project es >"$out" 2>&1 ) || true
  assert_file_exists "${sandbox}/.skelepress.env" "locale set --project writes into the current directory"
  assert_file_absent "${ROOT_DIR}/.skelepress.env" "locale set --project leaves the toolkit installation untouched"

  ( cd "$sandbox" && env -u SKELEPRESS_LANG "$CLI" locale show >"$out" 2>&1 ) || true
  assert_contains "$out" "project_config" "locale show reads the project file from the working directory"

  # The lookup walks up, so a subdirectory of the consumer still finds it.
  mkdir -p "${sandbox}/docs/infra"
  ( cd "${sandbox}/docs/infra" && env -u SKELEPRESS_LANG "$CLI" locale show >"$out" 2>&1 ) || true
  assert_contains "$out" "project_config" "locale show finds the project file from a subdirectory"

  # An existing file is replaced, not appended to or ignored.
  printf 'export SKELEPRESS_LANG=gl\n' >"${sandbox}/.skelepress.env"
  ( cd "$sandbox" && SKELEPRESS_LANG=en "$CLI" locale set --project es >"$out" 2>&1 ) || true
  assert_contains "${sandbox}/.skelepress.env" "^export SKELEPRESS_LANG=es$" "locale set --project replaces an existing file"

  rm -rf "$sandbox"
  rm -f "$out"
}
