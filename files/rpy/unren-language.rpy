# UnRen TL Language Selector
# The top-right button stays visible while game overlays are active.
# Click it or press F6 to choose a language found in game/tl/.
# The original preferences screen and game_menu are not modified.

init 999 python:
    import os as _unren_os

    def _unren_tl_language_directories():
        """Return existing tl subdirectories that Ren'Py has actually loaded."""
        language_root = _unren_os.path.join(config.gamedir, "tl")

        try:
            known_languages = set(renpy.known_languages())
            entries = _unren_os.listdir(language_root)
        except (OSError, IOError, TypeError, AttributeError):
            return []

        languages = []
        for entry in entries:
            if not entry or entry.startswith(".") or entry == "None":
                continue

            language_path = _unren_os.path.join(language_root, entry)
            if _unren_os.path.isdir(language_path) and entry in known_languages:
                languages.append(entry)

        languages.sort(key=lambda value: value.lower())
        return languages

    if "unren_language_hotkey" not in config.overlay_screens:
        config.overlay_screens.append("unren_language_hotkey")

screen unren_language_hotkey():
    key "K_F6" action Show("unren_language_menu")

    # Visible reminder and clickable entry point; switching is not F6-only.
    frame:
        xalign 0.99
        yalign 0.04
        background "#0009"
        padding (10, 6)

        textbutton "Language (F6)" action Show("unren_language_menu")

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

            label "Select Language"
            text "Click the Language (F6) button at the upper-right, or press F6."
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
                text "No loaded translations found. Check game/tl/ for valid translation scripts and restart the game."

            textbutton "Close" action Hide("unren_language_menu")
