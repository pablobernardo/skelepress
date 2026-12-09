#!/usr/bin/env python3
"""Exercise CLI-01 against a caller-supplied pinned legacy CLI and a native build."""

import argparse
import hashlib
import json
import os
import stat
import subprocess
import tempfile
from pathlib import Path

LEGACY_VERSION = b"skelepress 3.12.0\n"
NATIVE_VERSION = b"4.0.0-dev\n"
GO_TARGETS = tuple(f"{system}/{arch}" for system in ("linux", "darwin", "windows")
                   for arch in ("amd64", "arm64"))


def equal(actual, expected, label):
    if actual != expected:
        raise SystemExit(f"{label}: expected {expected!r}, got {actual!r}")


def expected_identity(target):
    system, arch = target.split("/", 1)
    identity = {"version": "4.0.0-dev", "stage": "foundation", "os": system, "arch": arch}
    return json.dumps(identity, separators=(",", ":")).encode() + b"\n"


def filesystem_snapshot(root):
    """Record fixture entries and content without following symbolic links."""
    entries = {}

    def visit(path):
        info = path.lstat()
        kind = stat.S_IFMT(info.st_mode)
        link = stat.S_ISLNK(info.st_mode)
        mode = oct(stat.S_IMODE(info.st_mode)) if os.name == "posix" and not link else None
        relative = path.relative_to(root).as_posix()
        if link:
            entries[relative] = (kind, mode, os.readlink(path))
        elif getattr(info, "st_file_attributes", 0) & stat.FILE_ATTRIBUTE_REPARSE_POINT:
            # Non-symlink Windows reparse points may redirect traversal too.
            entries[relative] = (kind, mode, getattr(info, "st_reparse_tag", 0))
        elif stat.S_ISREG(info.st_mode):
            entries[relative] = (kind, mode, hashlib.sha256(path.read_bytes()).hexdigest())
        else:
            entries[relative] = (kind, mode, None)
            if stat.S_ISDIR(info.st_mode):
                for child in path.iterdir():
                    visit(child)

    visit(root)
    return entries


def process_argv(binary, args, *, posix):
    # POSIX transports bytes. Bypass the parent's filesystem codec for test text.
    values = [arg.encode("utf-8") for arg in args] if posix else args
    return [os.fspath(binary), *values]


def check(legacy, native, root, target):
    cases = 0

    def run(binary, args):
        nonlocal cases
        cases += 1
        box = root / str(cases)
        dirs = ("home", "config", "cache", "tmp", "cwd", "bin")
        for name in dirs:
            (box / name).mkdir(parents=True, exist_ok=True)
        env = {
            "HOME": str(box / "home"), "XDG_CONFIG_HOME": str(box / "config"),
            "XDG_CACHE_HOME": str(box / "cache"), "TMPDIR": str(box / "tmp"),
            "PATH": str(box / "bin") if binary == native else os.environ.get("PATH", os.defpath),
            "LANG": "C", "LC_ALL": "C", "SKELEPRESS_LANG": "en",
            # Keep the legacy interpreter's import cache out of the side-effect sample.
            "PYTHONDONTWRITEBYTECODE": "1",
        }
        marker = box / "cwd" / "chapter one.md"
        marker.write_bytes(b"CLI-01 read-only sentinel\n")
        before = filesystem_snapshot(box)
        argv = process_argv(binary, args, posix=os.name == "posix")
        result = subprocess.run(argv, cwd=marker.parent, env=env,
                                capture_output=True, timeout=15, check=False)
        equal(filesystem_snapshot(box), before, f"{binary.name} {args} filesystem properties")
        return result.returncode, result.stdout, result.stderr

    empty = run(legacy, [])
    legacy_usage = empty[1]
    equal(empty, (1, legacy_usage, b""), "legacy missing command")
    heading, version_flag, version_cmd, legacy_info = legacy_usage.splitlines()[2:6]
    equal((heading, version_flag, version_cmd, legacy_info),
          (b"Usage:", b"  skelepress --version", b"  skelepress version", b"  skelepress info [--json]"),
          "legacy usage prefix")
    # Prototype help deliberately omits commands that would require deferred runtimes.
    usage = b"\n".join((heading, version_flag, version_cmd, b"  skelepress -V",
                        b"  skelepress info --json", b"  skelepress help | --help | -h", b""))
    native_help = usage + (b"  skelepress locale show\n"
                              b"  skelepress validate-config -c <skelepress.config.yaml>\n")
    for args in ([], ["", "version"]):
        if args:
            equal(run(legacy, args), empty, "legacy empty command token")
        equal(run(native, args), (1, usage, b""), "prototype missing command")

    expected_help = run(legacy, ["help"])
    equal((expected_help[0], expected_help[2]), (0, b""), "legacy help streams/status")
    for arg in (["help"], ["-h"], ["--help"], ["help", "a path with spaces"]):
        equal(run(legacy, arg), expected_help, f"legacy help {arg}")
        equal(run(native, arg), (0, native_help, b""), f"prototype help {arg}")
    for arg in (["version"], ["-V"], ["--version"], ["--version", "two words", "--"]):
        equal(run(legacy, arg), (0, LEGACY_VERSION, b""), f"legacy version {arg}")
        equal(run(native, arg), (0, NATIVE_VERSION, b""), f"prototype version {arg}")

    encoded = expected_identity(target)
    probe = run(legacy, ["info", "--json"])
    equal((probe[0], probe[2]), (0, b""), "legacy info JSON streams/status")
    info = json.loads(probe[1])
    schema = {
        "name": str, "version": str, "root_dir": str, "yaml_parser": str,
        "schema_path": str, "schema_exists": bool, "template_path": str, "template_exists": bool,
    }
    equal({k: type(v) for k, v in info.items()}, schema, "legacy info JSON keys and types")
    equal((info["name"], info["version"]), ("skelepress", "3.12.0"), "legacy identity")
    text = LEGACY_VERSION.decode() + f"root_dir: {info['root_dir']}\nyaml_parser: {info['yaml_parser']}\n"
    for kind in ("schema", "template"):
        text += f"{kind}_path: {info[kind+'_path']} (exists={str(info[kind+'_exists']).lower()})\n"
    equal(run(legacy, ["info"]), (0, text.encode(), b""), "legacy text info")
    equal(run(native, ["info"]), (2, b"", b""), "text info still unavailable")
    for args in (["info", "--json"], ["info", "--json", "--json"]):
        equal(run(legacy, args), probe, f"legacy info {args}")
        equal(run(native, args), (0, encoded, b""), f"prototype info {args}")

    modes = check_rejections(run, legacy, native, legacy_usage, usage)
    print(f"CLI-01: {cases} invocations passed on target {target}; exact expected streams and status verified.")
    print("Fixture entry names, types, file contents, applicable permission modes and link targets matched.")
    print("Intentional deltas: prototype-only usage, development version, foundation JSON, and unavailable text info.")
    print(f"Legacy ampersand mode: {', '.join(sorted(modes))}; approved: literal substitution and control escaping.")


