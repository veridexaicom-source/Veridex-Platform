"""Mutants for scripts/lint-address-register.py (unit 11 D2, plan EG2, Tier 2 T2-8 and T2-9).

Run: python3 tests/mutation/run_mutants.py lint_address_register
Every mutant must be killed by tests/test_lint_address_register.py. The Tier 2 reviewer's own
list (2026-10-08) is re-anchored on the revision 4 code and extended for the host-with-prefix,
stray-byte, zero-padded-octet and unreadable-file cases.
"""

TARGET = "scripts/lint-address-register.py"
TESTS = ["tests/test_lint_address_register.py"]

NL = "\n"

MUTANTS = [
    # --- the address pattern
    ("regex: digit lookbehind dropped", r"(?<!\d)(?<!\d\.)(\d{1,3}", r"(?<!\d\.)(\d{1,3}"),
    ("regex: digit-dot lookbehind dropped", r"(?<!\d)(?<!\d\.)(\d{1,3}", r"(?<!\d)(\d{1,3}"),
    ("regex: dot lookahead dropped", r"(?!\.?\d)(?:/", r"(?!\d)(?:/"),
    ("regex: digit lookahead dropped", r"(?!\.?\d)(?:/", r"(?!\.)(?:/"),
    ("regex: prefix not captured", r"(?:/(\d{1,2}))?", ""),
    ("regex: prefix limited to one digit", r"/(\d{1,2})", r"/(\d)"),
    ("regex: only three octet groups", r"(?:\.\d{1,3}){3}", r"(?:\.\d{1,3}){2}"),
    ("regex: octets limited to two digits", r"(\d{1,3}(?:", r"(\d{1,2}(?:"),
    # --- network notation
    ("net: no prefix counts as a network", "if prefix is None:" + NL + "        return False", "if prefix is None:" + NL + "        return True"),
    ("net: /32 counts as a network", ".prefixlen < 32", ".prefixlen <= 32"),
    ("net: host bits allowed", "strict=True", "strict=False"),
    ("net: invalid prefix counts as a network", "except ValueError:" + NL + "        return False" + NL + NL + NL + "def literals_in",
     "except ValueError:" + NL + "        return True" + NL + NL + NL + "def literals_in"),
    # --- literals
    ("literals: octets above 255 not skipped", "if any(int(o) > 255 for o in octets):" + NL + "                continue",
     "if False:" + NL + "                continue"),
    ("literals: 256 is an octet", "int(o) > 255", "int(o) > 256"),
    ("literals: zero padding not normalised", '".".join(str(int(o)) for o in octets)', "match.group(1)"),
    ("literals: networks flagged", "address in network and not is_network_notation(", "address in network and is_network_notation("),
    ("literals: network notation ignored", "address in network and not is_network_notation(address, match.group(2))", "address in network"),
    ("literals: outside the network flagged", "if address in network and not", "if True and not"),
    ("literals: first line skipped", "for lineno, line in enumerate(text.splitlines(), 1):" + NL + "        for match in IPV4.finditer(line):",
     "for lineno, line in list(enumerate(text.splitlines(), 1))[1:]:" + NL + "        for match in IPV4.finditer(line):"),
    ("literals: only the first match per line", "for match in IPV4.finditer(line):", "for match in list(IPV4.finditer(line))[:1]:"),
    ("literals: line numbers from zero", "for lineno, line in enumerate(text.splitlines(), 1):" + NL + "        for match",
     "for lineno, line in enumerate(text.splitlines(), 0):" + NL + "        for match"),
    # --- views of the bytes
    ("views: invalid UTF-8 raises", 'views = [data.decode("utf-8", errors="replace")]', 'views = [data.decode("utf-8")]'),
    ("views: NUL-stripped view dropped", 'if b"\\0" in data:', "if False:"),
    ("views: NULs kept", 'data.replace(b"\\0", b"")', "data"),
    ("views: NUL-stripped view raises on invalid bytes", 'views.append(data.replace(b"\\0", b"").decode("utf-8", errors="replace"))',
     'views.append(data.replace(b"\\0", b"").decode("utf-8"))'),
    ("views: only the first view is scanned", "for view in text_views(data) for hit", "for view in text_views(data)[:1] for hit"),
    ("views: hits not de-duplicated", "hits = {hit for view in text_views(data) for hit in literals_in(view, network)}",
     "hits = [hit for view in text_views(data) for hit in literals_in(view, network)]"),
    # --- reading files
    ("read: directories read", "if target.is_dir() or not target.exists():", "if not target.exists():"),
    ("read: missing files read", "if target.is_dir() or not target.exists():", "if target.is_dir():"),
    ("read: unreadable file not reported", "except OSError as exc:" + NL + '            failures.append(f"rule 9: cannot read',
     "except ZeroDivisionError as exc:" + NL + '            failures.append(f"rule 9: cannot read'),
    ("read: unreadable file stops the scan", '            failures.append(f"rule 9: cannot read {path}: {exc.__class__.__name__}")' + NL + "            continue",
     '            failures.append(f"rule 9: cannot read {path}: {exc.__class__.__name__}")' + NL + "            break"),
    # --- exclusions
    ("exclude: register not excluded", "EXCLUDED_FILES = {GROUP_VARS, HOSTS, ALLOWLIST}", "EXCLUDED_FILES = {HOSTS, ALLOWLIST}"),
    ("exclude: hosts not excluded", "EXCLUDED_FILES = {GROUP_VARS, HOSTS, ALLOWLIST}", "EXCLUDED_FILES = {GROUP_VARS, ALLOWLIST}"),
    ("exclude: allowlist not excluded", "EXCLUDED_FILES = {GROUP_VARS, HOSTS, ALLOWLIST}", "EXCLUDED_FILES = {GROUP_VARS, HOSTS}"),
    ("exclude: docs not excluded", 'EXCLUDED_PREFIXES = ("docs/",)', "EXCLUDED_PREFIXES = ()"),
    ("exclude: docs prefix without the slash", 'EXCLUDED_PREFIXES = ("docs/",)', 'EXCLUDED_PREFIXES = ("docs",)'),
    ("exclude: scripts excluded too", 'EXCLUDED_PREFIXES = ("docs/",)', 'EXCLUDED_PREFIXES = ("docs/", "scripts/")'),
    # Review of PR 577, T3-6: every tracked file is scanned, whatever its extension.
    ("exclude: .bin files skipped", "if path in EXCLUDED_FILES or path.startswith(EXCLUDED_PREFIXES):", 'if path in EXCLUDED_FILES or path.startswith(EXCLUDED_PREFIXES) or path.endswith(".bin"):'),
    ("exclude: .pdf files skipped in any case", "if path in EXCLUDED_FILES or path.startswith(EXCLUDED_PREFIXES):", 'if path in EXCLUDED_FILES or path.startswith(EXCLUDED_PREFIXES) or path.lower().endswith(".pdf"):'),
    ("exclude: .png files skipped", "if path in EXCLUDED_FILES or path.startswith(EXCLUDED_PREFIXES):", 'if path in EXCLUDED_FILES or path.startswith(EXCLUDED_PREFIXES) or path.endswith(".png"):'),
    ("exclude: .gz files skipped", "if path in EXCLUDED_FILES or path.startswith(EXCLUDED_PREFIXES):", 'if path in EXCLUDED_FILES or path.startswith(EXCLUDED_PREFIXES) or path.endswith(".gz"):'),
    ("exclude: .pyc files skipped", "if path in EXCLUDED_FILES or path.startswith(EXCLUDED_PREFIXES):", 'if path in EXCLUDED_FILES or path.startswith(EXCLUDED_PREFIXES) or path.endswith(".pyc"):'),
    ("reason: minimum lowered", "MIN_REASON_LENGTH = 20", "MIN_REASON_LENGTH = 10"),
    ("exclude: nothing is skipped", "if path in EXCLUDED_FILES or", "if False and"),
    # --- the allowlist
    ("allowlist: missing file is a failure", "except FileNotFoundError:", "except ZeroDivisionError:"),
    ("allowlist: unreadable file crashes", "except (OSError, UnicodeError) as exc:" + NL + '        return entries, [f"rule 10: cannot read',
     "except UnicodeError as exc:" + NL + '        return entries, [f"rule 10: cannot read'),
    ("allowlist: blank lines are entries", "if not raw.strip() or raw.lstrip().startswith(\"#\"):", "if raw.lstrip().startswith(\"#\"):"),
    ("allowlist: indented comments are entries", 'raw.lstrip().startswith("#")', 'raw.startswith("#")'),
    ("allowlist: comments are entries", "if not raw.strip() or raw.lstrip().startswith(\"#\"):", "if not raw.strip():"),
    ("allowlist: four fields accepted", "len(parts) != 3 or", "len(parts) < 3 or"),
    ("allowlist: empty fields accepted", " or not all(p.strip() for p in parts)", ""),
    ("allowlist: reason words of one letter count", r'[a-z]{3,}', r"[a-z]+"),
    ("allowlist: two words are enough", ".lower()))) < 3:", ".lower()))) < 2:"),
    ("allowlist: no reason needed", ".lower()))) < 3:", ".lower()))) < 0:"),
    ("allowlist: literal outside the network accepted", "if not in_net:", "if False:"),
    ("allowlist: unparsable literal accepted", "except ValueError:" + NL + "            in_net = False", "except ValueError:" + NL + "            in_net = True"),
    ("allowlist: literal outside the network not checked", "in_net = ipaddress.IPv4Address(literal) in network", "in_net = True"),
    ("allowlist: duplicates accepted", "if (path, literal) in entries:", "if False:"),
    ("allowlist: entry matched by path suffix", "if (path, literal) in allowed:", "if any(path.endswith(p) and literal == l for p, l in allowed):"),
    ("allowlist: entry matched by path only", "if (path, literal) in allowed:", "if any(path == p for p, _ in allowed):"),
    ("allowlist: matched entries not recorded", "used.add((path, literal))", "pass"),
    ("allowlist: stale entries ignored", "for path, literal in sorted(allowed - used):", "for path, literal in []:"),
    ("allowlist: stale reasons swapped", 'reason = "file is not tracked" if path not in present else "literal no longer appears"',
     'reason = "file is not tracked" if path in present else "literal no longer appears"'),
    # --- which files are tests
    # --- rule 11
    ("rule 11: more than one line accepted", "if len(found) != 1:", "if len(found) < 1:"),
    ("rule 11: no line accepted", "if len(found) != 1:", "if False:"),
    ("rule 11: unaligned network accepted", "return ipaddress.IPv4Network(found[0]), []", "return ipaddress.IPv4Network(found[0], strict=False), []"),
    ("rule 11: unreadable register accepted", "except (OSError, UnicodeError) as exc:" + NL + '        return None, [f"rule 11',
     "except UnicodeError as exc:" + NL + '        return None, [f"rule 11'),
    # --- exit paths
    ("main: failure exits 0", '        return 1' + NL + '    print("address register lint: PASS")', '        return 0' + NL + '    print("address register lint: PASS")'),
    ("main: git failure not reported", "except (OSError, subprocess.CalledProcessError) as exc:", "except OSError as exc:"),
    ("main: git failure ignored", "capture_output=True, check=True).stdout", "capture_output=True, check=False).stdout"),
    ("main: tracked files unsorted order irrelevant but empty list", 'return sorted(f for f in out.decode("utf-8").split("\\0") if f)',
     'return sorted(f for f in out.decode("utf-8").split("\\0") if f)[1:]'),
]

