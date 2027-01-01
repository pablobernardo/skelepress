#!/bin/bash
# CI dependency declarations; real package installation/rendering runs in L2/L3.

run_ci_security_thresholds_test() {
  if python3 "${ROOT_DIR}/tests/l1/security_thresholds.py"; then
    pass "security thresholds recognize only reviewed Semgrep warnings and preserve Gitleaks"
  else
    fail "security threshold regressions"
  fi
}

run_ci_render_dependencies_test() {
  local rule
  for rule in fonts svg existing template browser; do
    if python3 - "${ROOT_DIR}/.github/workflows/ci.yml" "$rule" <<'PY'
import re
import shlex
import sys
from pathlib import Path

workflow = Path(sys.argv[1]).read_text().replace("\\\n", " ")
previous = {
    "l2-render-integration": {"pandoc", "texlive-latex-base"},
    "l3-render-full": {"pandoc", "texlive-latex-base", "texlive-xetex", "nodejs", "npm"},
}
for job, old_packages in previous.items():
    block = re.search(r"^  " + job + r":\n(.*?)(?=^  [\w-]+:|\Z)", workflow, re.M | re.S)
    assert block, f"Missing integration job: {job}"
    commands = re.findall(r"^\s+sudo apt-get install -y (.+)$", block[1], re.M)
    packages = {package for command in commands for package in shlex.split(command)}
    rule = sys.argv[2]
    if rule == "browser":
        if job == "l3-render-full":
            assert "chromium-browser" not in packages, "Do not install Snap Chromium in L3"
            assert 'chrome_path="$(command -v google-chrome)"' in block[1]
            assert 'test -x "$chrome_path"' in block[1]
            assert 'test -r "$(npm root -g)/@mermaid-js/mermaid-cli/dist/index.html"' in block[1]
            assert 'PUPPETEER_EXECUTABLE_PATH="$chrome_path" bash tests/l3-local.sh' in block[1]
            assert "@mermaid-js/mermaid-cli@10.9.1" in block[1]
            assert "--no-sandbox" not in block[1]
        continue
    required = {
        "fonts": {"texlive-fonts-recommended"}, "svg": {"librsvg2-bin"},
        "existing": old_packages, "template": {"texlive-latex-extra"},
    }[rule]
    assert required <= packages, f"{job}: missing {sorted(required - packages)}"
    if rule == "template":
        assert "kpsewhich" in block[1] and "templates/default.tex" in block[1]
PY
    then
      pass "CI render dependencies: ${rule} in both L2 and L3"
    else
      fail "CI render dependencies: ${rule} in both L2 and L3"
    fi
  done
}

