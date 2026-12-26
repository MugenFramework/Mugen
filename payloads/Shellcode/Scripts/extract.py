#!/usr/bin/env python3
# -*- coding:utf-8 -*-
"""Extract .text from a PE (first section until ENDOFCODE marker). No pefile dependency."""

import argparse
import struct
import sys

END_TAG = b"ENDOFCODE"


def first_section_raw(pe: bytes) -> bytes:
    if pe[:2] != b"MZ":
        raise ValueError("not a PE file (missing MZ)")
    e_lfanew = struct.unpack_from("<I", pe, 0x3C)[0]
    if pe[e_lfanew : e_lfanew + 4] != b"PE\0\0":
        raise ValueError("invalid PE signature")
    num_sections = struct.unpack_from("<H", pe, e_lfanew + 6)[0]
    opt_size = struct.unpack_from("<H", pe, e_lfanew + 20)[0]
    if num_sections < 1:
        raise ValueError("PE has no sections")
    sec_off = e_lfanew + 24 + opt_size
    size_raw = struct.unpack_from("<I", pe, sec_off + 16)[0]
    ptr_raw = struct.unpack_from("<I", pe, sec_off + 20)[0]
    return pe[ptr_raw : ptr_raw + size_raw]


def main() -> int:
    parser = argparse.ArgumentParser(description="Extract shellcode from a PE.")
    parser.add_argument("-f", required=True, help="Path to the source executable", type=str)
    parser.add_argument("-o", required=True, help="Path to store the output raw binary", type=str)
    options = parser.parse_args()

    try:
        with open(options.f, "rb") as src:
            pe = src.read()
        section = first_section_raw(pe)
        tag = section.find(END_TAG)
        payload = section[:tag] if tag != -1 else section
        if not payload:
            print("[!] error: empty shellcode section", file=sys.stderr)
            return 1
        with open(options.o, "wb") as out:
            out.write(payload)
        return 0
    except Exception as exc:
        print(f"[!] error: {exc}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())