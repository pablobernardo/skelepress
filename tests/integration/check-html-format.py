#!/usr/bin/env python3
"""Exercise the html output format through the public CLI.

The plan assertions run dry and need no pandoc at all: the reader template,
--section-divs and --embed-resources are behaviors of the real HTML writer, not
of a plan shape, and the structural class below renders only where a real
pandoc exists.
"""
import json
import os
import re
import shutil
import subprocess
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]


class HtmlPlanTest(unittest.TestCase):
    """Plan shape: the html job is a full v1-compatible plan with its details."""
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        (self.root / "chapters").mkdir()
        (self.root / "chapters/one.md").write_text("# One\n\nHello.\n")
        (self.root / "chapters/two.md").write_text("# Two\n\nAgain.\n")
        self.config = {
            "version": 1, "project": {"name": "formats", "base_dir": str(self.root)},
            "document": {"title": "Formats", "author": "Example Author", "language": "es"},
            "input": {"chapters_dir": "chapters", "glob": "*.md", "order": "natural", "explicit_files": []},
            "output": {"dir": "out", "suffix": "test", "keep_merged_markdown": False,
                       "formats": ["html"]},
            "pandoc": {"pdf_engine": "xelatex", "toc": True, "toc_depth": 2,
                       "number_sections": False, "resource_path": ["chapters"]},
            "filters": {"emoji": {"enabled": False}, "mermaid": {"enabled": False}, "extra_lua_filters": []},
            "runtime": {"required_commands": ["pandoc"], "strict": True},
        }
        self.path = self.root / "skelepress.config.yaml"

    def run_cli(self, *args, env=None):
        self.path.write_text(json.dumps(self.config))
        return subprocess.run([str(ROOT / "bin/skelepress"), *args, "-c", str(self.path)],
                              capture_output=True, text=True,
                              env={**os.environ, "SKELEPRESS_LANG": "en", **(env or {})})

    def single_job(self, artifact_format):
        result = self.run_cli("render", "--dry-run", "--json")
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertEqual(result.stderr, "✅ Config valid\n")
        self.assertFalse((self.root / "out").exists())
        plan = json.loads(result.stdout)
        # A single format keeps the version-1 plan shape; only the envelope differs.
        job = plan if "jobs" not in plan else plan["jobs"][0]
        self.assertIn(artifact_format, job["pandoc"]["target"])
        return plan, job

    def test_html_job_plan_shape_and_argv(self):
        _, job = self.single_job("html")
        argv = job["pandoc"]["argv"]
        self.assertIn("--section-divs", argv)
        self.assertIn("--embed-resources", argv)
        self.assertTrue(any("templates/reader.html" in flag for flag in argv), argv)
        self.assertTrue(any("filters/lazy-images.lua" in flag for flag in argv), argv)
        self.assertTrue(any(flag.endswith("/filters/reader-table-scroll.lua") for flag in argv), argv)
        joined = " ".join(argv)
        self.assertIn("--metadata title=Formats", joined)
        self.assertIn("--metadata lang=es", joined)
        self.assertEqual(job["side_effects"]["html"], {
            "reader": True, "template_note": False, "image_conversion": False,
            "theme": "default", "custom_css": [],
        })
        # The html job does not claim typesetting that only LaTeX can decide.
        self.assertNotIn("-V", argv)

    def test_reader_preset_is_selected_by_the_html_plan(self):
        _, omitted = self.single_job("html")
        for theme in ("default", "technical-compact", "reading-comfortable", "field-guide"):
            with self.subTest(theme=theme):
                self.config["output"]["html"] = {"theme": theme}
                _, job = self.single_job("html")
                self.assertEqual(job["side_effects"]["html"]["theme"], theme)
                self.assertTrue(any("templates/reader.html" in arg for arg in job["pandoc"]["argv"]))
                if theme == "default":
                    self.assertEqual(job, omitted)

    def test_custom_css_paths_resolve_against_base_dir_in_declaration_order(self):
        config_dir = self.root / "config"
        config_dir.mkdir()
        self.path = config_dir / self.path.name
        self.config["project"]["base_dir"] = ".."
        styles = self.root / "styles"
        styles.mkdir()
        paths = [styles / "second.css", styles / "first.css"]
        for stylesheet in paths:
            stylesheet.write_text("/* léctura */\n", encoding="utf-8")
        self.config["output"]["html"] = {
            "theme": "default",
            "custom_css": ["styles/second.css", str(paths[1].resolve())],
        }
        plan, job = self.single_job("html")
        self.assertEqual(job["side_effects"]["html"], {
            "reader": True, "template_note": False, "image_conversion": False,
            "theme": "default", "custom_css": [str(path.resolve()) for path in paths],
        })
        self.assertNotIn("léctura", json.dumps(plan, ensure_ascii=False))

    def test_unsafe_css_is_rejected_before_any_format_runs(self):
        self.config["output"]["formats"] = ["pdf", "html", "epub"]
        self.config["output"]["html"] = {"custom_css": ["styles/rejected.css"]}
        styles = self.root / "styles"
        styles.mkdir()
        css = styles / "rejected.css"
        out = self.root / "out"
        out.mkdir()
        pdf = out / "formats-test.pdf"
        pdf.write_bytes(b"unchanged PDF\n")
        bin_dir = self.root / "bin"
        bin_dir.mkdir()
        pandoc = bin_dir / "pandoc"
        pandoc.write_text("#!/bin/sh\nexit 99\n", encoding="utf-8")
        pandoc.chmod(0o755)
        prefix = f"'{css.resolve()}' at line 2"
        close = f"Unsafe CSS in {prefix}: remove the HTML style closing sequence."
        imports = f"Unsupported CSS in {prefix}: @import is not allowed; list the stylesheet in 'output.html.custom_css'."
        remote = f"Unsupported CSS URL in {prefix}: %r; use a local file, data URL, or document fragment."
        missing = f"Invalid CSS resource in {prefix}: cannot read 'missing.svg'; use a readable file relative to the stylesheet."
        syntax = f"Invalid CSS in {prefix}: use a static URL or a well-formed CSS string."
        cases = (
            ('/* the HTML sequence </StYlE is not allowed */', close),
            ('main::after { content: "</style"; }', close),
            ('@IMPORT "local.css";', imports),
            (r'@\69mport url(local.css);', imports),
            ('main { background: url(http://example.invalid/art.svg); }', remote % 'http://example.invalid/art.svg'),
            ('main { background: URL("HTTPS://example.invalid/art.svg"); }', remote % 'HTTPS://example.invalid/art.svg'),
            ('main { background: image-set("//example.invalid/art.svg" 1x); }', remote % '//example.invalid/art.svg'),
            (r'main { background: u\72l(\2f\2f example.invalid/art.svg); }', remote % '//example.invalid/art.svg'),
            ('main { background: image-set(var(--source) 1x); }', syntax),
            ('main { background: url("missing.svg"); }', missing),
            ('main { background: url("unterminated); }', syntax),
        )
        for source, message in cases:
            css.write_text("/* fixture */\n" + source + "\n", encoding="utf-8")
            diagnostic = f"❌ {message}\n"
            for args in (("validate-config",), ("render", "--dry-run", "--json"), ("render",)):
                with self.subTest(source=source, command=args):
                    result = self.run_cli(*args, env={"PATH": f"{bin_dir}{os.pathsep}{os.environ['PATH']}"})
                    self.assertEqual(result.returncode, 1, result.stdout + result.stderr)
                    expected = ("", diagnostic) if "--json" in args else (diagnostic, "")
                    self.assertEqual((result.stdout, result.stderr), expected)
                    self.assertEqual(list(out.iterdir()), [pdf])
                    self.assertEqual(pdf.read_bytes(), b"unchanged PDF\n")

    def test_custom_css_does_not_change_pdf_or_epub_plans(self):
        stylesheet = self.root / "override.css"
        stylesheet.write_text("main { color: navy; }\n", encoding="utf-8")
        for target in ("pdf", "epub"):
            with self.subTest(target=target):
                self.config["output"]["formats"] = [target]
                self.config["output"].pop("html", None)
                _, original = self.single_job(target)
                self.config["output"]["html"] = {"custom_css": [stylesheet.name]}
                _, configured = self.single_job(target)
                self.assertEqual(configured, original)

    def test_invalid_reader_settings_reject_all_formats_without_writing(self):
        self.config["output"]["formats"] = ["pdf", "html", "epub"]
        styles = self.root / "styles"
        styles.mkdir()
        (styles / "valid.css").write_text("body {}\n", encoding="utf-8")
        (styles / "invalid.css").write_bytes(b"\xff")
        (styles / "not-a-file.css").mkdir()
        out = self.root / "out"
        out.mkdir()
        sentinel = out / "formats-test.pdf"
        sentinel.write_bytes(b"original publication\n")
        before = {path.name: path.read_bytes() for path in out.iterdir()}
        bad_path = "Invalid path in 'output.html.custom_css[{index}]': expected a readable UTF-8 CSS file ({path})"
        reader_only = "'{option}' requires 'output.html.reader: true' (got {value})"
        cases = (
            ({"theme": "no-such-theme"}, "'output.html.theme' must be one of: default, technical-compact, "
                                         "reading-comfortable, field-guide (got 'no-such-theme')"),
            ({"theme": 17}, "'output.html.theme' must be of type string (got 17)"),
            ({"custom_css": "styles/valid.css"}, "'output.html.custom_css' must be of type array (got 'styles/valid.css')"),
            ({"custom_css": [17]}, "'output.html.custom_css[0]' must be of type string (got 17)"),
            ({"custom_css": ["styles/valid.css", "styles/missing.css"]},
             bad_path.format(index=1, path=styles.resolve() / "missing.css")),
            ({"custom_css": ["styles/invalid.css"]},
             bad_path.format(index=0, path=styles.resolve() / "invalid.css")),
            ({"custom_css": ["styles/not-a-file.css"]},
             bad_path.format(index=0, path=styles.resolve() / "not-a-file.css")),
            ({"reader": False, "theme": "technical-compact"},
             reader_only.format(option="output.html.theme", value="'technical-compact'")),
            ({"reader": False, "custom_css": ["styles/valid.css"]},
             reader_only.format(option="output.html.custom_css", value="['styles/valid.css']")),
        )
        for html, message in cases:
            self.config["output"]["html"] = html
            diagnostic = f"❌ {message}\n"
            for args in (("validate-config",), ("render", "--dry-run", "--json"), ("render",)):
                with self.subTest(html=html, command=args):
                    result = self.run_cli(*args)
                    self.assertEqual(result.returncode, 1, result.stdout + result.stderr)
                    expected = ("", diagnostic) if "--json" in args else (diagnostic, "")
                    self.assertEqual((result.stdout, result.stderr), expected)
                    self.assertEqual({path.name: path.read_bytes() for path in out.iterdir()}, before)

    def test_html_artifact_named_by_format(self):
        _, job = self.single_job("html")
        self.assertTrue(str(job["pandoc"]["target"]["html"]).endswith("out/formats-test.html"))

    def test_reader_false_leaves_the_default_template(self):
        self.config["output"]["html"] = {"reader": False}
        _, job = self.single_job("html")
        argv = job["pandoc"]["argv"]
        self.assertEqual(job["side_effects"]["html"], {
            "reader": False, "template_note": False, "image_conversion": False,
            "theme": "default", "custom_css": [],
        })
        self.assertFalse(any("reader.html" in flag for flag in argv), argv)
        self.assertFalse(any(flag.endswith("/filters/reader-table-scroll.lua") for flag in argv), argv)
        self.assertIn("--section-divs", argv)
        self.assertIn("--embed-resources", argv)
        self.config["output"]["html"].update(theme="default", custom_css=[])
        _, explicit = self.single_job("html")
        self.assertEqual(explicit, job)

    def test_template_note_is_recorded_but_non_html_jobs_unchanged(self):
        self.config["pandoc"]["template"] = "book"
        self.config["output"]["formats"] = ["pdf", "html", "epub"]
        result = self.run_cli("render", "--dry-run", "--json")
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        plan = json.loads(result.stdout)
        by_format = {next(k for k in j["pandoc"]["target"] if k != "markdown"): j for j in plan["jobs"]}
        for target in ("pdf", "epub"):
            self.assertNotIn("html", by_format[target]["side_effects"])
            argv = by_format[target]["pandoc"]["argv"]
            self.assertFalse(any(flag.endswith("/filters/reader-table-scroll.lua") for flag in argv), argv)
        self.assertEqual(by_format["html"]["side_effects"]["html"]["template_note"], True)

    def test_unknown_html_field_is_rejected(self):
        self.config["output"]["html"] = {"reader": True, "pages": 2}
        result = self.run_cli("validate-config")
        self.assertEqual(result.returncode, 1)
        self.assertIn("disallowed fields: pages", result.stdout)

    def test_format_gated_files_stay_out_of_html(self):
        self.config["input"]["explicit_files"] = [
            {"file": "one.md", "formats": ["pdf"]},
            "two.md",
        ]
        result = self.run_cli("render", "--dry-run", "--json")
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        plan = json.loads(result.stdout)
        # macOS resolves /var to /private/var; the format gate is the assertion.
        self.assertEqual([Path(p).name for p in plan["chapters"]], ["two.md"])


