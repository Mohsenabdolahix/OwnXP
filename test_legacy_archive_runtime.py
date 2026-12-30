"""Disposable Schema-1 archive recovery via the compiled OwnXP executable.

Uses only generated synthetic rows in temporary directories. No workspace paths,
credentials or network access beyond a random loopback port are accepted.
The Windows option exercises the executable extracted from the release ZIP.
"""
import argparse
import copy
import hashlib
import http.client
import json
import os
from pathlib import Path
import secrets
import shutil
import socket
import sqlite3
import subprocess
import tempfile
import time
import zipfile
from contextlib import closing

LEGACY_PAYLOAD = {
    "version": 1,
    "projects": [{"id": "QA-P1", "name": "Synthetic project"}],
    "tasks": [{"id": "QA-T1", "title": "Fictional task", "status": "todo",
               "project": "QA-P1", "reminder": "", "nextAction": "Synthetic action"}],
    "milestones": [{"id": "QA-M1", "title": "Fictional milestone"}],
    "notes": [{"id": "QA-N1", "title": "Synthetic note", "body": "\u06cc\u0627\u062f\u062f\u0627\u0634\u062a"}],
    "settings": {"appearance": {"theme": "command", "font": "vazir"},
                 "legacyUnknownSetting": {"preserve": True}},
    "focus": {"status": "running", "phase": "work", "sessionId": "QA-F1",
              "endAt": 4102444800000, "taskId": "QA-T1"},
    "legacyExtra": {"preserve": ["old payload", 17]},
}
RAW = json.dumps(LEGACY_PAYLOAD, ensure_ascii=False, separators=(",", ":"))
OLD_HISTORY = json.dumps(dict(LEGACY_PAYLOAD, legacyExtra={"historical": True}),
                         ensure_ascii=False, separators=(",", ":"))
LEGACY_DELIVERED = ("QA-REMINDER|2000-01-01", "2000-01-01 00:00:00")


def seed_legacy_archive(path):
    with closing(sqlite3.connect(path)) as db:
        db.executescript("""
        CREATE TABLE workspace(id INTEGER PRIMARY KEY CHECK(id=1), revision INTEGER NOT NULL, payload TEXT NOT NULL, updated_at TEXT NOT NULL);
        CREATE TABLE history(revision INTEGER PRIMARY KEY,payload TEXT NOT NULL,updated_at TEXT NOT NULL);
        CREATE TABLE delivered(key TEXT PRIMARY KEY,delivered_at TEXT NOT NULL);
        CREATE TABLE meta(key TEXT PRIMARY KEY,value TEXT NOT NULL);
        INSERT INTO meta VALUES('schema_version','1');
        PRAGMA user_version=1;
        """)
        db.execute("INSERT INTO workspace VALUES(1,7,?,?)", (RAW, "2020-01-02 00:00:00"))
        db.execute("INSERT INTO history VALUES(6,?,?)", (OLD_HISTORY, "2020-01-01 00:00:00"))
        db.execute("INSERT INTO delivered VALUES(?,?)", LEGACY_DELIVERED)
        db.commit()


def request(port, key, method, route, body=None, status=200):
    url = "/" + key + "/" + route if key else "/" + route
    headers = {"X-FocusDesk": "1", "Origin": "http://127.0.0.1:" + str(port)}
    if body is not None:
        headers["Content-Type"] = "application/json"
        body = json.dumps(body).encode("utf-8")
    with closing(http.client.HTTPConnection("127.0.0.1", port, timeout=3)) as conn:
        conn.request(method, url, body=body, headers=headers)
        reply = conn.getresponse()
        raw = reply.read()
        assert reply.status == status, (method, route, reply.status, status)
        return json.loads(raw) if status == 200 else raw


