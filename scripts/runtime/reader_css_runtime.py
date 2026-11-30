"""Validate and prepare reader styles without exposing author CSS to Pandoc.

The scanner follows CSS string, escape, comment and URL token boundaries. CSS
is not parsed as template code: Pandoc sees only tool-generated asset stubs,
which its existing resource pipeline turns into data URLs. The original rules
are then inserted into the rendered HTML, one style element per source file.
"""
from __future__ import annotations

import re
from dataclasses import dataclass
from pathlib import Path
from urllib.parse import quote, unquote

from i18n_runtime import t
from schema_runtime import resolve_from_base


class ReaderCssError(Exception):
    """Localized configuration or embedding failure."""


@dataclass(frozen=True)
class Resource:
    content: bytes
    suffix: str
    fragment: str
    function: str | None


@dataclass
class Style:
    parts: list[str | Resource]


_SPACE = " \t\n"
_HEX = "0123456789abcdefABCDEF"
_STYLE_CLOSE = re.compile(r"</style", re.IGNORECASE | re.ASCII)
_SCHEME = re.compile(r"[a-z][a-z0-9+.-]*:", re.IGNORECASE | re.ASCII)
_CONTROLS = "".join(map(chr, range(33)))
_STRING_URL_FUNCTIONS = {"image", "image-set", "-webkit-image-set"}
_STATIC_IMAGE_FUNCTIONS = _STRING_URL_FUNCTIONS | {
    "linear-gradient", "radial-gradient", "conic-gradient", "repeating-linear-gradient",
    "repeating-radial-gradient", "repeating-conic-gradient", "cross-fade", "-webkit-cross-fade",
    "element", "type", "calc", "min", "max", "clamp",
}


def _escape(css: str, start: int) -> tuple[str, int]:
    """Decode a CSS escape, consuming the optional space after its hex digits."""
    i = start + 1
    if i == len(css):
        return "\ufffd", i
    end = i
    while end < min(i + 6, len(css)) and css[end] in _HEX:
        end += 1
    if end == i:
        return ("" if css[i] == "\n" else css[i]), i + 1
    value = int(css[i:end], 16)
    if end < len(css) and css[end] in _SPACE:
        end += 1
    return (chr(value) if 0 < value <= 0x10FFFF and not 0xD800 <= value <= 0xDFFF else "\ufffd"), end


def _name_char(char: str) -> bool:
    return char.isalnum() or char in "_-" or ord(char) >= 128


def _name(css: str, start: int) -> tuple[str, int]:
    i = start
    decoded = []
    while i < len(css):
        char = css[i]
        if char == "\\" and css[i + 1:i + 2] != "\n":
            char, i = _escape(css, i)
        elif _name_char(char):
            i += 1
        else:
            break
        decoded.append(char)
    return "".join(decoded).lower(), i


