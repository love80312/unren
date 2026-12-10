# RPA extraction compatibility and safety

UnRen-Go uses the bundled game Python runtime for RPA extraction. The primary
extractor is the embedded `rpatool.py`; a separate, smaller extractor is kept
as a fallback. Both are retained because they have different parser coverage.

## Supported format boundaries

| Format | Primary extractor | Fallback extractor | UnRen status |
|---|---:|---:|---|
| RPA 2.0 | Yes | No | Supported by primary |
| RPA 3.0 | Yes | Yes | Supported by both |
| RPA 3.2 | Yes | No | Supported by primary |
| RPA 4.0 sealed | No | No | Not currently decrypted by UnRen |
| RPA 1 (`.rpi` extension) | No | No | Not currently integrated |

RPA 4.0 is not equivalent to an ordinary unencrypted RPA archive. The pinned
upstream `rpycdec` project can inspect sealed archive file tables, but member
contents require the appropriate build-specific decryption key. UnRen does not
currently expose an RPA key input or connect `rpycdec`'s keyed RPA command to its
RPA workflow, so it must not report sealed RPA 4.0 members as extracted.

The official Ren'Py loader remains the format and precedence reference. The
`rpa-toolkit` project is useful comparative material for RPA 1/2/3/3.2 and
RPYC/RPYMC support, but its WTFPL license is not imported into UnRen. Format
claims in this document describe UnRen's own integrated extractors, not every
feature advertised by external tools. Reference projects:

- [Ren'Py official loader](https://github.com/renpy/renpy/blob/master/renpy/loader.py) — format handlers and archive priority.
- [rpycdec](https://github.com/cnfatal/rpycdec) — RPYC/RPYMC inspection and SDK-based AST round-trip tests.
- [rpa-toolkit](https://github.com/regiellis/rpa-toolkit) — comparative RPA v1/v2/v3/v3.2 implementation.
- [unrpyc](https://github.com/CensoredUsername/unrpyc) — Ren'Py 7/8 script decompiler compatibility.

## Existing-file and archive-collision policy

Ren'Py checks loose files on disk before archive contents. Therefore an
existing file in the game directory must not be replaced merely because an
RPA archive contains the same path. The embedded primary and fallback
extractors now share a no-clobber installer:

- Existing regular single-link files are preserved and the archive member is
  skipped.
- Existing symlinks, special files, and hard-linked destinations are rejected.
- New files are published through a same-directory hard link when supported, so
  the completed temporary file appears atomically. Filesystems that disallow
  hard links fall back to exclusive creation (`O_CREAT | O_EXCL`) before bytes
  are copied.
- If copying fails, the destination created by that attempt is removed; the
  archive source is retained.
- For an RPA 3.0 archive, the fallback can safely retry after a primary
  partial failure: completed outputs are skipped while missing members can
  still be extracted. The fallback intentionally does not claim RPA 2.0 or
  RPA 3.2 support.

Archive files are ordered in descending path order to match Ren'Py's descending
archive registration order. Where multiple archives contain the same member,
the first archive processed wins, matching the loader's expected priority for
ordinary same-directory `.rpa` archives. Existing loose files still take
precedence over all extracted archive members.

## Validation

The Python regression suite checks restricted pickle loading, compressed-index
size limits, truncated and trailing zlib streams, block boundaries, multi-block
entries and virtual prefixes, supported RPA headers, path traversal, Windows
reserved names, symlink/hardlink protection, and fallback behavior. The new
installer tests cover first-write success, collision preservation, symlinks,
hard links, and non-file destinations. The release workflow runs these tests
in a dedicated gate before any platform package job.

RPA archive indexes use Python pickle. Restricted unpickling reduces risk but
is not a guarantee against every malicious input. Only process archives from
sources you trust.
