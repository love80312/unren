#!/usr/bin/env python
# -*- coding: utf-8 -*-
# Python 2.7 / Python 3 compatible automatic unrpyc launcher.
from __future__ import print_function

import os
import subprocess
import sys

SUCCESS_MARKER = b"> 1 file were successfully decompiled."


def _write_output(data):
    if not data:
        return
    stream = getattr(sys.stdout, "buffer", sys.stdout)
    try:
        stream.write(data)
    except TypeError:
        stream.write(data.decode("utf-8", "replace"))
    try:
        stream.flush()
    except Exception:
        pass


def _find_input_path(args):
    for arg in reversed(args):
        lower = arg.lower()
        if lower.endswith(".rpyc") or lower.endswith(".rpymc"):
            if os.path.isfile(arg):
                return arg
    return None


def _get_output_path(input_path):
    root, extension = os.path.splitext(input_path)
    if extension.lower() == ".rpymc":
        return root + ".rpym"
    return root + ".rpy"


def _run_core(core_path, args):
    try:
        sys.stdout.flush()
    except Exception:
        pass

    # Do not rely on the embedded interpreter to add the script directory to
    # sys.path. Launch through a tiny Python 2.7/3-compatible bootstrap that
    # explicitly inserts the directory before executing the upstream core.
    bootstrap = (
        # Ren'Py 7 runtimes may lack runpy, so execute the core directly.
        "import os, sys\n"
        "core_path = sys.argv[1]\n"
        "script_dir = os.path.dirname(os.path.abspath(core_path))\n"
        "sys.path.insert(0, script_dir)\n"
        "sys.argv = [core_path] + sys.argv[2:]\n"
        "__file__ = core_path\n"
        "handle = open(core_path, 'rb')\n"
        "source = handle.read()\n"
        "handle.close()\n"
        "exec(compile(source, core_path, 'exec'), globals())\n"
    )
    command = [sys.executable, "-O", "-c", bootstrap, core_path] + list(args)
    process = subprocess.Popen(
        command,
        stdout=subprocess.PIPE,
        stderr=subprocess.STDOUT,
        cwd=os.getcwd()
    )
    output, _ = process.communicate()
    _write_output(output)
    return process.returncode, output


def _remove_partial_output(path, existed_before):
    if existed_before or not os.path.lexists(path):
        return
    # Only remove a regular file created by the failed attempt. Never remove
    # a directory, symlink, or pre-existing user output.
    if os.path.isfile(path) and not os.path.islink(path):
        try:
            os.remove(path)
        except OSError:
            pass


def _normalise_path(path):
    """Return a comparison form that works with relative and case-folded paths."""
    if not path:
        path = os.getcwd()
    return os.path.normcase(os.path.realpath(os.path.abspath(path)))


def _ensure_script_dir_on_path(script_dir):
    """Make sibling modules importable even when embedded Python omits script_dir."""
    script_dir = os.path.abspath(script_dir)
    expected = _normalise_path(script_dir)

    for item in sys.path:
        if _normalise_path(item) == expected:
            return False

    # Some embedded Ren'Py interpreters construct sys.path from their own
    # runtime configuration and omit the directory containing the invoked
    # script. Insert it before importing the bundled decompiler modules.
    sys.path.insert(0, script_dir)
    return True


def _check_decompiler_imports(script_dir):
    """Fail early with the active module path if the bundled package is unusable."""
    script_dir = os.path.abspath(script_dir)
    added_script_dir = _ensure_script_dir_on_path(script_dir)
    try:
        import decompiler
        from decompiler import astdump, translate
        from decompiler.renpycompat import (
            pickle_safe_loads, pickle_safe_dumps, pickle_loads
        )
        import deobfuscate
        # Keep references alive until the bootstrap check has completed.
        _ = (decompiler, astdump, translate, pickle_safe_loads,
             pickle_safe_dumps, pickle_loads, deobfuscate)
        if added_script_dir:
            sys.stderr.write(
                "UnRen: added launcher directory to Python module search path: %s\n"
                % script_dir
            )
        return True
    except Exception as error:
        package_dir = os.path.join(script_dir, "decompiler")
        package_init = os.path.join(package_dir, "__init__.py")
        sys.stderr.write("UnRen: decompiler import preflight failed: %s\n" % error)
        sys.stderr.write("UnRen: launcher directory: %s\n" % script_dir)
        sys.stderr.write("UnRen: expected package directory: %s\n" % package_dir)
        sys.stderr.write("UnRen: package __init__.py exists: %s\n" %
                         ("yes" if os.path.isfile(package_init) else "no"))
        sys.stderr.write("UnRen: Python module search path:\n")
        for item in sys.path:
            sys.stderr.write("  %s\n" % item)
        return False


def main():
    script_dir = os.path.dirname(os.path.abspath(__file__))
    core_path = os.path.join(script_dir, "unrpyc_core.py")
    args = sys.argv[1:]

    if not os.path.isfile(core_path):
        sys.stderr.write("UnRen: required core file unrpyc_core.py is missing.\n")
        return 2
    if not _check_decompiler_imports(script_dir):
        return 3

    input_path = _find_input_path(args)
    if input_path is None:
        # Keep compatibility with non-single-file invocations.
        code, _ = _run_core(core_path, args)
        return code

    output_path = _get_output_path(input_path)
    existed_before = os.path.lexists(output_path)
    code, output = _run_core(core_path, args)

    if SUCCESS_MARKER in output:
        return 0
    if existed_before:
        # The core intentionally skipped an existing output. Do not retry or
        # touch any file in that case.
        return code
    if "--try-harder" in args:
        return code if code else 1

    # An import failure is an environment/package problem, not a file-format
    # problem. Retrying it with a different decoder strategy cannot help.
    if (b"No module named decompiler" in output or
            b"No module named 'decompiler'" in output):
        return code if code else 1

    _remove_partial_output(output_path, existed_before)
    sys.stdout.write("\nUnRen: standard decode failed; retrying with --try-harder.\n")
    retry_args = list(args)
    try:
        input_index = retry_args.index(input_path)
    except ValueError:
        input_index = len(retry_args)
    retry_args.insert(input_index, "--try-harder")
    retry_code, retry_output = _run_core(core_path, retry_args)
    if SUCCESS_MARKER in retry_output:
        return 0
    _remove_partial_output(output_path, existed_before)
    return retry_code if retry_code else 1


if __name__ == "__main__":
    sys.exit(main())
