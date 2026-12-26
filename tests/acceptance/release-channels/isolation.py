"""Two offline release origins. Only the stable commands are real clients."""
import hashlib
import json
import os
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

from characterize import API, ASSET, NEXT, STABLE, executable, release

NEXT_API = "https://api.github.com/repos/pablobernardo/skelepress-next/releases"
NEXT_ASSET = ASSET.replace("skelepress_", "skelepress-next_")
NEXT_URL = NEXT_API + "/tags/" + NEXT
DATE = "2026-02-01T00:00:00Z"

# Offline transport: requests must match an exact fixture URL, including origin.
CURL = r"""#!/bin/bash
set -eu
case "$1" in
  -sS) url=$4 ;;
  -fsSL) url=$2 ;;
  *) exit 98 ;;
esac
echo "$url" >> requests
case "$url" in
  "$stable/latest") file=latest ;;
  "$stable/tags/$patch") file=stable ;;
  "$experimental") file=next ;;
  "https://assets.invalid/$patch.tar.gz"|"https://assets.invalid/$patch.txt")
    cp "assets/${url##*/}" "$4"; exit ;;
  *) exit 99 ;;
esac
if [[ -f "$file" ]]; then
    cat "$file"
    if [[ "$1" == -sS ]]; then printf '\n200'; fi
elif [[ "$1" == -sS ]]; then
    printf '{}\n404'
else
    echo 'curl: (22) HTTP 404' >&2
    exit 22
fi
"""


def digest(data):
    return hashlib.sha256(data).hexdigest()


def admitted(origin, metadata, data, checksums, approved):
    """Model the publisher's gate, not a check performed by legacy clients."""
    tag, name, build_digest = approved[origin]
    return (metadata["tag_name"] == tag
            and metadata["assets"][0]["name"] == name
            and digest(data) == build_digest
            and checksums == f"{build_digest}  {name}\n")


def snapshot(root):
    return {p.relative_to(root): (p.lstat().st_mode,
                                 os.readlink(p) if p.is_symlink() else
                                 p.read_bytes() if p.is_file() else None)
            for p in root.rglob("*")}


