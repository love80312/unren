> **README 維護備註：** 本文件由 ChatGPT 協助整理，日期：2026-12-10。

# UnRen-Go

Cross-platform Ren'Py game utility, ported from [UnRen 1.0.11d](https://f95zone.to/threads/unren-bat-v1-0-11d-rpa-extractor-rpyc-decompiler-console-developer-menu-enabler.3083/).

This is the personal `gofix_2` branch. It provides RPA extraction, multi-engine RPYC decompilation, safer temporary-file handling, and standalone game configuration patches.

## Features

- **RPA Extraction**: Extract Ren'Py archives in RPA-2.0, RPA-3.0, and RPA-3.2 formats.
- **RPYC/RPYMC Decompilation**: Batch-detect `.rpyc` scripts and `.rpymc` compiled modules, try the standalone `rpycdec` backend first; use bundled `unrpyc` as a per-file compatibility fallback when a suitable game Python runtime is available.
- **Native Portable RPYC Engines**: Windows x64／ARM64, Linux x64／ARM64, and macOS Intel x64／Apple Silicon ARM64 packages include a matching standalone `rpycdec` executable.
- **Python 2 / Python 3 Fallback**: Retains unrpyc v1.3.2 for Python 2.7 and unrpyc v2.0.2 for Python 3.9 or later. Ren'Py 7 uses Python 2; Ren'Py 8 uses Python 3.
- **Format-Aware Decoding**: The compiled-script backend detects legacy RPYC and RPC2 containers, tries Slot 1 before Slot 2, and reconstructs the serialized Ren'Py AST.
- **Game Detection**: Detect Ren'Py game directories and inspect generated version metadata before selecting a fallback Python runtime.
- **Developer Console/Menu**: Enable developer mode, including the developer console (SHIFT+O) and developer menu (SHIFT+D).
- **Quick Save/Load**: Enable F5/F9 quick save and load hotkeys without assuming a particular `config.underlay` layout.
- **Skip Unseen Content**: Force-enable skipping of unseen text.
- **Extended Rollback**: Extend the rollback limit and preserve existing game key bindings; add mouse-wheel-up rollback and mouse-wheel-down dialogue dismissal.
- **TL Language Selector**: Add an independent language selector for Ren'Py 7.x and 8.x. The selector and F6 hotkey are available only in the main-menu context; both are hidden during gameplay. It lists loaded language subdirectories under `game/tl/` without editing the game's `screens.rpy` or `game_menu`.
- **Single Game-Local Save Location**: Optional patch to make desktop saves and persistent data use only `game/saves`; Ren'Py Sync and all extra save locations are disabled for this option.
- **Controlled Source Cleanup**: Remove eligible RPA, RPYC, and RPYMC source files only after their respective processing steps succeed.
- **Output Protection**: Existing `.rpy` files are not overwritten; failed staged outputs are discarded and original `.rpyc` files are retained.

## Build and download

### Requirements

- Go 1.25.6 or later for building from source.
- Bash for running the cross-platform Go build script.
- A complete Git checkout with commit history. Windows Explorer version metadata is generated from the number of commits reachable from the checked-out `HEAD`.
- Python 3.12, PyInstaller 6.22.3, and the pinned `rpycdec` revision for building the standalone decoder.
- A game-bundled Python runtime is needed for RPA extraction and the legacy `unrpyc` fallback.
- The matching standalone `rpycdec` executable does not require a separate system Python installation or the game's Python runtime for RPYC/RPYMC decoding.

### Build the Go executables from source

Build all six supported 64-bit targets:

```bash
bash ./build.sh
```

The script generates these Go binaries in `dist/`:

| Operating System | Architecture | Output |
|---|---|---|
| Windows | x64 | `unren-go-windows-x64.exe` |
| Windows | ARM64 | `unren-go-windows-arm64.exe` |
| Linux | x64 | `unren-go-linux-x64` |
| Linux | ARM64 | `unren-go-linux-arm64` |
| macOS | Intel x64 | `unren-go-macos-x64` |
| macOS | Apple Silicon ARM64 | `unren-go-macos-arm64` |

