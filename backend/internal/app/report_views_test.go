package app

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

func TestDailyPersonMonthlyReports(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to disposable hadir_stage1_test")
	}
	parsed, err := url.Parse(dsn)
	if err != nil || parsed.Path != "/hadir_stage1_test" {
		t.Fatal("disposable test database required")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`TRUNCATE attendance,sessions,users,people,settings CASCADE`)
	if err = CreateAdmin(context.Background(), db, "report-qa", "test report password"); err != nil {
		t.Fatal(err)
	}
	server := NewServer(db, false)
	server.now = func() time.Time { return time.Date(2026, 12, 14, 1, 0, 0, 0, time.UTC) }
	var cookie *http.Cookie
	call := func(method, path string, body any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(body)
		r := httptest.NewRequest(method, path, bytes.NewReader(raw))
		r.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		server.ServeHTTP(w, r)
		return w
	}
	login := call("POST", "/api/auth/login", map[string]string{"username": "report-qa", "password": "test report password"})
	if login.Code != 200 {
		t.Fatal(login.Body)
	}
	cookie = login.Result().Cookies()[0]
	for i := 1; i <= 21; i++ {
		exec(`INSERT INTO people(id,token,name,number,role,group_name,class_parallel) VALUES($1,$2,$3,$4,'murid','9','A')`, fmt.Sprint(i), fmt.Sprint("token-", i), "Nama Sama", fmt.Sprintf("000%02d", i))
	}
	exec(`INSERT INTO people(id,token,name,number,role,group_name,employee_category) VALUES('teacher','t','Guru','000G','guru','RS','guru'),('staff','s','Staf','000S','guru','RS','staf')`)
	cfg := defaults
	cfg.Weekly = legacySchedule(cfg)
	cfg.Weekly[6].Student.Active = false
	cfg.Weekly[6].Teacher.Active = false
	raw, _ := json.Marshal(cfg)
	var body map[string]any
	json.Unmarshal(raw, &body)
	body["action"] = "settings"
	if w := call("POST", "/api/hadir", body); w.Code != 200 {
		t.Fatal(w.Body)
	}
	raw, _ = json.Marshal(cfg.Weekly)
	exec(`INSERT INTO weekly_schedules(settings_id,effective_from,schedule) VALUES('main','2026-12-01',$1)`, raw)
	exec(`INSERT INTO attendance(id,person_id,day,arrived,departed,status,late_minutes,note) VALUES
 ('late','1','2026-12-14','2026-12-14T00:08:00Z','2026-12-14T06:04:00Z','Terlambat',8,'Terlambat delapan menit'),
 ('open','2','2026-12-14','2026-12-14T00:00:00Z',NULL,'Tepat waktu',0,''),
 ('sick','3','2026-12-14',NULL,NULL,'Sakit',0,'Surat sakit'),('absent','4','2026-12-14',NULL,NULL,'Alpa',0,''),('excused','5','2026-12-14',NULL,NULL,'Izin',0,'')`)
	read := func(path string) classReport {
		t.Helper()
		w := call("GET", path, nil)
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body)
		}
		var report classReport
		if err := json.Unmarshal(w.Body.Bytes(), &report); err != nil {
			t.Fatal(err)
		}
		return report
	}
	base := "/api/reports/class?kind=murid&class=9&parallel=A"
	daily := base + "&mode=daily&from=2026-12-14&to=2026-12-14"
	t.Run("daily times and participant pages", func(t *testing.T) {
		report := read(daily + "&page=1")
		if report.Total != 21 || len(report.Rows) != 20 {
			t.Fatal("daily page")
		}
		entry := report.Rows[0].Entries[0]
		if entry.ID != "late" || entry.LateMinutes != 8 || entry.Arrived.Format(time.RFC3339) != "2026-12-14T00:08:00Z" || entry.Departed.Format(time.RFC3339) != "2026-12-14T06:04:00Z" {
			t.Fatal(entry)
		}
		if report.Rows[1].Entries[0].Departed != nil || report.Rows[1].Entries[0].Arrived == nil {
			t.Fatal("open attendance")
		}
		if report.Rows[5].Entries[0].Status != "Belum absen" {
			t.Fatal("unrecorded became absent")
		}
		if len(read(daily+"&page=2").Rows) != 1 {
			t.Fatal("second page")
		}
		if empty := read(strings.Replace(daily, "class=9", "class=missing", 1) + "&page=1"); empty.Total != 0 || len(empty.Rows) != 0 {
			t.Fatal("empty daily report")
		}
		exec(`UPDATE people SET group_name='8' WHERE id='21'`)
		if exact := read(daily + "&page=1"); exact.Total != 20 || len(exact.Rows) != 20 {
			t.Fatal("20 participant boundary")
		}
		exec(`UPDATE people SET group_name='9' WHERE id='21'`)

	})
	person := "/api/reports/class?mode=person&person_id=1&from=2026-11-24&to=2026-12-14"
	t.Run("individual date pages preserve full totals and identity", func(t *testing.T) {
		report := read(person + "&page=1")
		if report.Total != 21 || len(report.Rows) != 1 || len(report.Rows[0].Entries) != 20 || report.Rows[0].Person.ID != "1" {
			t.Fatal(report)
		}
		if report.Rows[0].Totals["Hadir"] != 1 || report.Rows[0].Totals["Terlambat"] != 1 || report.Rows[0].Totals["Alpa"] != 0 {
			t.Fatal(report.Rows[0].Totals)
		}
		if report.Rows[0].Entries[0].Day != "2026-12-14" || read(person + "&page=2").Rows[0].Entries[0].Day != "2026-11-24" {
			t.Fatal("date pagination")
		}
		if exact := read(strings.Replace(person, "2026-11-24", "2026-11-25", 1) + "&page=1"); exact.Total != 20 || len(exact.Rows[0].Entries) != 20 {
			t.Fatal("20 day boundary")
		}
		staff := read("/api/reports/class?mode=person&kind=guru&person_id=staff&from=2026-12-13&to=2026-12-14")
		if staff.Rows[0].Person.ID != "staff" || staff.Rows[0].Entries[1].Status != "Belum absen" {
			t.Fatal("individual staff")
		}
		other := read(strings.Replace(person, "person_id=1&", "person_id=2&", 1))
		if other.Rows[0].Entries[0].ID != "open" || other.Rows[0].Totals["Terlambat"] != 0 {
			t.Fatal("same-name isolation")
		}
	})
	monthly := base + "&mode=monthly&month=2026-12"
	t.Run("monthly totals exclude future and apply category holidays", func(t *testing.T) {
		report := read(monthly)
		if len(report.Days) != 14 || report.To != "2026-12-14" || report.Rows[0].Totals["Hadir"] != 1 || report.Rows[0].Totals["Terlambat"] != 1 || report.Rows[0].Totals["Libur"] != 2 || report.Rows[0].Totals["Belum absen"] != 11 {
			t.Fatal(report.Rows[0].Totals, report.Days)
		}
		if report.Rows[2].Totals["Sakit"] != 1 || report.Rows[3].Totals["Alpa"] != 1 || report.Rows[4].Totals["Izin"] != 1 {
			t.Fatal("absence categories")
		}
		staff := read("/api/reports/class?kind=guru&mode=monthly&month=2026-12&employee_category=staf&group=RS")
		teacher := read("/api/reports/class?kind=guru&mode=monthly&month=2026-12&employee_category=guru&group=RS")
		if staff.Total != 1 || staff.Rows[0].Totals["Libur"] != 0 || teacher.Rows[0].Totals["Libur"] != 2 {
			t.Fatal("staff schedule")
		}
		leap := read(base + "&mode=monthly&month=2024-02")
		if len(leap.Days) != 29 || leap.Days[28] != "2024-02-29" {
			t.Fatal("leap month")
		}
	})
	t.Run("xlsx and csv match modes across pages", func(t *testing.T) {
		for _, spec := range []struct {
			path, sheet string
			rows        int
		}{{daily, "Rekap Harian", 21}, {person, "Rekap Per Orang", 21}, {monthly, "Rekap Bulanan", 21}} {
			w := call("GET", spec.path+"&page=2&format=xlsx", nil)
			book, err := excelize.OpenReader(w.Body)
			if err != nil {
				t.Fatal(err)
			}
			rows, err := book.GetRows(spec.sheet)
			if err != nil || len(rows) != spec.rows+1 {
				t.Fatal(spec.sheet, len(rows), err)
			}
			if spec.sheet == "Rekap Bulanan" {
				if rows[1][4] != "1" || rows[1][5] != "1" {
					t.Fatal(rows[1])
				}
			} else if rows[1][6] != "07:08" || rows[1][7] != "13:04" || rows[1][2] != "00001" {
				t.Fatal(rows[1])
			}
			book.Close()
			csvBody := call("GET", spec.path+"&page=2&format=csv", nil)
			csvRows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(csvBody.Body.String(), "\ufeff"))).ReadAll()
			if err != nil {
				t.Fatal(err)
			}
			expected := 22
			if spec.sheet == "Rekap Bulanan" {
				expected = 21*14 + 1
			}
			if len(csvRows) != expected {
				t.Fatal("csv rows", len(csvRows), expected)
			}
		}
	})
	t.Run("correction refreshes all three views", func(t *testing.T) {
		w := call("POST", "/api/hadir", map[string]string{"action": "correct", "id": "late", "status": "Sakit", "note": "Koreksi uji", "reason": "Verifikasi surat sakit peserta"})
		if w.Code != 200 {
			t.Fatal(w.Body)
		}
		if read(daily).Rows[0].Entries[0].Status != "Sakit" || read(person).Rows[0].Entries[0].Status != "Sakit" || read(monthly).Rows[0].Totals["Hadir"] != 0 || read(monthly).Rows[0].Totals["Sakit"] != 1 {
			t.Fatal("stale correction")
		}
	})
	t.Run("validation access and legacy response", func(t *testing.T) {
		for _, path := range []string{base + "&mode=daily&from=2026-12-13&to=2026-12-14", base + "&mode=monthly&month=2027-01", base + "&mode=person", base + "&mode=other", strings.Replace(person, "2026-11-24", "2024-01-01", 1)} {
			if w := call("GET", path, nil); w.Code != 400 {
				t.Fatal(path, w.Code)
			}
		}
		if w := call("GET", strings.Replace(person, "person_id=1&", "person_id=missing&", 1), nil); w.Code != 404 {
			t.Fatal(w.Code)
		}
		legacy := read(base + "&from=2026-12-14&to=2026-12-14")
		if len(legacy.Rows[0].Statuses) != 1 || len(legacy.Rows[0].Entries) != 0 {
			t.Fatal("legacy shape")
		}
		cookie = nil
		for _, path := range []string{daily, person, monthly} {
			if w := call("GET", path, nil); w.Code != 401 {
				t.Fatal("guest report", w.Code)
			}
		}
	})
}
