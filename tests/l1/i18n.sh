#!/bin/bash
# i18n area tests. Sourced by tests/run.sh (not run standalone).

run_i18n_brazilian_messages_test() {
  local sandbox help
  sandbox="$(new_test_tmpdir)"
  help="$(printf '%s\n' \
    'Instalação de dependências — Skelepress' \
    '' \
    'Uso:' \
    '  scripts/delivery/bootstrap.sh [--dry-run] [--no-install] [--skip-link] [--yes] [--ci]' \
    '' \
    'Opções:' \
    '  --dry-run    Mostra os comandos sem executá-los' \
    '  --no-install Só verifica as dependências, sem instalá-las' \
    '  --skip-link  Não cria o link simbólico em ~/.local/bin/skelepress' \
    '  --yes        Modo não interativo (confirma a instalação automaticamente)' \
    '  --ci         Atalho para CI: equivalente a --yes --skip-link')"

  assert_locale_result "$sandbox" 0 "$help"$'\n' '' "Brazilian Portuguese bootstrap help" \
    env SKELEPRESS_LANG=pt-BR bash "$ROOT_DIR/scripts/delivery/bootstrap.sh" --help
  assert_locale_result "$sandbox" 1 '' "❌ Arquivo não encontrado: $sandbox/missing.md"$'\n' \
    "Brazilian Portuguese CLI file diagnostic" env SKELEPRESS_LANG=pt-BR "$CLI" draft "$sandbox/missing.md"

  rm -rf "$sandbox"
}

run_i18n_catalog_error_path_test() {
  local tmp out code=0
  tmp="$(mktemp -d)"
  out="$(mktemp)"
  cp -R "${ROOT_DIR}/i18n" "${tmp}/i18n"

  # An empty key is invalid. Reporting it must not fail first: the message uses a
  # {key} placeholder, and a runtime that names its first parameter `key` raises
  # "got multiple values" exactly while trying to explain the problem.
  "${REAL_PYTHON3}" - "${tmp}/i18n/locales/es.json" <<'PY'
import json
import sys

path = sys.argv[1]
data = json.load(open(path, encoding="utf-8"))
data[""] = data.pop(next(iter(data)))
json.dump(data, open(path, "w", encoding="utf-8"))
PY

  "${REAL_PYTHON3}" "${ROOT_DIR}/scripts/dev/check-i18n.py" "$tmp" >"$out" 2>&1 || code=$?
  assert_exit_code "1" "$code" "the i18n check fails on an invalid catalog key"
  assert_contains "$out" "invalid key" "the failure names the invalid key"
  assert_not_contains "$out" "Traceback" "the failure reports the problem instead of crashing"

  rm -rf "$tmp"
  rm -f "$out"
}

run_i18n_catalog_copy_test() {
  local sandbox code=0
  sandbox="$(new_test_tmpdir)"

  SKELEPRESS_LANG=fr "$CLI" --help >"$sandbox/stdout" 2>"$sandbox/stderr" || code=$?
  assert_exit_code 0 "$code" "French help exits successfully"
  if [[ ! -s "$sandbox/stderr" ]]; then
    pass "French help leaves stderr empty"
  else
    fail "French help unexpectedly writes to stderr"
  fi
  if grep -Fqx '  - draft synthétise une configuration minimale (skeledraft-AAAAMMJJ-HHMMSS-NNNN.pdf par défaut ; -t titre, -o sortie) et exécute le pipeline de rendu standard.' "$sandbox/stdout"; then
    pass "French help documents the full draft date in year, month and day order"
  else
    fail "French help should document skeledraft-AAAAMMJJ-HHMMSS-NNNN.pdf"
  fi

  # Check the raw catalogs: the JSON loader otherwise overwrites repeated keys,
  # and argparse normalizes the spacing in book --help.
  if "${REAL_PYTHON3}" - "$ROOT_DIR/i18n/locales" <<'PY'
from collections import Counter
import json
from pathlib import Path
import sys

duplicates = []
for path in sorted(Path(sys.argv[1]).glob("*.json")):
    with path.open(encoding="utf-8") as file:
        pairs = json.load(file, object_pairs_hook=list)
    duplicates.extend(f"{path.name}: {key}" for key, count in
                      Counter(key for key, _value in pairs).items() if count > 1)
sys.exit("\n".join(duplicates) if duplicates else 0)
PY
  then
    pass "locale catalogs define each message key once"
  else
    fail "locale catalogs must not repeat message keys"
  fi
  if "${REAL_PYTHON3}" - "$ROOT_DIR/i18n/locales/sv.json" <<'PY'
import json
import sys

with open(sys.argv[1], encoding="utf-8") as file:
    text = json.load(file)["book.help.out"]
sys.exit(0 if text and text == text.lstrip() else "book.help.out starts with whitespace")
PY
  then
    pass "Swedish book output help starts without whitespace"
  else
    fail "Swedish book output help must not start with whitespace"
  fi

  rm -rf "$sandbox"
}

