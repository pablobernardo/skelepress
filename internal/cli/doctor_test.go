package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const doctorUsage = "  skelepress doctor -c <skelepress.config.yaml>\n" +
	"  skelepress doctor --config <skelepress.config.yaml>\n"

func TestDoctorArguments(t *testing.T) {
	t.Setenv("SKELEPRESS_LANG", "en")
	project := t.TempDir()
	writeValidationFile(t, filepath.Join(project, "skelepress.config.yaml"), []byte("not a fallback"), 0600)
	const required = "❌ You must provide -c <skelepress.config.yaml>\n"
	const unknown = "❌ Unknown argument: …\n" + doctorUsage
	for _, tc := range []struct {
		name, out string
		args      []string
	}{
		{"no config discovery", required, nil},
		{"missing operand", required, []string{"-c"}},
		{"last operand empty", required, []string{"-c", "skelepress.config.yaml", "--config", ""}},
		{"missing file", "❌ Invalid path in '-c': …\n", []string{"--config", "not selected.yaml"}},
		{"no format override", unknown, []string{"-c", "skelepress.config.yaml", "--formats", "pdf"}},
		{"no JSON", unknown, []string{"--json"}},
		{"no positional config", unknown, []string{"private path\x1b"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertValidationCommand(t, "", project, 1, tc.out, append([]string{"doctor"}, tc.args...)...)
		})
	}
	t.Run("top-level help", func(t *testing.T) {
		assertValidationCommand(t, "", project, 0, prototypeUsage+"  skelepress locale show\n"+validateConfigUsage+doctorUsage, "--help")
	})
}

