package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed app.html seed.json team.html
var assets embed.FS

const addr = "127.0.0.1:48763"
const origin = "http://" + addr
const maxBody = 16 << 20

var mu sync.Mutex
var notifyMu sync.Mutex
var notifyBusy bool
var db *database
var prefix string
var dir string
var stop = make(chan struct{})
var stopOnce sync.Once

type state struct {
	Revision int64           `json:"revision"`
	Data     json.RawMessage `json:"data"`
}
type recoveryRequest struct {
	ID       int64  `json:"id"`
	Revision int64  `json:"revision"`
	Reason   string `json:"reason"`
}
type task struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Status   string `json:"status"`
	Reminder string `json:"reminder"`
}
type focusTimer struct {
	Status    string `json:"status"`
	Phase     string `json:"phase"`
	SessionID string `json:"sessionId"`
	EndAt     int64  `json:"endAt"`
}
type workspace struct {
	Focus      focusTimer        `json:"focus"`
	Version    int               `json:"version"`
	Tasks      []task            `json:"tasks"`
	Projects   []json.RawMessage `json:"projects"`
	Milestones []json.RawMessage `json:"milestones"`
	Notes      []json.RawMessage `json:"notes"`
}

func sqlText(s string) string { return "CAST(X'" + hex.EncodeToString([]byte(s)) + "' AS TEXT)" }
func valid(b []byte) bool {
	var w workspace
	if json.Unmarshal(b, &w) != nil || w.Version != 1 || w.Tasks == nil || w.Projects == nil || w.Milestones == nil || w.Notes == nil {
		return false
	}
	seen := map[string]bool{}
	for _, t := range w.Tasks {
		if t.ID == "" || t.Title == "" || seen[t.ID] {
			return false
		}
		seen[t.ID] = true
	}
	return true
}
func setup() error {
	var e error
	db, e = openDatabase(filepath.Join(dir, "workspace.sqlite"))
	if e != nil {
		return e
	}
	if e = initializeSchema(); e != nil {
		return e
	}
	seed, _ := assets.ReadFile("seed.json")
	if !valid(seed) {
		return errors.New("Invalid embedded seed")
	}
	return db.exec("INSERT OR IGNORE INTO workspace VALUES(1,1," + sqlText(string(seed)) + ",datetime('now'));")
}
func readState() (state, error) {
	var s state
	row, e := db.row("SELECT revision,payload FROM workspace WHERE id=1")
	if e != nil || len(row) != 2 {
		return s, fmt.Errorf("read state: %v", e)
	}
	s.Revision, e = strconv.ParseInt(row[0], 10, 64)
	s.Data = json.RawMessage(row[1])
	if !valid(s.Data) {
		return s, errors.New("Invalid database payload")
	}
	return s, e
}
func saveState(s state) (int64, error) {
	old, e := readState()
	if e != nil {
		return 0, e
	}
	if old.Revision != s.Revision {
		return 0, errConflict
	}
	rev := old.Revision + 1
	cmd := fmt.Sprintf("BEGIN IMMEDIATE; INSERT OR REPLACE INTO history SELECT revision,payload,updated_at FROM workspace WHERE id=1; UPDATE workspace SET revision=%d,payload=%s,updated_at=datetime('now') WHERE id=1; DELETE FROM history WHERE revision NOT IN (SELECT revision FROM history ORDER BY revision DESC LIMIT 30); COMMIT;", rev, sqlText(string(s.Data)))
	if e = db.exec(cmd); e != nil {
		_ = db.exec("ROLLBACK;")
		return 0, e
	}
	return rev, nil
}

