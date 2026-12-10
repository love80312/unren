#!/usr/bin/env python3
"""Validate portable rpycdec output and AST inspection against known samples.

This is a structural smoke/regression test, not a Ren'Py SDK round-trip test.
The latter requires matching SDK versions and is deliberately not claimed here.
"""

from __future__ import annotations

import argparse
import os
import subprocess
import sys
import tempfile
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
SAMPLE_DIR = ROOT / "未能解"
MAX_DIAGNOSTIC_CHARS = 12_000
EXPECTED_SAMPLE_NAMES = (
    "TOH_Characters.rpyc",
    "TOH_Characters_Screen.rpyc",
    "TOH_Final_Review.rpyc",
    "TOH_Global_Animations.rpyc",
    "TOH_Main_Menu_Screen.rpyc",
    "TOH_Replay_Gallery.rpyc",
    "TOH_Rewards_Gallery.rpyc",
    "TOH_Screens.rpyc",
    "TOH_Secret_Easter_Eggs.rpyc",
    "TOH_Stats.rpyc",
    "TOH_Tasks.rpyc",
    "TOH_Tutorial.rpyc",
    "TOH_Vault.rpyc",
    "gui.rpyc",
    "options.rpyc",
    "screens.rpyc",
    "script.rpyc",
)


def decoder_environment() -> dict[str, str]:
    """Use deterministic UTF-8 streams for the frozen Python decoder on Windows.

    The rpycdec `dump` command can emit non-ASCII AST values. When stdout is a
    pipe, Windows Python may otherwise select the system ANSI code page (for
    example cp1252), causing UnicodeEncodeError even though the RPYC is valid.
    """
    env = os.environ.copy()
    env["PYTHONUTF8"] = "1"
    env["PYTHONIOENCODING"] = "utf-8:backslashreplace"
    return env


def configure_console() -> None:
    """Prevent a diagnostic containing replacement characters from hiding a failure."""
    for stream in (sys.stdout, sys.stderr):
        reconfigure = getattr(stream, "reconfigure", None)
        if callable(reconfigure):
            try:
                reconfigure(errors="backslashreplace")
            except (OSError, ValueError):
                pass


def format_diagnostic(output: str, limit: int = MAX_DIAGNOSTIC_CHARS) -> str:
    """Keep both ends of a failure report without dumping megabytes to Actions."""
    value = output.strip()
    if len(value) <= limit:
        return value
    head = limit // 2
    tail = limit - head
    omitted = len(value) - limit
    return (
        value[:head]
        + f"\n... <省略 {omitted} 個字元；保留輸出開頭與結尾> ...\n"
        + value[-tail:]
    )


def run_command(
    command: list[str], cwd: Path, timeout: int = 120
) -> tuple[int, str]:
    result = subprocess.run(
        command,
        cwd=str(cwd),
        env=decoder_environment(),
        stdout=subprocess.PIPE,
        stderr=subprocess.STDOUT,
        text=True,
        encoding="utf-8",
        errors="replace",
        check=False,
        timeout=timeout,
    )
    return result.returncode, result.stdout


def validate_utf8_subprocess() -> tuple[bool, str]:
    """Prove that the child Python process receives UTF-8 stream settings."""
    probe = (
        "import os, sys\n"
        "print('encoding=' + str(sys.stdout.encoding))\n"
        "print('io=' + os.environ.get('PYTHONIOENCODING', ''))\n"
        "print('unicode=繁體中文-日本語-\\ufffd')\n"
    )
    try:
        code, output = run_command([sys.executable, "-c", probe], ROOT, timeout=15)
    except (OSError, subprocess.TimeoutExpired) as exc:
        return False, f"{type(exc).__name__}: {exc}"
    ok = (
        code == 0
        and "encoding=utf-8" in output.lower()
        and "io=utf-8:backslashreplace" in output.lower()
        and "繁體中文-日本語-\ufffd" in output
    )
    return ok, format_diagnostic(output)