The script embeds Windows VERSIONINFO resources into both Windows executables. It installs the pinned build-time tool `go-winres` when needed. The generated Windows file properties show product name, file description, file/product version, original filename, company, and copyright. The FileVersion and ProductVersion use `0.0.<commit-count>.0`; the count is calculated from the complete Git history at the build's `HEAD` and is independent of the CLI application version.

`build.sh` builds the Go application only. The standalone `rpycdec` executable must be built on its target operating system; the Actions workflow performs that native build and pairs it with the matching Go executable.

### Download the paired platform ZIP

The personal workflow runs on pushes to `gofix_2` and through manual dispatch. Every supported target gets its own Actions artifact:

| Artifact name | Platform |
|---|---|
| `UnRen-Go-windows-x64` | Windows x64 |
| `UnRen-Go-windows-arm64` | Windows ARM64 |
| `UnRen-Go-linux-x64` | Linux x64 |
| `UnRen-Go-linux-arm64` | Linux ARM64 |
| `UnRen-Go-macos-x64` | macOS Intel x64 |
| `UnRen-Go-macos-arm64` | macOS Apple Silicon ARM64 |

To download:

1. Open the repository's **Actions** tab.
2. Select the latest **Build (Platform ZIP Artifacts)** run for `gofix_2`.
3. Download the artifact matching the operating system and CPU architecture.
4. Extract the ZIP. It contains the matching `unren-go` executable, `rpycdec` executable, `THIRD_PARTY_LICENSES.md`, and `README-PORTABLE.txt`.
5. Keep the two executable files in the same directory. Do not mix files from different platform packages.

On Linux and macOS, run `chmod +x` on both executables after extraction if the ZIP utility did not preserve executable permissions. The workflow builds the decoder and runs the RPYC sample suite and Go integration tests natively on each target platform before uploading it.

