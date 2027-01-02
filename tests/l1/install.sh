#!/bin/bash
# Install area tests. Sourced by tests/run.sh (not run standalone).

run_checkout_install_retired_test() {
  local result message output
  if ! output=$("$REAL_PYTHON3" - "$ROOT_DIR" <<'PY'
import os
from pathlib import Path
import shutil
import stat
import subprocess
import sys
import tempfile

root = Path(sys.argv[1])
version = (root / "VERSION").read_text().strip()
installer = Path("scripts/delivery/install-local.sh")
bootstrap = Path("scripts/delivery/bootstrap.sh")

with tempfile.TemporaryDirectory(prefix="skelepress-retired-install-") as directory:
    work = Path(directory)
    checkout, control, home, tmp = (work / name for name in ("checkout", "control", "home", "tmp"))
    for path in (checkout / installer.parent, control, home, tmp):
        path.mkdir(parents=True)
    shutil.copy2(root / "Makefile", checkout)
    # Copy only the former entry points. No VERSION or payload is available in
    # the test checkout, so even the pre-retirement commands cannot install.
    if os.path.lexists(root / installer):
        shutil.copy2(root / installer, checkout / installer, follow_symlinks=False)
    if os.path.lexists(root / bootstrap):
        (checkout / bootstrap).write_text("printf 'unexpected bootstrap execution\\n' >&2\nexit 97\n")

    managed, launchers = work / "managed", work / "bin"
    launchers.mkdir()
    for base in (managed, home / ".local/share/skelepress", home / ".local/share/pandoc-pdf"):
        for tag in (f"v{version}", f"v{version}-dev", "v0.0.0"):
            binary = base / "versions" / tag / "bin/skelepress"
            binary.parent.mkdir(parents=True)
            binary.write_text(f"preserve {tag}\n")
            binary.chmod(0o751)
        (base / "current").symlink_to(f"versions/v{version}")
    (launchers / "skelepress").symlink_to(managed / "current/bin/skelepress")
    (launchers / "skelepress-dev").symlink_to(managed / f"versions/v{version}-dev/bin/skelepress")
    env = dict(PATH=os.defpath, LC_ALL="C", HOME=str(home), TMPDIR=str(tmp),
               SKELEPRESS_REPO_ROOT=str(checkout), SKELEPRESS_INSTALL_HOME=str(managed),
               SKELEPRESS_INSTALL_DIR=str(launchers), SKELEPRESS_UPDATE_HOME=str(managed))

    def snapshot():
        entries = {}
        for path in work.rglob("*"):
            info = path.lstat()
            data = (os.readlink(path) if path.is_symlink() else
                    path.read_bytes() if stat.S_ISREG(info.st_mode) else None)
            entries[path.relative_to(work)] = (info.st_mode, info.st_ino, info.st_ctime_ns, data)
        return entries

    def invoke(args, cwd):
        result = subprocess.run(args, cwd=cwd, env=env, capture_output=True, text=True)
        return result.returncode, result.stdout, result.stderr

    def reject(args, code=None, scenario="",
               diagnostic="Local checkout installation is unavailable on the 4.x development branch"):
        before = snapshot()
        observed = invoke(args, checkout)
        unchanged = snapshot() == before
        message = " ".join(map(str, args))
        if scenario:
            message += f" ({scenario})"
            # Make may add its own messages to either stream.
            rejected = observed[0] > 0 and diagnostic in observed[2].splitlines()
        else:
            # Compare with this host's missing-file diagnostic.
            stderr_ok = invoke(args, control) == (code, "", observed[2])
            rejected = observed[:2] == (code, "") and stderr_ok
        ok = rejected and unchanged
        if not ok:
            display = repr(observed).replace(str(work), "<sandbox>")
            message += f": got {display}; fixture unchanged={unchanged}"
        print(f"{0 if ok else 1}\t{message}")

    if (checkout / installer).is_symlink():
        sys.exit("checkout installer must not be a symlink")
    for target in ("install-local", "install-local-dev"):
        command = ["make", target]
        reject(command, scenario="clean checkout")
        collision = checkout / target
        collision.write_text("#!/bin/sh\nexit 0\n")
        collision.chmod(0o751)
        reject(command, scenario="existing executable")
        helper = collision.with_suffix(".sh")
        collision.rename(helper)
        reject(command, scenario="only .sh helper")
        helper.unlink()
        collision.unlink(missing_ok=True)
    for args in ([], ["dev"]):
        reject(["/bin/bash", installer, *args], 127)

    refusal = "Automatic dependency setup is unavailable on the 4.x development branch"
    reject(["make"], scenario="default target", diagnostic=refusal)
    for target in ("bootstrap", "bootstrap-dry", "bootstrap-yes", "bootstrap-ci"):
        command = ["make", target]
        reject(command, scenario="clean checkout", diagnostic=refusal)
        collision = checkout / target
        collision.mkdir()
        reject(command, scenario="existing directory", diagnostic=refusal)
        collision.rmdir()
        collision.write_text("#!/bin/sh\nexit 0\n")
        collision.chmod(0o751)
        reject(command, scenario="existing executable", diagnostic=refusal)
        helper = collision.with_suffix(".sh")
        collision.rename(helper)
        reject(command, scenario="only .sh helper", diagnostic=refusal)
        helper.unlink()
    reject(["/bin/bash", bootstrap], 127)
PY
); then
    fail "checkout install rejection fixture failed"
    return 1
  fi
  while IFS=$'\t' read -r result message; do
    if [[ "$result" == "0" ]]; then pass "$message"; else fail "$message"; fi
  done <<< "$output"
}
