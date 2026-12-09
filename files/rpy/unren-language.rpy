# UnRen TL Language Selector
# Hover the compact top-right language tab to expand "Language (F6)".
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

transform unren_language_button_expand:
    xsize 46
    on hover:
        ease 0.16 xsize 178
    on idle:
        ease 0.16 xsize 46

screen unren_language_hotkey():
    default _unren_language_hovered = False

    key "K_F6" action Show("unren_language_menu")

    button:
        at unren_language_button_expand
        xalign 0.99
        yalign 0.04
        padding (10, 7)
        background "#00000099"
        hover_background "#263A50DD"
        hovered SetScreenVariable("_unren_language_hovered", True)
        unhovered SetScreenVariable("_unren_language_hovered", False)
        action Show("unren_language_menu")

        hbox:
            spacing 7
            xalign 0.5
            yalign 0.5

            text "語" size 18 color "#FFFFFF"
            if _unren_language_hovered:
                text "Language (F6)" size 16 color "#FFFFFF"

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
            text "Hover over the upper-right language tab or press F6 to open this menu."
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