class Backend:
    def __init__(self, binary, directory):
        self.binary = binary
        self.directory = directory
        self.process = None
        self.key = secrets.token_hex(24)
        with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
            sock.bind(("127.0.0.1", 0))
            self.port = sock.getsockname()[1]

    def start(self):
        assert self.process is None
        env = {k: v for k, v in os.environ.items()
               if not k.upper().startswith(("OWNXP_", "FOCUSDESK_")) and k.upper() != "PORT"}
        host = "127.0.0.1:" + str(self.port)
        env.update(OWNXP_ADDR=host, OWNXP_ALLOWED_HOSTS=host, OWNXP_ORIGIN="http://" + host,
                   OWNXP_DATA=str(self.directory), OWNXP_NO_BROWSER="1",
                   OWNXP_SESSION_KEY=self.key)
        self.process = subprocess.Popen([str(self.binary)], env=env, cwd=self.directory,
                                        stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        deadline = time.monotonic() + 20
        try:
            while time.monotonic() < deadline:
                assert self.process.poll() is None, "OwnXP exited before startup"
                try:
                    if request(self.port, "", "GET", "healthz") == {"app": "OwnXP", "ok": True}:
                        self.call("GET", "api/state")
                        return
                except (OSError, http.client.HTTPException):
                    pass
                time.sleep(.1)
            raise AssertionError("OwnXP did not start on the isolated loopback endpoint")
        except BaseException:
            self.force_stop()
            raise

    def call(self, method, route, body=None, status=200):
        return request(self.port, self.key, method, route, body, status)

    def stop(self):
        assert self.process is not None
        try:
            assert self.call("POST", "api/stop") == {"ok": True}
            assert self.process.wait(timeout=15) == 0, "OwnXP did not shut down cleanly"
        finally:
            self.force_stop()

    def force_stop(self):
        if self.process is not None:
            if self.process.poll() is None:
                self.process.kill()
                self.process.wait(timeout=10)
            self.process = None


def check_disk(path, revision, data, before_restore=None):
    with closing(sqlite3.connect(path)) as db:
        assert db.execute("PRAGMA integrity_check").fetchall() == [("ok",)]
        assert db.execute("PRAGMA user_version").fetchone() == (2,)
        assert db.execute("SELECT value FROM meta WHERE key='schema_version'").fetchone() == ("2",)
        rev, payload = db.execute("SELECT revision,payload FROM workspace WHERE id=1").fetchone()
        assert (rev, json.loads(payload)) == (revision, data)
        if revision in (7, 9):
            assert payload == RAW, "legacy payload bytes changed"
        assert db.execute("SELECT payload FROM history WHERE revision=6").fetchone() == (OLD_HISTORY,)
        assert db.execute("SELECT key,delivered_at FROM delivered").fetchall() == [LEGACY_DELIVERED]
        rows = db.execute("SELECT schema_version,revision,payload FROM recovery_points WHERE reason='pre-migration-v2'").fetchall()
        assert rows == [(1, 7, RAW)], "migration point duplicated or altered"
        if before_restore is not None:
            rows = db.execute("SELECT schema_version,revision,payload FROM recovery_points WHERE reason='before-restore'").fetchall()
            assert len(rows) == 1 and rows[0][:2] == (2, 8)
            assert json.loads(rows[0][2]) == before_restore


def drill(binary, directory):
    archive = directory / "synthetic-schema1.sqlite"
    seed_legacy_archive(archive)
    archive_hash = hashlib.sha256(archive.read_bytes()).digest()
    work = directory / "disposable-workspace"
    work.mkdir()
    db_path = work / "workspace.sqlite"
    shutil.copyfile(archive, db_path)
    backend = Backend(binary, work)
    try:
        backend.start()
        assert backend.call("GET", "api/state") == {"revision": 7, "data": LEGACY_PAYLOAD}
        recovery = backend.call("GET", "api/recovery")
        assert recovery["schemaVersion"] == 2 and recovery["currentRevision"] == 7
        assert len(recovery["points"]) == 1
        point = recovery["points"][0]
        assert (point["reason"], point["revision"], point["schemaVersion"]) == ("pre-migration-v2", 7, 1)
        point_id = point["id"]
        assert request(backend.port, "invalid-qa-key", "GET", "api/state", status=404)
        backend.stop()
        check_disk(db_path, 7, LEGACY_PAYLOAD)
        print("PASS: compiled runtime opened copied Schema-1 archive; exact payload, history and reminder ledger preserved")

        backend.start()
        assert backend.call("GET", "api/recovery")["points"] == recovery["points"]
        changed = copy.deepcopy(LEGACY_PAYLOAD)
        changed["tasks"][0]["title"] = "Disposable mutation"
        changed["settings"]["appearance"]["theme"] = "studio"
        assert backend.call("PUT", "api/state", {"revision": 7, "data": changed}) == {"revision": 8}
        backend.call("POST", "api/recovery/restore", {"id": point_id, "revision": 7}, status=409)
        assert backend.call("GET", "api/state") == {"revision": 8, "data": changed}
        assert backend.call("GET", "api/recovery")["points"] == recovery["points"], "stale request created a point"
        backend.stop()
        check_disk(db_path, 8, changed)
        print("PASS: restart, persistent mutation and stale-revision rejection with no partial restore")

        backend.start()
        assert backend.call("GET", "api/state") == {"revision": 8, "data": changed}
        assert backend.call("POST", "api/recovery/restore", {"id": point_id, "revision": 8}) == {"revision": 9}
        assert backend.call("GET", "api/state") == {"revision": 9, "data": LEGACY_PAYLOAD}
        after = backend.call("GET", "api/recovery")
        assert after["schemaVersion"] == 2 and after["currentRevision"] == 9
        assert len(after["points"]) == 2
        assert after["points"][0]["reason"] == "before-restore" and after["points"][0]["revision"] == 8
        backend.stop()
        check_disk(db_path, 9, LEGACY_PAYLOAD, changed)

        backend.start()
        assert backend.call("GET", "api/state") == {"revision": 9, "data": LEGACY_PAYLOAD}
        assert backend.call("GET", "api/recovery") == after
        backend.stop()
        assert hashlib.sha256(archive.read_bytes()).digest() == archive_hash, "source archive changed"
        with closing(sqlite3.connect(archive)) as db:
            assert db.execute("PRAGMA user_version").fetchone() == (1,)
            assert db.execute("SELECT revision,payload FROM workspace").fetchone() == (7, RAW)
        print("PASS: recovery point restored at forward revision 9; before-restore safety point and running timer survive restart; original archive untouched")
    finally:
        backend.force_stop()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    group = parser.add_mutually_exclusive_group(required=True)
    group.add_argument("--binary", type=Path, help="Locally compiled OwnXP executable")
    group.add_argument("--windows-zip", type=Path, help="Windows release ZIP, opened only on Windows")
    options = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="ownxp-disposable-legacy-") as temporary:
        directory = Path(temporary)
        if options.windows_zip is not None:
            assert os.name == "nt", "Windows release smoke requires a Windows runner"
            binary = directory / "OwnXP.exe"
            with zipfile.ZipFile(options.windows_zip) as package:
                binary.write_bytes(package.read("OwnXP.exe"))
        else:
            binary = options.binary.resolve(strict=True)
        drill(binary, directory)
    print("PASS: synthetic archive recovery drill completed against the actual runtime")


if __name__ == "__main__":
    main()
