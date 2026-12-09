#!/usr/bin/env python3
"""Exercise the portable rpycdec executable against the repository sample corpus."""

from __future__ import annotations

import argparse
import subprocess
import sys
import tempfile
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
SAMPLE_DIR = ROOT / "未能解"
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


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("engine", type=Path, help="path to the built rpycdec executable")
    parser.add_argument(
        "--report",
        type=Path,
        default=ROOT / "dist" / "rpycdec-sample-test.txt",
        help="write a UTF-8 per-file result report",
    )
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

    lines = [
        "UnRen-Go portable rpycdec sample test",
        f"Engine: {engine.name}",
        f"Sample directory: {SAMPLE_DIR}",
        f"Sample count: {len(samples)}",
        f"Expected sample count: {len(EXPECTED_SAMPLE_NAMES)}",
        "",
    ]
    passed = 0
    failed = 0

    with tempfile.TemporaryDirectory(prefix="unren-rpycdec-samples-") as temp_root:
        temp_path = Path(temp_root)
        for sample in samples:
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
                result = subprocess.run(
                    command,
                    cwd=str(ROOT),
                    stdout=subprocess.PIPE,
                    stderr=subprocess.STDOUT,
                    text=True,
                    encoding="utf-8",
                    errors="replace",
                    check=False,
                    timeout=120,
                )
                output = output_dir / f"{sample.stem}.rpy"
                ok = (
                    result.returncode == 0
                    and output.is_file()
                    and not output.is_symlink()
                    and output.stat().st_size > 0
                )
                detail = (
                    f"exit={result.returncode}; "
                    f"output={'yes' if output.is_file() else 'no'}; "
                    f"bytes={output.stat().st_size if output.is_file() else 0}"
                )
                if not ok and result.stdout.strip():
                    detail += "\n" + result.stdout.strip()
            except subprocess.TimeoutExpired:
                ok = False
                detail = "timeout after 120 seconds"
            except OSError as exc:
                ok = False
                detail = f"execution error: {type(exc).__name__}: {exc}"

            if ok:
                passed += 1
                status = "PASS"
            else:
                failed += 1
                status = "FAIL"
            line = f"[{status}] {sample.name} ({sample.stat().st_size} bytes): {detail}"
            print(line)
            lines.append(line)

    summary = f"\nSUMMARY: {passed}/{len(samples)} passed; {failed} failed"
    print(summary)
    lines.append(summary)
    args.report.parent.mkdir(parents=True, exist_ok=True)
    args.report.write_text("\n".join(lines) + "\n", encoding="utf-8")
    return 0 if failed == 0 else 1


if __name__ == "__main__":
    raise SystemExit(main())
