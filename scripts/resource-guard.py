#!/usr/bin/env python3
"""Reserve bytes/inodes on every verification filesystem; terminate only our group."""
import os, pathlib, signal, subprocess, sys, time


def capacity(paths, minimum):
    seen = set()
    for raw in paths:
        path = pathlib.Path(raw).absolute()
        while not path.exists():
            path = path.parent
        st = path.stat()
        if st.st_dev in seen:
            continue
        seen.add(st.st_dev)
        fs = os.statvfs(path)
        free = fs.f_bavail * fs.f_frsize
        inodes = fs.f_favail
        if free < minimum or inodes < 100000:
            raise RuntimeError(f"capacity reserve: {path}: free={free}, inodes={inodes}, required_bytes={minimum}, required_inodes=100000")


def main():
    args = sys.argv[1:]
    if not args:
        raise SystemExit("usage: resource-guard.py command [args...]")
    paths = [os.getcwd(), '/tmp'] + [os.environ[k] for k in ('GOCACHE', 'GOMODCACHE', 'GOTMPDIR', 'ADRENO_EVIDENCE_DIR') if os.environ.get(k)]
    try:
        capacity(paths, int(os.environ.get('ADRENO_PREFLIGHT_BYTES', 8 << 30)))
    except RuntimeError as error:
        print(error, file=sys.stderr, flush=True)
        return 75
    if args == ['--check']:
        return 0
    child = subprocess.Popen(args, start_new_session=True)
    interrupted = False
    def stop(sig, frame):
        nonlocal interrupted
        interrupted = True
        if child.poll() is None:
            os.killpg(child.pid, signal.SIGTERM)
    signal.signal(signal.SIGTERM, stop)
    signal.signal(signal.SIGINT, stop)
    reason = None
    try:
        while child.poll() is None:
            if interrupted:
                reason = 'interrupted'
                break
            try:
                capacity(paths, int(os.environ.get('ADRENO_RUNTIME_RESERVE_BYTES', 2 << 30)))
            except RuntimeError as error:
                reason = str(error)
                break
            time.sleep(2)
    finally:
        if reason and child.poll() is None:
            print(reason, file=sys.stderr, flush=True)
            os.killpg(child.pid, signal.SIGTERM)
            try:
                child.wait(timeout=20)
            except subprocess.TimeoutExpired:
                os.killpg(child.pid, signal.SIGKILL)
        code = child.wait()
    return 75 if reason else code


if __name__ == '__main__':
    sys.exit(main())
