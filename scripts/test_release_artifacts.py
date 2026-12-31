from pathlib import Path
import json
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


def git_commit_count() -> int:
    result = subprocess.run(
        ["git", "rev-list", "--count", "HEAD"],
        cwd=ROOT,
        text=True,
        encoding="utf-8",
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        check=True,
        timeout=15,
    )
    count = int(result.stdout.strip(), 10)
    if count < 1:
        raise AssertionError(f"Git returned an invalid commit count: {count}")
    return count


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

    def test_macos_packages_are_built_only_on_request(self):
        workflow = (ROOT / ".github" / "workflows" / "release.yml").read_text(encoding="utf-8")
        automatic, manual = workflow.split("  build-macos-package:\n")
        self.assertNotIn("target: macos-", automatic)
        self.assertIn("target: macos-x64", manual)
        self.assertIn("target: macos-arm64", manual)
        self.assertIn("inputs.build_macos", manual)
        self.assertIn("steps: *package_steps", manual)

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

    def test_python_regression_gate_runs_the_rpycdec_harness_encoding_tests(self):
        workflow = (ROOT / ".github/workflows/release.yml").read_text(encoding="utf-8")
        harness = (ROOT / "scripts/test_rpycdec_samples_harness.py").read_text(encoding="utf-8")
        sample_test = (ROOT / "scripts/test_rpycdec_samples.py").read_text(encoding="utf-8")
        self.assertIn("scripts/test_rpycdec_samples_harness.py", workflow)
        self.assertIn("PYTHONIOENCODING", sample_test)
        self.assertIn("utf-8:backslashreplace", sample_test)
        self.assertIn("format_diagnostic", sample_test)
        self.assertIn("test_subprocess_receives_utf8_environment", harness)
        self.assertIn("test_failure_diagnostic_is_bounded", harness)

    def test_portable_decoder_entrypoint_forces_utf8_console_streams(self):
        entrypoint = (ROOT / "engines" / "rpycdec_entry.py").read_text(encoding="utf-8")
        self.assertIn('reconfigure(encoding="utf-8", errors="backslashreplace")', entrypoint)
        self.assertIn("configure_utf8_streams()", entrypoint)

    def test_go_winres_uses_the_supported_input_flag(self):
        workflow = (ROOT / ".github/workflows/release.yml").read_text(encoding="utf-8")
        build = (ROOT / "build.sh").read_text(encoding="utf-8")
        for source in (workflow, build):
            self.assertIn("go-winres make --in winres/winres.json", source)
            self.assertNotIn("go-winres make --arch", source)
            self.assertNotIn("--dir .", source)

    def test_windows_version_info_uses_full_git_history(self):
        workflow = (ROOT / ".github/workflows/release.yml").read_text(encoding="utf-8")
        build = (ROOT / "build.sh").read_text(encoding="utf-8")
        self.assertIn("fetch-depth: 0", workflow)
        self.assertIn("git rev-list --count HEAD", workflow)
        self.assertIn("git rev-list --count HEAD", build)
        self.assertIn('FILE_VERSION="0.0.${COMMIT_COUNT}.0"', workflow)
        self.assertIn('FILE_VERSION="0.0.${COMMIT_COUNT}.0"', build)
        self.assertNotIn('Select-String -Path "main.go"', workflow)

        for script_name in (
            "test_windows_version_info.ps1",
            "test_windows_rpycdec_version_info.ps1",
        ):
            script = (ROOT / "scripts" / script_name).read_text(encoding="utf-8")
            self.assertIn("[Parameter(Mandatory = $true)]", script)
            self.assertIn("[string] $ExpectedVersion", script)
            self.assertNotIn('"0.0.6.0"', script)
            self.assertIn('FileVersion      = $ExpectedVersion', script)
            self.assertIn('ProductVersion   = $ExpectedVersion', script)

    def test_windows_version_resource_has_dynamic_version_placeholders(self):
        build = (ROOT / "build.sh").read_text(encoding="utf-8")
        workflow = (ROOT / ".github/workflows/release.yml").read_text(encoding="utf-8")
        resource = json.loads((ROOT / "winres/winres.json").read_text(encoding="utf-8"))
        version = resource["RT_VERSION"]["#1"]["0000"]
        self.assertEqual(version["fixed"]["file_version"], "0.0.0.0")
        self.assertEqual(version["fixed"]["product_version"], "0.0.0.0")
        for language in ("0409", "0404"):
            self.assertEqual(version["info"][language]["FileVersion"], "0.0.0.0")
            self.assertEqual(version["info"][language]["ProductVersion"], "0.0.0.0")
            self.assertIn("CompanyName", version["info"][language])
        for source in (build, workflow):
            self.assertIn("--file-version \"$FILE_VERSION\"", source)
            self.assertIn("--product-version \"$FILE_VERSION\"", source)
        self.assertIn('"ProductName": "UnRen-Go"', json.dumps(version))
        self.assertIn("UnRen-Go - Ren'Py Game Utility", json.dumps(version))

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
        self.assertIn("writeDetectionError(os.Stdout, err)", main)
        for required in (
            "復原選項",
            "10)",
            "TL 語言切換器",
            "11)",
            "將桌面存檔與 persistent 資料改用 game/saves",
            "便攜式 rpycdec",
            "writeParagraph",
            "helpLineWidth",
        ):
            self.assertIn(required, help_source)

    def test_rpycdec_version_info_uses_commit_count_not_cli_app_version(self):
        generator = ROOT / "scripts/generate_pyinstaller_version_info.py"
        source = ROOT / "main.go"
        expected_count = git_commit_count()
        expected_tuple = f"0, 0, {expected_count}, 0"
        expected_version = f"0.0.{expected_count}.0"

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
                    self.assertIn(f"Git commit count {expected_count}", result.stdout)
                    version_source = output.read_text(encoding="utf-8")
                    self.assertIn(f"filevers=({expected_tuple})", version_source)
                    self.assertIn(f"prodvers=({expected_tuple})", version_source)
                    self.assertIn(f"StringStruct('FileVersion', '{expected_version}')", version_source)
                    self.assertIn(f"StringStruct('ProductVersion', '{expected_version}')", version_source)
                    self.assertIn("'040904B0'", version_source)
                    self.assertIn("'040404B0'", version_source)
                    self.assertIn(f"'OriginalFilename', '{filename}'", version_source)
                    self.assertIn("'ProductName', 'UnRen-Go RPYC Decoder'", version_source)
                    self.assertIn("'ProductName', 'UnRen-Go RPYC 解碼器'", version_source)


if __name__ == "__main__":
    unittest.main(verbosity=2)
