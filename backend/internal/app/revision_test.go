package app

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

func TestWeeklyClassReportAndUsername(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL")
	}
	parsed, err := url.Parse(dsn)
	if err != nil || parsed.Path != "/hadir_stage1_test" {
		t.Fatal("test database required")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if err = Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`TRUNCATE attendance,sessions,users,people,settings CASCADE`)
	if err = CreateAdmin(ctx, db, "revision", "a strong test password"); err != nil {
		t.Fatal(err)
	}
	server := NewServer(db, false)
	server.now = func() time.Time { return time.Date(2026, 12, 13, 0, 1, 0, 0, time.UTC) }
	var cookie *http.Cookie
	call := func(method, path string, body any) *httptest.ResponseRecorder {
		t.Helper()
		raw, _ := json.Marshal(body)
		r := httptest.NewRequest(method, path, bytes.NewReader(raw))
		if method == "POST" {
			r.Header.Set("Content-Type", "application/json")
		}
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		server.ServeHTTP(w, r)
		return w
	}
	login := call("POST", "/api/auth/login", map[string]string{"username": "revision@example.test", "password": "a strong test password"})
	if login.Code != 400 {
		t.Fatalf("email accepted: %s", login.Body)
	}
	login = call("POST", "/api/auth/login", map[string]string{"username": " REVISION ", "password": "a strong test password"})
	if login.Code != 200 {
		t.Fatal(login.Body)
	}
	cookie = login.Result().Cookies()[0]
	// Staff creation through the public API, QR identity is retained on edits.
	staff := call("POST", "/api/hadir", map[string]any{"action": "person", "name": "Staf RS", "number": "S001", "group": "Administrasi RS", "role": "guru", "employee_category": "staf"})
	if staff.Code != 200 {
		t.Fatal(staff.Body)
	}
	var staffID, staffToken string
	if err = db.QueryRow(`SELECT id,token FROM people WHERE number='S001' AND employee_category='staf'`).Scan(&staffID, &staffToken); err != nil {
		t.Fatal(err)
	}
	cfg := defaults
	cfg.Weekly = legacySchedule(cfg)
	cfg.Weekly[6].Student.Active = false
	cfg.Weekly[6].Staff.Arrival = "08:00"
	body := map[string]any{}
	raw, _ := json.Marshal(cfg)
	json.Unmarshal(raw, &body)
	body["action"] = "settings"
	saved := call("POST", "/api/hadir", body)
	if saved.Code != 200 {
		t.Fatal(saved.Body)
	}
	// Sunday closed for students, staff use their own arrival threshold.
	exec(`INSERT INTO people(id,token,name,number,role,group_name,class_parallel) VALUES
 ('a','token-a','=Alya','0001','murid','9','1'),('b','token-b','Bima','0002','murid','9','3'),('c','token-c','Citra','0003','murid','8','1')`)
	scan := call("POST", "/api/hadir", map[string]string{"action": "scan", "mode": "masuk", "token": "token-a"})
	if scan.Code != 400 {
		t.Fatalf("Sunday student scan: %d %s", scan.Code, scan.Body)
	}
	scan = call("POST", "/api/hadir", map[string]string{"action": "scan", "mode": "masuk", "token": staffToken})
	if scan.Code != 200 {
		t.Fatal(scan.Body)
	}
	var late int
	if err = db.QueryRow(`SELECT late_minutes FROM attendance WHERE person_id=$1`, staffID).Scan(&late); err != nil || late != 0 {
		t.Fatalf("staff schedule %d %v", late, err)
	}
	// Before the schedule's effective date legacy attendance rules apply.
	cfg, err = server.settingsAt(ctx, cfg, "2026-12-12")
	if err != nil || !hoursFor(cfg, "2026-12-12", "murid").Active {
		t.Fatal("historical schedule changed", err)
	}
	exec(`INSERT INTO attendance(id,person_id,day,arrived,status) VALUES('old-a','a','2026-12-12','2026-12-12T00:00:00Z','Tepat waktu')`)
	endpoint := "/api/reports/class?class=9&parallel=1&from=2026-12-12&to=2026-12-13"
	response := call("GET", endpoint, nil)
	var report classReport
	if err = json.Unmarshal(response.Body.Bytes(), &report); err != nil || response.Code != 200 {
		t.Fatal(response.Body, err)
	}
	if len(report.Rows) != 1 || report.Rows[0].Person.Number != "0001" || strings.Join(report.Rows[0].Statuses, ",") != "Tepat waktu,Libur" || report.Rows[0].Totals["Tepat waktu"] != 1 {
		t.Fatalf("class isolation and totals: %#v", report)
	}
	workbook := call("GET", endpoint+"&format=xlsx", nil)
	if workbook.Code != 200 {
		t.Fatal(workbook.Body)
	}
	book, err := excelize.OpenReader(workbook.Body)
	if err != nil {
		t.Fatal(err)
	}
	defer book.Close()
	for cell, want := range map[string]string{"A2": "=Alya", "B2": "0001", "E2": "Tepat waktu", "F2": "Libur", "G2": "1"} {
		got, err := book.GetCellValue("Rekap Kelas", cell)
		if err != nil || got != want {
			t.Fatalf("cell %s=%q want %q (%v)", cell, got, want, err)
		}
	}
	if formula, _ := book.GetCellFormula("Rekap Kelas", "A2"); formula != "" {
		t.Fatal("name became a formula")
	}
	if w := call("GET", "/api/reports/class?class=9&from=2025-01-01&to=2026-12-13", nil); w.Code != 400 {
		t.Fatal("unbounded report accepted")
	}
	// Gate role has no report or account listing access.
	exec(`UPDATE users SET role='petugas' WHERE username='revision'`)
	for _, path := range []string{endpoint, endpoint + "&format=xlsx", "/api/users"} {
		if w := call("GET", path, nil); w.Code != 403 {
			t.Fatalf("gate access: %s %d", path, w.Code)
		}
	}
}
