from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[1]
SUPPORTED_TARGETS = (
    "windows-x64",
    "windows-arm64",
    "linux-x64",
    "linux-arm64",
    "macos-x64",
    "macos-arm64",
)


class ReleaseArtifactTests(unittest.TestCase):
    def test_release_matrix_contains_only_supported_64_bit_targets(self):
        workflow = (ROOT / ".github/workflows/release.yml").read_text(encoding="utf-8")
        build = (ROOT / "build.sh").read_text(encoding="utf-8")
        for target in SUPPORTED_TARGETS:
            self.assertIn(target, workflow)
        self.assertNotIn("target: linux-x86\n", workflow)
        self.assertNotIn("target: linux-arm\n", workflow)
        self.assertNotIn('"linux 386 linux-x86"', build)
        self.assertNotIn('"linux arm linux-arm"', build)
        self.assertNotIn("windows-x86", build)

    def test_every_package_contains_a_matching_decoder_and_go_binary(self):
        workflow = (ROOT / ".github/workflows/release.yml").read_text(encoding="utf-8")
        self.assertIn("decoder_file:", workflow)
        self.assertIn("go_file:", workflow)
        self.assertIn('cp "dist/${{ matrix.go_file }}" package/', workflow)
        self.assertIn('cp "dist/${{ matrix.decoder_file }}" package/', workflow)
        self.assertIn("name: UnRen-Go-${{ matrix.target }}", workflow)
        self.assertIn("actions/upload-artifact@v7", workflow)

    def test_each_native_package_runs_decoder_samples_and_go_integration_tests(self):
        workflow = (ROOT / ".github/workflows/release.yml").read_text(encoding="utf-8")
        self.assertIn("scripts/test_rpycdec_samples.py", workflow)
        self.assertIn("go test ./... -count=1 -v", workflow)
        self.assertIn("UNREN_RPYCDEC:", workflow)

    def test_go_winres_uses_the_supported_input_flag(self):
        workflow = (ROOT / ".github/workflows/release.yml").read_text(encoding="utf-8")
        build = (ROOT / "build.sh").read_text(encoding="utf-8")
        for source in (workflow, build):
            self.assertIn("go-winres make --in winres/winres.json", source)
            self.assertNotIn("go-winres make --arch", source)
            self.assertNotIn("--dir .", source)

    def test_windows_version_resource_is_generated_and_verified(self):
        workflow = (ROOT / ".github/workflows/release.yml").read_text(encoding="utf-8")
        build = (ROOT / "build.sh").read_text(encoding="utf-8")
        resource = (ROOT / "winres/winres.json").read_text(encoding="utf-8")
        self.assertIn("test_windows_version_info.ps1", workflow)
        self.assertIn('Select-String -Path "main.go"', workflow)
        self.assertIn(
            "CompanyName      =",
            (ROOT / "scripts/test_windows_version_info.ps1").read_text(encoding="utf-8"),
        )
        self.assertIn("go-winres make", build)
        self.assertIn('"ProductName": "UnRen-Go"', resource)
        self.assertIn('"FileDescription": "UnRen-Go - Ren\'Py Game Utility"', resource)
        self.assertIn('"FileVersion": "0.0.6.0"', resource)
        self.assertIn('"0404"', resource)
        self.assertIn('"LegalCopyright"', resource)
        self.assertIn('"OriginalFilename"', resource)

    def test_go_build_script_lists_the_six_supported_targets(self):
        build = (ROOT / "build.sh").read_text(encoding="utf-8")
        for target in (
            '"windows amd64 windows-x64.exe"',
            '"windows arm64 windows-arm64.exe"',
            '"linux amd64 linux-x64"',
            '"linux arm64 linux-arm64"',
            '"darwin amd64 macos-x64"',
            '"darwin arm64 macos-arm64"',
        ):
            self.assertIn(target, build)

    def test_recovery_help_is_wired_to_the_updated_runtime_help(self):
        main = (ROOT / "main.go").read_text(encoding="utf-8")
        help_source = (ROOT / "main_help.go").read_text(encoding="utf-8")
        self.assertIn("writeDetailedHelp(os.Stderr)", main)
        for required in (
            "復原選項",
            "10) TL 語言切換器",
            "11) 將桌面存檔",
            "便攜式 rpycdec",
        ):
            self.assertIn(required, help_source)

    def test_windows_rpycdec_version_info_is_generated_and_verified(self):
        workflow = (ROOT / ".github/workflows/release.yml").read_text(encoding="utf-8")
        self.assertIn("scripts/generate_pyinstaller_version_info.py", workflow)
        self.assertIn("--output build/rpycdec-version-info.txt", workflow)
        self.assertIn(
            "version_args+=(--version-file ../rpycdec-version-info.txt)",
            workflow,
        )
        self.assertNotIn("--version-file build/rpycdec-version-info.txt", workflow)
        self.assertIn("scripts/test_windows_rpycdec_version_info.ps1", workflow)
        self.assertIn("Verify Windows rpycdec VERSIONINFO", workflow)

        # PyInstaller resolves --version-file relative to --specpath. Verify
        # that ../ from build/pyinstaller points to the generated build/ file.
        spec_dir = ROOT / "build" / "pyinstaller"
        generated_version_file = ROOT / "build" / "rpycdec-version-info.txt"
        resolved_version_file = (spec_dir / ".." / "rpycdec-version-info.txt").resolve()
        self.assertEqual(resolved_version_file, generated_version_file.resolve())

        generator = ROOT / "scripts/generate_pyinstaller_version_info.py"
        source = ROOT / "main.go"
        import re

        main_source = source.read_text(encoding="utf-8")
        version_match = re.search(
            r'^const\s+version\s*=\s*"([0-9]+(?:\.[0-9]+){0,3})"\s*$',
            main_source,
            re.MULTILINE,
        )
        self.assertIsNotNone(version_match, "main.go must contain the application version")
        source_version = version_match.group(1)
        components = tuple(int(part, 10) for part in source_version.split("."))
        padded = components + (0,) * (4 - len(components))
        expected_tuple = ", ".join(str(part) for part in padded)
        expected_version = ".".join(str(part) for part in padded)

        with tempfile.TemporaryDirectory(prefix="unren-version-info-test-") as temp_dir:
            for filename in ("rpycdec.exe", "rpycdec-windows-x64.exe"):
                with self.subTest(filename=filename):
                    output = Path(temp_dir) / f"{filename}.txt"
                    result = subprocess.run(
                        [
                            sys.executable,
                            str(generator),
                            "--source",
                            str(source),
                            "--output",
                            str(output),
                            "--filename",
                            filename,
                        ],
                        cwd=ROOT,
                        text=True,
                        encoding="utf-8",
                        stdout=subprocess.PIPE,
                        stderr=subprocess.STDOUT,
                        check=False,
                        timeout=30,
                    )
                    self.assertEqual(result.returncode, 0, result.stdout)
                    version_source = output.read_text(encoding="utf-8")
                    self.assertIn(f"filevers=({expected_tuple})", version_source)
                    self.assertIn(f"prodvers=({expected_tuple})", version_source)
                    self.assertIn(f"StringStruct('FileVersion', '{expected_version}')", version_source)
                    self.assertIn("'040904B0'", version_source)
                    self.assertIn("'040404B0'", version_source)
                    self.assertIn(f"'OriginalFilename', '{filename}'", version_source)
                    self.assertIn("'ProductName', 'UnRen-Go RPYC Decoder'", version_source)
                    self.assertIn("'ProductName', 'UnRen-Go RPYC 解碼器'", version_source)


if __name__ == "__main__":
    unittest.main(verbosity=2)
