import os
from pathlib import Path
import sqlite3
import tempfile
import unittest
from migrate_workspace import migrate


class MigrationTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        self.source = self.root / "old"
        self.source.mkdir(mode=0o700)
        db = self.source / "base.db"
        with sqlite3.connect(db) as conn:
            conn.executescript("CREATE TABLE projects(id INTEGER PRIMARY KEY,name TEXT NOT NULL UNIQUE); INSERT INTO projects VALUES(2,'தமிழ்'); PRAGMA user_version=1;")
        conn.close()
        db.chmod(0o600)
        folder = self.source / "studio/2"
        folder.mkdir(parents=True, mode=0o700)
        folder.parent.chmod(0o700)
        self.file = folder / "index.html"
        self.file.write_text("<h1>தமிழ்</h1>", encoding="utf-8")
        self.file.chmod(0o600)
        self.parent = self.root / "permanent"

    def test_copy_and_preserve(self):
        old = self.file.read_bytes()
        dest = migrate(self.source, self.parent)
        with sqlite3.connect(dest / "base.db") as db:
            self.assertEqual(db.execute("SELECT * FROM projects").fetchall(), [(2, "தமிழ்")])
        db.close()
        self.assertEqual((dest / "studio/2/index.html").read_bytes(), old)
        self.assertEqual(self.file.read_bytes(), old)
        self.assertEqual((dest / "base.db").stat().st_mode & 0o777, 0o600)
        self.assertEqual((dest / "studio").stat().st_mode & 0o777, 0o700)
        self.assertNotEqual(dest, migrate(self.source, self.parent))

    def test_symlink(self):
        self.file.unlink()
        self.file.symlink_to(self.source / "base.db")
        with self.assertRaises(ValueError):
            migrate(self.source, self.parent)
        self.assertEqual(list(self.parent.iterdir()), [])

    def test_unknown_file(self):
        (self.file.parent / "other.txt").touch()
        with self.assertRaises(ValueError):
            migrate(self.source, self.parent)
        self.assertTrue(self.file.exists())

    def test_sidecar(self):
        (self.source / "base.db-wal").touch()
        with self.assertRaises(ValueError):
            migrate(self.source, self.parent)
        self.assertFalse(self.parent.exists())

    def test_inside_source(self):
        with self.assertRaises(ValueError):
            migrate(self.source, self.source / "new")


if __name__ == "__main__":
    unittest.main()
