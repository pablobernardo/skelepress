"""Offline characterization, not a safety gate: some expected outcomes are unsafe."""
import hashlib
import json
import os
import platform
import re
import shutil
import subprocess
import sys
import tarfile
import tempfile
from pathlib import Path

API = "https://api.github.com/repos/pablobernardo/skelepress/releases"
OS = platform.system().lower()
ARCH = {"x86_64": "amd64", "aarch64": "arm64"}.get(platform.machine(), platform.machine())
ASSET = f"skelepress_{OS}_{ARCH}.tar.gz"
STABLE = "v3.12.1"  # Synthetic patch above both client versions.
NEXT = "v4.0.0"
RC = NEXT + "-rc.1"

# The clients ask for one object, never a sorted list. Model the server's
# decision explicitly, including deliberately incorrect /latest responses.
CURL = r"""#!/bin/bash
set -eu
out=
status=false
while (( $# )); do
    case "$1" in
        -o) out=$2; shift ;;
        -w) status=true; shift ;;
        -fsSL|-sS) ;;
        *) url=$1 ;;
    esac
    shift
done
printf '%s\n' "$url" >> requests
case "$url" in
    "$api/latest") file=latest ;;
    "$api/tags/"*) file="tags/${url##*/}" ;;
    https://assets.invalid/*) cp "assets/${url##*/}" "$out"; exit ;;
    *) exit 98 ;;
esac
if [[ -f "$file" ]]; then
    cat "$file"
    if $status; then printf '\n200'; fi
elif $status; then
    printf '{}\n404'
else
    echo 'curl: (22) HTTP 404' >&2
    exit 22
fi
"""


def executable(path, body):
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(body)
    path.chmod(0o755)


def release(root, tag, date, case):
    archive = root / "assets" / (tag + ".tar.gz")
    binary = root / "stub"
    version = NEXT if case == "substitution" else tag
    executable(binary, f'#!/bin/sh\necho {version} >> "$HOME/executions"\necho skelepress {version[1:]}\n')
    with tarfile.open(archive, "w:gz") as tar:
        tar.add(binary, "bin/skelepress-next" if case == "layout" else "bin/skelepress")
    digest = hashlib.sha256(archive.read_bytes()).hexdigest()
    checksum = root / "assets" / (tag + ".txt")
    checksum.write_text(f"{digest}  {ASSET}\n")

    def asset(name, file):
        return {"name": name, "browser_download_url": "https://assets.invalid/" + file.name}

    assets = [asset(ASSET if case != "platform" else "other.tar.gz", archive),
              asset("checksums.txt", checksum)]
    if case == "missing":
        assets.pop()
    return json.dumps({"tag_name": tag, "published_at": date,
                       "prerelease": case == "prerelease", "draft": case == "draft",
                       "assets": assets})


