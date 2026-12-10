#!/usr/bin/env python3
"""Regression tests for the shared embedded RPA no-overwrite installer."""

import errno
import os
import tempfile
import unittest
from unittest import mock
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
PYTHON_DIR = ROOT / "files" / "python"
HELPER = PYTHON_DIR / "safe_install.py"
OLD_CALL = "replace_file(temp_path, destination)"
NEW_CALL = "install_without_overwrite(temp_path, destination)"


def prepare_extractor(script_path, extraction_function):
    """Mirror the small source injection performed by files.prepareRPAExtractor."""
    source = script_path.read_text(encoding="utf-8")
    policy = HELPER.read_text(encoding="utf-8")
    if source.count(OLD_CALL) != 1:
        raise AssertionError(f"unexpected install call count in {script_path}")
    source = source.replace(OLD_CALL, NEW_CALL, 1)
    marker = f"\ndef {extraction_function}("
    if source.count(marker) != 1:
        raise AssertionError(f"missing extraction entry point {marker!r}")
    return source.replace(marker, "\n" + policy + marker, 1)


def load_installers():
    installers = []
    for filename, function_name in (
        ("rpatool.py", "extract_archive"),
        ("rpa.py", "extract"),
    ):
        script = PYTHON_DIR / filename
        generated = prepare_extractor(script, function_name)
        namespace = {"__name__": "unren_generated_rpa_test"}
        exec(compile(generated, str(script), "exec"), namespace)
        installers.append((filename, namespace["install_without_overwrite"]))
    return installers


INSTALLERS = load_installers()


class RPAInstallPolicyTests(unittest.TestCase):
    def test_python_safety_suite_is_required_before_platform_builds(self):
        workflow = (ROOT / ".github" / "workflows" / "release.yml").read_text(encoding="utf-8")
        self.assertIn("validate-python-regressions:", workflow)
        self.assertIn("python -m py_compile files/python/rpatool.py", workflow)
        self.assertIn("needs: validate-python-regressions", workflow)
        for test_script in (
            "scripts/test_archive_safety.py",
            "scripts/test_rpa_install_policy.py",
            "scripts/test_unrpyc_autodetect.py",
            "scripts/test_unrpyc_sys_path.py",
        ):
            self.assertIn(test_script, workflow)

    def test_generated_primary_and_fallback_use_the_same_no_overwrite_installer(self):
        for filename, installer in INSTALLERS:
            with self.subTest(extractor=filename), tempfile.TemporaryDirectory() as root:
                source = Path(root) / ".unren-temp"
                destination = Path(root) / "script.rpy"
                source.write_bytes(b"fresh archive payload")

                self.assertTrue(installer(str(source), str(destination)))
                self.assertEqual(destination.read_bytes(), b"fresh archive payload")
                self.assertFalse(source.exists())

    def test_exclusive_copy_fallback_is_used_when_hard_links_are_unavailable(self):
        for filename, installer in INSTALLERS:
            with self.subTest(extractor=filename), tempfile.TemporaryDirectory() as root:
                source = Path(root) / ".unren-temp"
                destination = Path(root) / "script.rpy"
                source.write_bytes(b"fallback payload")

                with mock.patch("os.link", side_effect=OSError(errno.EPERM, "hard links unavailable")):
                    self.assertTrue(installer(str(source), str(destination)))

                self.assertEqual(destination.read_bytes(), b"fallback payload")
                self.assertFalse(source.exists())

    def test_exclusive_copy_fallback_still_preserves_existing_files(self):
        for filename, installer in INSTALLERS:
            with self.subTest(extractor=filename), tempfile.TemporaryDirectory() as root:
                source = Path(root) / ".unren-temp"
                destination = Path(root) / "script.rpy"
                source.write_bytes(b"archive payload")
                destination.write_bytes(b"user loose file")

                with mock.patch("os.link", side_effect=OSError(errno.EPERM, "hard links unavailable")):
                    self.assertFalse(installer(str(source), str(destination)))

                self.assertEqual(destination.read_bytes(), b"user loose file")
                self.assertFalse(source.exists())

    def test_existing_loose_file_is_preserved_by_both_extractors(self):
        for filename, installer in INSTALLERS:
            with self.subTest(extractor=filename), tempfile.TemporaryDirectory() as root:
                source = Path(root) / ".unren-temp"
                destination = Path(root) / "script.rpy"
                source.write_bytes(b"archive payload")
                destination.write_bytes(b"user loose file")

                self.assertFalse(installer(str(source), str(destination)))
                self.assertEqual(destination.read_bytes(), b"user loose file")
                self.assertFalse(source.exists())

    def test_existing_symlink_is_rejected_without_touching_target(self):
        for filename, installer in INSTALLERS:
            with self.subTest(extractor=filename), tempfile.TemporaryDirectory() as root:
                source = Path(root) / ".unren-temp"
                target = Path(root) / "outside.txt"
                link = Path(root) / "script.rpy"
                source.write_bytes(b"archive payload")
                target.write_bytes(b"outside data")
                try:
                    link.symlink_to(target)
                except (OSError, NotImplementedError):
                    self.skipTest("symlinks are not available on this runner")

                with self.assertRaises((ValueError, OSError)):
                    installer(str(source), str(link))
                self.assertEqual(target.read_bytes(), b"outside data")
                self.assertTrue(source.exists())

    def test_existing_hard_link_is_rejected(self):
        for filename, installer in INSTALLERS:
            with self.subTest(extractor=filename), tempfile.TemporaryDirectory() as root:
                source = Path(root) / ".unren-temp"
                destination = Path(root) / "script.rpy"
                alias = Path(root) / "alias.rpy"
                source.write_bytes(b"archive payload")
                destination.write_bytes(b"linked user data")
                try:
                    os.link(str(destination), str(alias))
                except (OSError, NotImplementedError):
                    self.skipTest("hard links are not available on this runner")

                with self.assertRaises((ValueError, OSError)):
                    installer(str(source), str(destination))
                self.assertEqual(destination.read_bytes(), b"linked user data")
                self.assertEqual(alias.read_bytes(), b"linked user data")
                self.assertTrue(source.exists())

    def test_directory_destination_is_rejected(self):
        for filename, installer in INSTALLERS:
            with self.subTest(extractor=filename), tempfile.TemporaryDirectory() as root:
                source = Path(root) / ".unren-temp"
                destination = Path(root) / "script.rpy"
                source.write_bytes(b"archive payload")
                destination.mkdir()
                with self.assertRaises((ValueError, OSError)):
                    installer(str(source), str(destination))
                self.assertTrue(destination.is_dir())
                self.assertTrue(source.exists())


if __name__ == "__main__":
    unittest.main(verbosity=2)