def check_rejections(run, legacy, native, legacy_usage, usage):
    rejected = (
        (["not a command"], "command", "not a command"),
        (["--unknown"], "command", "--unknown"),
        (["--", "version"], "command", "--"),
        (["info", "--locale"], "argument", "--locale"),
        (["info", "--", "--json"], "argument", "--"),
        (["info", "--json", "--"], "argument", "--"),
        (["info", "chapter one.md", "another path.md"], "argument", "chapter one.md"),
    )
    for args, kind, token in rejected:
        line = f"❌ Unknown {kind}: {token}\n".encode()
        equal(run(legacy, args), (1, line + legacy_usage, b""), f"legacy reject {args}")
        equal(run(native, args), (1, line + usage, b""), f"prototype reject {args}")
    ampersand_modes = set()
    for prefix, kind in (([], "command"), (["info"], "argument")):
        args = [*prefix, "chapter one.md\n\n"]
        line = f"❌ Unknown {kind}: chapter one.md\n".encode()
        equal(run(legacy, args), (1, line + legacy_usage, b""), f"legacy trailing newline {args}")
        equal(run(native, args), (1, line + usage, b""), f"prototype trailing newline {args}")

        args = [*prefix, "Rock & Roll/{arg} ${command}.md"]
        literal = f"❌ Unknown {kind}: {args[-1]}\n".encode()
        placeholder = "command" if kind == "command" else "arg"
        substituted = literal.replace(b"&", ("{" + placeholder + "}").encode())
        legacy_amp = run(legacy, args)
        mode = "literal" if legacy_amp[1].startswith(literal) else "placeholder"
        ampersand_modes.add(mode)
        equal(legacy_amp, (1, (literal if mode == "literal" else substituted) + legacy_usage, b""),
              f"legacy shell-dependent diagnostic {args}")
        equal(run(native, args), (1, literal + usage, b""), f"prototype literal diagnostic {args}")
        for token, display in (
            ("café 日本語 📚", "café 日本語 📚"),
            ("first\nsecond\rthird", r"first\nsecond\rthird"),
            ("\x1b[31mred\x1b[0m\x07", r"\x1b[31mred\x1b[0m\a"),
            ("line\u2028next\u202e.md", r"line\u2028next\u202e.md"),
        ):
            args = [*prefix, token]
            old = f"❌ Unknown {kind}: {token}\n".encode()
            new = f"❌ Unknown {kind}: {display}\n".encode()
            equal(run(legacy, args), (1, old + legacy_usage, b""), f"legacy diagnostic {args}")
            equal(run(native, args), (1, new + usage, b""), f"prototype safe diagnostic {args}")
    args = ["validate-config", "--", "chapter one.md"]
    equal(run(legacy, args), (1, "❌ Unknown argument: --\n".encode() + legacy_usage, b""), "legacy validation reject")
    validate_usage = usage + b"  skelepress validate-config -c <skelepress.config.yaml>\n"
    equal(run(native, args), (1, "❌ Unknown argument: …\n".encode() + validate_usage, b""), "native validation reject")
    for args in (["render"], *([cmd, "--", "chapter one.md"] for cmd in
                                ("locale", "update", "doctor", "render", "draft", "book"))):
        equal(run(native, args), (2, b"", b""), f"unavailable {args}")
    return ampersand_modes


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--legacy", type=Path, required=True)
    parser.add_argument("--native", type=Path, required=True)
    parser.add_argument("--target", choices=GO_TARGETS, required=True, help="GOOS/GOARCH of the native executable")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="skelepress-cli-01-") as temp:
        check(args.legacy.resolve(strict=True), args.native.resolve(strict=True), Path(temp), args.target)


if __name__ == "__main__":
    main()
