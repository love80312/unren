# UnRen Game-Local Save Directory
# Store desktop saves and persistent data in game/save instead of the
# platform-specific Ren'Py user data directory.
# This must run in python early so Ren'Py selects the path before loading saves.

python early:
    import os as _unren_save_os

    # Keep mobile and browser builds on their platform-managed save locations.
    if not getattr(renpy, "mobile", False):
        config.savedir = _unren_save_os.path.join(config.gamedir, "save")
        print("UnRen: game-local save directory:", config.savedir)
