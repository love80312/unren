# RPYC decode engine

UnRen-Go remains a Go application. Go manages game discovery, file safety,
backend selection, output installation, and cleanup. RPYC deserialization and
Ren'Py AST reconstruction are delegated to specialized engines.

## Backend order

1. `rpycdec` is the first-choice portable backend. It recognizes legacy RPYC
   and RPC2 containers, supports original/translated slots, uses a restricted
   pickle unpickler, and writes readable source.
2. The bundled `unrpyc` implementation remains the compatibility fallback.
   It is attempted per file only when rpycdec fails and a game Python runtime
   exists. Ren'Py version detection reads generated `renpy/vc_version.py`
   metadata first. Ren'Py 7 uses Python 2; Ren'Py 8 uses Python 3. If both
   runtime families exist but version metadata remains unknown, UnRen refuses
   to guess and does not launch an incompatible interpreter.

The decoder choice is not based solely on the game's Ren'Py major version. The
RPYC backend parses the actual container and serialized AST. Game version is
used only to choose the legacy Python fallback. Batch discovery includes both
`.rpyc` script files and `.rpymc` compiled modules; they are installed as `.rpy`
and `.rpym` source files respectively.

## Paired platform packages

The Actions workflow creates one downloadable artifact for each supported
64-bit platform target:

- Windows x64
- Windows ARM64
- Linux x64
- Linux ARM64
- macOS Intel x64
- macOS Apple Silicon ARM64

Each artifact is a paired package containing its matching `unren-go` binary,
its native standalone `rpycdec` executable, and `THIRD_PARTY_LICENSES.md`.
The decoder is built by PyInstaller on a native runner for that operating
system and architecture; it is not cross-compiled from Windows. This avoids
shipping a Windows executable inside a Linux or macOS package.

The platform-specific decoder names are selected by `runner.findPortableRPYCDecoder`.
The Windows ARM64 and Linux ARM64 packages use the generic adjacent names
`rpycdec.exe` and `rpycdec`, respectively. Other targets use their explicit
platform names. `UNREN_RPYCDEC` can override the selected executable path.

The standalone decoder embeds its own Python runtime and does not require a
separate Python installation or the Ren'Py game's Python runtime. RPA
extraction still requires the game's bundled Python runtime. If the standalone
engine fails, the bundled `unrpyc` fallback also requires a compatible
interpreter inside the game.

## Windows file version information

Both Windows executables in each package carry Windows VERSIONINFO resources:
`unren-go` is generated with `go-winres`, and `rpycdec` is generated with
PyInstaller's `--version-file` option. The version number is derived from the
number of Git commits reachable from the packaged source revision, not from
`const version` in `main.go`; the CLI application version remains independent.
The decoder's `OriginalFilename` is set to the actual platform-specific
executable name. Both resources contain English and Traditional Chinese string
tables for the company, product, description, version, copyright, and comments.

The workflow validates both executables after building them. The PowerShell
checks read the Windows file version resource and compare the expected values
for each field. This checks the actual built files rather than only checking
the resource configuration source.

## Build and validation

Each native platform job performs the following steps:

1. Run the cross-platform Python safety, fallback, and harness regression gate
   before starting any native package build.
2. Build the standalone decoder with PyInstaller `6.22.3` from the pinned
   `rpycdec` revision
   `cnfatal/rpycdec@3be3068c4ff1c321027a90763bf3b2a7b2a738ac`.
3. On Windows, generate a bilingual PyInstaller VERSIONINFO file using the
   Git commit count, embed it in `rpycdec`, and verify the resulting EXE.
4. Run the decoder AST-dump and source-generation checks against every supplied
   sample under `未能解/` (currently 17 Ren'Py 7.8.2 `.rpyc` samples).
5. Run the Go test suite with `UNREN_RPYCDEC` pointing to that native decoder,
   exercising the actual sidecar integration on the same operating system.
6. Build the matching native Go executable. On Windows, embed and verify its
   separate VERSIONINFO resource. Upload both executables and the license
   notice together as `UnRen-Go-<platform>`.

The PyInstaller entry point explicitly configures stdout and stderr as UTF-8
with `backslashreplace`; the sample harness also sets `PYTHONUTF8=1` and
`PYTHONIOENCODING=utf-8:backslashreplace` for decoder subprocesses. This is
important on Windows, where a non-interactive process may otherwise use an
ANSI code page such as CP1252. An unrepresentable AST string could make the
`dump` command fail while writing its console output even when source
reconstruction succeeds. Failure diagnostics are bounded and use escaped
fallback characters so reporting one error cannot raise a second encoding
exception.

The sample checks require an AST dump to complete and the decompiled output to
be a non-empty UTF-8 source file without NUL bytes. They are stronger than an
exit-code-only smoke test, but they are **not** a proof of semantic equivalence.
A full round-trip comparison requires the matching Ren'Py SDK: compile the
source again and compare the original and rebuilt ASTs. The upstream `rpycdec`
project uses this SDK-based strategy; UnRen does not claim that test coverage
until matching SDK fixtures are added and run.

The sample files and sample reports are not included in downloadable
artifacts. Per-file PASS/FAIL results are printed in the relevant Actions job
log. Actions artifacts are retained for 30 days. This workflow does not create
GitHub Releases, tags, or release assets.

## Output safety

Both engines write output into private sibling staging directories. The
unrpyc fallback also reads a temporary copy of the compiled input. UnRen-Go
requires a non-empty regular source output and installs it with exclusive file
creation (`O_EXCL`). Existing `.rpy` and `.rpym` files are skipped and cannot be
replaced by a decoder race. Original `.rpyc` and `.rpymc` files are retained.
Failed temporary directories are removed.

## Third-party license

The pinned rpycdec project is MIT licensed. Its copyright and license text is
included in `THIRD_PARTY_LICENSES.md` in every platform package.
