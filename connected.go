package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// No OAuth tokens or client credentials are written to the workspace or disk.
var cloudMu sync.Mutex
var cloudToken, cloudStatus, cloudScope string
var cloudExpiry time.Time
var cloudGeneration uint64
var cloudClient = &http.Client{Timeout: 30 * time.Second}

const calendarScope = "https://www.googleapis.com/auth/calendar.events"
const driveScope = "https://www.googleapis.com/auth/drive.appdata"

type cloudCredentials struct {
	Installed struct {
		ClientID     string `json:"client_id"`
		ClientSecret string `json:"client_secret"`
	} `json:"installed"`
}

func randomString(n int) string {
	b := make([]byte, n)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}
func cloudError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	writeJSON(w, map[string]string{"error": msg})
}
func cloudRead(w http.ResponseWriter, r *http.Request, v any) bool {
	return json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(v) == nil
}
func cloudDisconnect() {
	cloudMu.Lock()
	defer cloudMu.Unlock()
	cloudGeneration++
	cloudToken = ""
	cloudScope = ""
	cloudStatus = "Disconnected"
	cloudExpiry = time.Time{}
}
func cloudState() map[string]any {
	cloudMu.Lock()
	defer cloudMu.Unlock()
	connected := cloudToken != "" && time.Now().Before(cloudExpiry)
	status := cloudStatus
	if cloudToken != "" && !connected {
		status = "Session expired; reconnect"
	}
	return map[string]any{"connected": connected, "status": status, "calendar": connected && strings.Contains(cloudScope, calendarScope), "drive": connected && strings.Contains(cloudScope, driveScope), "expires": cloudExpiry}
}
func beginOAuth(c cloudCredentials, service string) error {
	if !strings.HasSuffix(c.Installed.ClientID, ".apps.googleusercontent.com") || c.Installed.ClientSecret == "" {
		return errors.New("Select a valid Google Desktop OAuth client JSON")
	}
	scopes := calendarScope + " " + driveScope
	switch service {
	case "calendar":
		scopes = calendarScope
	case "drive":
		scopes = driveScope
	case "both":
	default:
		return errors.New("Invalid service")
	}
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return e
	}
	redirect := "http://" + l.Addr().String() + "/oauth/callback"
	nonce, verifier := randomString(32), randomString(48)
	hash := sha256.Sum256([]byte(verifier))
	cloudMu.Lock()
	cloudGeneration++
	gen := cloudGeneration
	cloudToken = ""
	cloudScope = ""
	cloudStatus = "Waiting for Google consent"
	cloudMu.Unlock()
	finish := func(token, scope, status string, expires int) {
		cloudMu.Lock()
		defer cloudMu.Unlock()
		if cloudGeneration == gen {
			cloudToken = token
			cloudScope = scope
			cloudStatus = status
			cloudExpiry = time.Now().Add(time.Duration(expires) * time.Second)
		}
	}
	var once sync.Once
	mux := http.NewServeMux()
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 40 * time.Second}
	mux.HandleFunc("/oauth/callback", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Query().Get("state") != nonce {
			http.Error(w, "Invalid OAuth state", 400)
			return
		}
		once.Do(func() {
			defer func() { time.AfterFunc(time.Second, func() { srv.Close() }) }()
			code := r.URL.Query().Get("code")
			if code == "" {
				finish("", "", "Authorization cancelled", 0)
				fmt.Fprint(w, "Authorization cancelled. Return to FocusDesk.")
				return
			}
			form := url.Values{"client_id": {c.Installed.ClientID}, "client_secret": {c.Installed.ClientSecret}, "code": {code}, "code_verifier": {verifier}, "redirect_uri": {redirect}, "grant_type": {"authorization_code"}}
			resp, e := cloudClient.PostForm("https://oauth2.googleapis.com/token", form)
			if e != nil {
				finish("", "", "Token request failed", 0)
				http.Error(w, "Token request failed", 502)
				return
			}
			defer resp.Body.Close()
			var t struct {
				AccessToken string `json:"access_token"`
				Scope       string `json:"scope"`
				Expires     int    `json:"expires_in"`
			}
			if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&t) != nil || t.AccessToken == "" || t.Expires <= 0 {
				finish("", "", "Google declined token exchange", 0)
				http.Error(w, "Google declined token exchange", 502)
				return
			}
			finish(t.AccessToken, t.Scope, "Connected", t.Expires)
			fmt.Fprint(w, "Google connection established. Return to FocusDesk and refresh connection status.")
		})
	})
	go srv.Serve(l)
	time.AfterFunc(5*time.Minute, func() { once.Do(func() { finish("", "", "Authorization timed out", 0) }); srv.Close() })
	q := url.Values{"client_id": {c.Installed.ClientID}, "redirect_uri": {redirect}, "response_type": {"code"}, "scope": {scopes}, "state": {nonce}, "code_challenge": {base64.RawURLEncoding.EncodeToString(hash[:])}, "code_challenge_method": {"S256"}, "access_type": {"online"}, "prompt": {"select_account consent"}}
	if e = openBrowser("https://accounts.google.com/o/oauth2/v2/auth?" + q.Encode()); e != nil {
		once.Do(func() { finish("", "", "Could not open consent browser", 0) })
		srv.Close()
		return e
	}
	return nil
}
func googleRequest(method, endpoint, contentType string, payload io.Reader, scope string) ([]byte, int, error) {
	cloudMu.Lock()
	token := cloudToken
	allowed := strings.Contains(cloudScope, scope) && time.Now().Before(cloudExpiry)
	cloudMu.Unlock()
	if token == "" || !allowed {
		return nil, 401, errors.New("Connect the required Google service first")
	}
	r, e := http.NewRequest(method, endpoint, payload)
	if e != nil {
		return nil, 500, e
	}
	r.Header.Set("Authorization", "Bearer "+token)
	if contentType != "" {
		r.Header.Set("Content-Type", contentType)
	}
	res, e := cloudClient.Do(r)
	if e != nil {
		return nil, 502, errors.New("Google request failed; check internet connection")
	}
	defer res.Body.Close()
	b, e := io.ReadAll(io.LimitReader(res.Body, maxBody+1))
	if e != nil || len(b) > maxBody {
		return nil, 502, errors.New("Invalid or oversized response")
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return b, res.StatusCode, fmt.Errorf("Google returned HTTP %d", res.StatusCode)
	}
	return b, res.StatusCode, nil
}
func cloudID() (string, error) {
	p := filepath.Join(dir, "workspace-id.txt")
	mu.Lock()
	defer mu.Unlock()
	b, e := os.ReadFile(p)
	if e == nil && len(b) == 32 {
		return string(b), nil
	}
	if e != nil && !os.IsNotExist(e) {
		return "", e
	}
	b = make([]byte, 16)
	if _, e = rand.Read(b); e != nil {
		return "", e
	}
	s := hex.EncodeToString(b)
	return s, os.WriteFile(p, []byte(s), 0600)
}