func TestDoctorAvailability(t *testing.T) {
	base, err := os.ReadFile("../../tests/fixtures/valid-missing-template.config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	const runtimeBlock = "runtime:\n  required_commands:\n    - pandoc\n  strict: true\n"
	if !strings.Contains(string(base), runtimeBlock) {
		t.Fatal("doctor fixture runtime block changed")
	}
	const ok = "✅ Checked only PATH availability for listed commands, not render readiness.\n"
	const missing = "❌ Doctor detected missing dependencies:\n"
	const warn = "⚠️  Doctor warnings: missing dependencies (runtime.strict=false):\n"
	const proceed = "Continuing because runtime.strict=false\n"
	const guidance = "Make the listed tools executable and available on PATH. Only PATH availability was checked, not render readiness.\n"
	const tex = "A TeX engine is required to render a PDF; runtime.strict=false cannot waive it.\n"
	for _, tc := range []struct {
		name, list, strict, format, locale, out, pathMode string
		engine, available                                 string
		code                                              int
	}{
		{"absolute PATH finds tool without executing it", "[custom.tool+1]", "true", "epub", "en", ok, "", "", "", 0},
		{"relative PATH finds tool without executing it", "[custom.tool+1]", "true", "epub", "en", ok, "relative", "", "", 0},
		{"mixed PATH distinguishes executable, non-executable and missing tools", "[custom.tool+1, absolute-only, not-executable, absent-tool]", "true", "epub", "en", missing + "   - not-executable\n   - absent-tool\n" + guidance, "mixed", "", "", 1},
		{"strict missing in declaration order", "[z-missing, custom.tool+1, a_missing]", "true", "epub", "en", missing + "   - z-missing\n   - a_missing\n" + guidance, "", "", "", 1},
		{"lax still warns", "[z-missing, a_missing]", "false", "epub", "en", warn + "   - z-missing\n   - a_missing\n" + proceed + guidance, "", "", "", 0},
		{"localized warning", "[z-missing]", "false", "epub", "es", "⚠️  Avisos de doctor: faltan dependencias (runtime.strict=false):\n   - z-missing\nSe continúa porque runtime.strict=false\nHaz que las herramientas de la lista sean ejecutables y estén disponibles en PATH. Solo se comprobó su disponibilidad en PATH, no si se puede renderizar.\n", "", "", "", 0},
		{"invalid name redacted even in lax mode", `['private/name']`, "false", "", "en", "❌ Invalid command name in runtime.required_commands: …\n", "", "", "", 1},
		{"absent runtime", "", "", "", "en", "❌ In 'root' required fields are missing: runtime\n", "", "", "", 1},
		{"absent commands", "", "true", "", "en", "❌ In 'runtime' required fields are missing: required_commands\n", "", "", "", 1},
		{"empty commands for non-PDF formats", "[]", "true", "epub, html", "en", ok, "", "", "", 0},
		{"blank entries ignored", `[' ', '']`, "true", "epub", "es", "✅ Solo se comprobó la disponibilidad en PATH de los comandos de la lista, no si se puede renderizar.\n", "", "", "", 0},
		{"explicit PDF engine not waivable", "[xelatex]", "false", "pdf", "en", tex + missing + "   - xelatex\n" + guidance, "", "", "pandoc", 1},
		{"omitted formats preserve PDF severity", "[xelatex]", "false", "", "en", tex + missing + "   - xelatex\n" + guidance, "", "", "pandoc", 1},
		{"EPUB engine is an ordinary listed command", "[xelatex]", "false", "epub", "en", warn + "   - xelatex\n" + proceed + guidance, "", "", "", 0},
		{"other TeX name is an ordinary listed command", "[lualatex]", "false", "pdf", "en", warn + "   - lualatex\n" + proceed + guidance, "", "", "pandoc xelatex", 0},
		{"malformed YAML", "[unclosed", "true", "", "en", "❌ Invalid YAML\n", "", "", "", 1},
		{"EPUB repeats explicit misses in order", "[one, two, one]", "false", "epub", "en", warn + "   - one\n   - two\n   - one\n" + proceed + guidance, "", "", "", 0},
		{"HTML repeats explicit Pandoc", "[pandoc, one, pandoc]", "true", "html", "en", missing + "   - pandoc\n   - one\n   - pandoc\n" + guidance, "", "", "", 1},
		{"PDF repeats only explicit misses", "[one, pandoc, two, one, xelatex, pandoc, xelatex]", "false", "pdf", "en", warn + "   - one\n   - two\n   - one\n" + proceed + guidance, "", "", "pandoc xelatex", 0},
		{"mixed PDF merges both mandatory tools in place", "[xelatex, one, pandoc, one, xelatex, pandoc]", "false", "html, pdf", "en", tex + missing + "   - xelatex\n   - one\n   - pandoc\n   - one\n" + guidance, "", "", "", 1},
		{"default PDF needs both tools with an empty list", "[]", "true", "", "en", missing + "   - pandoc\n   - xelatex\n" + guidance, "", "", "", 1},
		{"available derived tools are not executed", "[]", "true", "pdf", "en", ok, "relative", "", "pandoc xelatex", 0},
		{"Pandoc alone is fatal in lax mixed formats", "[]", "false", "html, pdf", "en", missing + "   - pandoc\n" + guidance, "", "", "xelatex", 1},
		{"configured engine alone is fatal without fallback", "[]", "false", "epub, pdf", "en", tex + missing + "   - lualatex\n" + guidance, "", "lualatex", "pandoc xelatex", 1},
		{"configured engine is accepted by name", "[]", "true", "pdf", "en", ok, "", "lualatex", "pandoc lualatex", 0},
		{"declared misses precede derived misses", "[custom-missing]", "false", "pdf", "en", tex + missing + "   - custom-missing\n   - pandoc\n   - xelatex\n" + guidance, "", "", "", 1},
		{"overlapping Pandoc retains declaration order and becomes fatal", "[z-missing, xelatex, pandoc, pandoc, a_missing]", "false", "pdf", "en", missing + "   - z-missing\n   - pandoc\n   - a_missing\n" + guidance, "", "", "xelatex", 1},
		{"localized missing derived engine", "[]", "false", "pdf", "es", "Se necesita un motor TeX para generar el PDF; runtime.strict=false no puede omitirlo.\n❌ Doctor detectó dependencias faltantes:\n   - xelatex\nHaz que las herramientas de la lista sean ejecutables y estén disponibles en PATH. Solo se comprobó su disponibilidad en PATH, no si se puede renderizar.\n", "", "", "pandoc", 1},
		{"engine path redacted instead of probed", "[]", "false", "pdf", "en", "❌ Invalid command name in pandoc.pdf_engine: …\n", "", "tools/custom.tool+1", "pandoc", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project := qualifiedValidationProject(t)
			bin := filepath.Join(project, "tools")
			stub := []byte("#!/bin/sh\nprintf ran > doctor-sentinel\nexit 9\n")
			writeValidationFile(t, filepath.Join(bin, "custom.tool+1"), stub, 0700)
			for name := range strings.FieldsSeq(tc.available) {
				writeValidationFile(t, filepath.Join(bin, name), stub, 0700)
			}
			writeValidationFile(t, filepath.Join(project, "chapters", "one.md"), []byte("# One\n"), 0600)
			path := bin
			switch tc.pathMode {
			case "relative":
				path = "tools"
			case "mixed":
				absolute := filepath.Join(project, "absolute-bin")
				writeValidationFile(t, filepath.Join(absolute, "absolute-only"), stub, 0700)
				writeValidationFile(t, filepath.Join(bin, "not-executable"), stub, 0600)
				path = "tools" + string(os.PathListSeparator) + absolute
			}
			t.Setenv("PATH", path)
			t.Setenv("GODEBUG", "execerrdot=1") // Exercise relative lookup with Go's guard enabled.
			t.Setenv("SKELEPRESS_LANG", tc.locale)
			t.Setenv("SKELEPRESS_FORMATS", "epub") // Must not override PDF severity.
			var block string
			if tc.strict != "" {
				block = "runtime:\n  strict: " + tc.strict + "\n"
				if tc.list != "" {
					block += "  required_commands: " + tc.list + "\n"
				}
			}
			yaml := strings.Replace(string(base), runtimeBlock, block, 1)
			if tc.format != "" {
				yaml = strings.Replace(yaml, "output:\n", "output:\n  formats: ["+tc.format+"]\n", 1)
			}
			if tc.engine != "" {
				yaml = strings.Replace(yaml, "pdf_engine: xelatex", "pdf_engine: "+tc.engine, 1)
			}
			writeValidationFile(t, filepath.Join(project, "selected config.yaml"), []byte(yaml), 0600)
			assertValidationCommand(t, "", project, tc.code, tc.out, "doctor", "-c", "not selected.yaml", "--config", "selected config.yaml")
		})
	}
}