Actions artifacts are retained for 30 days. This workflow does not create GitHub Releases, tags, or release assets. The 32-bit Linux targets (x86 and ARM) are no longer part of the standard build matrix; the supported release packages are the six 64-bit targets listed above.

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
3. Extract RPA archives, then decompile RPYC/RPYMC files (1+2 only).
4. Perform all processing operations and apply all convenience patches (1, 2, and 6-9).
5. Apply all convenience patches (6-9).
6. Enable developer mode (SHIFT+O console and SHIFT+D developer menu).
7. Enable F5/F9 quick save/load hotkeys.
8. Enable skipping unseen content.
9. Extend rollback and enable mouse-wheel dialogue controls.
10. Install the optional TL language selector (Ren'Py 7/8, main menu only).
11. Use only `game/saves` for desktop saves and persistent data.

Option 3 does not change game convenience settings. Option 4 performs extraction, decompilation, and options 6-9. Option 5 only applies options 6-9. Options 10 and 11 are separate and are not included in options 4 or 5.

Source cleanup is disabled in interactive mode for safety.

### TL language selector

Choose option 10 to create `game/unren-language.rpy`. This option requires generated `renpy/vc_version.py` metadata that explicitly identifies the game as Ren'Py 7.x or 8.x. Runtime-folder guesses are not accepted for this option. Ren'Py 6.x is intentionally not supported. If the metadata is missing, unsupported, or contradictory, UnRen skips the language-selector patch rather than guessing.

The language tab appears only in Ren'Py's main-menu context. Clicking it or pressing **F6** opens the language menu. After a new game is started or a save is loaded, Ren'Py changes its built-in `main_menu` state to `False`; the tab and the F6 binding are then absent. Language switching is therefore unavailable during story playback and from the in-game pause menu. Menus opened from the main menu, such as Preferences, remain within the main-menu context and can still use the selector.

The selector uses Ren'Py 7/8's built-in `main_menu` state as its gate. It does not rewrite `screens.rpy`, replace the game's `preferences` screen, or edit `game_menu`. It adds an independent always-shown screen when the Ren'Py version exposes that API, with a fallback to overlay screens on older versions. It does not force-edit the game's own menu layout.

The selector scans `config.gamedir/tl/` and lists only existing direct subdirectories that Ren'Py reports through the public `renpy.known_languages()` API. Choosing **Original Text** switches back to the game's source language; choosing a folder uses its name as the Ren'Py language identifier. It uses the native `Language()` action and does not mutate Ren'Py's internal translator registry.

The selector does not create translations or translate any text. A language folder must already exist under `game/tl/` and contain usable Ren'Py translation files for the language to have an effect. The game must be restarted after adding or changing translation files so Ren'Py can load them.

### Single game-local save directory

Choose option 11 to create `game/unren-save-location.rpy` and verify/create `game/saves/`. On desktop platforms, the patch sets `config.savedir` during Ren'Py's `python early` phase to the exact `config.gamedir/saves` path used by Ren'Py's built-in game-local save location. Ren'Py's multi-location manager de-duplicates this identical path, so the AppData location is not added as a second active location.

After Ren'Py's built-in Sync initialization, the patch clears `config.extra_savedirs` and disables Ren'Py Sync. This prevents the additional `%APPDATA%\RenPy\...\sync` save location from being used. Android, iOS, macOS app bundles, and browser builds retain their platform-managed save locations.

This is an opt-in change and is intentionally excluded from options 4 and 5. Existing saves in `%APPDATA%\RenPy\...` are not moved or deleted; after enabling this patch, those old saves are no longer part of the active save locations. Back up and manually migrate any required `.save` and `persistent` data into `game/saves/` before using the new location. Do not copy older persistent data over a newer version. Any previous `game/save/` folder created by the earlier option 11 draft is left untouched and is not an active save location under this corrected patch. The game installation directory must be writable. Games installed under protected locations such as `Program Files` may fail to save locally; in that case remove `unren-save-location.rpy` to restore Ren'Py's original path behavior. Removing UnRen patch files does not delete `game/saves/` or its contents.

The patch deliberately clears every entry in `config.extra_savedirs`, not only Ren'Py Sync. Games that depend on custom extra save folders or Ren'Py Sync will no longer use those locations while this patch is active.

### Command-line mode

```bash
# Extract RPA archives.
./unren-go -e /path/to/game

# Decompile RPYC and RPYMC files.
./unren-go -d /path/to/game

# Extract RPA archives and decompile RPYC scripts.
./unren-go -e -d /path/to/game

# Extract, decompile, and apply all four convenience patches.
./unren-go --all /path/to/game

# Enable selected convenience patches.
./unren-go --console --skip /path/to/game

# Perform all command-line operations and remove eligible source files.
./unren-go --all --clean /path/to/game
```

### Command-line options

| Flag | Short | Description |
|---|---|---|
| `--extract` | `-e` | Extract RPA archives. |
| `--decompile` | `-d` | Decompile `.rpyc` and `.rpymc` files. |
| `--all` | `-a` | Extract RPA archives, decompile RPYC scripts, and apply the four convenience patches. |
| `--clean` | `-c` | Remove eligible `.rpa`, `.rpyc`, and `.rpymc` sources after successful processing. |
| `--console` | | Enable developer mode and its console/menu. |
| `--quicksave` | | Enable F5/F9 quick save/load. |
| `--skip` | | Force-enable skipping unseen content. |
| `--rollback` | | Enable extended rollback controls. |
| `--help` | `-h` | Show help and usage. |
| `--version` | `-v` | Show version information. |

The TL language selector and single game-local save patch are currently interactive-menu operations and are not part of `--all`.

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

1. **Portable `rpycdec`**: UnRen-Go searches for the matching standalone decoder beside itself. The `UNREN_RPYCDEC` environment variable can override the path. The standalone engine detects legacy RPYC and RPC2 containers, tries Slot 1 (original source) before Slot 2 (translated source), and uses a restricted pickle unpickler.
2. **Bundled `unrpyc` fallback**: If the portable engine fails, UnRen-Go attempts the original bundled unrpyc backend when a compatible Python runtime is available in the game. This fallback is attempted independently for each file.

The legacy fallback uses Python 2.7 for Ren'Py 7 and Python 3.9 or later for Ren'Py 8. Generated `renpy/vc_version.py` metadata is checked first. Runtime directory names are used only as a fallback. If both Python 2 and Python 3 runtimes exist and the Ren'Py major version cannot be determined reliably, UnRen-Go refuses to guess and does not launch an incompatible interpreter.

### Portable runtime scope

Each supported platform ZIP contains a native standalone RPYC engine and the matching Go executable. Keep them in the same directory. No system Python installation is required for RPYC/RPYMC decompilation through the standalone backend. RPA extraction still requires the game's bundled Python runtime. The legacy `unrpyc` fallback also requires a compatible game-bundled interpreter.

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

The Actions workflow runs on pushes to `gofix_2` and through manual dispatch. It checks out the complete Git history so Windows VERSIONINFO can derive a deterministic file/product version from the number of commits reachable from the exact build revision. It builds six platform packages on native runners. Each job:

1. Builds the matching standalone `rpycdec` executable with pinned PyInstaller and upstream source versions.
2. Runs CLI smoke tests and validates the supplied 17 Ren'Py 7.8.2 RPYC samples.
3. Runs the Go test suite with the matching `rpycdec` sidecar, including real process integration where supported by the test suite.
4. Builds the matching native Go executable.
5. Verifies Windows VERSIONINFO fields on Windows targets.
6. Uploads a paired Actions artifact containing both executables, license notices, and portable usage notes.

Per-file sample results are printed in each platform job log; no sample report is placed in the downloadable artifacts. See [docs/RPYC_ENGINE.md](docs/RPYC_ENGINE.md) for backend details and test behavior.

## Version

CLI application version: `0.0.6`.

Windows Explorer FileVersion and ProductVersion are generated from the number of commits reachable from the checked-out Git `HEAD`, using the numeric format `0.0.<commit-count>.0`. For example, a source revision with 82 reachable commits produces `0.0.82.0`. This is a build-history identifier, not a replacement for the CLI application version or a semantic release tag.

```bash
./unren-go --version
```

## Credits

- **Original UnRen utility:** [Sam](https://f95zone.to/members/sam.7899/) — the original UnRen 1.0.11d Windows batch script.
- **RPYC decompiler:** [unrpyc](https://github.com/CensoredUsername/unrpyc) by Yuri K. Schlesner, CensoredUsername, and Jackmcbarn. This branch retains unrpyc v1.3.2 for Python 2 and v2.0.2 for Python 3.
- **Additional RPYC decoder:** [rpycdec](https://github.com/cnfatal/rpycdec) by cnfatal, pinned to a specific upstream revision for all native portable platform builds. Its MIT license is included in `THIRD_PARTY_LICENSES.md`.
- **Windows VERSIONINFO tooling:** [go-winres](https://github.com/tc-hib/go-winres), used only at build time to embed Explorer file details.
- **RPA extraction:** [rpatool](https://github.com/Shizmob/rpatool) by Shizmob. This project uses a modified, read-only extraction implementation with additional archive-safety checks. The upstream project is licensed under WTFPL v2.
- **Ren'Py:** Credit for the Ren'Py engine and archive format goes to Tom Rothamel (renpytom) and the Ren'Py contributors.

## License and attribution

This repository does not currently contain a top-level project `LICENSE` file. The licenses of bundled third-party components should not be interpreted as a single project-wide license.

- The bundled unrpyc source retains its MIT license and copyright notices.
- The `rpycdec` component is MIT licensed; its license is included in `THIRD_PARTY_LICENSES.md`.
- The upstream rpatool component is licensed under the WTFPL v2.
- `go-winres` is used only as a build-time tool and is not incorporated into the distributed executable.
- Refer to the respective upstream projects for their full license terms and attribution requirements.

Use these tools only with game files and archives that you are authorized to access, extract, or modify.
