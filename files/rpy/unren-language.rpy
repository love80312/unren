# UnRen TL Language Selector
# Press F6 during gameplay to choose a language found in game/tl/.
# The original preferences screen and game_menu are not modified.

init 999 python:
    import os as _unren_os

    def _unren_tl_language_directories():
        """Return existing language subdirectories and register them with Ren'Py."""
        language_root = _unren_os.path.join(config.gamedir, "tl")
        languages = []

        try:
            entries = _unren_os.listdir(language_root)
        except (OSError, IOError, TypeError):
            entries = []

        for entry in entries:
            if not entry or entry.startswith(".") or entry == "None":
                continue

            language_path = _unren_os.path.join(language_root, entry)
            if _unren_os.path.isdir(language_path):
                languages.append(entry)

        languages.sort(key=lambda value: value.lower())

        # Some older/custom games maintain the language list on the script
        # translator. Register folders that are present but not yet listed.
        try:
            translator = renpy.game.script.translator
            registered = translator.languages
            for language in languages:
                if hasattr(registered, "add"):
                    registered.add(language)
                elif language not in registered:
                    registered.append(language)
        except Exception:
            # The public Language() action remains the only switch mechanism.
            pass

        return languages

    if "unren_language_hotkey" not in config.overlay_screens:
        config.overlay_screens.append("unren_language_hotkey")

screen unren_language_hotkey():
    key "K_F6" action Show("unren_language_menu")

screen unren_language_menu():
    modal True
    zorder 200

    key "K_ESCAPE" action Hide("unren_language_menu")

    frame:
        xalign 0.5
        yalign 0.5
        xmaximum 800
        ymaximum 700

        vbox:
            spacing 12

            label "Language"
            textbutton "Original Text" action [ Language(None), Hide("unren_language_menu") ]

            $ _unren_languages = _unren_tl_language_directories()

            if _unren_languages:
                viewport:
                    xmaximum 560
                    ymaximum 420
                    mousewheel True
                    draggable True
                    scrollbars "vertical"

                    vbox:
                        spacing 6
                        for language in _unren_languages:
                            textbutton language action [ Language(language), Hide("unren_language_menu") ]
            else:
                text "No language folders found in game/tl/."

            textbutton "Close" action Hide("unren_language_menu")
