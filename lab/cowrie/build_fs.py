"""Build a custom fake filesystem (fs.pickle) for Cowrie.

Run it INSIDE the Cowrie image (scripts/build-cowrie-fs.sh does that), so it
starts from the exact filesystem that Cowrie version ships with.

It removes Cowrie's well-known fingerprints and adds our own story:
  * hostname "svr04" -> HOSTNAME (default my-web-01)
  * user "phil" (and /home/phil) -> "deploy" (/home/deploy)
  * every file under honeyfs/ is added or replaced at the same path
    (e.g. honeyfs/home/deploy/backup.sh -> /home/deploy/backup.sh)

Usage: python build_fs.py <honeyfs-dir> <output.pickle>
"""

import copy
import os
import pickle
import sys

DEFAULT_PICKLE = "/cowrie/cowrie-git/src/cowrie/data/fs.pickle"
HOSTNAME = os.environ.get("HOSTNAME_FAKE", "my-web-01")
OLD_USER, NEW_USER = b"phil", b"deploy"
DEPLOY_UID = 1000
MTIME = 1764590400  # 2025-12-01, so files don't all look brand new

# Entry layout used by Cowrie (cowrie/shell/fs.py)
A_NAME, A_TYPE, A_UID, A_GID, A_SIZE, A_MODE, A_CTIME, A_CONTENTS, A_TARGET, A_REALFILE = range(10)
T_LINK, T_DIR, T_FILE = 0, 1, 2
DIR_MODE, FILE_MODE = 0o040755, 0o100644


def child(node, name):
    return next((c for c in node[A_CONTENTS] if c[A_NAME] == name), None)


def get(tree, path):
    node = tree
    for part in [p for p in path.split("/") if p]:
        node = child(node, part)
        if node is None:
            return None
    return node


def ensure_dir(tree, path, uid=0):
    node = tree
    for part in [p for p in path.split("/") if p]:
        nxt = child(node, part)
        if nxt is None:
            nxt = [part, T_DIR, uid, uid, 4096, DIR_MODE, MTIME, [], None, None]
            node[A_CONTENTS].append(nxt)
        node = nxt
    return node


def set_file(tree, path, data, uid=0, mode=FILE_MODE):
    parent_path, name = path.rsplit("/", 1)
    parent = ensure_dir(tree, parent_path or "/", uid)
    node = child(parent, name)
    if node is None:
        node = [name, T_FILE, uid, uid, 0, mode, MTIME, b"", None, None]
        parent[A_CONTENTS].append(node)
    node[A_TYPE], node[A_UID], node[A_GID], node[A_MODE] = T_FILE, uid, uid, mode
    node[A_CONTENTS], node[A_SIZE], node[A_REALFILE] = data, len(data), None
    node[A_TARGET] = None  # in case it was a symlink (e.g. /etc/os-release)


def mode_for(path):
    name = os.path.basename(path)
    if name.endswith(".sh"):
        return 0o100755
    if name in (".bash_history", ".my.cnf", ".env"):
        return 0o100600
    return FILE_MODE


def main(honeyfs, out):
    with open(DEFAULT_PICKLE, "rb") as f:
        tree = pickle.load(f)
    tree = copy.deepcopy(tree)

    # 1. Rename the default user everywhere it appears in /etc.
    for p in ("/etc/passwd", "/etc/group", "/etc/shadow"):
        n = get(tree, p)
        if n is not None and isinstance(n[A_CONTENTS], bytes):
            set_file(tree, p, n[A_CONTENTS].replace(OLD_USER, NEW_USER), n[A_UID], n[A_MODE])

    home = get(tree, "/home")
    old_home = child(home, OLD_USER.decode())
    if old_home is not None:
        old_home[A_NAME] = NEW_USER.decode()

        def chown(n):
            n[A_UID] = n[A_GID] = DEPLOY_UID
            if isinstance(n[A_CONTENTS], list):
                for c in n[A_CONTENTS]:
                    chown(c)

        chown(old_home)

    # 2. Hostname.
    set_file(tree, "/etc/hostname", (HOSTNAME + "\n").encode())

    # 3. Overlay our own files.
    added = []
    for root, _dirs, files in os.walk(honeyfs):
        for fname in files:
            real = os.path.join(root, fname)
            virtual = "/" + os.path.relpath(real, honeyfs)
            uid = DEPLOY_UID if virtual.startswith("/home/deploy") else 0
            with open(real, "rb") as f:
                set_file(tree, virtual, f.read(), uid, mode_for(virtual))
            added.append(virtual)

    with open(out, "wb") as f:
        pickle.dump(tree, f)

    # Self-check: no default fingerprints left.
    leftovers = []

    def scan(n, path):
        if b"svr04" in (n[A_CONTENTS] if isinstance(n[A_CONTENTS], bytes) else b""):
            leftovers.append(path)
        if n[A_NAME] in ("phil", "svr04"):
            leftovers.append(path)
        if isinstance(n[A_CONTENTS], list):
            for c in n[A_CONTENTS]:
                scan(c, path.rstrip("/") + "/" + c[A_NAME])

    scan(tree, "/")
    print(f"hostname={HOSTNAME} user={NEW_USER.decode()} added={len(added)} file(s): {', '.join(sorted(added))}")
    if leftovers:
        print("WARNING, fingerprints left:", leftovers)
        sys.exit(1)
    print(f"wrote {out}")


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2])
