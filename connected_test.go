package main

import (
	"bytes"
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCalendarEvent(t *testing.T) {
	task := cloudTask{ID: "OFF-08", Title: "SMS LBS", Due: "2026-11-30", PlanDate: "2026-11-29"}
	a, e := makeCalendarEvent(task, "ws", "due")
	if e != nil {
		t.Fatal(e)
	}
	b, _ := makeCalendarEvent(task, "ws", "due")
	if a["id"] != b["id"] {
		t.Fatal("unstable ID")
	}
	p, _ := makeCalendarEvent(task, "ws", "planned")
	if p["id"] == a["id"] || p["start"].(map[string]string)["date"] != "2026-11-29" {
		t.Fatal("planned mismatch")
	}
	if a["end"].(map[string]string)["date"] != "2026-12-01" {
		t.Fatal("end date not exclusive")
	}
	task.Status = "done"
	if _, e = makeCalendarEvent(task, "ws", "due"); e == nil {
		t.Fatal("completed task accepted")
	}
}
func TestBackupBody(t *testing.T) {
	data := []byte(`{"version":1,"tasks":[]}`)
	b, ct, e := backupBody(data)
	if e != nil {
		t.Fatal(e)
	}
	typ, p, e := mime.ParseMediaType(ct)
	if e != nil || typ != "multipart/related" {
		t.Fatal(ct)
	}
	r := multipart.NewReader(bytes.NewReader(b), p["boundary"])
	meta, _ := r.NextPart()
	m, _ := io.ReadAll(meta)
	if !strings.Contains(string(m), "appDataFolder") {
		t.Fatal(string(m))
	}
	part, _ := r.NextPart()
	body, _ := io.ReadAll(part)
	if !bytes.Equal(body, data) {
		t.Fatal("changed data")
	}
}
func TestCloudDisconnected(t *testing.T) {
	cloudDisconnect()
	_, code, e := googleRequest("GET", "https://www.googleapis.com/", "", nil, driveScope)
	if code != 401 || e == nil {
		t.Fatal("request allowed without consent")
	}
	r := httptest.NewRequest("GET", "/api/cloud/status", nil)
	w := httptest.NewRecorder()
	cloudRoutes(w, r, "api/cloud/status")
	var v map[string]any
	json.Unmarshal(w.Body.Bytes(), &v)
	if v["connected"] != false {
		t.Fatal(v)
	}
	if e := beginOAuth(cloudCredentials{}, "both"); e == nil {
		t.Fatal("invalid credential accepted")
	}
}

type mockTransport func(*http.Request) (*http.Response, error)

func (m mockTransport) RoundTrip(r *http.Request) (*http.Response, error) { return m(r) }
func TestGoogleRequestMock(t *testing.T) {
	old := cloudClient
	defer func() { cloudClient = old; cloudDisconnect() }()
	cloudMu.Lock()
	cloudToken = "fake-test-token"
	cloudScope = driveScope
	cloudExpiry = time.Now().Add(time.Minute)
	cloudMu.Unlock()
	cloudClient = &http.Client{Transport: mockTransport(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Authorization") != "Bearer fake-test-token" {
			t.Fatal("missing bearer")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"files":[]}`)), Header: make(http.Header)}, nil
	})}
	b, _, e := googleRequest("GET", "https://www.googleapis.com/drive/v3/files", "", nil, driveScope)
	if e != nil || string(b) != `{"files":[]}` {
		t.Fatal(e, string(b))
	}
	_, code, e := googleRequest("GET", "https://www.googleapis.com/calendar/v3/", "", nil, calendarScope)
	if code != 401 || e == nil {
		t.Fatal("cross scope permitted")
	}
}
