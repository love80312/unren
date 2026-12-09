# UnRen Single Game-Local Save Directory
# Desktop saves and persistent data use only game/saves.
# config.savedir must be selected during python early, before save locations initialize.

python early:
    import os as _unren_save_os

    # Keep platform-managed locations on mobile, macOS app bundles, and browser builds.
    if not getattr(renpy, "mobile", False) and not getattr(renpy, "macapp", False) and not getattr(renpy, "emscripten", False):
        # Match the exact path Ren'Py adds as its built-in game-local save location.
        # MultiLocation then de-duplicates the same path instead of adding AppData.
        config.savedir = _unren_save_os.path.join(config.gamedir, "saves")

# Ren'Py 7.8.2 adds its Sync directory at init priority 1100.
# Run immediately afterward to leave exactly one active desktop save location.
init 1101 python:
    if not getattr(renpy, "mobile", False) and not getattr(renpy, "macapp", False) and not getattr(renpy, "emscripten", False):
        config.save_directory = None
        config.extra_savedirs[:] = []
        config.has_sync = None
