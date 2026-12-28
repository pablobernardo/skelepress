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
  "$stable/tags/$preview_tag") file= ;;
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
            and checksums == f"{build_digest}  {name}\n".encode("ascii"))


def snapshot(root):
    return {p.relative_to(root): (p.lstat().st_mode,
                                 os.readlink(p) if p.is_symlink() else
                                 p.read_bytes() if p.is_file() else None)
            for p in (root, *root.rglob("*")) if os.path.lexists(p)}


def exercise(root, source):
    (root / "assets").mkdir()
    executable(root / "bin/curl", CURL)
    env = {"HOME": str(root), "TMPDIR": str(root), "SKELEPRESS_LANG": "en",
           "PATH": f"{root}/bin:{Path(sys.executable).parent}:/usr/bin:/bin",
           "SKELEPRESS_INSTALL_HOME": str(root / "stable-home"),
           "SKELEPRESS_INSTALL_DIR": str(root / "bin"),
           "stable": API, "patch": STABLE, "preview_tag": NEXT, "experimental": NEXT_URL}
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
        checksum_url = meta["assets"][1]["browser_download_url"]
        checksum = root / "assets" / checksum_url.rsplit("/", 1)[-1]
        if origin == NEXT_API:
            # The shared fixture uses the stable filename even for preview bytes.
            assert not admitted(origin, meta, own, checksum.read_bytes(), approved)
            checksum.write_bytes(f"{digest(own)}  {name}\n".encode("ascii"))
        advertised = checksum.read_bytes()
        assert admitted(origin, meta, own, advertised, approved), (origin, name, advertised)
        # Even a renamed foreign archive with a matching checksum must fail.
        foreign_checksum = f"{digest(foreign)}  {name}\n".encode("ascii")
        assert not admitted(origin, meta, foreign, foreign_checksum, approved)
        other = NEXT_API if origin == API else API
        assert not admitted(other, meta, own, advertised, approved)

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

    history = root / "requests"
    executions = root / "executions"

    def state():
        preserved = [snapshot(p) for p in (root / ".skele", root / ".config", root / "bin")]
        return preserved, snapshot(managed), snapshot(executions)

    def run(args, urls, status=0, *, activates_stable=False):
        history.write_text("")
        before = state()
        r = subprocess.run(args, cwd=root, env=env, stdin=subprocess.DEVNULL,
                           capture_output=True, text=True)
        after = state()
        assert after[0] == before[0], (args, "channel, preferences or launcher changed")
        if not activates_stable:
            assert after == before, (args, "installed state or execution markers changed")
        assert history.read_text().splitlines() == urls, (args, history.read_text())
        assert r.returncode == status, (args, r)
        return r

    check = [cli, "update", "--check"]
    update = [cli, "update", "--yes"]
    discover = ["curl", "-fsSL", NEXT_URL]
    stable_url = API + "/latest"
    assert json.loads(run(discover, [NEXT_URL]).stdout) == next_meta
    result = run(check, [stable_url])
    assert STABLE[1:] in result.stdout and NEXT[1:] not in result.stdout
    # Stable tag lookup cannot see an experimental tag on the other origin.
    missing_tag = API + "/tags/" + NEXT
    result = run(update + ["--to", NEXT], [missing_tag], 1)
    assert result.stdout == "" and result.stderr == f"❌ no release published at {missing_tag} yet\n", result
    latest.unlink()
    run(update, [stable_url], 1)
    run(["bash", source / "scripts/delivery/install.sh"], [stable_url], 22)
    assert json.loads(run(discover, [NEXT_URL]).stdout) == next_meta
    latest.write_text(json.dumps(stable))
    experimental.unlink()
    run(discover, [NEXT_URL], 22)
    assert STABLE[1:] in run(check, [stable_url]).stdout

    # With both online the legacy updater may activate only its stable patch.
    experimental.write_text(json.dumps(next_meta))
    downloads = [a["browser_download_url"] for a in stable["assets"]]
    run(update, [stable_url, API + "/tags/" + STABLE, *downloads], activates_stable=True)
    assert executions.read_text() == STABLE + "\n"
    assert (managed / "current").resolve() == managed / "versions" / STABLE

    # A fresh installation uses separate disposable paths, never the existing pair.
    fresh = root / "fresh"
    env["SKELEPRESS_INSTALL_HOME"] = str(fresh)
    env["SKELEPRESS_INSTALL_DIR"] = str(fresh / "bin")
    run(["bash", source / "scripts/delivery/install.sh"], [stable_url, *downloads])
    assert (fresh / "bin/skelepress").resolve(strict=True) == fresh / "versions" / STABLE / "bin/skelepress"


if __name__ == "__main__":
    if not __debug__:
        sys.exit("Run without -O: assertions are required")
    client = Path(sys.argv[1]).resolve()
    with tempfile.TemporaryDirectory() as tmp:
        exercise(Path(tmp).resolve(), client)
    print("PASS", (client / "VERSION").read_text().strip(), "two-origin simulation")
