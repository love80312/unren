"""PyInstaller entry point for the portable rpycdec backend."""

import sys

from rpycdec.cli import main
from renpy import ast, util


def configure_utf8_streams() -> None:
    """Make AST and diagnostic output deterministic across Windows code pages."""
    for stream in (sys.stdout, sys.stderr):
        reconfigure = getattr(stream, "reconfigure", None)
        if callable(reconfigure):
            reconfigure(encoding="utf-8", errors="backslashreplace")


def fix_call_expression() -> None:
    """Add the "pass" that "call expression X pass (args)" requires.

    rpycdec omits it, which silently turns the arguments into a function call
    on the label expression.
    """
    original = ast.Call.get_code

    def get_code(self, **kwargs) -> str:
        code = original(self, **kwargs)
        arguments = util.attr(self, "arguments")
        if util.attr(self, "expression") and arguments:
            position = code.rfind(util.get_code(arguments, **kwargs))
            code = code[:position] + " pass " + code[position:]
        return code

    ast.Call.get_code = get_code


def fix_menu_say() -> None:
    """Drop "nointeract" from the say statement inside a menu.

    It is implied there, and the menu parser of older Ren'Py 7 releases rejects
    it as "end of line expected".
    """
    original = ast.Menu.get_code

    def get_code(self, **kwargs) -> str:
        code = original(self, **kwargs)
        say = kwargs.get("menu_say")
        if say:
            line = util.get_code(say, **kwargs)
            position = line.rfind(" nointeract")
            if position > line.rfind('"'):
                fixed = line[:position] + line[position + len(" nointeract") :]
                code = code.replace(util.indent(line), util.indent(fixed), 1)
        return code

    ast.Menu.get_code = get_code


if __name__ == "__main__":
    configure_utf8_streams()
    fix_call_expression()
    fix_menu_say()
    raise SystemExit(main())
