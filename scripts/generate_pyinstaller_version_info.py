#!/usr/bin/env python3
"""Generate PyInstaller VERSIONINFO from the reachable Git commit count.

The CLI application version remains defined in main.go. Windows Explorer's
FileVersion and ProductVersion instead use 0.0.<commit-count>.0 so the Details
tab reflects this branch's build history rather than an old application tag.
"""

from __future__ import annotations

import argparse
import ast
import subprocess
from pathlib import Path


def read_commit_version(source: Path) -> tuple[tuple[int, int, int, int], int]:
    """Return a four-part Windows version derived from commits reachable at HEAD."""
    if not source.is_file():
        raise ValueError(f"version source file does not exist: {source}")

    repository_root = source.resolve().parent
    try:
        result = subprocess.run(
            ["git", "rev-list", "--count", "HEAD"],
            cwd=repository_root,
            check=True,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            text=True,
            encoding="utf-8",
            timeout=15,
        )
    except (OSError, subprocess.SubprocessError) as exc:
        raise ValueError(
            "cannot read the Git commit history; build from a complete Git checkout "
            "with the full history available"
        ) from exc

    raw_count = result.stdout.strip()
    if not raw_count.isdecimal():
        raise ValueError(f"Git returned an invalid commit count: {raw_count!r}")
    commit_count = int(raw_count, 10)
    if commit_count < 1:
        raise ValueError(f"Git commit count must be positive, got {commit_count}")
    if commit_count > 65535:
        raise ValueError(
            f"Git commit count exceeds the Windows 16-bit version component limit: {commit_count}"
        )

    return (0, 0, commit_count, 0), commit_count


def build_version_info(version_tuple: tuple[int, int, int, int], filename: str) -> str:
    """Build a UTF-8 PyInstaller VSVersionInfo source file."""
    file_version = ".".join(str(part) for part in version_tuple)
    file_tuple = ", ".join(str(part) for part in version_tuple)

    fields = [
        ("CompanyName", "UnRen-Go Project", "UnRen-Go 專案"),
        (
            "FileDescription",
            "UnRen-Go Portable RPYC/RPYMC Decompiler",
            "UnRen-Go 便攜式 RPYC／RPYMC 反編譯器",
        ),
        ("FileVersion", file_version, file_version),
        ("InternalName", "rpycdec", "rpycdec"),
        (
            "LegalCopyright",
            "Copyright (C) 2026 UnRen-Go contributors",
            "Copyright © 2026 UnRen-Go contributors",
        ),
        ("OriginalFilename", filename, filename),
        ("ProductName", "UnRen-Go RPYC Decoder", "UnRen-Go RPYC 解碼器"),
        ("ProductVersion", file_version, file_version),
        (
            "Comments",
            "Standalone Ren'Py RPYC/RPYMC decompiler",
            "獨立執行的 Ren'Py RPYC／RPYMC 反編譯器",
        ),
    ]

    def string_table(language: str, field_index: int) -> str:
        entries = [
            f"            StringStruct({name!r}, {values[field_index]!r})"
            for name, *values in fields
        ]
        joined_entries = ",\n".join(entries)
        return (
            f"      StringTable(\n"
            f"        {language!r},\n"
            f"        [\n"
            f"{joined_entries}\n"
            f"        ]\n"
            f"      )"
        )

    result = f'''# UTF-8 PyInstaller VERSIONINFO generated from the Git commit count.
# FileVersion and ProductVersion use 0.0.<commit-count>.0.
VSVersionInfo(
  ffi=FixedFileInfo(
    filevers=({file_tuple}),
    prodvers=({file_tuple}),
    mask=0x3f,
    flags=0x0,
    OS=0x40004,
    fileType=0x1,
    subtype=0x0,
    date=(0, 0)
  ),
  kids=[
    StringFileInfo(
      [
{string_table("040904B0", 0)},
{string_table("040404B0", 1)}
      ]
    ),
    VarFileInfo([VarStruct('Translation', [1033, 1200, 1028, 1200])])
  ]
)
'''

    # Fail before invoking PyInstaller if the generated resource is malformed.
    ast.parse(result, filename="rpycdec-version-info.txt")
    return result


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--source",
        type=Path,
        required=True,
        help="path to main.go; its parent directory is used to locate the Git repository",
    )
    parser.add_argument("--output", type=Path, required=True, help="output VERSIONINFO text path")
    parser.add_argument("--filename", required=True, help="exact Windows executable basename")
    args = parser.parse_args()

    filename = Path(args.filename).name
    if not filename or filename in {".", ".."}:
        parser.error("--filename must be a non-empty executable basename")

    try:
        version_tuple, commit_count = read_commit_version(args.source)
        content = build_version_info(version_tuple, filename)
        args.output.parent.mkdir(parents=True, exist_ok=True)
        args.output.write_text(content, encoding="utf-8", newline="\n")
    except (OSError, ValueError, SyntaxError) as exc:
        parser.exit(2, f"ERROR: {exc}\n")

    file_version = ".".join(str(part) for part in version_tuple)
    print(
        f"Generated Windows VERSIONINFO for {filename}: {file_version} "
        f"(Git commit count {commit_count})"
    )
    print(f"Output: {args.output}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
