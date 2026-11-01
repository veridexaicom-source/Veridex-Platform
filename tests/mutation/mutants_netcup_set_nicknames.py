"""Mutants for the address-register read in scripts/netcup-set-nicknames.py (unit 11 D2, Tier 2 T2-7, T2-8).

Run: python3 tests/mutation/run_mutants.py netcup_set_nicknames
Every mutant must be killed by tests/test_netcup_set_nicknames.py.
"""

TARGET = "scripts/netcup-set-nicknames.py"
TESTS = ["tests/test_netcup_set_nicknames.py"]

NL = "\n"

MUTANTS = [
    ("line: indented line matches", "(?m)^kubevip_vip:", "(?m)kubevip_vip:"),
    ("line: double-quoted value dropped", r'(?:"([^"\n]*)"|', "(?:"),
    ("line: single-quoted value dropped", r"|'([^'\n]*)'|", "|"),
    ("line: bare value dropped", r"""|([^\s#"']+))""", ")"),
    ("line: trailing comment not allowed", r"[ \t]*(?:#.*)?$", r"[ \t]*$"),
    ("line: trailing blanks not allowed", r"[ \t]*(?:#.*)?$", r"(?:#.*)?$"),
    ("line: space after the colon not required", r"kubevip_vip:[ \t]+(?:", r"kubevip_vip:[ \t]*(?:"),
    ("file: unreadable register crashes", "except (OSError, UnicodeError) as exc:", "except ZeroDivisionError as exc:"),
    ("file: non-UTF-8 register crashes", "except (OSError, UnicodeError) as exc:", "except OSError as exc:"),
    ("count: duplicates accepted", "if len(found) != 1:", "if len(found) < 1:"),
    ("count: none accepted", "if len(found) != 1:", "if False:"),
    ("address: invalid value crashes", "except ValueError as exc:", "except ZeroDivisionError as exc:"),
    ("address: value returned unchanged", "return str(ipaddress.IPv4Address(found[0]))", "return found[0]"),
    ("path: default ignored", "path = path or GROUP_VARS", "path = path"),
    ("path: always the default", "path = path or GROUP_VARS", "path = GROUP_VARS"),
    ("order: register read after authentication",
     "    vip = register_vip()  # before authentication and any write (unit 11 D2)" + NL + "    token = nd.authenticate(Path(args.token_cache))",
     "    token = nd.authenticate(Path(args.token_cache))" + NL + "    vip = register_vip()  # before authentication and any write (unit 11 D2)"),
    ("order: register not read in main", "    vip = register_vip()  # before authentication and any write (unit 11 D2)", '    vip = "192.0.2.100"  # before authentication and any write (unit 11 D2)'),
    ("report: assigned VIP not detected", "if ip == vip:", "if ip != vip:"),
    ("report: assigned VIP message dropped", 'print(f"  !! VIP {vip} IS ASSIGNED:', 'print(f"  !! VIP {vip} IS NOT ASSIGNED:'),
]