type cloudTask struct{ ID, Title, Due, PlanDate, Status, Reminder string }

func makeCalendarEvent(t cloudTask, workspaceID, kind string) (map[string]any, error) {
	date := t.Due
	if kind == "planned" {
		date = t.PlanDate
	} else if kind != "due" {
		return nil, errors.New("Invalid date type")
	}
	day, e := time.Parse("2006-01-02", date)
	if e != nil || t.Status == "done" {
		return nil, errors.New("Task has no eligible date or is completed")
	}
	h := sha256.Sum256([]byte(workspaceID + "|" + t.ID + "|" + kind))
	id := "fd" + hex.EncodeToString(h[:])
	return map[string]any{"id": id, "summary": "[FocusDesk] " + t.Title, "description": "FocusDesk task " + t.ID + " • " + kind, "start": map[string]string{"date": date}, "end": map[string]string{"date": day.AddDate(0, 0, 1).Format("2006-01-02")}, "transparency": "transparent", "visibility": "private", "extendedProperties": map[string]any{"private": map[string]string{"focusdeskWorkspace": workspaceID, "focusdeskTask": t.ID, "focusdeskKind": kind}}}, nil
}
func cloudPublish(id, kind string) ([]byte, error) {
	mu.Lock()
	s, e := readState()
	mu.Unlock()
	if e != nil {
		return nil, e
	}
	var ws struct{ Tasks []cloudTask }
	if e = json.Unmarshal(s.Data, &ws); e != nil {
		return nil, e
	}
	wid, e := cloudID()
	if e != nil {
		return nil, e
	}
	for _, t := range ws.Tasks {
		if t.ID != id {
			continue
		}
		event, e := makeCalendarEvent(t, wid, kind)
		if e != nil {
			return nil, e
		}
		b, _ := json.Marshal(event)
		base := "https://www.googleapis.com/calendar/v3/calendars/primary/events"
		result, status, e := googleRequest("POST", base, "application/json", bytes.NewReader(b), calendarScope)
		if status == 409 {
			eid := event["id"].(string)
			old, _, err := googleRequest("GET", base+"/"+eid, "", nil, calendarScope)
			var existing struct {
				ExtendedProperties struct{ Private map[string]string }
			}
			if err != nil || json.Unmarshal(old, &existing) != nil || existing.ExtendedProperties.Private["focusdeskWorkspace"] != wid || existing.ExtendedProperties.Private["focusdeskTask"] != id || existing.ExtendedProperties.Private["focusdeskKind"] != kind {
				return nil, errors.New("Existing event ownership could not be verified")
			}
			delete(event, "id")
			b, _ = json.Marshal(event)
			result, _, e = googleRequest("PATCH", base+"/"+eid, "application/json", bytes.NewReader(b), calendarScope)
		}
		return result, e
	}
	return nil, errors.New("Task not found")
}
func backupBody(data []byte) ([]byte, string, error) {
	var b bytes.Buffer
	m := multipart.NewWriter(&b)
	p, e := m.CreatePart(textproto.MIMEHeader{"Content-Type": {"application/json; charset=UTF-8"}})
	if e != nil {
		return nil, "", e
	}
	meta, _ := json.Marshal(map[string]any{"name": "FocusDesk-backup-" + time.Now().UTC().Format("20060102T150405Z") + ".json", "parents": []string{"appDataFolder"}, "mimeType": "application/json"})
	p.Write(meta)
	p, e = m.CreatePart(textproto.MIMEHeader{"Content-Type": {"application/json"}})
	if e != nil {
		return nil, "", e
	}
	p.Write(data)
	m.Close()
	return b.Bytes(), "multipart/related; boundary=" + m.Boundary(), nil
}
func cloudRoutes(w http.ResponseWriter, r *http.Request, route string) {
	switch route {
	case "api/cloud/status":
		if r.Method != "GET" {
			break
		}
		writeJSON(w, cloudState())
		return
	case "api/cloud/connect":
		if r.Method != "POST" {
			break
		}
		var x struct {
			Credentials cloudCredentials
			Service     string
		}
		if !cloudRead(w, r, &x) {
			cloudError(w, 400, "Invalid credentials JSON")
			return
		}
		if e := beginOAuth(x.Credentials, x.Service); e != nil {
			cloudError(w, 400, e.Error())
			return
		}
		writeJSON(w, cloudState())
		return
	case "api/cloud/disconnect":
		if r.Method != "POST" {
			break
		}
		cloudDisconnect()
		writeJSON(w, cloudState())
		return
	case "api/cloud/publish":
		if r.Method != "POST" {
			break
		}
		var x struct{ ID, Kind string }
		if !cloudRead(w, r, &x) {
			cloudError(w, 400, "Invalid task")
			return
		}
		b, e := cloudPublish(x.ID, x.Kind)
		if e != nil {
			cloudError(w, 400, e.Error())
			return
		}
		var v map[string]any
		json.Unmarshal(b, &v)
		writeJSON(w, map[string]any{"id": v["id"], "htmlLink": v["htmlLink"]})
		return
	case "api/cloud/backup":
		if r.Method != "POST" {
			break
		}
		mu.Lock()
		s, e := readState()
		mu.Unlock()
		if e != nil {
			cloudError(w, 500, "Database read failed")
			return
		}
		b, ct, e := backupBody(s.Data)
		if e != nil {
			cloudError(w, 500, "Backup encoding failed")
			return
		}
		out, _, e := googleRequest("POST", "https://www.googleapis.com/upload/drive/v3/files?uploadType=multipart&fields=id,name,createdTime", ct, bytes.NewReader(b), driveScope)
		if e != nil {
			cloudError(w, 400, e.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(out)
		return
	case "api/cloud/backups":
		if r.Method != "GET" {
			break
		}
		q := url.Values{"spaces": {"appDataFolder"}, "q": {"trashed = false"}, "fields": {"nextPageToken,files(id,name,createdTime,size)"}, "orderBy": {"createdTime desc"}, "pageSize": {"100"}}
		if p := r.URL.Query().Get("pageToken"); p != "" {
			q.Set("pageToken", p)
		}
		out, _, e := googleRequest("GET", "https://www.googleapis.com/drive/v3/files?"+q.Encode(), "", nil, driveScope)
		if e != nil {
			cloudError(w, 400, e.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(out)
		return
	case "api/cloud/download":
		if r.Method != "POST" {
			break
		}
		var x struct{ ID string }
		if !cloudRead(w, r, &x) || x.ID == "" || strings.ContainsAny(x.ID, "/?#") {
			cloudError(w, 400, "Invalid file ID")
			return
		}
		out, _, e := googleRequest("GET", "https://www.googleapis.com/drive/v3/files/"+url.PathEscape(x.ID)+"?alt=media", "", nil, driveScope)
		if e != nil || !valid(out) {
			cloudError(w, 400, "Backup unavailable or invalid")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(out)
		return
	}
	http.NotFound(w, r)
}
