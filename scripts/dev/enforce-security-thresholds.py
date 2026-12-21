#!/usr/bin/env python3
from __future__ import annotations

import hashlib
import json
import os
import stat
import sys
from contextlib import ExitStack
from pathlib import Path

# V4-017 S4: changes to this enforcement logic or any reviewed identity require
# explicit security review. Never refresh these values from an incoming scan.
_DARWIN_SOURCE = Path("internal/payloadidentity/interop_darwin.go")
_DARWIN_SHA256 = "7f652d29ee78530d9ef279ed17e6088a637ff8bcaf6d776c92af21a6c3f5855e"
_UNSAFE_RULE = "go.lang.security.audit.unsafe.use-of-unsafe-block"
_MATCH_ID = (
    "fe4cffc2c3dbe6591e299ab14c64ea3a65788c5833ff23e04ff56087ca4e6d7847"
    "6c20eff3de1f4894b4e96bf072221cdfee5e1ff507402c435e950ee4e03019"
)
# Pinned matchBasedId/v1 suffix (0–2) -> D01–D03: line, end column, snippet.
_DARWIN_FINDINGS = (
    (23, 35, "\t\tuintptr(unsafe.Pointer(&name[0])))"),
    (44, 34, "\t\tuintptr(unsafe.Pointer(request)),"),
    (45, 36, "\t\tuintptr(unsafe.Pointer(&reply[0])), size, reportFullSize, 0)"),
)


def _unique_object(pairs: list[tuple[str, object]]) -> dict:
    obj: dict = {}
    for key, value in pairs:
        if key in obj:
            raise ValueError(f"duplicate JSON member: {key}")
        obj[key] = value
    return obj


def _reject_json_constant(value: str) -> None:
    raise ValueError(f"invalid JSON constant: {value}")


def _to_int(value: str, default: int) -> int:
    try:
        return int(value)
    except Exception:
        return default


def _load_sarif(path: Path, *, exact: bool) -> dict:
    try:
        data = json.loads(
            path.read_text(encoding="utf-8"),
            object_pairs_hook=_unique_object if exact else None,
            parse_constant=_reject_json_constant if exact else None,
        )
    except Exception as exc:
        raise SystemExit(f"❌ Could not parse SARIF file {path}: {exc}")

    if not isinstance(data, dict):
        raise SystemExit(f"❌ Invalid SARIF payload in {path}: root must be object")
    return data


def _count_levels(payload: dict) -> dict[str, int]:
    counts = {"error": 0, "warning": 0, "note": 0, "none": 0}
    runs = payload.get("runs", [])
    if not isinstance(runs, list):
        return counts

    for run in runs:
        if not isinstance(run, dict):
            continue
        results = run.get("results", [])
        if not isinstance(results, list):
            continue
        for result in results:
            if not isinstance(result, dict):
                continue
            level = result.get("level", "warning")
            if not isinstance(level, str):
                level = "warning"
            level = level.lower()
            if level not in counts:
                level = "warning"
            counts[level] += 1
    return counts


def _darwin_source_matches() -> bool:
    # Open the fixed checkout path component by component, not the SARIF URI.
    # Directory descriptors and O_NOFOLLOW also reject symlink substitutions.
    try:
        directory_flags = os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW
        with ExitStack() as opened:
            directory = os.open(Path(__file__).resolve().parents[2], directory_flags)
            opened.callback(os.close, directory)
            for name in _DARWIN_SOURCE.parts[:-1]:
                directory = os.open(name, directory_flags, dir_fd=directory)
                opened.callback(os.close, directory)
            fd = os.open(_DARWIN_SOURCE.name, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK, dir_fd=directory)
            opened.callback(os.close, fd)
            if not stat.S_ISREG(os.fstat(fd).st_mode):
                return False
            with open(fd, "rb", closefd=False) as source:
                return hashlib.sha256(source.read()).hexdigest() == _DARWIN_SHA256
    except (OSError, AttributeError, NotImplementedError):
        return False


def _pinned_semgrep_run(run: dict) -> bool:
    try:
        if set(run) != {"invocations", "results", "tool"} or set(run["tool"]) != {"driver"}:
            return False
        invocation, = run["invocations"]
        if (set(invocation) != {"executionSuccessful", "toolExecutionNotifications"}
                or invocation["executionSuccessful"] is not True
                or invocation["toolExecutionNotifications"] != []):
            return False
        driver = run["tool"]["driver"]
        if driver["name"] != "Semgrep OSS" or driver["semanticVersion"] != "1.86.0":
            return False
        rules = driver["rules"]
        if not isinstance(rules, list) or not all(isinstance(rule["id"], str) for rule in rules):
            return False
        unsafe_rule, = (rule for rule in rules if rule["id"] == _UNSAFE_RULE)
        return unsafe_rule["defaultConfiguration"] == {"level": "warning"}
    except (KeyError, TypeError, ValueError):
        return False