run_i18n_catalog_consistency_test() {
  local out
  out="$(mktemp)"

  if "${REAL_PYTHON3}" "${ROOT_DIR}/scripts/dev/check-i18n.py" "${ROOT_DIR}" >"$out" 2>&1; then
    pass "i18n check validates catalogs and placeholders"
  else
    fail "i18n check should validate catalogs"
  fi
  assert_contains "$out" "i18n OK" "i18n check reports OK status"

  rm -f "$out"
}

run_unknown_command_test() {
  local out
  out="$(mktemp)"
  set +e
  SKELEPRESS_LANG=en "$CLI" unknown-command >"$out" 2>&1
  local code=$?
  set -e
  assert_exit_code "1" "$code" "unknown command returns exit 1"
  assert_contains "$out" "Unknown command" "unknown command shows error"
  rm -f "$out"
}

run_i18n_default_fallback_english_test() {
  local out
  local tmp_home
  local project_env
  local project_env_backup
  out="$(mktemp)"
  tmp_home="$(mktemp -d)"
  project_env="${ROOT_DIR}/.skelepress.env"
  project_env_backup=""

  if [[ -f "$project_env" ]]; then
    project_env_backup="$(mktemp)"
    cp "$project_env" "$project_env_backup"
    rm -f "$project_env"
  fi

  set +e
  HOME="$tmp_home" XDG_CONFIG_HOME="$tmp_home/.config" env -u SKELEPRESS_LANG -u LC_ALL -u LANG "$CLI" unknown-command >"$out" 2>&1
  local code=$?
  set -e

  if [[ -n "$project_env_backup" ]]; then
    cp "$project_env_backup" "$project_env"
    rm -f "$project_env_backup"
  fi

  assert_exit_code "1" "$code" "default fallback keeps exit 1"
  assert_contains "$out" "Unknown command" "default fallback uses English"
  rm -rf "$tmp_home"
  rm -f "$out"
}

run_i18n_force_english_unknown_command_test() {
  local out
  out="$(mktemp)"
  set +e
  SKELEPRESS_LANG=en "$CLI" unknown-command >"$out" 2>&1
  local code=$?
  set -e
  assert_exit_code "1" "$code" "unknown command keeps exit 1 in English"
  assert_contains "$out" "Unknown command" "unknown command translates to English"
  assert_contains "$out" "Usage:" "help uses English title"
  rm -f "$out"
}

run_shared_i18n_runtime_test() {
  if [[ ! -f "${ROOT_DIR}/scripts/runtime/i18n.sh" ]]; then
    fail "scripts/runtime/i18n.sh must exist: it is the single shell i18n runtime"
    return 0
  fi
  pass "scripts/runtime/i18n.sh exists"

  local entry
  for entry in bin/skelepress scripts/delivery/bootstrap.sh; do
    if grep -q 'scripts/runtime/i18n.sh' "${ROOT_DIR}/${entry}"; then
      pass "${entry} sources the shared i18n runtime"
    else
      fail "${entry} must source scripts/runtime/i18n.sh instead of duplicating locale logic"
    fi
    if grep -qE '^resolve_lang\(\) \{|^list_supported_locales\(\) \{' "${ROOT_DIR}/${entry}"; then
      fail "${entry} still defines its own locale resolution"
    else
      pass "${entry} has no local locale resolution"
    fi
  done

  local out
  out="$(mktemp)"
  if SKELEPRESS_LANG=es bash "${ROOT_DIR}/scripts/delivery/bootstrap.sh" --help >"$out" 2>&1; then
    pass "bootstrap --help runs with the shared runtime"
  else
    fail "bootstrap --help should run with the shared runtime"
  fi
  assert_contains "$out" "Bootstrap de instalación" "bootstrap inherits the project language"
  rm -f "$out"
}
