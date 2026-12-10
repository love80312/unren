# README TL Language Selector Section Replacement

將 README.md 原本的 `### TL language selector` 整節替換為以下內容：

### TL language selector

Choose option 10 to create `game/unren-language.rpy`. The selector supports Ren'Py 7.x and 8.x only; Ren'Py 6.x is intentionally unsupported.

Version detection first reads the game's `game/script_version.txt`. If this file exists, is readable, contains a valid integer version tuple, and identifies Ren'Py 7.x or 8.x, UnRen adopts that result immediately. Other `vc_version.py` files and Python runtime directory names cannot override a valid `script_version.txt`. This avoids rejecting a valid game marker because an unrelated SDK/runtime copy contains stale or malformed metadata.

Only when `game/script_version.txt` is absent does UnRen inspect available `renpy/vc_version.py` files. Conflicting valid fallback sources are rejected. A present but malformed, unreadable, or unsupported `script_version.txt` is a hard failure and is not silently replaced by a weaker source.

Option 10 prints diagnostics showing the exact game directory and `script_version.txt` path checked, whether the file exists, the parsing result, the selected metadata source, and the reason for any failure. Runtime folder names and ordinary `.rpy` syntax are not used to guess the engine version.

The language tab appears only in Ren'Py's main-menu context. Clicking it or pressing **F6** opens the language menu. After a new game is started or a save is loaded, Ren'Py changes its built-in `main_menu` state to `False`; the tab and F6 binding are then absent. Language switching is unavailable during story playback and from the in-game pause menu.

The selector does not rewrite `screens.rpy`, replace the game's preferences screen, or edit `game_menu`. It adds an independent overlay screen and uses Ren'Py's native `Language()` action. The selector scans `config.gamedir/tl/` and lists existing direct subdirectories that Ren'Py reports through the public `renpy.known_languages()` API. It does not mutate Ren'Py's internal translator registry.

A language folder must contain usable Ren'Py translation files. Adding or changing translation files requires restarting the game so Ren'Py can load them. If a game suppresses overlay screens in its main-menu context, the tab and F6 entry point may not appear; UnRen does not force-edit the game's own menus to work around that restriction.
