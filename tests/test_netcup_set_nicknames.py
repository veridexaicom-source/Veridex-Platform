"""Tests for the address-register read in scripts/netcup-set-nicknames.py (unit 11 D2, Tier 2 T2-7).

The script used to hard-code the kube-vip VIP; it now reads kubevip_vip from the register
before authenticating or writing anything, and a bad register line must stop it first.
"""

import importlib.util
import ipaddress
import pathlib
import sys
import tempfile
import unittest
from unittest import mock

REPO = pathlib.Path(__file__).resolve().parents[1]
spec = importlib.util.spec_from_file_location("nick", REPO / "scripts" / "netcup-set-nicknames.py")
nick = importlib.util.module_from_spec(spec)
spec.loader.exec_module(nick)
VIP = "192.0.2.100"  # TEST-NET-1; fixtures only


def register(text: str) -> pathlib.Path:
    handle = tempfile.NamedTemporaryFile("wb", suffix=".yml", delete=False)
    handle.write(text.encode("utf-8"))
    handle.close()
    path = pathlib.Path(handle.name)
    return path


class RegisterVipTests(unittest.TestCase):
    def read(self, text: str) -> str:
        path = register(text)
        try:
            return nick.register_vip(path)
        finally:
            path.unlink()

    def assert_error(self, text: str):
        path = register(text)
        try:
            with self.assertRaises(nick.nd.DiscoveryError):
                nick.register_vip(path)
        finally:
            path.unlink()

    def test_real_register_value_is_an_ipv4_address_from_the_file(self):
        vip = nick.register_vip()
        ipaddress.IPv4Address(vip)
        text = (REPO / "ansible/inventory/production/group_vars/all.yml").read_text(encoding="utf-8")
        self.assertIn(f'kubevip_vip: "{vip}"', text)

    def test_accepted_spellings(self):
        for line in (f'kubevip_vip: "{VIP}"', f"kubevip_vip: '{VIP}'", f"kubevip_vip: {VIP}",
                     f'kubevip_vip: "{VIP}"  # the API VIP', f"kubevip_vip:   {VIP}   ", f'kubevip_vip: "{VIP}"\r'):
            with self.subTest(line):
                self.assertEqual(self.read("a: 1\n" + line + "\nb: 2\n"), VIP)

    def test_rejected_register_lines_raise_the_scripts_own_error(self):
        for text in ("", "other: 1\n", f"  kubevip_vip: {VIP}\n", f"# kubevip_vip: {VIP}\n",
                     f"kubevip_vip: {VIP}\nkubevip_vip: {VIP}\n", 'kubevip_vip: "10.2.0"\n',
                     'kubevip_vip: "{{ vip }}"\n', 'kubevip_vip: ""\n', "kubevip_vip:\n",
                     'kubevip_vip: "999.1.1.1"\n', "kubevip_vip: ::1\n", f'kubevip_vip: "{VIP}\n',
                     f"kubevip_vip:{VIP}\n", f'kubevip_vip:"{VIP}"\n'):
            with self.subTest(text):
                self.assert_error(text)

    def test_missing_or_unreadable_register_raises_the_scripts_own_error(self):
        with tempfile.TemporaryDirectory() as tmp:
            for path in (pathlib.Path(tmp) / "absent.yml", pathlib.Path(tmp)):
                with self.subTest(str(path.name)):
                    with self.assertRaises(nick.nd.DiscoveryError):
                        nick.register_vip(path)

    def test_non_utf8_register_raises_the_scripts_own_error(self):
        handle = tempfile.NamedTemporaryFile("wb", suffix=".yml", delete=False)
        handle.write(b"kubevip_vip: \xff\xfe\n")
        handle.close()
        path = pathlib.Path(handle.name)
        try:
            with self.assertRaises(nick.nd.DiscoveryError):
                nick.register_vip(path)
        finally:
            path.unlink()

    def test_default_path_is_the_production_register(self):
        self.assertEqual(nick.GROUP_VARS, REPO / "ansible/inventory/production/group_vars/all.yml")
        with mock.patch.object(nick, "GROUP_VARS", register(f'kubevip_vip: "{VIP}"\n')):
            self.assertEqual(nick.register_vip(), VIP)


class OrderingTests(unittest.TestCase):
    """The register is read before authentication, so a bad line fails before any write."""

    def run_main(self, *argv):
        with mock.patch.object(sys, "argv", ["netcup-set-nicknames.py", *argv]):
            return nick.main()

    def test_bad_register_stops_before_authentication(self):
        bad = register("kubevip_vip: nonsense\n")
        try:
            with mock.patch.object(nick, "GROUP_VARS", bad), \
                    mock.patch.object(nick.nd, "authenticate", side_effect=AssertionError("authenticated")) as auth:
                with self.assertRaises(nick.nd.DiscoveryError):
                    self.run_main("--apply")
                auth.assert_not_called()
        finally:
            bad.unlink()

    def test_register_is_read_before_authenticate(self):
        order = []
        good = register(f'kubevip_vip: "{VIP}"\n')
        real = nick.register_vip

        def spy(*args, **kwargs):
            order.append("register")
            return real(*args, **kwargs)

        def auth(*args, **kwargs):
            order.append("authenticate")
            raise RuntimeError("stop after authenticate")

        try:
            with mock.patch.object(nick, "GROUP_VARS", good), mock.patch.object(nick, "register_vip", spy), \
                    mock.patch.object(nick.nd, "authenticate", auth):
                with self.assertRaises(RuntimeError):
                    self.run_main("--apply")
        finally:
            good.unlink()
        self.assertEqual(order, ["register", "authenticate"])

    def test_main_reports_the_register_vip(self):
        good = register(f'kubevip_vip: "{VIP}"\n')
        printed = []
        try:
            with mock.patch.object(nick, "GROUP_VARS", good), \
                    mock.patch.object(nick.nd, "authenticate", return_value="token"), \
                    mock.patch.object(nick.nd, "api_get", return_value=[]), \
                    mock.patch("builtins.print", side_effect=lambda *a, **k: printed.append(" ".join(map(str, a)))):
                self.assertEqual(self.run_main(), 0)
        finally:
            good.unlink()
        self.assertTrue(any(f"VIP {VIP} is unassigned" in line for line in printed), printed)

    def test_main_flags_an_assigned_vip(self):
        good = register(f'kubevip_vip: "{VIP}"\n')
        printed = []
        servers = [{"id": 938801, "name": "n", "nickname": "veridex-server-1"}]

        def api_get(path, token):
            if path == "/servers":
                return servers
            if path.endswith("/interfaces"):
                return [{"mac": "aa", "ipv4Addresses": [{"ip": VIP}]}]
            return {}

        try:
            with mock.patch.object(nick, "GROUP_VARS", good), \
                    mock.patch.object(nick.nd, "authenticate", return_value="token"), \
                    mock.patch.object(nick.nd, "api_get", side_effect=api_get), \
                    mock.patch("builtins.print", side_effect=lambda *a, **k: printed.append(" ".join(map(str, a)))):
                self.run_main()
        finally:
            good.unlink()
        self.assertTrue(any(f"VIP {VIP} IS ASSIGNED" in line for line in printed), printed)


if __name__ == "__main__":
    unittest.main()
