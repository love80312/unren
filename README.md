> **README 維護備註：** 本文件由 ChatGPT 協助整理，日期：2026-12-09。

# UnRen-Go

Cross-platform Ren'Py game utility, ported from [UnRen 1.0.11d](https://f95zone.to/threads/unren-bat-v1-0-11d-rpa-extractor-rpyc-decompiler-console-developer-menu-enabler.3083/).

This is the personal `gofix_2` branch. It provides RPA extraction, multi-engine RPYC decompilation, safer temporary-file handling, and game configuration patches.

## Features

- **RPA Extraction**: Extract Ren'Py archives in RPA-2.0, RPA-3.0, and RPA-3.2 formats.
- **RPYC/RPYMC Decompilation**: Batch-detect `.rpyc` scripts and `.rpymc` compiled modules, try the standalone `rpycdec` backend first; use bundled `unrpyc` as a per-file compatibility fallback when a suitable game Python runtime is available.
- **Portable Windows x64 RPYC Engine**: The Actions artifact includes `rpycdec-windows-x64.exe`, which carries its own Python runtime and does not require a system Python installation or the game's Python runtime.
- **Python 2 / Python 3 Fallback**: Retains unrpyc v1.3.2 for Python 2.7 and unrpyc v2.0.2 for Python 3.9 or later. Ren'Py 7 uses Python 2; Ren'Py 8 uses Python 3.
- **Format-Aware Decoding**: The compiled-script backend detects legacy RPYC and RPC2 containers, tries Slot 1 before Slot 2, and reconstructs the serialized Ren'Py AST.
- **Game Detection**: Detect Ren'Py game directories and inspect generated version metadata before selecting a fallback Python runtime.
- **Developer Console/Menu**: Enable the developer console (SHIFT+O) and developer menu (SHIFT+D).
- **Quick Save/Load**: Enable F5/F9 quick save and load hotkeys.
- **Skip Unseen Content**: Force-enable skipping of unseen text.
- **Extended Rollback**: Enable rollback using the mouse wheel.
- **Controlled Source Cleanup**: Remove eligible RPA, RPYC, and RPYMC source files only after their respective processing steps succeed.
- **Output Protection**: Existing `.rpy` files are not overwritten; failed staged outputs are discarded and original `.rpyc` files are retained.

## Build and download

### Requirements

- Go 1.25.6 or later for building from source.
- Bash for running the cross-platform build script.
- A game-bundled Python runtime is needed for RPA extraction and the legacy unrpyc fallback.
- The portable Windows x64 RPYC backend does not require a separate Python installation or a game-bundled Python runtime.

### Build from source

Build for the current host platform:

```bash
go build -o unren-go .
```

Build all supported Go platforms:

```bash
bash ./build.sh
```

The build script generates the following Go binaries:

| Operating System | Architecture | Output |
|---|---|---|
| Windows | x64 | `unren-go-windows-x64.exe` |
| Windows | x86 | `unren-go-windows-x86.exe` |
| Windows | ARM64 | `unren-go-windows-arm64.exe` |
| Linux | x64 | `unren-go-linux-x64` |
| Linux | x86 | `unren-go-linux-x86` |
| Linux | ARM64 | `unren-go-linux-arm64` |
| Linux | ARM | `unren-go-linux-arm` |
| macOS | x64 | `unren-go-macos-x64` |
| macOS | ARM64 | `unren-go-macos-arm64` |

Generated Go binaries are placed in `dist/`.

### Download GitHub Actions artifacts

The personal workflow runs on pushes to `gofix_2` and through manual dispatch.

1. Open the repository's **Actions** tab.
2. Select the latest **Build (Actions Artifact)** run for `gofix_2`.
3. Download the `UnRen-Go-gofix_2-<commit-sha>` artifact.
4. Extract the ZIP.
5. For portable Windows x64 RPYC decompilation, keep `unren-go-windows-x64.exe` and `rpycdec-windows-x64.exe` in the same directory.

The Windows x64 workflow builds the standalone decoder with a pinned `rpycdec` revision and PyInstaller version. Other platforms currently retain the game-Python/unrpyc fallback and do not yet have a matching standalone RPYC executable.

The Windows workflow also tests the 17 RPYC files under `未能解/`. It writes per-file results to `rpycdec-sample-test.txt`. A separate native Windows job runs the Go test suite with the downloaded sidecar and exercises the real `script.rpyc` sample through the Go runner. The overall Actions run fails if sample validation or the Windows integration job fails.

