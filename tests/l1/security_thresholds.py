#!/usr/bin/env python3
"""Exercise the public threshold checker without running either scanner."""

import copy
import json
import os
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
SCRIPT = Path("scripts/dev/enforce-security-thresholds.py")
SOURCE = Path("internal/payloadidentity/interop_darwin.go")
RULE = "go.lang.security.audit.unsafe.use-of-unsafe-block"
MATCH_ID = (
    "fe4cffc2c3dbe6591e299ab14c64ea3a65788c5833ff23e04ff56087ca4e6d7847"
    "6c20eff3de1f4894b4e96bf072221cdfee5e1ff507402c435e950ee4e03019"
)
EVIDENCE_ERROR = "❌ semgrep evidence does not match the three reviewed Darwin warnings and source\n"


def reviewed_scan():
    results = []
    for index, (line, end, snippet) in enumerate((
        (23, 35, "\t\tuintptr(unsafe.Pointer(&name[0])))"),
        (44, 34, "\t\tuintptr(unsafe.Pointer(request)),"),
        (45, 36, "\t\tuintptr(unsafe.Pointer(&reply[0])), size, reportFullSize, 0)"),
    )):
        results.append({
            "ruleId": RULE,
            "fingerprints": {"matchBasedId/v1": f"{MATCH_ID}_{index}"},
            "locations": [{"physicalLocation": {
                "artifactLocation": {"uri": f"/src/{SOURCE.as_posix()}", "uriBaseId": "%SRCROOT%"},
                "region": {"startLine": line, "endLine": line, "startColumn": 11,
                           "endColumn": end, "snippet": {"text": snippet}},
            }}],
            "message": {"text": "Reviewed warning"},
            "properties": {},
        })
    return {"version": "2.1.0", "runs": [{
        "tool": {"driver": {"name": "Semgrep OSS", "semanticVersion": "1.86.0", "rules": [
            {"id": RULE, "defaultConfiguration": {"level": "warning"}},
        ]}},
        "invocations": [{"executionSuccessful": True, "toolExecutionNotifications": []}],
        "results": results,
    }]}


