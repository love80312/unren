# Python 2.7 / Python 3 compatible slot-aware deobfuscation adapter.
# The upstream decoder remains the source of extraction/decryption strategies;
# this adapter adds deterministic slot fallback without changing slot priority.
from __future__ import print_function

import struct
import deobfuscate_core as _core
from deobfuscate_core import *  # noqa: F401,F403


def _candidate_slots(file_object):
    file_object.seek(0)
    data = file_object.read()
    file_object.seek(0)

    header_position = None
    if data[:10] == b"RENPY RPC2":
        header_position = 10
    else:
        # Match the same conservative nine-integer signature used by the
        # upstream header-scan extractor. Do not try arbitrary slot 2 zlib
        # chunks in legacy files; that could mistake unrelated embedded data
        # for a translated script.
        position = 0
        while position + 36 <= len(data):
            try:
                a, b, c, d, e, f, g, h, i = struct.unpack(
                    "<IIIIIIIII", data[position:position + 36]
                )
            except Exception:
                break
            if a == 1 and d == 2 and g == 0 and b + c == e:
                header_position = position
                break
            position += 1

    slots = []
    if header_position is not None:
        position = header_position
        while position + 12 <= len(data):
            try:
                slot_id, start, length = struct.unpack(
                    "<III", data[position:position + 12]
                )
            except Exception:
                break
            if (slot_id, start, length) == (0, 0, 0):
                break
            if (slot_id > 0 and start >= 0 and length > 0 and
                    start <= len(data) and length <= len(data) - start):
                slots.append(slot_id)
            position += 12

        # A recognized RPC2/embedded header may have an incomplete slot table.
        # Retain the two conventional candidates; extractors validate them.
        slots.extend([1, 2])
    else:
        # Legacy files are a single compressed pickle stream.
        slots = [1]

    # Slot 1 is the original source and remains preferred. Other available
    # slots are fallbacks, most commonly slot 2 (translated content).
    unique_slots = set(slots)
    return sorted(unique_slots, key=lambda value: (value != 1, value))


def read_ast(file_object, context):
    diagnosis = ["Automatic slot-aware deobfuscation:"]

    for slot_id in _candidate_slots(file_object):
        raw_data_candidates = []
        seen_raw_data = set()
        for extractor in _core.EXTRACTORS:
            try:
                raw_data = extractor(file_object, slot_id)
            except Exception as error:
                diagnosis.append(
                    "slot %s / %s: %s" %
                    (slot_id, getattr(extractor, "__name__", "extractor"), error)
                )
                continue
            if raw_data and raw_data not in seen_raw_data:
                seen_raw_data.add(raw_data)
                raw_data_candidates.append(raw_data)

        if not raw_data_candidates:
            continue

        for raw_data in raw_data_candidates:
            try:
                _, statements, details = _core.try_decrypt_section(raw_data)
            except Exception as error:
                diagnosis.append("slot %s pickle/decrypt failed: %s" % (slot_id, error))
                continue

            diagnosis.append("slot %s decoded successfully" % slot_id)
            if details:
                diagnosis.extend(details)
            context.log("\n".join(diagnosis))
            return statements

    diagnosis.append("All detected slots and decryption strategies failed.")
    context.log("\n".join(diagnosis))
    raise ValueError("\n".join(diagnosis))