def exercise(root, source):
    (root / "assets").mkdir()
    executable(root / "bin/curl", CURL)
    env = {"HOME": str(root), "TMPDIR": str(root), "SKELEPRESS_LANG": "en",
           "PATH": f"{root}/bin:{Path(sys.executable).parent}:/usr/bin:/bin",
           "SKELEPRESS_INSTALL_HOME": str(root / "stable-home"),
           "SKELEPRESS_INSTALL_DIR": str(root / "bin"),
           "stable": API, "patch": STABLE, "experimental": NEXT_URL}
    history = root / "requests"

    def run(args, urls, status=0):
        history.write_text("")
        r = subprocess.run(args, cwd=root, env=env, stdin=subprocess.DEVNULL,
                           capture_output=True, text=True)
        assert history.read_text().splitlines() == urls, (args, history.read_text())
        assert r.returncode == status, (args, r)
        return r

    stable = json.loads(release(root, STABLE, DATE, "stable"))
    next_meta = json.loads(release(root, NEXT, DATE, "layout"))
    next_meta["assets"][0]["name"] = NEXT_ASSET
    next_meta["prerelease"] = True
    patch = (root / "assets" / (STABLE + ".tar.gz")).read_bytes()
    preview = (root / "assets" / (NEXT + ".tar.gz")).read_bytes()
    # Independent expected identities stand in for trusted build records.
    approved = {API: (STABLE, ASSET, digest(patch)),
                NEXT_API: (NEXT, NEXT_ASSET, digest(preview))}
    for origin, meta, own, foreign in ((API, stable, patch, preview),
                                       (NEXT_API, next_meta, preview, patch)):
        name = meta["assets"][0]["name"]
        assert admitted(origin, meta, own, f"{digest(own)}  {name}\n", approved)
        # Even a renamed foreign archive with a matching checksum must fail.
        assert not admitted(origin, meta, foreign, f"{digest(foreign)}  {name}\n", approved)
        other = NEXT_API if origin == API else API
        assert not admitted(other, meta, own, f"{digest(own)}  {name}\n", approved)

    latest = root / "latest"
    experimental = root / "next"
    latest.write_text(json.dumps(stable))
    (root / "stable").write_bytes(latest.read_bytes())
    experimental.write_text(json.dumps(next_meta))

    managed = root / "stable-home"
    previous = managed / "versions" / "previous"
    for item in ("bin/skelepress", "scripts/runtime/i18n.sh", "i18n/locales/en.json", "VERSION"):
        dest = previous / item
        dest.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(source / item, dest)
    (managed / "current").symlink_to(previous)
    cli = root / "bin/skelepress"
    cli.symlink_to(managed / "current/bin/skelepress")
    channel = root / ".skele/press/channels/next"
    executable(channel / "versions/previous/bin/skelepress-next", "#!/bin/sh\nexit 97\n")
    (channel / "current").symlink_to("versions/previous")
    (root / "bin/skelepress-next").symlink_to(channel / "current/bin/skelepress-next")
    for base in (channel / "config", root / ".config/skelepress"):
        base.mkdir(parents=True, exist_ok=True)
        (base / "config.env").write_text("# retained preference\n")

    def state():
        return [snapshot(p) for p in (managed, root / "bin", root / ".skele", root / ".config")]

    before = state()
    check = [cli, "update", "--check"]
    update = [cli, "update", "--yes"]
    discover = ["curl", "-fsSL", NEXT_URL]
    stable_url = API + "/latest"
    assert json.loads(run(discover, [NEXT_URL]).stdout) == next_meta
    result = run(check, [stable_url])
    assert STABLE[1:] in result.stdout and NEXT[1:] not in result.stdout
    # Stable tag lookup cannot see an experimental tag on the other origin.
    run(update + ["--to", NEXT], [API + "/tags/" + NEXT], 1)
    latest.unlink()
    run(update, [stable_url], 1)
    run(["bash", source / "scripts/delivery/install.sh"], [stable_url], 22)
    assert json.loads(run(discover, [NEXT_URL]).stdout) == next_meta
    latest.write_text(json.dumps(stable))
    experimental.unlink()
    run(discover, [NEXT_URL], 22)
    assert STABLE[1:] in run(check, [stable_url]).stdout
    assert state() == before and not (root / "executions").exists()

    # With both online the legacy updater may activate only its stable patch.
    experimental.write_text(json.dumps(next_meta))
    downloads = [a["browser_download_url"] for a in stable["assets"]]
    run(update, [stable_url, API + "/tags/" + STABLE, *downloads])
    assert (root / "executions").read_text() == STABLE + "\n"
    assert (managed / "current").resolve() == managed / "versions" / STABLE
    assert state()[1:] == before[1:]
    after_update = state()

    # A fresh installation uses separate disposable paths, never the existing pair.
    fresh = root / "fresh"
    env["SKELEPRESS_INSTALL_HOME"] = str(fresh)
    env["SKELEPRESS_INSTALL_DIR"] = str(fresh / "bin")
    run(["bash", source / "scripts/delivery/install.sh"], [stable_url, *downloads])
    assert (fresh / "bin/skelepress").resolve(strict=True) == fresh / "versions" / STABLE / "bin/skelepress"
    assert state() == after_update and (root / "executions").read_text() == STABLE + "\n"


if __name__ == "__main__":
    if not __debug__:
        sys.exit("Run without -O: assertions are required")
    client = Path(sys.argv[1]).resolve()
    with tempfile.TemporaryDirectory() as tmp:
        exercise(Path(tmp).resolve(), client)
    print("PASS", (client / "VERSION").read_text().strip(), "two-origin simulation")