class SecurityThresholdsTest(unittest.TestCase):
    def check_gate(self, report, expected, tool="semgrep", checkout=ROOT):
        with tempfile.TemporaryDirectory(prefix="skelepress-sarif-") as scratch:
            raw = report if isinstance(report, str) else json.dumps(report)
            path = Path(scratch) / "scan.sarif"
            path.write_bytes(raw.encode())
            script = checkout / SCRIPT
            before = script.read_bytes()
            env = {**os.environ, f"{tool.upper()}_ERROR_THRESHOLD": "0",
                   f"{tool.upper()}_WARNING_THRESHOLD": "0"}
            result = subprocess.run([sys.executable, str(script), str(path), tool],
                                    cwd=scratch, env=env, capture_output=True, text=True, timeout=10)
            self.assertEqual(path.read_bytes(), raw.encode())
            self.assertEqual(script.read_bytes(), before)
            self.assertEqual(list(Path(scratch).iterdir()), [path])
            self.assertEqual((result.returncode, result.stdout, result.stderr), expected)

    def check_semgrep(self, report, raw, reviewed, error="", checkout=ROOT):
        self.check_gate(report, (
            int(bool(error)), f"[semgrep] findings: raw={raw}, reviewed={reviewed}, blocking={raw-reviewed}\n", error,
        ), checkout=checkout)

    def test_exact_warnings_with_default_or_explicit_level(self):
        report = reviewed_scan()
        self.check_semgrep(report, 3, 3)
        report["runs"][0]["results"].reverse()
        report["runs"][0]["results"][0]["level"] = "warning"
        self.check_semgrep(report, 3, 3)

    def test_unrelated_unsafe_in_another_file_or_same_file(self):
        for another_file in (True, False):
            with self.subTest(another_file=another_file):
                report = reviewed_scan()
                results = report["runs"][0]["results"]
                extra = copy.deepcopy(results[0])
                extra["fingerprints"]["matchBasedId/v1"] = f"{MATCH_ID}_3"
                location = extra["locations"][0]["physicalLocation"]
                if another_file:
                    location["artifactLocation"]["uri"] = "/src/other.go"
                else:
                    location["region"].update(startLine=50, endLine=50)
                    extra["level"] = "note"
                results.append(extra)
                self.check_semgrep(report, 4, 3,
                                   "❌ semgrep threshold violation: blocking findings (1) exceed max allowed 0\n")

    def test_result_identity_mismatches(self):
        def region(result):
            return result["locations"][0]["physicalLocation"]["region"]

        for name, mutate in (
            ("rule", lambda r: r.update(ruleId="other.rule")),
            ("severity", lambda r: r.update(level="error")),
            ("null severity", lambda r: r.update(level=None)),
            ("fingerprint from a different slot", lambda r: r["fingerprints"].update({"matchBasedId/v1": f"{MATCH_ID}_1"})),
            ("URI", lambda r: r["locations"][0]["physicalLocation"]["artifactLocation"].update(uri=SOURCE.as_posix())),
            ("column", lambda r: region(r).update(endColumn=36)),
            ("line", lambda r: region(r).update(endLine=24)),
            ("snippet", lambda r: region(r)["snippet"].update(text="changed")),
            ("multiple locations", lambda r: r["locations"].append(copy.deepcopy(r["locations"][0]))),
            ("suppression", lambda r: r.update(suppressions=[{"kind": "inSource"}])),
        ):
            with self.subTest(name=name):
                report = reviewed_scan()
                mutate(report["runs"][0]["results"][0])
                self.check_semgrep(report, 3, 0, EVIDENCE_ERROR)

    def test_duplicate_missing_and_malformed_results(self):
        for name, mutate, raw in (
            ("duplicate", lambda rs: rs.append(copy.deepcopy(rs[0])), 4),
            ("missing slot", lambda rs: rs.pop(), 2),
            ("zero matches", lambda rs: rs.clear(), 0),
            ("malformed entry", lambda rs: rs.__setitem__(0, None), 3),
        ):
            with self.subTest(name=name):
                report = reviewed_scan()
                mutate(report["runs"][0]["results"])
                self.check_semgrep(report, raw, 0, EVIDENCE_ERROR)

    def test_run_and_rule_evidence(self):
        for name, mutate, raw in (
            ("version", lambda p, r, d: p.update(version="2.0.0"), 3),
            ("scanner", lambda p, r, d: d.update(name="Other scanner"), 3),
            ("scanner version", lambda p, r, d: d.update(semanticVersion="1.87.0"), 3),
            ("unsuccessful", lambda p, r, d: r["invocations"][0].update(executionSuccessful=False), 3),
            ("missing invocation", lambda p, r, d: r.pop("invocations"), 3),
            ("rule severity", lambda p, r, d: d["rules"][0].update(defaultConfiguration={"level": "error"}), 3),
            ("duplicate rule", lambda p, r, d: d["rules"].append(copy.deepcopy(d["rules"][0])), 3),
            ("missing runs", lambda p, r, d: p.pop("runs"), 0),
            ("duplicate run", lambda p, r, d: p["runs"].append(copy.deepcopy(r)), 6),
            ("missing results", lambda p, r, d: r.pop("results"), 0),
            ("malformed results", lambda p, r, d: r.update(results={}), 0),
        ):
            with self.subTest(name=name):
                report = reviewed_scan()
                run = report["runs"][0]
                mutate(report, run, run["tool"]["driver"])
                self.check_semgrep(report, raw, 0, EVIDENCE_ERROR)

    def test_duplicate_json_member(self):
        raw = json.dumps(reviewed_scan()).replace('"version":', '"version": "2.0.0", "version":', 1)
        with tempfile.TemporaryDirectory(prefix="skelepress-sarif-json-") as scratch:
            path = Path(scratch) / "scan.sarif"
            path.write_text(raw, encoding="utf-8")
            result = subprocess.run([sys.executable, str(ROOT / SCRIPT), str(path), "semgrep"],
                                    capture_output=True, text=True, timeout=10)
            self.assertEqual((result.returncode, result.stdout, result.stderr), (
                1, "", f"❌ Could not parse SARIF file {path.resolve()}: duplicate JSON member: version\n",
            ))
            self.assertEqual(path.read_text(encoding="utf-8"), raw)

    def test_missing_changed_and_symlinked_checkout_source(self):
        original = (ROOT / SOURCE).read_bytes()
        for state in ("missing", "changed", "file symlink", "directory symlink"):
            with self.subTest(state=state), tempfile.TemporaryDirectory(prefix="skelepress-checkout-") as scratch:
                checkout = Path(scratch)
                script = checkout / SCRIPT
                script.parent.mkdir(parents=True)
                script.write_bytes((ROOT / SCRIPT).read_bytes())
                source = checkout / SOURCE
                if state == "directory symlink":
                    source.parent.parent.mkdir()
                    source.parent.symlink_to((ROOT / SOURCE).parent, target_is_directory=True)
                else:
                    source.parent.mkdir(parents=True)
                    if state == "changed":
                        source.write_bytes(original + b"\n// changed\n")
                    elif state == "file symlink":
                        source.symlink_to(ROOT / SOURCE)
                before = source.read_bytes() if source.exists() else None
                self.check_semgrep(reviewed_scan(), 3, 0, EVIDENCE_ERROR, checkout=checkout)
                self.assertEqual(source.read_bytes() if source.exists() else None, before)
                self.assertEqual(source.is_symlink(), state == "file symlink")
                self.assertEqual(source.parent.is_symlink(), state == "directory symlink")
        self.assertEqual((ROOT / SOURCE).read_bytes(), original)

    def test_gitleaks_keeps_zero_thresholds(self):
        for level in (None, "warning", "error"):
            with self.subTest(level=level):
                results = [] if level is None else [{"level": level}]
                self.check_gate({"runs": [{"results": results}]}, (
                    int(bool(level)),
                    f"[gitleaks] findings: error={int(level == 'error')}, warning={int(level == 'warning')}, "
                    "note=0 (max-allowed error=0, warning=0)\n",
                    f"❌ gitleaks threshold violation: {level} findings (1) exceed max allowed 0\n" if level else "",
                ), tool="gitleaks")


if __name__ == "__main__":
    unittest.main()
