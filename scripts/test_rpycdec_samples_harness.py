#!/usr/bin/env python3
"""Regression tests for the cross-platform rpycdec sample-test harness."""

import io
import os
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

from test_rpycdec_samples import configure_console, format_diagnostic, run_command


ROOT = Path(__file__).resolve().parents[1]


class RPYCDecHarnessTests(unittest.TestCase):
    def test_subprocess_receives_utf8_environment_and_keeps_unicode_output(self):
        with tempfile.TemporaryDirectory(prefix="unren-rpycdec-utf8-") as temp:
            root = Path(temp)
            probe = root / "probe.py"
            probe.write_text(
                "import os, sys\n"
                "print('encoding=' + str(sys.stdout.encoding))\n"
                "print('io=' + os.environ.get('PYTHONIOENCODING', ''))\n"
                "print('unicode=繁體中文-日本語-\\ufffd')\n",
                encoding="utf-8",
            )
            code, output = run_command([sys.executable, str(probe)], root)

        self.assertEqual(code, 0, output)
        self.assertIn("encoding=utf-8", output.lower())
        self.assertIn("io=utf-8:backslashreplace", output.lower())
        self.assertIn("繁體中文-日本語-�", output)

    def test_frozen_entrypoint_overrides_a_legacy_windows_codepage(self):
        with tempfile.TemporaryDirectory(prefix="unren-rpycdec-entrypoint-") as temp:
            root = Path(temp)
            package = root / "rpycdec"
            package.mkdir()
            (package / "__init__.py").write_text("", encoding="utf-8")
            stub = root / "renpy"
            stub.mkdir()
            (stub / "__init__.py").write_text(
                "class util:\n"
                "    attr = staticmethod(lambda node, name: getattr(node, name, None))\n"
                "    get_code = staticmethod(lambda value, **kwargs: value)\n"
                "    indent = staticmethod(lambda text: '    ' + text)\n"
                "class ast:\n"
                "    class Call:\n"
                "        expression = True\n"
                "        arguments = '(x)'\n"
                "        def get_code(self, **kwargs):\n"
                "            return 'call expression f(x) from here'\n"
                "    class Menu:\n"
                "        def get_code(self, **kwargs):\n"
                "            return 'menu:\\n    ' + kwargs['menu_say']\n",
                encoding="utf-8",
            )
            (package / "cli.py").write_text(
                "from renpy import ast\n"
                "def main():\n"
                "    print(ast.Call().get_code())\n"
                "    print(ast.Menu().get_code(menu_say='extend \"\" nointeract'))\n"
                "    print('entrypoint-日本語-繁體中文-\\ufffd')\n"
                "    return 0\n",
                encoding="utf-8",
            )
            env = os.environ.copy()
            env["PYTHONIOENCODING"] = "cp1252"
            env["PYTHONPATH"] = str(root) + os.pathsep + env.get("PYTHONPATH", "")
            result = subprocess.run(
                [sys.executable, str(ROOT / "engines" / "rpycdec_entry.py")],
                cwd=str(ROOT),
                env=env,
                stdout=subprocess.PIPE,
                stderr=subprocess.STDOUT,
                check=False,
                timeout=15,
            )
            output = result.stdout.decode("utf-8", "replace")

        self.assertEqual(result.returncode, 0, output)
        self.assertIn("entrypoint-日本語-繁體中文-\ufffd", output)
        self.assertIn("call expression f pass (x) from here", output)
        self.assertIn('    extend ""', output)
        self.assertNotIn("nointeract", output)

    def test_parent_diagnostic_console_escapes_unrepresentable_characters(self):
        original = sys.stdout
        capture = io.TextIOWrapper(io.BytesIO(), encoding="cp1252", errors="strict")
        try:
            sys.stdout = capture
            configure_console()
            print("diagnostic-\ufffd")
            capture.flush()
            written = capture.buffer.getvalue()
        finally:
            sys.stdout = original
            capture.close()

        self.assertIn(b"diagnostic-\\ufffd", written)

    def test_failure_diagnostic_is_bounded_and_keeps_both_ends(self):
        source = "START-" + ("x" * 40_000) + "-END-\ufffd"
        preview = format_diagnostic(source, limit=2_000)
        self.assertLessEqual(len(preview), 2_100)
        self.assertIn("START-", preview)
        self.assertIn("-END-\ufffd", preview)
        # This models the Windows cp1252 console: unsupported characters are
        # escaped instead of raising a second exception while reporting one.
        preview.encode("cp1252", errors="backslashreplace")


if __name__ == "__main__":
    unittest.main(verbosity=2)
