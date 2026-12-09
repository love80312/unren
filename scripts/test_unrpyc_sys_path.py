import importlib.util
import os
import shutil
import sys
import tempfile
import unittest
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
LAUNCHER_SOURCE = ROOT / "files" / "python" / "unrpyc_autodetect" / "auto_unrpyc.py"


def normalized(path):
    return os.path.normcase(os.path.realpath(os.path.abspath(path or os.getcwd())))


class LauncherSearchPathTests(unittest.TestCase):
    def test_preflight_inserts_launcher_dir_when_embedded_python_omits_it(self):
        temp_dir = Path(tempfile.mkdtemp(prefix="unrpyc-syspath-test-"))
        module_name = "_unren_test_auto_launcher"
        original_path = list(sys.path)
        saved_modules = {}
        try:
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
            (temp_dir / "deobfuscate.py").write_text("# test module\n", encoding="utf-8")

            spec = importlib.util.spec_from_file_location(module_name, str(LAUNCHER_SOURCE))
            launcher = importlib.util.module_from_spec(spec)
            spec.loader.exec_module(launcher)

            # Simulate the embedded runtime's sys.path from the reported log:
            # game Python directories only, with no launcher/temp directory.
            expected = normalized(str(temp_dir))
            sys.path[:] = [item for item in sys.path if normalized(item) != expected]

            for name in list(sys.modules):
                if name == "decompiler" or name.startswith("decompiler.") or name == "deobfuscate":
                    saved_modules[name] = sys.modules.pop(name)

            self.assertTrue(launcher._check_decompiler_imports(str(temp_dir)))
            self.assertEqual(normalized(sys.path[0]), expected)
        finally:
            sys.path[:] = original_path
            for name in list(sys.modules):
                if name == "decompiler" or name.startswith("decompiler.") or name == "deobfuscate":
                    sys.modules.pop(name, None)
            sys.modules.update(saved_modules)
            shutil.rmtree(str(temp_dir), ignore_errors=True)

    def test_core_child_bootstrap_executes_with_launcher_directory_available(self):
        temp_dir = Path(tempfile.mkdtemp(prefix="unrpyc-core-bootstrap-test-"))
        try:
            package = temp_dir / "child_probe.py"
            package.write_text("VALUE = 'loaded-from-launcher-dir'\n", encoding="utf-8")
            core = temp_dir / "core_probe.py"
            core.write_text(
                "import child_probe\n"
                "print(child_probe.VALUE)\n",
                encoding="utf-8",
            )

            spec = importlib.util.spec_from_file_location(
                "_unren_test_core_bootstrap", str(LAUNCHER_SOURCE)
            )
            launcher = importlib.util.module_from_spec(spec)
            spec.loader.exec_module(launcher)

            code, output = launcher._run_core(str(core), [])
            self.assertEqual(code, 0, output)
            self.assertIn("loaded-from-launcher-dir", output.decode("utf-8", "replace"))
        finally:
            shutil.rmtree(str(temp_dir), ignore_errors=True)

    def test_path_comparison_handles_normalized_relative_paths(self):
        temp_dir = Path(tempfile.mkdtemp(prefix="unrpyc-path-normalize-"))
        try:
            spec = importlib.util.spec_from_file_location(
                "_unren_test_path_launcher", str(LAUNCHER_SOURCE)
            )
            launcher = importlib.util.module_from_spec(spec)
            spec.loader.exec_module(launcher)

            original_path = list(sys.path)
            try:
                sys.path[:] = [str(temp_dir)]
                self.assertFalse(launcher._ensure_script_dir_on_path(str(temp_dir)))
                self.assertEqual(len(sys.path), 1)
            finally:
                sys.path[:] = original_path
        finally:
            shutil.rmtree(str(temp_dir), ignore_errors=True)


if __name__ == "__main__":
    unittest.main()