run_ci_full_gate_test() {
  if python3 - "${ROOT_DIR}/.github/workflows/ci.yml" <<'PY'
import re
import sys
from pathlib import Path

workflow = Path(sys.argv[1]).read_text()
inputs, jobs = workflow.split("jobs:\n", 1)
for name in ("run_full_gate_macos", "run_native_pdf"):
    flag = re.search(rf"^      {name}:\n(.*?)(?=^      [\w-]+:|\Z)", inputs, re.M | re.S)
    assert flag and "        default: false\n" in flag[1] and "        type: boolean\n" in flag[1], name
job = re.search(r"^  full-gate-macos:\n(.*?)(?=^  [\w-]+:|\Z)", jobs, re.M | re.S)
assert job, "Missing disposable full-gate job"
block = job[1]
header, checkout, pandoc, legacy, go, native = re.split(r"^      - name: ", block, flags=re.M)
assert re.search(r"^    if: >-\n      \$\{\{ github.event_name == 'workflow_dispatch' &&\n"
                 r"          \(inputs.run_full_gate_macos \|\| inputs.run_native_pdf\) \}\}$", header, re.M)
assert "    runs-on: macos-15\n" in header and "    timeout-minutes: 20\n" in header
assert "\npermissions:\n  contents: read\n" in inputs and "permissions:" not in header
assert checkout.startswith("Checkout\n        uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1")
assert "\n          persist-credentials: false\n" in checkout and "\n        if:" not in checkout
assert "\n          HOMEBREW_NO_AUTO_UPDATE=1 brew install pandoc\n" in pandoc and "\n        if:" not in pandoc
for step, name in ((legacy, "run_full_gate_macos"), (go, "run_native_pdf"), (native, "run_native_pdf")):
    assert step.splitlines()[1] == f"        if: inputs.{name}", name
assert "actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5" in go and "cache: false" in go
clean = 'test -z "$(git status --porcelain || echo failed)"'
for step, gate, scope, extra in (
    (legacy, "make gate", "gate", {"NODE_COMPILE_CACHE": "node"}),
    (native, "make gate-native || gate_status=$?", "native",
     {"GOCACHE": "go-build", "GOMODCACHE": "go-mod"}),
):
    pre, post = step.split(f"\n          {gate}\n")
    for side in (pre, post):
        assert '\n          test "$(git rev-parse HEAD)" = "$GITHUB_SHA"\n' in "\n" + side, gate
        assert f"\n          {clean}\n" in "\n" + side, gate
    assert post.index(clean) < post.index('exit "$gate_status"'), gate
    assert "git rev-parse HEAD 'HEAD^{tree}'" in pre, gate
    assert f'scratch="$(mktemp -d "${{RUNNER_TEMP%/}}/skelepress-{scope}.XXXXXXXX")"' in pre, gate
    for name, child in {"HOME": "home", "TMPDIR": "tmp", "XDG_CACHE_HOME": "cache", **extra}.items():
        assert f'\n          export {name}="${{scratch}}/{child}"\n' in pre, (gate, name)
assert 'git -C "$TMPDIR" rev-parse --show-toplevel' in legacy
assert 'test "$discovery" -eq 128' in legacy
for required in ("command -v pandoc", "pandoc --version"):
    assert legacy.index(required) < legacy.index("\n          make gate\n"), required
assert not re.search(r"\b(?:sudo|doas|su|pkexec|osascript|docker|installer|basictex)\b|bootstrap\.sh|/Library/TeX", block, re.I)
assert re.findall(r"\bbrew[ \t]+([^\n]+)", block) == ["install pandoc", "install poppler"]
native = native.split("\n          make gate-native", 1)[0]
assert '\n          test "$(uname -m)" = arm64\n' in native
assert '\n          test "$(go env GOVERSION)" = go1.27.4\n' in native
assert 'texbin="${scratch}/TinyTeX/bin/universal-darwin"' in native
assert 'export PATH="$texbin:$PATH"' in native
assert re.findall(r'^          (.*\btlmgr\b.*)$', native, re.M) == [
    '"$texbin/tlmgr" update --self', '"$texbin/tlmgr" install fvextra truncate newunicodechar',
]
for tool in ("xelatex", "xdvipdfmx"):
    assert f'test "$(command -v {tool})" = "$texbin/{tool}"' in native
assert "c6b2be2473875aca88d46377b02747ec894e74622179c47c5211841be5be6e73" in native
assert native.index("TinyTeX-darwin-v2026.12.04.tar.xz") < native.index("shasum -a 256 -c -") < native.index("tar -x")
PY
  then
    pass "manual full gate uses a disposable Git-backed macOS VM without changing defaults"
  else
    fail "manual full gate must preserve native allocation inside a disposable Git-backed macOS VM"
  fi
}

