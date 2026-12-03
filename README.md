# Skelepress

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/brand/logo/skelepress-logo-white.svg">
  <img src="docs/brand/logo/skelepress-logo-dark.svg" alt="Skelepress" width="360">
</picture>

---

[![CI](https://github.com/pablobernardo/skelepress/actions/workflows/ci.yml/badge.svg)](https://github.com/pablobernardo/skelepress/actions/workflows/ci.yml)

Agnostic toolkit for generating PDFs and EPUBs with Pandoc via a CLI (`skelepress`) using declarative configuration per consumer repository (`skelepress.config.yaml`).

## What it does

- **PDF and EPUB from one configuration.** Declare the chapters once and render a typeset PDF, a reflowable EPUB3, or both in a single invocation — see the [usage guide](docs/user/usage.md).
- **Books with built-in styles.** `skelepress book` turns a manifest — one volume or a multi-volume series — into a book, with eight shipped styles from A4 to KDP trim sizes — see the [books guide](docs/user/books.md#built-in-book-styles).
- **Quick drafts without a configuration.** `skelepress draft notas.md` renders loose Markdown through the same pipeline, so a throwaway PDF needs no `skelepress.config.yaml`.
- **Checked before it renders.** `skelepress doctor` verifies the toolchain and `skelepress validate-config` applies the schema, so a bad configuration never reaches Pandoc.

## Install

On macOS or Linux, no clone and no token:

```bash
curl -fsSL https://raw.githubusercontent.com/pablobernardo/skelepress/main/scripts/delivery/install.sh | bash
```

It installs the latest release into `~/.local/share/skelepress/versions/<tag>` behind a
`current` pointer and links `skelepress` into `~/.local/bin`; `skelepress update`
replaces it later. Piping a script into a shell is a choice, not a requirement, so if
you would rather read it first:

```bash
curl -fsSLO https://raw.githubusercontent.com/pablobernardo/skelepress/main/scripts/delivery/install.sh
less install.sh
bash install.sh
```

Then `skelepress doctor` checks that `pandoc`, a TeX engine and `mmdc` are where the
toolkit expects them. System dependencies are in [the installation guide](docs/user/install.md).

## First render and main commands

Start with a `skelepress.config.yaml` for your repository; the
[examples](docs/user/usage.md#examples-in-this-repository) show complete configurations
and the documents they render.

```bash
skelepress doctor                              # check the local toolchain
skelepress validate-config -c skelepress.config.yaml  # validate a configuration
skelepress render -c skelepress.config.yaml           # produce the PDF
skelepress render -c skelepress.config.yaml --formats html  # or one format for this run
```

`skelepress --help` lists every command; [the usage guide](docs/user/usage.md)
documents them, including CI integration for consuming repositories.

## Optional agent skill

The [documentation-to-PDF skill](skills/skelepress-documentation/SKILL.md) uses the
Agent Skills format to guide compatible agents through existing Markdown,
configuration, preflight and PDF review.
See [skill installation](docs/user/install.md#optional-agent-skill); it does not install
the toolkit or its system dependencies.

## Documentation

[Read the documentation](https://press.skele.foo/) for installation and usage guides.

The full index, with one line per document and the question it answers, is
[`docs/README.md`](docs/README.md). The three starting points are
[`docs/user/install.md`](docs/user/install.md),
[`docs/user/usage.md`](docs/user/usage.md) and
[`docs/dev/architecture.md`](docs/dev/architecture.md).

## Contributing

Setup, tests, commit conventions and the rules that keep this toolkit reusable are
in [CONTRIBUTING.md](CONTRIBUTING.md).

## Built with Gentle AI

The 2.0.0 refactor of this toolkit was built with [Gentle AI](https://github.com/Gentleman-Programming/gentle-ai#built-with-gentle-ai).

<a href="https://github.com/Gentleman-Programming/gentle-ai">
  <img width="220" src="https://raw.githubusercontent.com/Gentleman-Programming/gentle-ai/main/docs/assets/brand/built-with-gentle-ai.png" alt="Built with Gentle-AI" />
</a>

This acknowledgement does not imply official affiliation or endorsement by Gentle AI, Gentle Shell or Pi.

## License

MIT.

## Author

Pablo Bernardo — https://github.com/pablobernardo
