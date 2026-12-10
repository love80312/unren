# README TL Language Selector Section Replacement

將 README.md 原本的 `### TL language selector` 整節替換為以下內容：

### TL language selector

Choose option 10 to create `game/unren-language.rpy`. The selector supports Ren'Py 7.x and 8.x only; Ren'Py 6.x is intentionally unsupported.

For version detection, UnRen first reads the standard packaged `game/script_version.txt`, which Ren'Py's distribution process normally generates from the engine's `version_tuple` (without the build/commit component), such as `(7, 8, 2)` or `(8, 1, 3)`. If that file is absent, UnRen checks available `renpy/vc_version.py` build metadata. When both are present, they must agree. Missing, malformed, unsupported, or contradictory metadata causes the language-selector patch to be skipped. Python runtime directory names are not used to guess the supported major version.

The language tab appears only in Ren'Py's main-menu context. Clicking it or pressing **F6** opens the language menu. After a new game is started or a save is loaded, Ren'Py changes its built-in `main_menu` state to `False`; the tab and F6 binding are then absent. Language switching is unavailable during story playback and from the in-game pause menu.

The selector does not rewrite `screens.rpy`, replace the game's preferences screen, or edit `game_menu`. It adds an independent overlay screen and uses Ren'Py's native `Language()` action. The selector scans `config.gamedir/tl/` and lists existing direct subdirectories that Ren'Py reports through the public `renpy.known_languages()` API. It does not mutate Ren'Py's internal translator registry.

A language folder must contain usable Ren'Py translation files. Adding or changing translation files requires restarting the game so Ren'Py can load them. If a game suppresses overlay screens in its main-menu context, the tab and F6 entry point may not appear; UnRen does not force-edit the game's own menus to work around that restriction.