run_ci_candidate_acceptance_test() {
  if python3 - "${ROOT_DIR}/.github/workflows/ci.yml" <<'PY'
import re
import sys
from pathlib import Path
workflow = Path(sys.argv[1]).read_text()
flag = re.search(r"^      run_release_acceptance:\n(.*?)(?=^      [\w-]+:|\Z)", workflow, re.M | re.S)
assert flag and "default: false" in flag[1] and "type: boolean" in flag[1]
job = re.search(r"^  l3-render-full:\n(.*?)(?=^  [\w-]+:|\Z)", workflow, re.M | re.S)[1]
assert "inputs.run_release_acceptance == true" in job
assert "python3 scripts/dev/check-release-candidate.py --out" in job
assert "actions/upload-artifact@cf430e030ddbb5b0abf93d22962f4752f3646cd9" in job
assert "if-no-files-found: error" in job
assert "fonts-freefont-ttf" in job and "poppler-utils" in job
PY
  then
    pass "optional candidate acceptance provisions and retains release evidence"
  else
    fail "candidate acceptance must be opt-in with required dependencies and evidence"
  fi
  if python3 - "${ROOT_DIR}/.github/workflows/ci.yml" <<'PY'
import re
import shutil
import subprocess
import sys
import tempfile
import textwrap
from pathlib import Path

workflow = Path(sys.argv[1]).read_text()
step = re.search(r"^      - name: Accept committed release candidate\n.*?"
                 r"^        run: \|\n(.*?)(?=^      - name:|\Z)", workflow, re.M | re.S)
assert step, "Missing release acceptance step"
bash = shutil.which("bash")
assert bash
with tempfile.TemporaryDirectory(prefix="skelepress-ci-chrome-") as scratch:
    root = Path(scratch)
    chrome = root / "google-chrome"
    trace = root / "trace"
    for tool, body in {
        "google-chrome": "exit 0\n",
        "sudo": "exit 0\n",
        "make": 'test "${PUPPETEER_EXECUTABLE_PATH:-}" = "$CHROME" || exit 81\n'
                'printf "make %s\\n" "$*" >>"$TRACE"\n',
        "python3": 'test "${PUPPETEER_EXECUTABLE_PATH:-}" = "$CHROME" || exit 82\n'
                   'printf "python3 %s\\n" "$*" >>"$TRACE"\n',
    }.items():
        executable = root / tool
        executable.write_text("#!/bin/sh\n" + body)
        executable.chmod(0o755)
    result = subprocess.run([bash, "-eo", "pipefail", "-c", textwrap.dedent(step[1])],
                            cwd=root, capture_output=True, text=True, timeout=5,
                            env={"PATH": str(root), "RUNNER_TEMP": str(root),
                                 "CHROME": str(chrome), "TRACE": str(trace)})
    assert (result.returncode, result.stdout, result.stderr) == (0, "", ""), result
    assert trace.read_text() == ("make gate\npython3 scripts/dev/check-release-candidate.py --out "
                                 f"{root}/skelepress-candidate-evidence\n")
PY
  then
    pass "release acceptance gives both the gate and candidate checker hosted Chrome"
  else
    fail "release acceptance must give hosted Chrome to both commands"
  fi
  if python3 - "${ROOT_DIR}/scripts/dev/check-release-candidate.py" <<'PY'
import os
import subprocess
import sys
import tempfile
from pathlib import Path
script = sys.argv[1]
help_result = subprocess.run([sys.executable, script, "--help"], capture_output=True, text=True, timeout=10)
assert help_result.returncode == 0 and "--out" in help_result.stdout and not help_result.stderr
env = os.environ.copy()
env.pop("GITHUB_ACTIONS", None)
env.pop("RUNNER_ENVIRONMENT", None)
with tempfile.TemporaryDirectory(prefix="skelepress-candidate-guard-") as scratch:
    result = subprocess.run([sys.executable, script, "--out", scratch + "/output"],
                            env=env, capture_output=True, text=True, timeout=10)
    assert (result.returncode, result.stdout, result.stderr) == (
        1, "", "Run release acceptance only in a disposable GitHub-hosted VM.\n")
    assert not list(Path(scratch).iterdir()), "Rejected acceptance populated output"
PY
  then
    pass "candidate acceptance exposes help and rejects non-VM execution without writes"
  else
    fail "candidate acceptance must fail closed outside the disposable VM"
  fi
}