var errConflict = errors.New("revision conflict")

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}
func handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	if r.Host != addr || !strings.HasPrefix(r.URL.Path, prefix) {
		http.NotFound(w, r)
		return
	}
	route := strings.TrimPrefix(r.URL.Path, prefix)
	if r.Method != "GET" && (r.Header.Get("X-FocusDesk") != "1" || r.Header.Get("Origin") != origin) {
		http.Error(w, "Forbidden", 403)
		return
	}
	switch {
	case strings.HasPrefix(route, "api/cloud/"):
		cloudRoutes(w, r, route)
	case route == "" && r.Method == "GET":
		b, _ := assets.ReadFile("app.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(b)
	case route == "api/state" && r.Method == "GET":
		mu.Lock()
		s, e := readState()
		mu.Unlock()
		if e != nil {
			http.Error(w, "Database read failed", 500)
			log.Print(e)
			return
		}
		writeJSON(w, s)
	case route == "api/state" && r.Method == "PUT":
		var s state
		b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
		if e != nil || json.Unmarshal(b, &s) != nil || !valid(s.Data) {
			http.Error(w, "Invalid workspace", 400)
			return
		}
		mu.Lock()
		rev, e := saveState(s)
		mu.Unlock()
		if e == errConflict {
			http.Error(w, "Conflict", 409)
			return
		}
		if e != nil {
			log.Print(e)
			http.Error(w, "Save failed", 500)
			return
		}
		writeJSON(w, map[string]int64{"revision": rev})
	case route == "api/recovery" && r.Method == "GET":
		mu.Lock()
		points, e := listRecoveryPoints()
		s, stateError := readState()
		version, versionError := databaseSchemaVersion()
		mu.Unlock()
		if e != nil || stateError != nil || versionError != nil {
			http.Error(w, "Recovery status failed", 500)
			log.Printf("recovery status: %v %v %v", e, stateError, versionError)
			return
		}
		writeJSON(w, map[string]any{"schemaVersion": version, "currentRevision": s.Revision, "points": points})
	case route == "api/recovery/create" && r.Method == "POST":
		var request recoveryRequest
		b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 4096))
		if e != nil || json.Unmarshal(b, &request) != nil {
			http.Error(w, "Invalid recovery request", 400)
			return
		}
		mu.Lock()
		point, e := createRecoveryPoint(request.Reason)
		mu.Unlock()
		if e != nil {
			http.Error(w, "Recovery point failed", 500)
			log.Print(e)
			return
		}
		writeJSON(w, point)
	case route == "api/recovery/restore" && r.Method == "POST":
		var request recoveryRequest
		b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 4096))
		if e != nil || json.Unmarshal(b, &request) != nil || request.ID < 1 {
			http.Error(w, "Invalid restore request", 400)
			return
		}
		mu.Lock()
		rev, e := restoreRecoveryPoint(request.ID, request.Revision)
		mu.Unlock()
		if e == errConflict {
			http.Error(w, "Conflict", 409)
			return
		}
		if e != nil {
			http.Error(w, "Restore failed", 500)
			log.Print(e)
			return
		}
		writeJSON(w, map[string]int64{"revision": rev})
	case route == "api/test-reminder" && r.Method == "POST":
		if !startNotice("FocusDesk", "Test reminder — یادآوری آزمایشی", nil) {
			http.Error(w, "Reminder already open", 409)
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
	case route == "api/stop" && r.Method == "POST":
		writeJSON(w, map[string]bool{"ok": true})
		go func() { time.Sleep(300 * time.Millisecond); stopOnce.Do(func() { close(stop) }) }()
	default:
		http.NotFound(w, r)
	}
}
func reminderTime(s string) (time.Time, error) {
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02T15:04"} {
		if t, e := time.ParseInLocation(layout, s, time.Local); e == nil {
			return t, nil
		}
	}
	return time.Time{}, errors.New("invalid reminder")
}
func startNotice(title, body string, done func()) bool {
	notifyMu.Lock()
	if notifyBusy {
		notifyMu.Unlock()
		return false
	}
	notifyBusy = true
	notifyMu.Unlock()
	go func() {
		defer func() { notifyMu.Lock(); notifyBusy = false; notifyMu.Unlock() }()
		if showNotice(title, body) && done != nil {
			done()
		}
	}()
	return true
}
func scanReminders() {
	mu.Lock()
	defer mu.Unlock()
	s, e := readState()
	if e != nil {
		return
	}
	var work workspace
	if json.Unmarshal(s.Data, &work) != nil {
		return
	}
	// The timer uses an absolute Unix millisecond deadline; the UI logs the completed session.
	f := work.Focus
	if f.Status == "running" && f.EndAt > 0 && f.EndAt <= time.Now().UnixMilli() && f.SessionID != "" {
		key := "focus|" + f.SessionID + "|" + strconv.FormatInt(f.EndAt, 10)
		row, e := db.row("SELECT key FROM delivered WHERE key=" + sqlText(key))
		if e == nil && len(row) == 0 {
			msg := "Focus session complete. Log the session and take a break.\nجلسه تمرکز پایان یافت."
			if f.Phase != "work" {
				msg = "Break complete. Ready for the next focus session.\nزمان استراحت تمام شد."
			}
			if startNotice("FocusDesk • Pomodoro", msg, func() {
				mu.Lock()
				defer mu.Unlock()
				if e := db.exec("INSERT OR IGNORE INTO delivered VALUES(" + sqlText(key) + ",datetime('now'));"); e != nil {
					log.Print(e)
				}
			}) {
				return
			}
		}
	}
	for _, t := range work.Tasks {
		if t.Status == "done" || t.Reminder == "" {
			continue
		}
		when, e := reminderTime(t.Reminder)
		if e != nil || when.After(time.Now()) {
			continue
		}
		key := t.ID + "|" + t.Reminder
		row, e := db.row("SELECT key FROM delivered WHERE key=" + sqlText(key))
		if e != nil || len(row) > 0 {
			continue
		}
		startNotice("FocusDesk • Reminder", t.Title+"\n"+t.ID, func() {
			mu.Lock()
			defer mu.Unlock()
			if e := db.exec("INSERT OR IGNORE INTO delivered VALUES(" + sqlText(key) + ",datetime('now'));"); e != nil {
				log.Print(e)
			}
		})
		return
	}
}
func main() {
	if len(os.Args) > 1 && os.Args[1] == "--team-server" {
		if e := runTeam(); e != nil {
			log.Fatal(e)
		}
		return
	}
	if e := run(); e != nil {
		log.Print(e)
		showNotice("FocusDesk", e.Error())
		os.Exit(1)
	}
}
func run() error {
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	dir = filepath.Join(filepath.Dir(exe), "data")
	if override := os.Getenv("FOCUSDESK_DATA"); override != "" {
		dir = override
	}
	if e = os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	f, e := os.OpenFile(filepath.Join(dir, "focusdesk.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if e == nil {
		defer f.Close()
		log.SetOutput(f)
	}
	listener, e := net.Listen("tcp4", addr)
	if e != nil {
		b, err := os.ReadFile(filepath.Join(dir, "session.txt"))
		if err == nil && len(b) == 48 {
			url := origin + "/" + string(b) + "/"
			client := http.Client{Timeout: 2 * time.Second}
			r, err := client.Get(url + "api/state")
			if err == nil {
				r.Body.Close()
				if r.StatusCode == 200 {
					if os.Getenv("FOCUSDESK_NO_BROWSER") == "" {
						return openBrowser(url)
					}
					return nil
				}
			}
		}
		return fmt.Errorf("Port 48763 is busy. Stop the other FocusDesk instance or application.")
	}
	defer listener.Close()
	if e = setup(); e != nil {
		return e
	}
	defer db.close()
	token := make([]byte, 24)
	if _, e = rand.Read(token); e != nil {
		return e
	}
	key := hex.EncodeToString(token)
	prefix = "/" + key + "/"
	if e = os.WriteFile(filepath.Join(dir, "session.txt"), []byte(key), 0600); e != nil {
		return e
	}
	defer os.Remove(filepath.Join(dir, "session.txt"))
	server := &http.Server{Handler: http.HandlerFunc(handler), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 20 * time.Second}
	go func() {
		if e := server.Serve(listener); e != nil && e != http.ErrServerClosed {
			log.Print(e)
			stopOnce.Do(func() { close(stop) })
		}
	}()
	log.Print("FocusDesk started on loopback")
	if os.Getenv("FOCUSDESK_NO_BROWSER") == "" {
		if e = openBrowser(origin + prefix); e != nil {
			log.Print(e)
			showNotice("FocusDesk", "Could not open browser. Open "+origin+prefix)
		}
	}
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	scanReminders()
	for {
		select {
		case <-ticker.C:
			scanReminders()
		case <-stop:
			server.Close()
			return nil
		}
	}
}