def main() -> int:
    configure_console()
    utf8_ok, utf8_detail = validate_utf8_subprocess()
    if not utf8_ok:
        print("[FAIL] UTF-8 subprocess output preflight: " + utf8_detail, file=sys.stderr)
        return 2
    print("[PASS] UTF-8 subprocess output preflight")

    parser = argparse.ArgumentParser()
    parser.add_argument("engine", type=Path, help="path to the built rpycdec executable")
    args = parser.parse_args()

    engine = args.engine.resolve()
    if not engine.is_file():
        print(f"ERROR: decoder executable not found: {engine}", file=sys.stderr)
        return 2

    samples = sorted(SAMPLE_DIR.glob("*.rpyc"), key=lambda item: item.name.casefold())
    if not samples:
        print(f"ERROR: no RPYC samples found in {SAMPLE_DIR}", file=sys.stderr)
        return 2
    expected_names = tuple(sorted(EXPECTED_SAMPLE_NAMES, key=str.casefold))
    actual_names = tuple(sample.name for sample in samples)
    if actual_names != expected_names:
        print(
            "ERROR: RPYC sample corpus does not match the pinned 17-file set.",
            file=sys.stderr,
        )
        print(f"Expected: {expected_names}", file=sys.stderr)
        print(f"Actual:   {actual_names}", file=sys.stderr)
        return 2

    passed = 0
    failed = 0

    with tempfile.TemporaryDirectory(prefix="unren-rpycdec-samples-") as temp_root:
        temp_path = Path(temp_root)
        for sample in samples:
            checks: list[str] = []
            failure_output = ""
            ok = True

            # AST dump independently exercises container loading and
            # deserialization before the source-generation path is accepted.
            try:
                dump_code, dump_output = run_command(
                    [str(engine), "rpyc", "dump", str(sample)], ROOT
                )
                dump_ok = dump_code == 0 and bool(dump_output.strip())
                checks.append(
                    f"AST dump={'yes' if dump_ok else 'no'}"
                    f" ({len(dump_output.encode('utf-8'))} bytes)"
                )
                if not dump_ok:
                    ok = False
                    failure_output = dump_output
            except subprocess.TimeoutExpired:
                ok = False
                checks.append("AST dump=timeout after 120 seconds")
            except OSError as exc:
                ok = False
                checks.append(f"AST dump=execution error: {type(exc).__name__}: {exc}")

            output_dir = temp_path / sample.stem
            output_dir.mkdir(parents=True, exist_ok=True)
            command = [
                str(engine),
                "rpyc",
                "decompile",
                str(sample),
                "-o",
                str(output_dir),
            ]
            try:
                result_code, result_output = run_command(command, ROOT)
                output = output_dir / f"{sample.stem}.rpy"
                output_exists = output.is_file() and not output.is_symlink()
                output_size = output.stat().st_size if output_exists else 0
                source_ok = False
                source_issue = "missing or non-regular output"
                if output_exists and output_size > 0:
                    raw = output.read_bytes()
                    if b"\x00" in raw:
                        source_issue = "generated source contains NUL bytes"
                    else:
                        try:
                            source_text = raw.decode("utf-8")
                            source_ok = bool(source_text.strip())
                            source_issue = "valid non-empty UTF-8 source" if source_ok else "empty text source"
                        except UnicodeDecodeError as exc:
                            source_issue = f"generated source is not UTF-8: {exc}"
                decompile_ok = result_code == 0 and source_ok
                checks.append(
                    f"decompile={'yes' if decompile_ok else 'no'}; "
                    f"exit={result_code}; bytes={output_size}; {source_issue}"
                )
                if not decompile_ok:
                    ok = False
                    if result_output.strip():
                        failure_output = (failure_output + "\n" + result_output).strip()
            except subprocess.TimeoutExpired:
                ok = False
                checks.append("decompile=timeout after 120 seconds")
            except OSError as exc:
                ok = False
                checks.append(f"decompile=execution error: {type(exc).__name__}: {exc}")

            if ok:
                passed += 1
                status = "PASS"
            else:
                failed += 1
                status = "FAIL"
            print(f"[{status}] {sample.name} ({sample.stat().st_size} bytes): " + "; ".join(checks))
            if not ok and failure_output:
                print(format_diagnostic(failure_output))

    print(f"\nSUMMARY: {passed}/{len(samples)} passed; {failed} failed")
    print("NOTE: passing verifies successful AST dump and non-empty UTF-8 source generation;")
    print("      it does not prove semantic equivalence without a matching Ren'Py SDK round trip.")
    return 0 if failed == 0 else 1


if __name__ == "__main__":
    raise SystemExit(main())