Actions artifacts are retained for 30 days. This workflow does not create GitHub Releases, tags, or release assets. Successful cross-compilation does not replace runtime testing on each target operating system.

## Usage

### Interactive mode

Run without arguments to launch the interactive menu:

```bash
./unren-go
```

The program detects the game in the current directory by default. You can also specify the game directory:

```bash
./unren-go /path/to/game
```

The interactive menu provides the following operations:

1. Extract RPA archives.
2. Decompile RPYC scripts and RPYMC compiled modules.
3. Enable the developer console and menu.
4. Enable quick save/load.
5. Enable skipping unseen content.
6. Enable extended rollback.
7. Apply patch options 3–6.
8. Extract, decompile, and apply all patch options.

Source cleanup is disabled in interactive mode for safety.

### Command-line mode

```bash
# Extract RPA archives.
./unren-go -e /path/to/game

# Decompile RPYC and RPYMC files.
./unren-go -d /path/to/game

# Extract RPA archives and decompile RPYC scripts.
./unren-go -e -d /path/to/game

# Extract, decompile, and apply all patches.
./unren-go --all /path/to/game

# Enable selected patch options.
./unren-go --console --skip /path/to/game

# Perform all operations and remove eligible source files.
./unren-go --all --clean /path/to/game
```

### Command-line options

| Flag | Short | Description |
|---|---|---|
| `--extract` | `-e` | Extract RPA archives. |
| `--decompile` | `-d` | Decompile `.rpyc` and `.rpymc` files. |
| `--all` | `-a` | Extract RPA archives, decompile RPYC scripts, and apply all patches. |
| `--clean` | `-c` | Remove eligible `.rpa`, `.rpyc`, and `.rpymc` sources after successful processing. |
| `--console` | | Enable the developer console and menu. |
| `--quicksave` | | Enable quick save/load. |
| `--skip` | | Force-enable skipping unseen content. |
| `--rollback` | | Enable extended rollback. |
| `--help` | `-h` | Show help and usage. |
| `--version` | `-v` | Show version information. |

`--clean` must be used together with `--extract`, `--decompile`, or `--all`. It does not start an extraction or decompilation operation by itself; invalid combinations are rejected before game detection.

Automation mode returns a nonzero exit code when an operation fails, allowing scripts and CI to detect failures.

## Archive extraction safety

The embedded RPA extraction tools include validation to reduce the risk of malformed or malicious archives affecting files outside the intended extraction directory.

- Uses restricted pickle handling for archive indexes.
- Limits compressed and decompressed archive-index sizes.
- Rejects truncated or invalid zlib streams and invalid archive entry boundaries.
- Rejects absolute paths and parent-directory traversal.
- Rejects invalid path components, control characters, and reserved Windows device names.
- Prevents extraction paths from escaping the selected output directory through symbolic-link parent directories.
- Refuses to overwrite symbolic links, non-regular files, and files with multiple hard links.
- Writes extracted data to a temporary file before installing the destination.

The primary extractor is the modified `rpatool.py` implementation. If it fails, UnRen-Go attempts the simpler `rpa.py` fallback, which supports RPA-3.0 only.

## RPYC decompilation

Batch discovery includes `.rpyc` and `.rpymc`; outputs are written as `.rpy` and `.rpym` respectively. The decoder selection is based on the compiled container and serialized data, not solely on the game's displayed Ren'Py version.

### Backend order

1. **Portable `rpycdec`**: On Windows x64, UnRen-Go searches for `rpycdec-windows-x64.exe` beside itself. The `UNREN_RPYCDEC` environment variable can override the path. The standalone engine detects legacy RPYC and RPC2 containers, tries Slot 1 (original source) before Slot 2 (translated source), and uses a restricted pickle unpickler.
2. **Bundled `unrpyc` fallback**: If the portable engine fails, UnRen-Go attempts the original bundled unrpyc backend when a compatible Python runtime is available in the game. This fallback is attempted independently for each file.

The legacy fallback uses Python 2.7 for Ren'Py 7 and Python 3.9 or later for Ren'Py 8. Generated `renpy/vc_version.py` metadata is checked first. Runtime directory names are used only as a fallback. If both Python 2 and Python 3 runtimes exist and the Ren'Py major version cannot be determined reliably, UnRen-Go refuses to guess and does not launch an incompatible interpreter.

### Portable runtime scope