@unittest.skipUnless(shutil.which("pandoc"), "requires a real pandoc")
class HtmlArtifactTest(unittest.TestCase):
    """The real render keeps the reader promises: structure, TOC, lazy images."""

    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        chapters = self.root / "chapters"
        chapters.mkdir()
        (chapters / "one.md").write_text(
            "# First\n\nHello.\n\n![a diagram](media/pic.png)\n\nBye.\n"
        )
        media = self.root / "chapters/media"
        media.mkdir()
        hot, path = tempfile.mkstemp(suffix=".png")
        with os.fdopen(hot, "wb") as fh:
            fh.write(b" fak_png ")
        shutil.copy(path, media / "pic.png")
        os.unlink(path)
        self.config = {
            "version": 1, "project": {"name": "formats", "base_dir": str(self.root)},
            "document": {"title": "Html Reader", "language": "en"},
            "input": {"chapters_dir": "chapters", "glob": "*.md", "order": "natural",
                      "explicit_files": []},
            "output": {"dir": "out", "suffix": "test", "keep_merged_markdown": False,
                       "formats": ["html"]},
            "pandoc": {"pdf_engine": "xelatex", "toc": True, "toc_depth": 2,
                       "number_sections": False, "resource_path": ["chapters", "chapters/media"]},
            "filters": {"emoji": {"enabled": False}, "mermaid": {"enabled": False},
                        "extra_lua_filters": []},
            "runtime": {"required_commands": ["pandoc"], "strict": True},
        }
        self.path = self.root / "skelepress.config.yaml"

    def run_cli(self, *args):
        self.path.write_text(json.dumps(self.config))
        return subprocess.run([str(ROOT / "bin/skelepress"), *args, "-c", str(self.path)],
                              capture_output=True, text=True,
                              env={**os.environ, "SKELEPRESS_LANG": "en"})

    def test_reader_artifact_structure(self):
        result = self.run_cli("render")
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        artifact = self.root / "out/html-reader-test.html"
        text = artifact.read_text(encoding="utf-8")
        # One self-contained artifact: the stylesheet travels inside the file.
        self.assertIn("skelepress reader", text)
        # The generated-with credit rides in the header and links the toolkit.
        self.assertIn('class="credit"', text)
        self.assertIn("github.com/pablobernardo/skelepress", text)
        self.assertIn('<html lang="en">', text)
        # Pandoc section divs and the populated sidebar TOC the reader navigates.
        self.assertIn("<section id=", text)
        self.assertIn('id="TOC"', text)
        self.assertIn("#content", text)
        # Images resolve and travel lazy: no external references remain.
        self.assertIn('loading="lazy"', text)
        self.assertIn('decoding="async"', text)
        self.assertIn("data:image/", text)
        # Nothing may reach back to the project tree: the artifact is all
        # the reader needs.
        self.assertNotIn("media/pic.png", text)

    def test_only_the_selected_preset_is_embedded_without_metadata_override(self):
        artifact = self.root / "out/html-reader-test.html"
        result = self.run_cli("render")
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)

        def get_styles():
            return re.findall(r"<style\b[^>]*>.*?</style>", artifact.read_text(encoding="utf-8"), re.S)

        base_styles = get_styles()
        self.assertEqual(len(base_styles), 1)
        self.assertNotIn("data-reader-preset", base_styles[0])

        # The layout belongs to output.html.theme, not the document metadata Pandoc reads.
        (self.root / "layout.yaml").write_text(
            "title: Html Reader\nreader-technical-compact: true\nreader-reading-comfortable: true\n",
            encoding="utf-8",
        )
        self.config["pandoc"]["metadata_file"] = "layout.yaml"
        for theme in ("default", "technical-compact", "reading-comfortable"):
            with self.subTest(theme=theme):
                self.config["output"]["html"] = {"theme": theme}
                result = self.run_cli("render")
                self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
                styles = get_styles()
                if theme == "default":
                    self.assertEqual(styles, base_styles)
                else:
                    self.assertEqual(len(styles), 2)
                    self.assertEqual(styles[0], base_styles[0])
                    self.assertTrue(styles[1].startswith(f'<style data-reader-preset="{theme}">'))
                self.assertEqual(list(artifact.parent.iterdir()), [artifact])

    def test_custom_css_is_self_contained_and_follows_the_selected_preset(self):
        styles = self.root / "styles"
        source_dir = styles / "nested"
        source_dir.mkdir(parents=True)
        (source_dir / "picture one.svg").write_text(
            '<svg xmlns="http://www.w3.org/2000/svg" width="7" height="9"/>', encoding="utf-8",
        )
        inline = "data:image/gif;base64,R0lGODlhAQABAAAAACw="
        (source_dir / "first.css").write_text(
            f'main {{ color: navy; background-image: url("picture%20one.svg"); }}\n'
            f'main h1 {{ background-image: url("{inline}"); }}\n'
            'main svg { fill: url(#accent); }\n'
            'main::before { content: "$title$ @import text"; }\n',
            encoding="utf-8",
        )
        (styles / "second.css").write_text("main { color: maroon; }\n", encoding="utf-8")
        self.config["output"]["html"] = {
            "theme": "technical-compact", "custom_css": ["styles/nested/first.css", "styles/second.css"],
        }
        result = self.run_cli("render")
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertEqual(result.stderr, "")
        self.assertNotIn("color: maroon", result.stdout)
        artifact = self.root / "out/html-reader-test.html"
        text = artifact.read_text(encoding="utf-8")
        head, _, _ = text.partition("</head>")
        markers = (
            "--ink: #1f2933", 'data-reader-preset="technical-compact"',
            "color: navy", "color: maroon",
        )
        positions = []
        for marker in markers:
            position = head.find(marker)
            self.assertGreaterEqual(position, 0, f"Missing style marker: {marker!r}")
            positions.append(position)
        self.assertEqual(positions, sorted(positions))
        self.assertIn('url("data:image/svg+xml;base64,', head)
        self.assertIn(inline, head)
        self.assertIn("url(#accent)", head)
        self.assertIn('content: "$title$ @import text"', head)
        self.assertNotIn("picture%20one.svg", head)
        self.assertEqual(list(artifact.parent.iterdir()), [artifact])

    def test_compact_and_comfortable_presets_embed_complete_palette_pairs(self):
        names = ("ink", "paper", "page-bg", "toc-hover", "accent", "rule", "code-bg")
        light = "#1f2933 #fdfdfc #f3f5f8 #e7ecf2 #35619c #d9d9d4 #f4f4f0"
        dark_by_theme = {
            "technical-compact": "#dbe4ee #1a2028 #131820 #232d3a #96c1f5 #2f3a47 #212a35",
            "reading-comfortable": "#e4dace #26221e #1e1b18 #342c25 #dbb28a #494038 #302923",
        }
        selectors = {
            "light": r"(?m)^:root\s*\{([^}]*)\}",
            "system dark": (r'@media\s*\(\s*prefers-color-scheme\s*:\s*dark\s*\)\s*\{\s*'
                            r':root:not\(\[data-theme="light"\]\)\s*\{([^}]*)\}'),
            "manual dark": r'html\[data-theme="dark"\]\s*\{([^}]*)\}',
        }

        for theme, dark in dark_by_theme.items():
            with self.subTest(theme=theme):
                self.config["output"]["html"] = {"theme": theme}
                result = self.run_cli("render")
                self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
                self.assertEqual(result.stderr, "")
                artifact = self.root / "out/html-reader-test.html"
                style = re.search(
                    rf'<style data-reader-preset="{theme}">(.*?)</style>',
                    artifact.read_text(encoding="utf-8"), re.S,
                )
                assert style is not None, f"missing {theme} preset stylesheet"
                maps = {}
                for entry, selector in selectors.items():
                    with self.subTest(entry=entry):
                        block = re.search(selector, style.group(1))
                        assert block is not None, f"missing {entry} palette"
                        # Parse the declarations so formatting is immaterial, but
                        # require exactly one declaration per palette token.
                        maps[entry] = [(key, value.strip()) for key, value in
                                       re.findall(r"--([\w-]+)\s*:\s*([^;]+);", block.group(1))
                                       if key in names]
                        values = (light if entry == "light" else dark).split()
                        self.assertCountEqual(maps[entry], [(key, values[i]) for i, key in enumerate(names)])
                if "system dark" in maps and "manual dark" in maps:
                    self.assertCountEqual(maps["system dark"], maps["manual dark"])
                self.assertEqual(list(artifact.parent.iterdir()), [artifact])

    def test_field_guide_preset_embeds_its_palette_after_the_base(self):
        self.config["output"]["html"] = {"theme": "field-guide"}
        result = self.run_cli("render")
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        artifact = self.root / "out/html-reader-test.html"
        text = artifact.read_text(encoding="utf-8")
        styles = re.findall(r"<style\b[^>]*>.*?</style>", text, re.S)
        # The base style stays first and intact; the preset follows it.
        self.assertEqual(len(styles), 2)
        self.assertNotIn("data-reader-preset", styles[0])
        self.assertTrue(styles[1].startswith('<style data-reader-preset="field-guide">'))
        for marker in ("--paper: #2a241c", "--page-bg: #221d16", "--ink: #e6ded2",
                       "--toc-hover: #352d23", "--accent: #d4a45f", "--rule: #454a3c",
                       "--code-bg: #332b21"):
            self.assertIn(marker, styles[1], f"missing field-guide palette token: {marker}")
        # The preset carries both dark entry points, like the base palette.
        self.assertIn("@media (prefers-color-scheme: dark)", styles[1])
        self.assertIn('html[data-theme="dark"]', styles[1])
        # Both dark maps must stay identical: a maintainer editing one copy
        # and not the other would produce conflicting dark colors (advisory
        # R2-003 of the 3.11.0 review cycle).
        media_match = re.search(
            r"@media \(prefers-color-scheme: dark\)\s*\{\s*:root:not\(\[data-theme=\"light\"\]\)\s*\{([^}]*)\}",
            styles[1])
        stored_match = re.search(
            r'html\[data-theme="dark"\]\s*\{([^}]*)\}',
            styles[1])
        self.assertIsNotNone(media_match, "the media-query dark block is missing")
        self.assertIsNotNone(stored_match, 'the html[data-theme="dark"] block is missing')
        assert media_match is not None and stored_match is not None
        self.assertEqual(" ".join(media_match.group(1).split()),
            " ".join(stored_match.group(1).split()),
            "the preset's two dark entry points disagree; keep them in sync")
        # Both-modes rule: the preset block carries its own light context;
        # it never redefines the default light paper.
        self.assertNotIn("--paper: #fdfdfc", styles[1])

    def test_field_guide_typography_rules_are_embedded(self):
        self.config["output"]["html"] = {"theme": "field-guide"}
        result = self.run_cli("render")
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        artifact = self.root / "out/html-reader-test.html"
        styles = re.findall(r"<style\b[^>]*>.*?</style>", artifact.read_text(encoding="utf-8"), re.S)
        preset = [s for s in styles if s.startswith('<style data-reader-preset="field-guide">')][0]
        # The procedure/checklist reading task is a layout contract, not only
        # a palette: step spacing, bold step markers, compact nested lists.
        for marker in ("--reader-step-gap: 2.6rem",
                       "main > section.level1 { padding-top: var(--reader-step-gap); }",
                       "main ol > li { margin-block: .45em; }",
                       "main ol > li::marker { font-weight: 700; }",
                       "main ol ol, main ul ul, main ol li ul, main ul li ol { margin-block: .25em; }"):
            self.assertIn(marker, preset, f"missing field-guide rule: {marker}")

    def test_wave2_reader_shell(self):
        result = self.run_cli("render")
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        artifact = self.root / "out/html-reader-test.html"
        text = artifact.read_text(encoding="utf-8")
        # Manual theme control: the toggle button and the attribute-based
        # palette switch, with the stored choice surviving a reload.
        self.assertIn("theme-toggle", text)
        self.assertIn('data-theme="dark"', text)
        self.assertIn("localStorage", text)
        # The chapter search box is a real input, not just CSS.
        self.assertIn('type="search"', text)
        self.assertIn("aria-label=", text)
        # The mobile drawer carries a second TOC container with its own id.
        self.assertIn("toc-drawer", text)
        self.assertIn('id="TOC-drawer"', text)
        # Render deferral is guarded by a support query, never unconditional.
        self.assertIn("@supports (content-visibility: auto)", text)
        self.assertIn("contain-intrinsic-size", text)
        # On wide screens the sidebar spans the full height with its own
        # fold button inside it, and the reading bar belongs to the content
        # column: after the sidebar, before the title over the sheet.
        self.assertIn('class="reader-bar"', text)
        self.assertGreater(text.index('class="reader-bar"'), text.index('class="layout"'))
        self.assertLess(text.index('class="reader-bar"'), text.index('class="content-title"'))
        self.assertIn('class="sidebar-fold"', text)
        self.assertLess(text.index('sidebar-fold'), text.index('class="masthead"'))
        self.assertIn('aria-label="Hide the side contents panel"', text)
        # The expand icon restores the folded sidebar; script-owned visibility.
        self.assertIn('class="expand-sidebar"', text)
        self.assertIn('aria-label="Show the side contents panel"', text)
        # No bar toggle on narrow screens: the drawer's own summary is the
        # single control for that panel, so no duplicate hamburger exists.
        self.assertNotIn('class="sidebar-toggle"', text)
        # Script-owned controls hide themselves without script: the bootstrap
        # marks <html> as .js and the CSS keeps the bar and fold button out of
        # the no-JS document (advisory R3-004).
        self.assertIn('document.documentElement.classList.add("js")', text)
        self.assertIn("html:not(.js) .reader-bar", text)
        self.assertIn("html:not(.js) .sidebar-fold", text)
        # Navigation is per chapter: the script installs a pager at the end of
        # each top-level section; no single document-ending pager exists.
        self.assertNotIn('class="pager" hidden', text)
        self.assertIn("installPager", text)
        # Chapter mode is an explicit script-applied choice, and its hiding
        # rules never apply when the script is absent.
        self.assertIn("mode-toggle", text)
        self.assertIn('aria-pressed="false"', text)
        self.assertIn("main.chapter-mode > section[id]", text)
        self.assertNotIn('class="chapter-mode"', text)
        # Chapter mode is the default shape: the script applies it unless a
        # stored scroll choice says otherwise.
        self.assertIn('!== "scroll"', text)
        # The search box takes keyboard rails: arrows walk the results.
        self.assertIn("ArrowDown", text)
        self.assertIn("ArrowUp", text)
        # The view switch is one fixed stacked-sheets icon; the highlight
        # (aria-pressed styling) carries the mode, not the icon.
        self.assertIn('aria-label="Switch between chapter view and full view"', text)
        self.assertIn("view-icon", text)
        self.assertNotIn("view-icon view-full", text)
        self.assertIn('.mode-toggle[aria-pressed="true"]', text)

    def test_reader_false_artifact_has_no_reader_shell(self):
        self.config["output"]["html"] = {"reader": False}
        with (self.root / "chapters/one.md").open("a", encoding="utf-8") as chapter:
            chapter.write("\n| Format | Purpose |\n| ------ | ------- |\n| HTML | Reading |\n")
        result = self.run_cli("render")
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        artifact = self.root / "out/html-reader-test.html"
        text = artifact.read_text(encoding="utf-8")
        self.assertNotIn("skelepress reader", text)
        self.assertNotIn("reader-table-scroll", text)
        self.assertIn("<table>", text)
        # The document itself is still a complete html publication.
        self.assertIn("<h1", text)
        self.assertIn('loading="lazy"', text)


if __name__ == "__main__":
    unittest.main(verbosity=2)
