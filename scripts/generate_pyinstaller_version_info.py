#!/usr/bin/env python3
"""Generate a PyInstaller Windows VERSIONINFO file from main.go's version.

The generated file is consumed only by Windows builds.  The version number is
read from the Go application source so the two Windows executables cannot
silently drift to different product versions.
"""

from __future__ import annotations

import argparse
import ast
import re
from pathlib import Path

VERSION_PATTERN = re.compile(
    r'^const\s+version\s*=\s*"([0-9]+(?:\.[0-9]+){0,3})"\s*$',
    re.MULTILINE,
)


def read_application_version(source: Path) -> tuple[str, tuple[int, int, int, int]]:
    """Return the displayed version and its four-part Windows version tuple."""
    try:
        source_text = source.read_text(encoding="utf-8")
    except OSError as exc:
        raise ValueError(f"cannot read version source {source}: {exc}") from exc

    match = VERSION_PATTERN.search(source_text)
    if match is None:
        raise ValueError(
            f'could not find a numeric Go declaration like const version = "0.0.6" in {source}'
        )

    version = match.group(1)
    components = tuple(int(part, 10) for part in version.split("."))
    if any(component > 65535 for component in components):
        raise ValueError(f"version component exceeds the Windows 16-bit limit: {version}")
    padded = components + (0,) * (4 - len(components))
    return version, (padded[0], padded[1], padded[2], padded[3])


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
        return (
            f"      StringTable(\n"
            f"        {language!r},\n"
            f"        [\n"
            f"{',\n'.join(entries)}\n"
            f"        ]\n"
            f"      )"
        )

    result = f'''# UTF-8 PyInstaller VERSIONINFO generated from main.go.
# Do not edit the version values here; update main.go and regenerate this file.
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
    parser.add_argument("--source", type=Path, required=True, help="path to main.go")
    parser.add_argument("--output", type=Path, required=True, help="output VERSIONINFO text path")
    parser.add_argument("--filename", required=True, help="exact Windows executable basename")
    args = parser.parse_args()

    filename = Path(args.filename).name
    if not filename or filename in {".", ".."}:
        parser.error("--filename must be a non-empty executable basename")

    try:
        version, version_tuple = read_application_version(args.source)
        content = build_version_info(version_tuple, filename)
        args.output.parent.mkdir(parents=True, exist_ok=True)
        args.output.write_text(content, encoding="utf-8", newline="\n")
    except (OSError, ValueError, SyntaxError) as exc:
        parser.exit(2, f"ERROR: {exc}\n")

    file_version = ".".join(str(part) for part in version_tuple)
    print(f"Generated Windows VERSIONINFO for {filename}: {file_version} (source version {version})")
    print(f"Output: {args.output}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
