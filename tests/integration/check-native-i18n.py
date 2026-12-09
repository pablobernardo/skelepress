#!/usr/bin/env python3
"""Compare the native configuration-free LANG-01 subset with pinned legacy Bash."""

import argparse
import json
import os
import runpy
import subprocess
import tempfile
from pathlib import Path

CLI = runpy.run_path(str(Path(__file__).with_name("check-native-cli.py")))
equal = CLI["equal"]
snapshot = CLI["filesystem_snapshot"]


def diagnostic(catalog, field, value):
    return ("❌ " + catalog[f"cli.error.unknown_{field}"].replace("{" + field + "}", value) + "\n").encode()


def check(legacy, native, root):
    cases = (
        ("default", {}, "en"),
        ("empty", {"SKELEPRESS_LANG": "", "LC_ALL": "", "LANG": ""}, "en"),
        ("explicit wins", {"SKELEPRESS_LANG": "ES_ar.UTF-8@euro", "LC_ALL": "C", "LANG": "de"}, "es"),
        # C is installed on POSIX hosts; Bash can warn before the CLI starts for an uninstalled LC_ALL.
        ("LC_ALL wins", {"SKELEPRESS_LANG": "", "LC_ALL": "C", "LANG": "de"}, "en"),
        ("LANG with empty LC_ALL", {"LC_ALL": "", "LANG": "de"}, "de"),
        ("exact region", {"SKELEPRESS_LANG": "pt_PT"}, "pt-pt"),
        ("base language", {"SKELEPRESS_LANG": "pt_AO"}, "pt"),
        ("unknown source still wins", {"SKELEPRESS_LANG": "zz-ZZ", "LANG": "es"}, "en"),
        ("LC_MESSAGES ignored", {"LC_MESSAGES": "es", "LANG": "de"}, "de"),
        ("malformed isolated", {"SKELEPRESS_LANG": "../es", "LANG": "de"}, "en"),
        ("malformed suffix retains base", {"SKELEPRESS_LANG": "es-/../../fr"}, "es"),
        ("legacy drops trailing LF", {"SKELEPRESS_LANG": "es\n"}, "es"),
        ("legacy drops LF after suffix removal", {"SKELEPRESS_LANG": "es\n\n.UTF-8"}, "es"),
        ("legacy preserves CR before trailing LF", {"SKELEPRESS_LANG": "es\r\n"}, "en"),
        ("on-disk catalog is not selectable", {"SKELEPRESS_LANG": "foreign", "LANG": "de"}, "en"),
    )
    invocations = 0
    for n, (label, overrides, locale) in enumerate(cases):
        box = root / str(n)
        for name in ("home", "config", "cwd", "bin", "tmp"):
            (box / name).mkdir(parents=True)
        if label == "on-disk catalog is not selectable":
            runtime_catalogs = box / "cwd" / "i18n" / "locales"
            runtime_catalogs.mkdir(parents=True)
            (runtime_catalogs / "foreign.json").write_text(
                '{"cli.help.usage":"UNINTENDED_RUNTIME_CATALOG"}', encoding="utf-8"
            )
        env = {"HOME": str(box / "home"), "XDG_CONFIG_HOME": str(box / "config"),
               "SKELEPRESS_PROJECT_ENV": str(box / "absent-project-preference"),
               "TMPDIR": str(box / "tmp"), "PYTHONDONTWRITEBYTECODE": "1", **overrides}
        before = snapshot(box)

        def run(binary, args, *, box=box, env=env, before=before, label=label):
            nonlocal invocations
            invocations += 1
            path = str(box / "bin") if binary == native else os.environ.get("PATH", os.defpath)
            argv = CLI["process_argv"](binary, args, posix=os.name == "posix")
            p = subprocess.run(argv, cwd=box / "cwd", env=env | {"PATH": path},
                               capture_output=True, timeout=15, check=False)
            equal(snapshot(box), before, f"{label}: fixture remains unchanged")
            return p.returncode, p.stdout, p.stderr

        catalog_path = legacy.parent.parent / "i18n" / "locales" / f"{locale}.json"
        catalog = json.loads(catalog_path.read_bytes())
        heading = catalog["cli.help.usage"].encode()
        code, old_usage, err = run(legacy, [])
        equal((code, err, old_usage.splitlines()[2]), (1, b"", heading), f"{label}: legacy usage")
        compact = heading + (b"\n  skelepress --version\n  skelepress version\n  skelepress -V\n"
                             b"  skelepress info --json\n  skelepress help | --help | -h\n")
        equal(run(native, []), (1, compact, b""), f"{label}: native usage")
        code, old_help, err = run(legacy, ["--help"])
        equal((code, err, old_help.splitlines()[2]), (0, b"", heading), f"{label}: legacy help heading")
        native_help = compact + (b"  skelepress locale show\n"
                              b"  skelepress validate-config -c <skelepress.config.yaml>\n")
        equal(run(native, ["--help"]), (0, native_help, b""), f"{label}: native compact help")
        for prefix, field in (([], "command"), (["info"], "arg")):
            text = "café 日本語 chapter one.md"
            line = diagnostic(catalog, field, text)
            equal(run(legacy, [*prefix, text]), (1, line + old_usage, b""), f"{label}: legacy {field}")
            equal(run(native, [*prefix, text]), (1, line + compact, b""), f"{label}: native {field}")
            if label == "explicit wins":
                raw = "café & {arg} ${command}:\n\x1b[31mred\r\n\n"
                old = run(legacy, [*prefix, raw])
                old_literal = diagnostic(catalog, field, raw.rstrip("\n"))
                old_substituted = diagnostic(catalog, field, raw.rstrip("\n").replace("&", "{" + field + "}"))
                expected = old_literal if old[1].startswith(old_literal) else old_substituted
                equal(old, (1, expected + old_usage, b""), f"{label}: legacy control/ampersand {field}")
                safe = r"café & {arg} ${command}:\n\x1b[31mred\r"
                equal(run(native, [*prefix, raw]), (1, diagnostic(catalog, field, safe) + compact, b""),
                      f"{label}: approved safe display {field}")
    print(f"LANG-01 subset: {invocations} invocations; exact localized diagnostics, native compact help, and unchanged fixtures.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--legacy", type=Path, required=True)
    parser.add_argument("--native", type=Path, required=True)
    args = parser.parse_args()
    if os.name != "posix":
        parser.error("a POSIX host that can execute the pinned Bash entry point is required")
    with tempfile.TemporaryDirectory(prefix="skelepress-lang-01-") as temp:
        check(args.legacy.resolve(), args.native.resolve(), Path(temp))


if __name__ == "__main__":
    main()
