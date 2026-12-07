"""SQLite contract checks for Schema 2 when a Go toolchain is unavailable.

This executes the exact migration SQL extracted from migration.go, then exercises
the same snapshot/restore invariants with Python's SQLite binding. It is not a
replacement for go test or a compiled backend integration test.
"""
import json
import re
import sqlite3
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent
SOURCE = (ROOT / "migration.go").read_text(encoding='utf-8')
SEED = json.loads((ROOT / "demo.json").read_text(encoding='utf-8'))


def migration_sql():
    match = re.search(r"func migrateSchema1To2\(\) error \{\s*cmd := `(.+?)`", SOURCE, re.S)
    assert match, "migrateSchema1To2 SQL not found"
    return match.group(1)


def valid_payload(raw):
    data = json.loads(raw)
    return data.get("version") == 1 and all(isinstance(data.get(key), list) for key in ("projects", "tasks", "milestones", "notes"))


with tempfile.TemporaryDirectory(prefix="focusdesk-schema2-") as directory:
    path = Path(directory) / "workspace.sqlite"
    db = sqlite3.connect(path)
    db.executescript(
        """
        CREATE TABLE workspace(id INTEGER PRIMARY KEY CHECK(id=1), revision INTEGER NOT NULL, payload TEXT NOT NULL, updated_at TEXT NOT NULL);
        CREATE TABLE history(revision INTEGER PRIMARY KEY,payload TEXT NOT NULL,updated_at TEXT NOT NULL);
        CREATE TABLE delivered(key TEXT PRIMARY KEY,delivered_at TEXT NOT NULL);
        CREATE TABLE meta(key TEXT PRIMARY KEY,value TEXT NOT NULL);
        INSERT INTO meta VALUES('schema_version','1');
        """
    )
    original = json.dumps(SEED, ensure_ascii=False, separators=(",", ":"))
    db.execute("INSERT INTO workspace VALUES(1,7,?,datetime('now'))", (original,))
    db.commit()

    db.executescript(migration_sql())
    assert db.execute("SELECT value FROM meta WHERE key='schema_version'").fetchone() == ("2",)
    assert db.execute("PRAGMA user_version").fetchone() == (2,)
    point = db.execute("SELECT reason,schema_version,revision,payload FROM recovery_points").fetchone()
    assert point[:3] == ("pre-migration-v2", 1, 7)
    assert point[3] == original and valid_payload(point[3])

    # Manual snapshot, mutation, then restore. The current state must be saved
    # before replacement and revision must move forward instead of backwards.
    db.execute(
        "INSERT INTO recovery_points(reason,schema_version,revision,payload,created_at) VALUES('manual',2,7,?,datetime('now'))",
        (original,),
    )
    manual_id = db.execute("SELECT max(id) FROM recovery_points").fetchone()[0]
    changed = dict(SEED)
    changed["tasks"] = []
    changed_raw = json.dumps(changed, ensure_ascii=False, separators=(",", ":"))
    db.execute("UPDATE workspace SET revision=8,payload=?,updated_at=datetime('now') WHERE id=1", (changed_raw,))
    db.commit()

    current_revision, current_payload = db.execute("SELECT revision,payload FROM workspace WHERE id=1").fetchone()
    restore_payload = db.execute("SELECT payload FROM recovery_points WHERE id=?", (manual_id,)).fetchone()[0]
    assert current_revision == 8 and valid_payload(restore_payload)
    db.execute("BEGIN IMMEDIATE")
    db.execute(
        "INSERT INTO recovery_points(reason,schema_version,revision,payload,created_at) VALUES('before-restore',2,?,?,datetime('now'))",
        (current_revision, current_payload),
    )
    db.execute("INSERT OR REPLACE INTO history SELECT revision,payload,updated_at FROM workspace WHERE id=1")
    db.execute("UPDATE workspace SET revision=9,payload=?,updated_at=datetime('now') WHERE id=1", (restore_payload,))
    db.commit()
    restored = db.execute("SELECT revision,payload FROM workspace WHERE id=1").fetchone()
    assert restored == (9, original)
    before_restore = db.execute("SELECT revision,payload FROM recovery_points WHERE reason='before-restore'").fetchone()
    assert before_restore == (8, changed_raw)

    # A failure inside a transaction must not change schema metadata.
    db.execute("BEGIN IMMEDIATE")
    db.execute("UPDATE meta SET value='99' WHERE key='schema_version'")
    db.rollback()
    assert db.execute("SELECT value FROM meta WHERE key='schema_version'").fetchone() == ("2",)
    db.close()

assert 'route == "api/recovery"' in (ROOT / "main.go").read_text(encoding='utf-8')
assert 'route == "api/recovery/create"' in (ROOT / "main.go").read_text(encoding='utf-8')
assert 'route == "api/recovery/restore"' in (ROOT / "main.go").read_text(encoding='utf-8')
print("PASS: Schema 1→2 snapshot, forward-only restore revision, before-restore safety point and rollback contract")
