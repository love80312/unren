import importlib.util
import io
import os
import struct
import subprocess
import sys
import tempfile
import types
import unittest
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
AUTO_DIR = ROOT / "files" / "python" / "unrpyc_autodetect"
LAUNCHER_SOURCE = AUTO_DIR / "auto_unrpyc.py"
ADAPTER_SOURCE = AUTO_DIR / "auto_deobfuscate.py"


class UnrpycLauncherTests(unittest.TestCase):
    def _run_launcher(self, core_source, preexisting_output=False, with_package=True):
        temp_dir = Path(tempfile.mkdtemp(prefix="unrpyc-launcher-test-"))
        try:
            launcher = temp_dir / "unrpyc.py"
            core = temp_dir / "unrpyc_core.py"
            sample = temp_dir / "sample.rpyc"
            output = temp_dir / "sample.rpy"
            launcher.write_bytes(LAUNCHER_SOURCE.read_bytes())
            core.write_text(core_source, encoding="utf-8")
            # The wrapper preflight imports the same package modules that the
            # upstream script imports. Provide minimal modules for launcher
            # tests without requiring Ren'Py or the bundled interpreter.
            (temp_dir / "deobfuscate.py").write_bytes(ADAPTER_SOURCE.read_bytes())
            (temp_dir / "deobfuscate_core.py").write_text(
                "EXTRACTORS = []\ndef try_decrypt_section(data):\n    raise ValueError('test stub')\n",
                encoding="utf-8",
            )
            if with_package:
                package = temp_dir / "decompiler"
                package.mkdir()
                (package / "__init__.py").write_text("# test package\n", encoding="utf-8")
                (package / "astdump.py").write_text("# test module\n", encoding="utf-8")
                (package / "translate.py").write_text("# test module\n", encoding="utf-8")
                (package / "renpycompat.py").write_text(
                    "def pickle_safe_loads(data): return data, None\n"
                    "def pickle_safe_dumps(data): return data\n"
                    "def pickle_loads(data): return data\n",
                    encoding="utf-8",
                )
            sample.write_bytes(b"test rpyc")
            if preexisting_output:
                output.write_text("keep existing", encoding="utf-8")

            process = subprocess.run(
                [sys.executable, str(launcher), str(sample)],
                stdout=subprocess.PIPE,
                stderr=subprocess.STDOUT,
                check=False,
            )
            return process.returncode, process.stdout.decode("utf-8", "replace"), output
        finally:
            # The caller reads any resulting output before the temporary
            # directory is removed by the test cleanup.
            pass

    def test_standard_failure_retries_with_try_harder(self):
        source = r'''import os, sys
args = sys.argv[1:]
input_path = [x for x in args if x.lower().endswith('.rpyc')][-1]
root, _ = os.path.splitext(input_path)
if '--try-harder' in args:
    open(root + '.rpy', 'w').write('complete')
    print('> 1 file were successfully decompiled.')
else:
    open(root + '.rpy', 'w').write('partial')
    print('standard decoder failed')
    sys.exit(1)
'''
        code, output, rpy = self._run_launcher(source)
        try:
            self.assertEqual(code, 0, output)
            self.assertIn("--try-harder", output)
            self.assertIn("> 1 file were successfully decompiled.", output)
            self.assertEqual(rpy.read_text(encoding="utf-8"), "complete")
        finally:
            if rpy.parent.exists():
                import shutil
                shutil.rmtree(str(rpy.parent), ignore_errors=True)

    def test_missing_decompiler_package_reports_search_path_before_running_core(self):
        code, output, rpy = self._run_launcher(
            "print('core should not run')\n", with_package=False
        )
        try:
            self.assertEqual(code, 3, output)
            self.assertIn("decompiler import preflight failed", output)
            self.assertIn("expected package directory", output)
            self.assertIn("Python module search path", output)
            self.assertNotIn("core should not run", output)
            self.assertFalse(rpy.exists())
        finally:
            import shutil
            shutil.rmtree(str(rpy.parent), ignore_errors=True)

    def test_import_error_does_not_trigger_format_retry(self):
        source = "import sys\nprint('ImportError: No module named decompiler')\nsys.exit(1)\n"
        code, output, rpy = self._run_launcher(source)
        try:
            self.assertNotEqual(code, 0)
            self.assertIn("No module named decompiler", output)
            self.assertNotIn("standard decode failed; retrying", output)
            self.assertFalse(rpy.exists())
        finally:
            import shutil
            shutil.rmtree(str(rpy.parent), ignore_errors=True)

    def test_preexisting_rpy_is_never_overwritten_or_retried(self):
        source = "import sys\nprint('Skipping existing output')\nsys.exit(0)\n"
        code, output, rpy = self._run_launcher(source, preexisting_output=True)
        try:
            self.assertEqual(code, 0, output)
            self.assertNotIn("standard decode failed; retrying", output)
            self.assertEqual(rpy.read_text(encoding="utf-8"), "keep existing")
        finally:
            import shutil
            shutil.rmtree(str(rpy.parent), ignore_errors=True)


