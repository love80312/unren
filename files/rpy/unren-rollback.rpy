# UnRen Rollback and Dialogue Wheel Controls
# Wheel up: rollback | Wheel down: dismiss/advance dialogue
# PageUp: rollback
# Keep the game's own rollback-blocking behavior and existing key bindings.

init 999 python:
    renpy.config.rollback_enabled = True
    renpy.config.hard_rollback_limit = 256
    renpy.config.rollback_length = 256

    # Add keys instead of replacing the game's full keymap.
    try:
        rollback_keys = config.keymap.setdefault('rollback', [])
        for unren_key in ('K_PAGEUP', 'repeat_K_PAGEUP', 'anyrepeat_K_PAGEUP', 'anyrepeat_KP_PAGEUP', 'K_AC_BACK', 'mousedown_4'):
            if unren_key not in rollback_keys:
                rollback_keys.append(unren_key)
    except Exception:
        pass

    # Wheel-down dialogue advance (requested UnRen behavior).
    try:
        dismiss_keys = config.keymap.setdefault('dismiss', [])
        if 'mousedown_5' not in dismiss_keys:
            dismiss_keys.append('mousedown_5')
    except Exception:
        pass
