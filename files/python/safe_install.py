"""Shared no-clobber installer injected into UnRen's embedded RPA extractors.

The Ren'Py loader checks loose files before archives. An extracted archive
must therefore never replace an existing loose file. A same-directory hard
link publishes a complete staged file atomically where supported; the fallback
uses exclusive creation so it still cannot replace an existing destination.
"""

# Existing files whose content differs from the archived member. The extractors
# exit with status 3 when this is not empty, so --clean keeps the archive.
skipped_different = []


def install_without_overwrite(source, destination):
    """Install a completed temp file without replacing the destination.

    Returns True when a new file is installed. Returns False when a regular,
    single-link destination already exists. Unsafe existing objects are errors.
    The source temp file is removed on success or a benign collision.
    """
    import errno
    import shutil
    import stat

    source_info = os.lstat(source)
    if not stat.S_ISREG(source_info.st_mode):
        raise ValueError("temporary extraction output is not a regular file")

    def skip_existing_file():
        # Re-check with lstat: never follow or silently accept a symlink,
        # special file, or hard-linked target that appeared during a race.
        existing = os.lstat(destination)
        if (not stat.S_ISREG(existing.st_mode) or
                getattr(existing, "st_nlink", 1) > 1):
            raise ValueError("refusing to overwrite an unsafe existing output path")
        import filecmp
        if not filecmp.cmp(source, destination, shallow=False):
            skipped_different.append(destination)
            print("Skipping existing file (not overwritten): {0}".format(destination))
        os.remove(source)
        return False

    # source and destination are created in the same parent directory. A
    # hard link makes the complete, already-written file visible in one step.
    if hasattr(os, "link"):
        try:
            os.link(source, destination)
        except OSError as exc:
            if getattr(exc, "errno", None) == errno.EEXIST:
                return skip_existing_file()

            # Some filesystems or Windows policies may disallow hard links.
            # Keep extraction functional with the exclusive-copy path below.
            fallback_errnos = set(
                value for value in (
                    getattr(errno, "EPERM", None),
                    getattr(errno, "EACCES", None),
                    getattr(errno, "ENOSYS", None),
                    getattr(errno, "ENOTSUP", None),
                    getattr(errno, "EOPNOTSUPP", None),
                    getattr(errno, "EMLINK", None),
                ) if value is not None
            )
            if getattr(exc, "errno", None) not in fallback_errnos:
                raise
        else:
            try:
                os.remove(source)
            except OSError:
                try:
                    os.remove(destination)
                except OSError:
                    pass
                raise
            return True

    # Portable fallback for filesystems that do not permit hard links. The
    # final component is still opened with O_EXCL, never following an existing
    # file, symlink, directory, or other object at that path.
    flags = os.O_WRONLY | os.O_CREAT | os.O_EXCL
    if hasattr(os, "O_BINARY"):
        flags |= os.O_BINARY
    try:
        descriptor = os.open(destination, flags, 0o666)
    except OSError as exc:
        if getattr(exc, "errno", None) == errno.EEXIST:
            return skip_existing_file()
        raise

    try:
        with os.fdopen(descriptor, "wb") as target:
            with open(source, "rb") as input_file:
                shutil.copyfileobj(input_file, target, COPY_CHUNK_BYTES)
            target.flush()
            if hasattr(os, "fsync"):
                os.fsync(target.fileno())
    except Exception:
        # This path was created by our O_EXCL call, so removing it cannot
        # delete a file that belonged to the user before extraction began.
        try:
            os.remove(destination)
        except OSError:
            pass
        raise

    try:
        os.remove(source)
    except OSError:
        try:
            os.remove(destination)
        except OSError:
            pass
        raise

    return True
