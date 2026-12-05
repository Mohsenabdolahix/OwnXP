package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
)

const currentSchemaVersion = 2
const maxRecoveryPoints = 20

type recoveryPoint struct {
	ID            int64  `json:"id"`
	Reason        string `json:"reason"`
	SchemaVersion int    `json:"schemaVersion"`
	Revision      int64  `json:"revision"`
	CreatedAt     string `json:"createdAt"`
}

func initializeSchema() error {
	if e := db.exec(`PRAGMA journal_mode=WAL; PRAGMA synchronous=FULL; PRAGMA busy_timeout=5000;
CREATE TABLE IF NOT EXISTS workspace(id INTEGER PRIMARY KEY CHECK(id=1), revision INTEGER NOT NULL, payload TEXT NOT NULL, updated_at TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS history(revision INTEGER PRIMARY KEY,payload TEXT NOT NULL,updated_at TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS delivered(key TEXT PRIMARY KEY,delivered_at TEXT NOT NULL);`); e != nil {
		return e
	}
	row, e := db.row("SELECT name FROM sqlite_master WHERE type='table' AND name='meta'")
	if e != nil {
		return e
	}
	if len(row) == 0 {
		if e = db.exec(`BEGIN IMMEDIATE;
CREATE TABLE meta(key TEXT PRIMARY KEY,value TEXT NOT NULL);
INSERT INTO meta(key,value) VALUES('schema_version','1');
COMMIT;`); e != nil {
			_ = db.exec("ROLLBACK;")
			return fmt.Errorf("initialize schema metadata: %w", e)
		}
	}
	version, e := databaseSchemaVersion()
	if e != nil {
		return e
	}
	if version > currentSchemaVersion {
		return fmt.Errorf("database schema %d is newer than this app supports (%d)", version, currentSchemaVersion)
	}
	for version < currentSchemaVersion {
		switch version {
		case 1:
			e = migrateSchema1To2()
		default:
			e = fmt.Errorf("no migration path from schema %d", version)
		}
		if e != nil {
			return e
		}
		version++
	}
	return nil
}

func databaseSchemaVersion() (int, error) {
	row, e := db.row("SELECT value FROM meta WHERE key='schema_version'")
	if e != nil || len(row) != 1 {
		return 0, fmt.Errorf("read schema version: %v", e)
	}
	version, e := strconv.Atoi(row[0])
	if e != nil || version < 1 {
		return 0, errors.New("invalid database schema version")
	}
	return version, nil
}

func migrateSchema1To2() error {
	cmd := `BEGIN IMMEDIATE;
CREATE TABLE IF NOT EXISTS recovery_points(
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 reason TEXT NOT NULL,
 schema_version INTEGER NOT NULL,
 revision INTEGER NOT NULL,
 payload TEXT NOT NULL,
 created_at TEXT NOT NULL
);
INSERT INTO recovery_points(reason,schema_version,revision,payload,created_at)
 SELECT 'pre-migration-v2',1,revision,payload,datetime('now') FROM workspace WHERE id=1;
UPDATE meta SET value='2' WHERE key='schema_version';
PRAGMA user_version=2;
COMMIT;`
	if e := db.exec(cmd); e != nil {
		_ = db.exec("ROLLBACK;")
		return fmt.Errorf("migrate schema 1 to 2: %w", e)
	}
	return nil
}

func createRecoveryPoint(reason string) (recoveryPoint, error) {
	if reason == "" {
		reason = "manual"
	}
	if len(reason) > 80 {
		return recoveryPoint{}, errors.New("recovery reason is too long")
	}
	s, e := readState()
	if e != nil {
		return recoveryPoint{}, e
	}
	version, e := databaseSchemaVersion()
	if e != nil {
		return recoveryPoint{}, e
	}
	cmd := fmt.Sprintf(`BEGIN IMMEDIATE;
INSERT INTO recovery_points(reason,schema_version,revision,payload,created_at) VALUES(%s,%d,%d,%s,datetime('now'));
DELETE FROM recovery_points WHERE id NOT IN (SELECT id FROM recovery_points ORDER BY id DESC LIMIT %d);
COMMIT;`, sqlText(reason), version, s.Revision, sqlText(string(s.Data)), maxRecoveryPoints)
	if e = db.exec(cmd); e != nil {
		_ = db.exec("ROLLBACK;")
		return recoveryPoint{}, e
	}
	row, e := db.row("SELECT id,reason,schema_version,revision,created_at FROM recovery_points ORDER BY id DESC LIMIT 1")
	if e != nil {
		return recoveryPoint{}, e
	}
	return parseRecoveryPoint(row)
}

func listRecoveryPoints() ([]recoveryPoint, error) {
	rows, e := db.rows("SELECT id,reason,schema_version,revision,created_at FROM recovery_points ORDER BY id DESC LIMIT 20")
	if e != nil {
		return nil, e
	}
	points := make([]recoveryPoint, 0, len(rows))
	for _, row := range rows {
		point, e := parseRecoveryPoint(row)
		if e != nil {
			return nil, e
		}
		points = append(points, point)
	}
	return points, nil
}

func parseRecoveryPoint(row []string) (recoveryPoint, error) {
	if len(row) != 5 {
		return recoveryPoint{}, errors.New("invalid recovery point row")
	}
	id, e := strconv.ParseInt(row[0], 10, 64)
	if e != nil {
		return recoveryPoint{}, e
	}
	schema, e := strconv.Atoi(row[2])
	if e != nil {
		return recoveryPoint{}, e
	}
	revision, e := strconv.ParseInt(row[3], 10, 64)
	if e != nil {
		return recoveryPoint{}, e
	}
	return recoveryPoint{ID: id, Reason: row[1], SchemaVersion: schema, Revision: revision, CreatedAt: row[4]}, nil
}

func restoreRecoveryPoint(id, expectedRevision int64) (int64, error) {
	current, e := readState()
	if e != nil {
		return 0, e
	}
	if current.Revision != expectedRevision {
		return 0, errConflict
	}
	row, e := db.row("SELECT payload FROM recovery_points WHERE id=" + strconv.FormatInt(id, 10))
	if e != nil || len(row) != 1 {
		return 0, errors.New("recovery point not found")
	}
	payload := json.RawMessage(row[0])
	if !valid(payload) {
		return 0, errors.New("recovery point contains invalid workspace data")
	}
	version, e := databaseSchemaVersion()
	if e != nil {
		return 0, e
	}
	nextRevision := current.Revision + 1
	cmd := fmt.Sprintf(`BEGIN IMMEDIATE;
INSERT INTO recovery_points(reason,schema_version,revision,payload,created_at) VALUES('before-restore',%d,%d,%s,datetime('now'));
INSERT OR REPLACE INTO history SELECT revision,payload,updated_at FROM workspace WHERE id=1;
UPDATE workspace SET revision=%d,payload=%s,updated_at=datetime('now') WHERE id=1;
DELETE FROM history WHERE revision NOT IN (SELECT revision FROM history ORDER BY revision DESC LIMIT 30);
DELETE FROM recovery_points WHERE id NOT IN (SELECT id FROM recovery_points ORDER BY id DESC LIMIT %d);
COMMIT;`, version, current.Revision, sqlText(string(current.Data)), nextRevision, sqlText(string(payload)), maxRecoveryPoints)
	if e = db.exec(cmd); e != nil {
		_ = db.exec("ROLLBACK;")
		return 0, e
	}
	return nextRevision, nil
}
