#!/usr/bin/env python3
"""Allocated KiB in live test stores, tolerating files removed by atomic rename."""
import os, sys

def directory_bytes(roots):
    total = 0
    def walk_error(error):
        if not isinstance(error, FileNotFoundError):
            raise error
    for root in roots:
        # A missing root is an error; only transient descendants may disappear.
        total += os.stat(root, follow_symlinks=False).st_blocks * 512
        for directory, dirs, files in os.walk(root, onerror=walk_error):
            for name in dirs + files:
                try:
                    total += os.stat(os.path.join(directory, name), follow_symlinks=False).st_blocks * 512
                except FileNotFoundError:
                    continue
    return total

if __name__ == '__main__':
    print((directory_bytes(sys.argv[1:]) + 1023) // 1024)