class _Stylesheet:
    def __init__(self, path: Path, css: str):
        self.path = path
        # Apply CSS input preprocessing in addition to read_text's CR/CRLF handling.
        self.css = css.replace("\f", "\n").replace("\x00", "\ufffd")
        self.parts: list[str | Resource] = []
        self.copied = 0

    def _error(self, offset: int, key: str, fallback: str, **values: object) -> ReaderCssError:
        return ReaderCssError(t(key, fallback, path=self.path, line=self.css.count("\n", 0, offset) + 1, **values))

    def _syntax(self, offset: int) -> ReaderCssError:
        return self._error(
            offset, "validate.error.html_css_syntax",
            "Invalid CSS in '{path}' at line {line}: use a static URL or a well-formed CSS string.",
        )

    def _string(self, start: int) -> tuple[str, int]:
        css = self.css
        i = start + 1
        decoded = []
        while i < len(css):
            char = css[i]
            if char == css[start]:
                return "".join(decoded), i + 1
            if char == "\\":
                char, i = _escape(css, i)
            elif char == "\n":
                break
            else:
                i += 1
            decoded.append(char)
        raise self._syntax(start)

    def _comment_end(self, start: int) -> int:
        end = self.css.find("*/", start + 2)
        return len(self.css) if end == -1 else end + 2

    def _ignore_space(self, i: int, *, comments: bool = False) -> int:
        css = self.css
        while i < len(css):
            if css[i] in _SPACE:
                i += 1
            elif comments and css.startswith("/*", i):
                i = self._comment_end(i)
            else:
                break
        return i

    def _url(self, start: int, body: int, name: str) -> tuple[str, int]:
        css = self.css
        i = self._ignore_space(body, comments=(name == "src"))
        if css[i:i + 1] in ('"', "'"):
            value, end = self._string(i)
            i = self._ignore_space(end, comments=True)
            if css[i:i + 1] == ")":
                return value, i + 1
            raise self._syntax(start)
        if name == "src":
            raise self._syntax(start)

        decoded = []
        while i < len(css):
            char = css[i]
            if char in _SPACE:
                i = self._ignore_space(i)
            if css[i:i + 1] == ")":
                return "".join(decoded), i + 1
            if char == "\\" and css[i + 1:i + 2] not in ("", "\n"):
                char, i = _escape(css, i)
            elif char in _SPACE + "\\\"'(" or ord(char) < 32 or ord(char) == 127:
                break
            else:
                i += 1
            decoded.append(char)
        raise self._syntax(start)

    def _replace(self, start: int, end: int, part: str | Resource) -> None:
        self.parts.extend((self.css[self.copied:start], part))
        self.copied = end

    def _resource(self, start: int, end: int, value: str, *, function: str | None = None) -> None:
        # URL parsing ignores tabs/newlines and leading/trailing ASCII controls.
        # Check normalized syntax before any filesystem operation.
        address = value.replace("\t", "").replace("\n", "").strip(_CONTROLS)
        if address.lower().startswith("data:") or address.startswith("#"):
            return
        if _SCHEME.match(address) or address.replace("\\", "/").startswith("//"):
            raise self._error(
                start, "validate.error.html_css_remote",
                "Unsupported CSS URL in '{path}' at line {line}: {url}; use a local file, data URL, or document fragment.",
                url=repr(value),
            )
        file_name, _, fragment = address.partition("#")
        try:
            file_path = self.path.parent / unquote(file_name.partition("?")[0], errors="strict")
            if not file_path.is_file():
                raise OSError
            content = file_path.read_bytes()
        except (OSError, RuntimeError, ValueError):
            raise self._error(
                start, "validate.error.html_css_resource",
                "Invalid CSS resource in '{path}' at line {line}: cannot read {url}; use a readable file relative to the stylesheet.",
                url=repr(value),
            ) from None
        suffix = file_path.suffix if re.fullmatch(r"\.[A-Za-z0-9]+", file_path.suffix) else ""
        self._replace(start, end, Resource(content, suffix, quote(fragment, safe="%:/?+"), function))

    def prepare(self) -> Style:
        css = self.css
        close = _STYLE_CLOSE.search(css)
        if close:
            raise self._error(
                close.start(), "validate.error.html_css_style_close",
                "Unsafe CSS in '{path}' at line {line}: remove the HTML style closing sequence.",
            )

        i = 0
        blocks: list[tuple[str, str]] = []
        while i < len(css):
            char = css[i]
            string_url = bool(blocks and blocks[-1][1] in _STRING_URL_FUNCTIONS)
            if css.startswith("/*", i):
                end = self._comment_end(i)
                # Source-map directives are tooling, not styles, and can fetch
                # URLs in developer tools. Keep the CSS comment boundary.
                if re.match(r"[\t ]*[#@][\t ]*sourceMappingURL\s*=", css[i + 2:end]):
                    self._replace(i, end, "/**/")
                i = end
            elif char in ('"', "'"):
                value, end = self._string(i)
                if string_url:
                    self._resource(i, end, value)
                i = end
            elif char == "@":
                name, end = _name(css, i + 1)
                if name == "import":
                    raise self._error(
                        i, "validate.error.html_css_import",
                        "Unsupported CSS in '{path}' at line {line}: @import is not allowed; "
                        "list the stylesheet in 'output.html.custom_css'.",
                    )
                i = end
            elif char in "([{":
                blocks.append(({"(": ")", "[": "]", "{": "}"}[char], ""))
                i += 1
            elif char in ")]}":
                if blocks and blocks[-1][0] == char:
                    blocks.pop()
                i += 1
            else:
                name, end = _name(css, i)
                if not name or css[end:end + 1] != "(":
                    i = max(i + 1, end)
                elif name in {"url", "src"}:
                    value, end = self._url(i, end + 1, name)
                    self._resource(i, end, value, function=name)
                    i = end
                else:
                    if string_url and name not in _STATIC_IMAGE_FUNCTIONS:
                        raise self._syntax(i)
                    blocks.append((")", name))
                    i = end + 1
        self.parts.append(css[self.copied:])
        return Style(self.parts)


