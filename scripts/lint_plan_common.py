"""Shared markdown view for the plan linters.

Both plan linters must judge the same text a reader sees, so they share one
view: line endings normalised, HTML comments removed, and fenced code removed
the way CommonMark detects it (backtick or tilde fences, up to three spaces of
indent, a closing fence at least as long, an unclosed fence running to the end).
Tables are parsed the way GitHub renders them: up to three leading spaces, a
separator row after the header, rows until a blank line, and backslash-escaped
pipes kept inside their cell. Indented code (four or more spaces) is not a table.
"""

from __future__ import annotations

import re
import unicodedata

_FENCE_OPEN = re.compile(r"^ {0,3}(`{3,}|~{3,})(.*)$")
_SEPARATOR = re.compile(r"^ {0,3}\|?\s*:?-{3,}:?\s*(\|\s*:?-{3,}:?\s*)*\|?\s*$")
_CONFUSABLES = str.maketrans(
    {
        # Cyrillic and Greek letters that render like Latin ones.
        "а": "a", "е": "e", "о": "o", "р": "p", "с": "c", "х": "x", "у": "y", "к": "k",
        "м": "m", "н": "h", "т": "t", "в": "b", "і": "i", "ј": "j", "ѕ": "s", "ь": "b",
        "А": "A", "В": "B", "Е": "E", "К": "K", "М": "M", "Н": "H", "О": "O", "Р": "P",
        "С": "C", "Т": "T", "Х": "X", "У": "Y", "І": "I", "Ј": "J", "Ѕ": "S",
        "α": "a", "ο": "o", "ν": "v", "ρ": "p", "τ": "t", "ι": "i", "κ": "k", "υ": "u",
        "Α": "A", "Β": "B", "Ε": "E", "Ζ": "Z", "Η": "H", "Ι": "I", "Κ": "K", "Μ": "M",
        "Ν": "N", "Ο": "O", "Ρ": "P", "Τ": "T", "Χ": "X", "Υ": "Y",
    }
)


def lint_view(text: str) -> str:
    """The text a reader sees: CRLF folded, HTML comments and fenced code removed."""
    text = text.replace("\r\n", "\n").replace("\r", "\n")
    text = re.sub(r"(?s)<!--.*?(?:-->|\Z)", "", text)
    out: list[str] = []
    fence: tuple[str, int] | None = None
    for line in text.split("\n"):
        if fence is None:
            match = _FENCE_OPEN.match(line)
            if match and not (match.group(1)[0] == "`" and "`" in match.group(2)):
                fence = (match.group(1)[0], len(match.group(1)))
                continue
            out.append(line)
        else:
            closing = re.match(rf"^ {{0,3}}({re.escape(fence[0])}{{{fence[1]},}})\s*$", line)
            if closing:
                fence = None
    return "\n".join(out)


def skeleton(value: str) -> str:
    """Casefolded, NFKC text with invisible characters removed and look-alike letters folded to Latin."""
    value = unicodedata.normalize("NFKC", value).translate(_CONFUSABLES)
    value = "".join(ch for ch in value if unicodedata.category(ch) not in {"Cf", "Cc"} or ch in "\t ")
    return value.replace(" ", " ").strip().casefold()


def split_cells(line: str) -> list[str]:
    """Cells of one table line; a backslash-escaped pipe stays inside its cell."""
    body = line.strip(" \t ")
    if body.startswith("|"):
        body = body[1:]
    if body.endswith("|") and not body.endswith("\\|"):
        body = body[:-1]
    cells, current, escaped = [], [], False
    for ch in body:
        if escaped:
            current.append(ch)
            escaped = False
        elif ch == "\\":
            current.append(ch)
            escaped = True
        elif ch == "|":
            cells.append("".join(current).strip())
            current = []
        else:
            current.append(ch)
    cells.append("".join(current).strip())
    return cells


def parse_tables(text: str) -> list[tuple[list[str], list[list[str]]]]:
    """Every table in text as (header cells, body rows); text should already be a lint_view."""
    lines = text.split("\n")
    tables = []
    i = 0
    while i < len(lines) - 1:
        if "|" in lines[i] and re.match(r"^ {0,3}\S", lines[i]) and _SEPARATOR.match(lines[i + 1]):
            header = split_cells(lines[i])
            rows = []
            j = i + 2
            while j < len(lines) and lines[j].strip() and "|" in lines[j] and re.match(r"^ {0,3}\S", lines[j]):
                rows.append(split_cells(lines[j]))
                j += 1
            tables.append((header, rows))
            i = j
        else:
            i += 1
    return tables


def section(text: str, heading: str) -> str:
    """Text under the single heading line equal to heading, up to the next heading of the same or higher level."""
    level = len(heading) - len(heading.lstrip("#"))
    lines = text.split("\n")
    starts = [i for i, line in enumerate(lines) if re.match(r"^ {0,3}" + re.escape(heading) + r"\s*$", line)]
    if len(starts) != 1:
        return ""
    body = []
    for line in lines[starts[0] + 1 :]:
        if re.match(rf"^ {{0,3}}#{{1,{level}}}\s", line):
            break
        body.append(line)
    return "\n".join(body)


def sections(text: str, heading: str) -> int:
    return sum(1 for line in text.split("\n") if re.match(r"^ {0,3}" + re.escape(heading) + r"\s*$", line))
