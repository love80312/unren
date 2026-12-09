# RPYC decode engine

UnRen-Go remains a Go application. Go manages game discovery, file safety,
backend selection, output installation, and cleanup. RPYC deserialization and
Ren'Py AST reconstruction are delegated to specialized engines.

## Backend order

1. `rpycdec` is the first-choice portable backend. It recognizes legacy RPYC
   and RPC2 containers, tries the original slot before the translated slot,
   uses a restricted pickle unpickler, and writes readable source.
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

## Portable Windows x64 package

The Actions workflow builds `rpycdec-windows-x64.exe` with PyInstaller from the
pinned upstream revision:

`cnfatal/rpycdec@3be3068c4ff1c321027a90763bf3b2a7b2a738ac` and
PyInstaller `6.22.3`.

The final Actions Artifact contains both:

- `unren-go-windows-x64.exe`
- `rpycdec-windows-x64.exe`

Keep both files in the same directory. The standalone decoder embeds its own
Python runtime and does not require a separate Python installation or the
Ren'Py game's Python runtime. `UNREN_RPYCDEC` can override the executable path.
The final artifact also includes `THIRD_PARTY_LICENSES.md`.

The Windows x64 workflow packages the standalone backend. The Windows x86 Go
binary is intentionally not built or included because the bundled portable
RPYC decoder is x64-only. Linux x86 and the other configured targets remain.
Other platforms retain the existing game-Python/unrpyc path until matching
native portable engines are built and tested.

## Output safety

Both engines write output into private sibling staging directories. The
unrpyc fallback also reads a temporary copy of the compiled input. UnRen-Go
requires a non-empty regular source output and installs it with exclusive file
creation (`O_EXCL`). Existing `.rpy` and `.rpym` files are skipped and cannot be
replaced by a decoder race. Original `.rpyc` and `.rpymc` files are retained.
Failed temporary directories are removed.

## Actual sample validation

The Windows Actions job runs `scripts/test_rpycdec_samples.py` against every
`.rpyc` file under `未能解/` (currently 17 supplied Ren'Py 7.8.2 samples). It
prints a PASS/FAIL line for each file and a final summary in the decoder job
log. The test remains a required CI gate, but it does not generate or upload a
sample report. The user-facing artifacts contain only the portable decoder,
license notices, and configured Go binaries. A final validation job fails the
overall Actions workflow if any sample failed.

The source sample files are not included in the downloadable artifacts; they
remain in the repository and are consumed by the Windows workflow. A separate
native Windows job also runs the actual Go runner against `script.rpyc` with the
downloaded portable executable, covering backend discovery, process
invocation, staging, validation, and final output installation.

## Third-party license

The pinned rpycdec project is MIT licensed. Its copyright and license text are
included in `THIRD_PARTY_LICENSES.md`.
