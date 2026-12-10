"""PyInstaller entry point for the portable rpycdec backend."""

import sys

from rpycdec.cli import main


def configure_utf8_streams() -> None:
    """Make AST and diagnostic output deterministic across Windows code pages."""
    for stream in (sys.stdout, sys.stderr):
        reconfigure = getattr(stream, "reconfigure", None)
        if callable(reconfigure):
            reconfigure(encoding="utf-8", errors="backslashreplace")


if __name__ == "__main__":
    configure_utf8_streams()
    raise SystemExit(main())