def _matches_darwin_finding(result: object, index: int, finding: tuple[int, int, str]) -> bool:
    # Accept only the pinned result shape, not SARIF rule/location overrides or suppressions.
    if (not isinstance(result, dict)
            or result.keys() - {"ruleId", "level", "fingerprints", "locations", "message", "properties"}
            or result.get("ruleId") != _UNSAFE_RULE
            or result.get("level", "warning") != "warning"
            or result.get("fingerprints") != {"matchBasedId/v1": f"{_MATCH_ID}_{index}"}):
        return False
    line, end_column, snippet = finding
    coordinates = {"startLine": line, "endLine": line, "startColumn": 11, "endColumn": end_column}
    locations = result.get("locations")
    if not isinstance(locations, list) or locations != [{"physicalLocation": {
        "artifactLocation": {"uri": f"/src/{_DARWIN_SOURCE.as_posix()}", "uriBaseId": "%SRCROOT%"},
        "region": {**coordinates, "snippet": {"text": snippet}},
    }}]:
        return False
    region = locations[0]["physicalLocation"]["region"]
    message = result.get("message")
    return (all(type(region[key]) is int for key in coordinates)
            and isinstance(message, dict) and isinstance(message.get("text"), str)
            and isinstance(result.get("properties", {}), dict))


def _enforce_semgrep(payload: dict) -> None:
    runs = payload.get("runs")
    result_lists = ([run.get("results") for run in runs if isinstance(run, dict)]
                    if isinstance(runs, list) else [])
    raw = sum(len(results) for results in result_lists if isinstance(results, list))
    reviewed = 0
    if (payload.get("version") == "2.1.0" and isinstance(runs, list) and len(runs) == 1
            and result_lists and isinstance(result_lists[0], list) and _pinned_semgrep_run(runs[0])
            and all(sum(_matches_darwin_finding(result, index, finding) for result in result_lists[0]) == 1
                    for index, finding in enumerate(_DARWIN_FINDINGS))
            and _darwin_source_matches()):
        reviewed = len(_DARWIN_FINDINGS)

    blocking = raw - reviewed
    print(f"[semgrep] findings: raw={raw}, reviewed={reviewed}, blocking={blocking}")
    if not reviewed:
        raise SystemExit("❌ semgrep evidence does not match the three reviewed Darwin warnings and source")
    if blocking:
        raise SystemExit(f"❌ semgrep threshold violation: blocking findings ({blocking}) exceed max allowed 0")


def main() -> None:
    if len(sys.argv) != 3:
        raise SystemExit("Usage: enforce-security-thresholds.py <sarif-file> <tool>")

    sarif_file = Path(sys.argv[1]).resolve()
    tool = sys.argv[2].strip().lower()
    if tool not in {"semgrep", "gitleaks"}:
        raise SystemExit("❌ Tool must be one of: semgrep, gitleaks")

    payload = _load_sarif(sarif_file, exact=tool == "semgrep")
    if tool == "semgrep":
        _enforce_semgrep(payload)
        return
    counts = _count_levels(payload)

    env_prefix = tool.upper()
    error_threshold = _to_int(os.getenv(f"{env_prefix}_ERROR_THRESHOLD", "0"), 0)
    warning_threshold = _to_int(os.getenv(f"{env_prefix}_WARNING_THRESHOLD", "0"), 0)

    errors = counts["error"]
    warnings = counts["warning"]
    notes = counts["note"]

    print(
        f"[{tool}] findings: error={errors}, warning={warnings}, note={notes} "
        f"(max-allowed error={error_threshold}, warning={warning_threshold})"
    )

    violations: list[str] = []
    if errors > error_threshold:
        violations.append(f"error findings ({errors}) exceed max allowed {error_threshold}")
    if warnings > warning_threshold:
        violations.append(f"warning findings ({warnings}) exceed max allowed {warning_threshold}")

    if violations:
        raise SystemExit(f"❌ {tool} threshold violation: {'; '.join(violations)}")


if __name__ == "__main__":
    main()
