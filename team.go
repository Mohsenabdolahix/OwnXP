package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type tmMember struct{ ID, Name, Role, KeyHash string }
type tmInvite struct {
	Hash, Role string
	Expires    int64
}
type tmTask struct {
	ID, Title, Status, Assignee, Due string
	Revision                         int64
}
type tmEvent struct{ At, Actor, Action string }
type tmSpace struct {
	ID, Name string
	Members  []tmMember
	Invites  []tmInvite
	Tasks    []tmTask
	Activity []tmEvent
}
type tmRequest struct {
	Setup, Name, Role, Invite, ID, Title, Status, Assignee, Due string
	Revision                                                    int64
}
type tmServer struct {
	db    *database
	mu    sync.Mutex
	setup string
}

func tmKey() string {
	b := make([]byte, 32)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}
func tmHash(k string) string { h := sha256.Sum256([]byte(k)); return hex.EncodeToString(h[:]) }
func tmEq(a, b string) bool  { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }
func tmPublic(s tmSpace, m tmMember) any {
	members := make([]map[string]string, 0, len(s.Members))
	for _, x := range s.Members {
		members = append(members, map[string]string{"id": x.ID, "name": x.Name, "role": x.Role})
	}
	return map[string]any{"id": s.ID, "name": s.Name, "members": members, "tasks": s.Tasks, "activity": s.Activity, "me": map[string]string{"id": m.ID, "name": m.Name, "role": m.Role}}
}
func (t *tmServer) persist(s tmSpace) error {
	b, e := json.Marshal(s)
	if e != nil {
		return e
	}
	return t.db.exec("INSERT INTO teams(id,payload) VALUES(" + sqlText(s.ID) + "," + sqlText(string(b)) + ") ON CONFLICT(id) DO UPDATE SET payload=excluded.payload")
}
func (t *tmServer) get(id string) (tmSpace, error) {
	var s tmSpace
	r, e := t.db.row("SELECT payload FROM teams WHERE id=" + sqlText(id))
	if e != nil || len(r) != 1 {
		return s, fmt.Errorf("workspace not found")
	}
	e = json.Unmarshal([]byte(r[0]), &s)
	return s, e
}
func (t *tmServer) record(s *tmSpace, m tmMember, action string) {
	s.Activity = append([]tmEvent{{time.Now().UTC().Format(time.RFC3339), m.Name, action}}, s.Activity...)
	if len(s.Activity) > 100 {
		s.Activity = s.Activity[:100]
	}
}
func (t *tmServer) addMember(s *tmSpace, name, role string) (tmMember, string) {
	k := tmKey()
	m := tmMember{ID: tmKey()[:16], Name: name, Role: role, KeyHash: tmHash(k)}
	s.Members = append(s.Members, m)
	return m, k
}
func (t *tmServer) serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if r.URL.Path == "/" && r.Method == "GET" {
		b, _ := assets.ReadFile("team.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(b)
		return
	}
	if !strings.HasPrefix(r.URL.Path, "/api/") {
		http.NotFound(w, r)
		return
	}
	var q tmRequest
	if r.Method == "POST" {
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") || json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&q) != nil {
			http.Error(w, "Invalid request", 400)
			return
		}
	} else if r.Method != "GET" {
		http.Error(w, "Method not allowed", 405)
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	fail := func(code int, msg string) { http.Error(w, msg, code) }
	finish := func(s tmSpace, m tmMember, key string) {
		if e := t.persist(s); e != nil {
			log.Print(e)
			fail(500, "Save failed")
			return
		}
		writeJSON(w, map[string]any{"workspace": tmPublic(s, m), "key": key})
	}
	name := strings.TrimSpace(q.Name)
	if r.Method == "POST" && r.URL.Path == "/api/create" {
		if !tmEq(q.Setup, t.setup) {
			fail(403, "Invalid setup key")
			return
		}
		if name == "" || len(name) > 160 || strings.TrimSpace(q.Title) == "" || len(q.Title) > 160 {
			fail(400, "Team and member names required")
			return
		}
		s := tmSpace{ID: tmKey()[:24], Name: strings.TrimSpace(q.Title), Tasks: []tmTask{}, Members: []tmMember{}, Invites: []tmInvite{}, Activity: []tmEvent{}}
		m, k := t.addMember(&s, name, "owner")
		t.record(&s, m, "Created team")
		finish(s, m, s.ID+"."+k)
		return
	}
	if r.Method == "POST" && r.URL.Path == "/api/join" {
		parts := strings.Split(q.Invite, ".")
		if len(parts) != 2 || name == "" || len(name) > 160 {
			fail(400, "Invalid invitation")
			return
		}
		s, e := t.get(parts[0])
		if e != nil {
			fail(403, "Invalid invitation")
			return
		}
		idx := -1
		for i, x := range s.Invites {
			if tmEq(x.Hash, tmHash(parts[1])) && x.Expires > time.Now().Unix() {
				idx = i
				break
			}
		}
		if idx < 0 {
			fail(403, "Invitation expired or used")
			return
		}
		m, k := t.addMember(&s, name, s.Invites[idx].Role)
		s.Invites = append(s.Invites[:idx], s.Invites[idx+1:]...)
		t.record(&s, m, "Joined team")
		finish(s, m, s.ID+"."+k)
		return
	}
	parts := strings.Split(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), ".")
	if len(parts) != 2 {
		fail(401, "Access key required")
		return
	}
	s, e := t.get(parts[0])
	if e != nil {
		fail(401, "Invalid access key")
		return
	}
	var m tmMember
	for _, x := range s.Members {
		if tmEq(x.KeyHash, tmHash(parts[1])) {
			m = x
			break
		}
	}
	if m.ID == "" {
		fail(401, "Invalid access key")
		return
	}
	if r.Method == "GET" && r.URL.Path == "/api/state" {
		writeJSON(w, tmPublic(s, m))
		return
	}
	if r.Method != "POST" {
		fail(405, "Method not allowed")
		return
	}
	switch r.URL.Path {
	case "/api/invite":
		if m.Role != "owner" && m.Role != "admin" {
			fail(403, "Not allowed")
			return
		}
		if q.Role != "member" && q.Role != "viewer" && (q.Role != "admin" || m.Role != "owner") {
			fail(400, "Invalid role")
			return
		}
		k := tmKey()
		s.Invites = append(s.Invites, tmInvite{tmHash(k), q.Role, time.Now().Add(24 * time.Hour).Unix()})
		t.record(&s, m, "Created "+q.Role+" invitation")
		if e := t.persist(s); e != nil {
			fail(500, "Save failed")
			return
		}
		writeJSON(w, map[string]string{"invite": s.ID + "." + k})
		return
	case "/api/role":
		if m.Role != "owner" {
			fail(403, "Owner only")
			return
		}
		if q.Role != "admin" && q.Role != "member" && q.Role != "viewer" && q.Role != "remove" {
			fail(400, "Invalid role")
			return
		}
		found := false
		for i, x := range s.Members {
			if x.ID == q.ID && x.Role != "owner" {
				if q.Role == "remove" {
					s.Members = append(s.Members[:i], s.Members[i+1:]...)
					for j := range s.Tasks {
						if s.Tasks[j].Assignee == x.ID {
							s.Tasks[j].Assignee = ""
							s.Tasks[j].Revision++
						}
					}
				} else {
					s.Members[i].Role = q.Role
					if q.Role == "viewer" {
						for j := range s.Tasks {
							if s.Tasks[j].Assignee == x.ID {
								s.Tasks[j].Assignee = ""
								s.Tasks[j].Revision++
							}
						}
					}
				}
				t.record(&s, m, "Changed access: "+x.Name+" / "+q.Role)
				found = true
				break
			}
		}
		if !found {
			fail(400, "Member not found")
			return
		}
	case "/api/task":
		if m.Role == "viewer" {
			fail(403, "Read-only access")
			return
		}
		if strings.TrimSpace(q.Title) == "" || len(q.Title) > 500 {
			fail(400, "Task title required")
			return
		}
		if q.Status != "todo" && q.Status != "doing" && q.Status != "waiting" && q.Status != "done" {
			fail(400, "Invalid status")
			return
		}
		if q.Due != "" {
			if _, e := time.Parse("2006-01-02", q.Due); e != nil {
				fail(400, "Invalid due date")
				return
			}
		}
		if q.Assignee != "" {
			ok := false
			for _, x := range s.Members {
				if x.ID == q.Assignee && x.Role != "viewer" {
					ok = true
				}
			}
			if !ok {
				fail(400, "Invalid assignee")
				return
			}
		}
		if q.ID == "" {
			s.Tasks = append(s.Tasks, tmTask{tmKey()[:16], strings.TrimSpace(q.Title), q.Status, q.Assignee, q.Due, 1})
			t.record(&s, m, "Created task: "+q.Title)
		} else {
			found := false
			for i, x := range s.Tasks {
				if x.ID == q.ID {
					if x.Revision != q.Revision {
						fail(409, "Task changed; refresh and retry")
						return
					}
					s.Tasks[i] = tmTask{x.ID, strings.TrimSpace(q.Title), q.Status, q.Assignee, q.Due, x.Revision + 1}
					found = true
					break
				}
			}
			if !found {
				fail(404, "Task not found")
				return
			}
			t.record(&s, m, "Updated task: "+q.Title)
		}
	default:
		fail(404, "Unknown route")
		return
	}
	finish(s, m, "")
}
func runTeam() error {
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	p := os.Getenv("FOCUSDESK_TEAM_DATA")
	if p == "" {
		p = filepath.Join(filepath.Dir(exe), "team-data")
	}
	if e = os.MkdirAll(p, 0700); e != nil {
		return e
	}
	d, e := openDatabase(filepath.Join(p, "teams.sqlite"))
	if e != nil {
		return e
	}
	defer d.close()
	if e = d.exec("PRAGMA journal_mode=WAL; PRAGMA busy_timeout=5000; CREATE TABLE IF NOT EXISTS teams(id TEXT PRIMARY KEY,payload TEXT NOT NULL);"); e != nil {
		return e
	}
	kfile := filepath.Join(p, "setup-key.txt")
	k, e := os.ReadFile(kfile)
	if os.IsNotExist(e) {
		k = []byte(tmKey())
		if e = os.WriteFile(kfile, k, 0600); e != nil {
			return e
		}
	} else if e != nil {
		return e
	}
	t := &tmServer{db: d, setup: string(k)}
	addr := os.Getenv("FOCUSDESK_TEAM_ADDR")
	if addr == "" {
		addr = "127.0.0.1:48764"
	}
	cert, key := os.Getenv("FOCUSDESK_TEAM_CERT"), os.Getenv("FOCUSDESK_TEAM_TLS_KEY")
	if !strings.HasPrefix(addr, "127.0.0.1:") && (cert == "" || key == "") {
		return fmt.Errorf("Non-loopback requires TLS certificate and key")
	}
	srv := &http.Server{Addr: addr, Handler: http.HandlerFunc(t.serve), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, MaxHeaderBytes: 16384}
	fmt.Println("Team server:", addr, "\nSetup key file:", kfile)
	if cert != "" && key != "" {
		return srv.ListenAndServeTLS(cert, key)
	}
	return srv.ListenAndServe()
}
