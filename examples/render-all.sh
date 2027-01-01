#!/usr/bin/env bash
set -euo pipefail

# Render every config-driven example from wherever this script is invoked.
cd "$(dirname "$0")"

SKELEPRESS_BIN="${SKELEPRESS_BIN:-../bin/skelepress}"
# FORMATS narrows what every example renders, for an environment that carries one
# toolchain and not the other: the EPUB acceptance job has no LaTeX. It derives a
# temporary configuration from the example's own one, in the same directory so
# every relative path keeps resolving, and deletes it on exit: same contract, no
# second configuration to drift from. Unset, each example renders what it declares.
FORMATS="${FORMATS:-}"

if [[ ! -x "$SKELEPRESS_BIN" ]]; then
  echo "❌ skelepress not executable at ${SKELEPRESS_BIN}" >&2
  exit 1
fi

derived_configs=()
cleanup() {
  if (( ${#derived_configs[@]} > 0 )); then
    rm -f "${derived_configs[@]}"
  fi
}
trap cleanup EXIT

render_example() {
  local config="$1"
  if [[ -z "$FORMATS" ]]; then
    "$SKELEPRESS_BIN" render -c "$config"
    return
  fi

  local derived
  derived="$(dirname "$config")/.formats-override.config.yaml"
  sed -E "s/^([[:space:]]*formats:)[[:space:]]*\[[^]]*\]/\1 [${FORMATS}]/" "$config" >"$derived"
  # A configuration whose formats are not an inline list is not something this
  # runner can narrow safely, so say so instead of rendering the wrong thing.
  if ! grep -qE "^[[:space:]]*formats: \[${FORMATS}\]" "$derived"; then
    echo "❌ FORMATS=${FORMATS}: could not narrow the formats of ${config}" >&2
    exit 1
  fi
  derived_configs+=("$derived")
  "$SKELEPRESS_BIN" render -c "$derived"
}

render_example ohmyfake/skelepress.config.yaml
render_example no-titlepage/skelepress.config.yaml
render_example manual/skelepress.config.yaml
render_example documentation/skelepress.config.yaml