The Actions workflow currently packages the standalone RPYC engine for Windows x64. Keep `unren-go-windows-x64.exe` and `rpycdec-windows-x64.exe` together. No system Python installation is required for RPYC decompilation through this backend. RPA extraction still requires the game's bundled Python runtime. Other operating systems currently use the existing game-Python/unrpyc fallback.

### Output and source safety

Both RPYC engines write into private sibling staging directories. The unrpyc fallback also reads a temporary copy of the original compiled file. A completed non-empty regular output is installed with exclusive file creation, so an existing or concurrently created `.rpy`／`.rpym` file is not overwritten. Failed or empty temporary output is discarded. Original `.rpyc`／`.rpymc` files are retained unless the user explicitly enables `--clean` and the applicable processing operation succeeds.

Existing `.rpy` and `.rpym` files are skipped. The special `un.rpyc` file is also skipped.

### Decompilation success verification

A process exit code alone is not sufficient. UnRen-Go requires the selected backend to complete successfully and produce a non-empty regular output file in the private staging directory. The output is then installed without overwriting an existing path. For the legacy unrpyc backend, the explicit one-file success marker is also required.

## Source cleanup behavior

The `--clean` option applies different rules to RPA, RPYC, and RPYMC source files.

### RPA cleanup

RPA archives are removed only when all RPA extraction operations complete without errors. If an archive cannot be extracted, RPA cleanup is skipped.

### RPYC cleanup

- Only `.rpyc` and `.rpymc` files successfully decompiled during the current run are eligible for removal.
- Existing `.rpy`／`.rpym` outputs are skipped and their compiled sources are preserved.
- Failed or unprocessed RPYC／RPYMC files are preserved.
- The special `un.rpyc` file is never added to the cleanup list.
- If any RPYC／RPYMC decompilation fails, or directory traversal reports an error, compiled-script cleanup is skipped for that run.

If an eligible RPYC source cannot be deleted because of a filesystem error, the operation reports a failure.

## Temporary files

The embedded Python scripts are extracted into a private temporary directory created by UnRen-Go, rather than being written directly into the game directory. The directory is removed when the runner finishes. RPYC outputs are staged beside their respective source files and are removed after installation or failure.

## Tests and continuous integration

The Actions workflow runs on pushes to `gofix_2` and through manual dispatch. It performs:

1. A Windows x64 standalone `rpycdec` build and CLI smoke tests.
2. Per-file decompilation attempts against the exact pinned set of 17 Ren'Py 7.8.2 RPYC samples.
3. Native Windows Go tests, including an integration test that invokes the real portable decoder through the Go runner.
4. Go tests and Python regression tests on Linux.
5. Cross-platform Go builds for nine targets.
6. Artifact upload, including the portable decoder, main Go binaries, license notices, and sample report.
7. A final validation job that fails the workflow if any sample fails or the Windows integration job does not pass.

The sample report records the result for each file. See [docs/RPYC_ENGINE.md](docs/RPYC_ENGINE.md) for backend details and test behavior.

## Version

Current application version: `0.0.6`

```bash
./unren-go --version
```

## Credits

- **Original UnRen utility:** [Sam](https://f95zone.to/members/sam.7899/) — the original UnRen 1.0.11d Windows batch script.
- **RPYC decompiler:** [unrpyc](https://github.com/CensoredUsername/unrpyc) by Yuri K. Schlesner, CensoredUsername, and Jackmcbarn. This branch retains unrpyc v1.3.2 for Python 2 and v2.0.2 for Python 3.
- **Additional RPYC decoder:** [rpycdec](https://github.com/cnfatal/rpycdec) by cnfatal, pinned to a specific upstream revision for the portable Windows x64 build. Its MIT license is included in `THIRD_PARTY_LICENSES.md`.
- **RPA extraction:** [rpatool](https://github.com/Shizmob/rpatool) by Shizmob. This project uses a modified, read-only extraction implementation with additional archive-safety checks. The upstream project is licensed under WTFPL v2.
- **Ren'Py:** Credit for the Ren'Py engine and archive format goes to Tom Rothamel (renpytom) and the Ren'Py contributors.

## License and attribution

This repository does not currently contain a top-level project `LICENSE` file. The licenses of bundled third-party components should not be interpreted as a single project-wide license.

- The bundled unrpyc source retains its MIT license and copyright notices.
- The `rpycdec` component is MIT licensed; its license is included in `THIRD_PARTY_LICENSES.md`.
- The upstream rpatool component is licensed under the WTFPL v2.
- Refer to the respective upstream projects for their full license terms and attribution requirements.

Use these tools only with game files and archives that you are authorized to access, extract, or modify.