class SlotAdapterTests(unittest.TestCase):
    def _load_adapter(self, decoded_slots):
        fake_core = types.ModuleType("deobfuscate_core")
        fake_core.EXTRACTORS = []

        def extract_slot(file_object, slot_id):
            file_object.seek(0)
            return ("slot%d" % slot_id).encode("ascii")

        def try_decrypt_section(raw_data):
            slot_id = int(raw_data[-1:])
            if slot_id not in decoded_slots:
                raise ValueError("slot %d cannot be decoded" % slot_id)
            return None, ["decoded-slot-%d" % slot_id], ["slot %d success" % slot_id]

        fake_core.EXTRACTORS.append(extract_slot)
        fake_core.try_decrypt_section = try_decrypt_section
        previous = sys.modules.get("deobfuscate_core")
        sys.modules["deobfuscate_core"] = fake_core
        try:
            spec = importlib.util.spec_from_file_location("unren_test_deobfuscate", str(ADAPTER_SOURCE))
            module = importlib.util.module_from_spec(spec)
            spec.loader.exec_module(module)
            return module, previous
        except Exception:
            if previous is None:
                sys.modules.pop("deobfuscate_core", None)
            else:
                sys.modules["deobfuscate_core"] = previous
            raise

    def _header_with_two_slots(self):
        # The payload bytes are not decoded by this routing test. The header is
        # enough for the adapter to discover both slot IDs.
        return b"RENPY RPC2" + struct.pack(
            "<IIIIIIIII", 1, 46, 1, 2, 47, 1, 0, 0, 0
        ) + b"xx"

    def _context(self):
        class Context(object):
            def __init__(self):
                self.messages = []

            def log(self, message):
                self.messages.append(message)
        return Context()

    def test_slot_two_is_used_after_slot_one_failure(self):
        module, previous = self._load_adapter({2})
        try:
            context = self._context()
            result = module.read_ast(io.BytesIO(self._header_with_two_slots()), context)
            self.assertEqual(result, ["decoded-slot-2"])
            self.assertTrue(any("slot 2 decoded successfully" in x for x in context.messages))
        finally:
            if previous is None:
                sys.modules.pop("deobfuscate_core", None)
            else:
                sys.modules["deobfuscate_core"] = previous

    def test_slot_one_remains_preferred(self):
        module, previous = self._load_adapter({1, 2})
        try:
            context = self._context()
            result = module.read_ast(io.BytesIO(self._header_with_two_slots()), context)
            self.assertEqual(result, ["decoded-slot-1"])
        finally:
            if previous is None:
                sys.modules.pop("deobfuscate_core", None)
            else:
                sys.modules["deobfuscate_core"] = previous

    def test_legacy_file_does_not_probe_arbitrary_slot_two_chunks(self):
        module, previous = self._load_adapter({1, 2})
        try:
            self.assertEqual(
                module._candidate_slots(io.BytesIO(b"legacy compressed stream")),
                [1],
            )
        finally:
            if previous is None:
                sys.modules.pop("deobfuscate_core", None)
            else:
                sys.modules["deobfuscate_core"] = previous


if __name__ == "__main__":
    unittest.main()
