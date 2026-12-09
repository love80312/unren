from pathlib import Path
import unittest

ROOT = Path(__file__).resolve().parents[1]


class ReleaseArtifactTests(unittest.TestCase):
    def test_windows_x86_is_not_a_build_target_but_linux_x86_remains(self):
        build = (ROOT / "build.sh").read_text(encoding="utf-8")
        self.assertNotIn("windows 386 windows-x86.exe", build)
        self.assertIn("linux 386 linux-x86", build)

    def test_decoder_artifact_does_not_upload_sample_report(self):
        workflow = (ROOT / ".github/workflows/release.yml").read_text(encoding="utf-8")
        self.assertNotIn("rpycdec-sample-test.txt", workflow)
        self.assertIn("dist/rpycdec-windows-x64.exe", workflow)
        self.assertIn("dist/THIRD_PARTY_LICENSES.md", workflow)

    def test_sample_validator_prints_results_without_report_file(self):
        script = (ROOT / "scripts/test_rpycdec_samples.py").read_text(encoding="utf-8")
        self.assertNotIn("--report", script)
        self.assertNotIn("write_text", script)
        self.assertIn("SUMMARY:", script)


if __name__ == "__main__":
    unittest.main()
