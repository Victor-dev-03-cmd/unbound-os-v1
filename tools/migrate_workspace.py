"""Copy a stopped UNBOUND test workspace to a new private persistent directory."""
import argparse
from contextlib import closing
import os
from pathlib import Path
import shutil
import sqlite3
import stat
import tempfile


def private(path, directory):
    info = path.lstat()
    kind = stat.S_ISDIR if directory else stat.S_ISREG
    mode = 0o700 if directory else 0o600
    if not kind(info.st_mode) or stat.S_IMODE(info.st_mode) != mode or info.st_uid != os.getuid():
        raise ValueError(f"unsafe permissions or type: {path}")
    if not directory and info.st_nlink != 1:
        raise ValueError(f"hard-linked file: {path}")


def inspect(db):
    if db.execute("PRAGMA integrity_check").fetchall() != [("ok",)]:
        raise ValueError("SQLite integrity check failed")
    if db.execute("PRAGMA user_version").fetchone() != (1,):
        raise ValueError("unsupported Base schema")
    rows = db.execute("SELECT id, name FROM projects ORDER BY id LIMIT 129").fetchall()
    if len(rows) > 128 or any(not isinstance(i, int) or i <= 0 or not isinstance(n, str) for i, n in rows):
        raise ValueError("invalid or oversized project registry")
    return rows


def migrate(source, parent):
    source, parent = Path(source), Path(parent)
    if not source.is_absolute() or not parent.is_absolute():
        raise ValueError("absolute paths required")
    private(source, True)
    database = source / "base.db"
    private(database, False)
    if database.stat().st_size > 16 * 1024 * 1024:
        raise ValueError("database exceeds migration limit")
    for suffix in ("-wal", "-shm", "-journal"):
        if os.path.lexists(str(database) + suffix):
            raise ValueError("SQLite sidecar exists; stop all Base/Workspace activity before migration")
    if parent.resolve().is_relative_to(source.resolve()):
        raise ValueError("destination must be outside source")
    parent.mkdir(mode=0o700, parents=True, exist_ok=True)
    private(parent, True)
    target = Path(tempfile.mkdtemp(prefix="workspace-", dir=parent))
    try:
        dest = target / "base"
        dest.mkdir(mode=0o700)
        output = dest / "base.db"
        fd = os.open(output, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
        os.close(fd)
        with closing(sqlite3.connect(database.as_uri() + "?mode=ro", uri=True)) as src, closing(sqlite3.connect(output)) as dst:
            rows = inspect(src)
            src.backup(dst)
            if inspect(dst) != rows:
                raise ValueError("database verification failed")
        studio = source / "studio"
        if os.path.lexists(studio):
            private(studio, True)
            (dest / "studio").mkdir(mode=0o700)
            ids = {str(i) for i, _ in rows}
            for folder in studio.iterdir():
                if folder.name not in ids:
                    raise ValueError("unknown project directory; migration stopped")
                private(folder, True)
                entries = list(folder.iterdir())
                if any(f.name != "index.html" for f in entries):
                    raise ValueError("unexpected source files; migration stopped")
                new = dest / "studio" / folder.name
                new.mkdir(mode=0o700)
                for f in entries:
                    private(f, False)
                    if f.stat().st_size > 65536:
                        raise ValueError("source file exceeds limit")
                    data = f.read_bytes()
                    data.decode("utf-8")
                    with (new / f.name).open("xb") as out:
                        os.fchmod(out.fileno(), 0o600)
                        out.write(data)
                        out.flush()
                        os.fsync(out.fileno())
                    if (new / f.name).read_bytes() != data:
                        raise ValueError("source verification failed")
        private(output, False)
        return dest
    except BaseException:
        shutil.rmtree(target)
        raise


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("--parent", type=Path, default=Path.home() / ".local/share/unbound/workspaces")
    args = parser.parse_args()
    print(migrate(args.source, args.parent))
