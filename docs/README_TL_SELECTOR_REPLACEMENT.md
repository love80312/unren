# README TL Language Selector Section Replacement

Replace the existing `### TL language selector` section in `README.md` with:

### TL language selector

Choose option 10 to create `game/unren-language.rpy`. The selector supports Ren'Py 7.x and 8.x; Ren'Py 6.x is unsupported.

The selector registers its independent screen in `config.always_shown_screens` when that API is available (Ren'Py 7.5.3+ and 8.0.3+). This keeps the screen visible in the main menu and game menus even when the game suppresses ordinary overlay screens. Older releases fall back to `config.overlay_screens`; if a game suppresses overlays in its main menu, that older engine may require a game-specific navigation-screen integration. The screen uses a high z-order to avoid being obscured by ordinary menu screens.

The visible button and F6 binding are guarded by Ren'Py's `main_menu` state. They are available from the main menu and menus opened from it, but are absent during story playback and the in-game pause menu. The generated patch does not rewrite `screens.rpy`, `navigation`, the preferences screen, or `game_menu`.

The selector scans `config.gamedir/tl/` and lists existing direct subdirectories that Ren'Py reports through the public `renpy.known_languages()` API. It uses the native `Language()` action and does not mutate Ren'Py's internal translator registry. A language folder must contain usable Ren'Py translation files; restart the game after adding or changing translation files so Ren'Py can load them.