def probe(root, source, case, tag, action, expected, pin=None):
    for directory in ("tags", "assets", "tmp", "managed/versions", "bin"):
        (root / directory).mkdir(parents=True)
    executable(root / "bin/curl", CURL)
    old, new = "2026-01-01T00:00:00Z", "2026-02-01T00:00:00Z"
    if case == "stable-newer":
        old, new = new, old
    if case == "tie":
        old = new
    for name in dict.fromkeys([STABLE, NEXT, tag]):
        if case in ("stable", "withdrawn", "withdrawn-pin") and name == NEXT:
            continue
        data = release(root, name, old if name == STABLE else new, case)
        (root / "tags" / name).write_text(data)
    if case != "404":
        latest = (root / "tags" / (STABLE if pin else tag)).read_text()
        (root / "latest").write_text("{}" if case == "incomplete" else latest)
    if case == "mismatch":
        (root / "tags" / STABLE).write_text((root / "tags" / NEXT).read_text())

    home = root / "managed"
    current = home / "current"
    launcher = root / "bin/skelepress"
    previous = home / "versions" / ("v" + (source / "VERSION").read_text().strip())
    if action == "install":
        command = ["bash", source / "scripts/delivery/install.sh"]
    else:
        # Seed the released layout with only the files needed by update.
        for name in ("bin/skelepress", "scripts/runtime/i18n.sh", "i18n/locales/en.json", "VERSION"):
            dest = previous / name
            dest.parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(source / name, dest)
        current.symlink_to(previous)
        launcher.symlink_to(current / "bin/skelepress")
        command = [launcher, "update", "--check" if action == "check" else "--yes"]
        if pin:
            command.extend(["--to", pin])

    env = {"HOME": str(root), "TMPDIR": str(root / "tmp"), "api": API,
           "PATH": f"{root}/bin:{Path(sys.executable).parent}:/usr/bin:/bin",
           "SKELEPRESS_LANG": "en", "SKELEPRESS_INSTALL_HOME": str(home),
           "SKELEPRESS_INSTALL_DIR": str(root / "bin")}
    result = subprocess.run(command, cwd=root, env=env, stdin=subprocess.DEVNULL,
                            capture_output=True, text=True)
    requests = (root / "requests").read_text().splitlines()
    ran = root / "executions"
    executed = ran.read_text().splitlines() if ran.exists() else []
    evidence = (case, action, pin, result.returncode, result.stdout, result.stderr, requests, executed)
    success = expected in ("activate", "available", "newer")
    assert result.returncode == (0 if success else 22 if case == "404" and action == "install" else 1), evidence
    assert bool(result.stderr) == (not success and (action == "install" or case in ("404", "withdrawn-pin"))), evidence
    assert result.stdout or result.stderr, evidence
    routes = [] if pin else [API + "/latest"]
    if action == "update" and case not in ("404", "incomplete"):
        routes.append(API + "/tags/" + tag)
    payload = NEXT if case == "mismatch" else tag
    if action != "check" and expected in ("activate", "rollback", "bad-layout"):
        routes.extend("https://assets.invalid/" + payload + ext for ext in (".tar.gz", ".txt"))
    assert requests == routes, evidence
    if action == "check" and success:
        assert tag[1:] in result.stdout, evidence
        assert ("Update available" if expected == "available" else "newer") in result.stdout, evidence
    if case == "substitution":
        payload = NEXT
    should_run = action == "update" and expected in ("activate", "rollback")
    assert executed == ([payload] if should_run else []), evidence
    if expected == "activate":
        assert current.readlink() == home / "versions" / tag, evidence
        assert launcher.resolve(strict=True) == current.resolve() / "bin/skelepress", evidence
        assert f"echo {payload} >>" in launcher.read_text(), evidence
    elif action == "install":
        assert not os.path.lexists(current) and not os.path.lexists(launcher), evidence
    else:
        assert current.readlink() == previous and launcher.readlink() == current / "bin/skelepress", evidence
        assert launcher.read_bytes() == (source / "bin/skelepress").read_bytes(), evidence
        assert list((home / "versions").iterdir()) == [previous], evidence
    print(case, action, pin or "-", result.returncode, expected, "ran:", executed)


def main(source):
    version = (source / "VERSION").read_text().strip()
    assert re.fullmatch(r"3\.\d+\.\d+", version), version
    print("Client", version, OS, ARCH)
    cases = [
        # name, latest tag, install, check, update
        ("stable", STABLE, "activate", "available", "activate"),
        ("next-newer", STABLE, "activate", "available", "activate"),
        ("stable-newer", STABLE, "activate", "available", "activate"),
        ("tie", STABLE, "activate", "available", "activate"),
        ("alpha", NEXT + "-alpha.1", "activate", "reject", "rollback"),
        ("beta", NEXT + "-beta.1", "activate", "reject", "rollback"),
        ("rc", RC, "activate", "reject", "rollback"),
        ("misclassified", NEXT, "activate", "available", "activate"),
        ("prerelease", NEXT, "activate", "available", "activate"),
        ("draft", NEXT, "activate", "available", "activate"),
        ("missing", NEXT, "reject", "available", "reject"),
        ("platform", NEXT, "reject", "available", "reject"),
        ("layout", NEXT, "bad-layout", "available", "bad-layout"),
        ("substitution", STABLE, "activate", "available", "rollback"),
        ("incomplete", STABLE, "reject", "reject", "reject"),
        ("404", STABLE, "reject", "reject", "reject"),
        ("downgrade", "v3.1.0", "activate", "available" if version == "3.0.0" else "newer", "activate"),
        ("withdrawn", STABLE, "activate", "available", "activate"),
    ]
    for case, tag, *outcomes in cases:
        for index, action in enumerate(("install", "check", "update")):
            expected = outcomes[index]
            with tempfile.TemporaryDirectory() as tmp:
                probe(Path(tmp).resolve(), source, case, tag, action, expected)
    for case, pin, expected in [
        ("pin", STABLE, "activate"), ("normalize", STABLE[1:], "activate"),
        ("pin-next", NEXT, "activate"), ("pin-rc", RC, "rollback"),
        ("mismatch", STABLE, "rollback"), ("withdrawn-pin", NEXT, "reject"),
    ]:
        with tempfile.TemporaryDirectory() as tmp:
            probe(Path(tmp).resolve(), source, case, "v" + pin.lstrip("v"), "update", expected, pin)


if __name__ == "__main__":
    if not __debug__:
        sys.exit("Run without -O: assertions are required")
    main(Path(sys.argv[1]).resolve())