def prepare_stylesheets(base: Path, paths: list[str]) -> list[Style]:
    """The validation and execution entry point, with no writes or network I/O."""
    styles = []
    for index, raw_path in enumerate(paths):
        path: str | Path = raw_path
        try:
            path = resolve_from_base(base, raw_path)
            if not path.is_file():
                raise OSError
            css = path.read_text(encoding="utf-8-sig")
        except (OSError, RuntimeError, ValueError):
            raise ReaderCssError(t(
                "validate.error.html_custom_css_file",
                "Invalid path in 'output.html.custom_css[{index}]': expected a readable UTF-8 CSS file ({path})",
                index=index, path=path,
            )) from None
        styles.append(_Stylesheet(path, css).prepare())
    return styles


_ASSET_START = "<!-- skelepress: reader CSS assets start -->"
_ASSET_END = "<!-- skelepress: reader CSS assets end -->"
_EMBEDDED_SRC = re.compile(r'<img\b[^>]*?\ssrc="(data:[a-zA-Z0-9./+_-]+;base64,[A-Za-z0-9+/=]*)"[^>]*>')


def _embed_error(path: Path) -> ReaderCssError:
    return ReaderCssError(t(
        "render.error.html_css_embed",
        "Could not embed custom reader CSS in '{path}'; check the reader template and Pandoc output.",
        path=path,
    ))


def stage_template(original: Path, scratch: Path, styles: list[Style]) -> Path:
    """Make a trusted template copy with byte snapshots for --embed-resources."""
    template = original.read_text(encoding="utf-8")
    if template.count("\n</head>") != 1:
        raise _embed_error(original)
    tags = []
    for style in styles:
        for part in style.parts:
            if isinstance(part, Resource):
                asset = scratch / f"asset-{len(tags)}{part.suffix}"
                asset.write_bytes(part.content)
                tags.append(f'<img src="{asset.as_uri()}" alt="">')
    start = "\n".join((_ASSET_START, *tags, _ASSET_END, "</head>"))
    staged = scratch / original.name
    staged.write_text(template.replace("\n</head>", "\n" + start), encoding="utf-8")
    return staged


def insert_styles(rendered: Path, styles: list[Style]) -> None:
    """Replace the trusted resource stubs with prepared styles, not template code."""
    html = rendered.read_text(encoding="utf-8")
    if html.count(_ASSET_START) != 1 or html.count(_ASSET_END) != 1:
        raise _embed_error(rendered)
    head, _, rest = html.partition(_ASSET_START)
    stubs, end, tail = rest.partition(_ASSET_END)
    urls = _EMBEDDED_SRC.findall(stubs)
    if not end or len(urls) != sum(isinstance(part, Resource) for style in styles for part in style.parts):
        raise _embed_error(rendered)
    assets = iter(urls)
    style_tags = []
    for style in styles:
        fragments = []
        for part in style.parts:
            if isinstance(part, Resource):
                data = next(assets)
                if part.fragment:
                    data += "#" + part.fragment
                uri = f'"{data}"'
                fragments.append(f"{part.function}({uri})" if part.function else uri)
            else:
                fragments.append(part)
        style_tags.append("<style>\n" + "".join(fragments) + "\n</style>")
    rendered.write_text(head + "\n".join(style_tags) + tail, encoding="utf-8")