# --- revision 13 (review of PR 577: exact reviewed fixtures, padded reasons, narrow console)
D2_NEW = [
    ("fixtures: unreviewed paths accepted", "        if not is_reviewed_fixture(path):", "        if False:"),
    ("fixtures: any tests/ path accepted", "    return path in REVIEWED_FIXTURES", '    return path in REVIEWED_FIXTURES or path.startswith("tests/")'),
    ("fixtures: any test_ file accepted", "    return path in REVIEWED_FIXTURES", '    return path in REVIEWED_FIXTURES or path.rsplit("/", 1)[-1].startswith("test_")'),
    ("fixtures: any _test.go accepted", "    return path in REVIEWED_FIXTURES", '    return path in REVIEWED_FIXTURES or path.endswith("_test.go")'),
    ("fixtures: prefix match", "    return path in REVIEWED_FIXTURES", "    return any(path.startswith(f) for f in REVIEWED_FIXTURES)"),
    ("fixtures: suffix match", "    return path in REVIEWED_FIXTURES", "    return any(path.endswith(f) for f in REVIEWED_FIXTURES)"),
    ("fixtures: case-insensitive match", "    return path in REVIEWED_FIXTURES", "    return path.lower() in {f.lower() for f in REVIEWED_FIXTURES}"),
    ("fixtures: config_test.go dropped", '    "services/auth-service/internal/config/config_test.go",' + NL, ""),
    ("fixtures: hubble test dropped", '    "tests/test_capture_units_8_9_hubble.py",' + NL, ""),
    ("fixtures: lessons test dropped", '    "tests/test_lint_agent_lessons.py",' + NL, ""),
    ("fixtures: harness test dropped", '    "tools/gate14-c5-harness/harness_test.go",' + NL, ""),
    ("fixtures: extra path added", '    "tests/test_lint_agent_lessons.py",' + NL, '    "tests/test_lint_agent_lessons.py",' + NL + '    "scripts/tool.py",' + NL),
    ("reason: length not required", "if len(reason_text(reason)) < MIN_REASON_LENGTH or len(set(", "if len(set("),
    ("reason: raw length used", "if len(reason_text(reason)) < MIN_REASON_LENGTH or", "if len(reason) < MIN_REASON_LENGTH or"),
    ("reason: one fewer character accepted", "if len(reason_text(reason)) < MIN_REASON_LENGTH or", "if len(reason_text(reason)) < MIN_REASON_LENGTH - 1 or"),
    ("reason: one more character needed", "if len(reason_text(reason)) < MIN_REASON_LENGTH or", "if len(reason_text(reason)) <= MIN_REASON_LENGTH or"),
    ("reason: length alone is enough", "if len(reason_text(reason)) < MIN_REASON_LENGTH or len(set(", "if len(reason_text(reason)) < MIN_REASON_LENGTH and len(set("),
    ("reason: punctuation replaced by a space", 're.sub(r"[^A-Za-z0-9 ]", "", reason)', 're.sub(r"[^A-Za-z0-9 ]", " ", reason)'),
    ("reason: punctuation kept", 're.sub(r"[^A-Za-z0-9 ]", "", reason)', "reason"),
    ("reason: digits stripped", 'r"[^A-Za-z0-9 ]"', 'r"[^A-Za-z ]"'),
    ("reason: capitals stripped", 'r"[^A-Za-z0-9 ]"', 'r"[^a-z0-9 ]"'),
    ("reason: spaces stripped", 'r"[^A-Za-z0-9 ]"', 'r"[^A-Za-z0-9]"'),
    ("reason: spaces not collapsed", '    return " ".join(re.sub(r"[^A-Za-z0-9 ]", "", reason).split())', '    return re.sub(r"[^A-Za-z0-9 ]", "", reason).strip()'),
    ("reason: words joined without a space", '    return " ".join(re.sub(r"[^A-Za-z0-9 ]", "", reason).split())', '    return "".join(re.sub(r"[^A-Za-z0-9 ]", "", reason).split())'),
    ("console: backslash escapes dropped", '.encode("ascii", "backslashreplace")', '.encode("ascii", "ignore")'),
    ("console: question marks used", '.encode("ascii", "backslashreplace")', '.encode("ascii", "replace")'),
    ("console: output not made safe", '        print(safe_text(f"FAIL: {failure}"))', '        print(f"FAIL: {failure}")'),
    ("console: nothing printed", '        print(safe_text(f"FAIL: {failure}"))', "        pass"),
]
MUTANTS += D2_NEW
