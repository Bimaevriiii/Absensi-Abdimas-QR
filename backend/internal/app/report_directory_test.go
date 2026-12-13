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
	"sync"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

func TestReportPaginationAndEmployeeDirectory(t *testing.T) {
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
	ctx := context.Background()
	if err = Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`TRUNCATE attendance,sessions,users,people,settings CASCADE`); err != nil {
		t.Fatal(err)
	}
	if err = CreateAdmin(ctx, db, "qa", "test report password"); err != nil {
		t.Fatal(err)
	}
	server := NewServer(db, false)
	server.now = func() time.Time { return time.Date(2026, 12, 13, 1, 0, 0, 0, time.UTC) }
	var cookie *http.Cookie
	call := func(method, path string, body []byte) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, bytes.NewReader(body))
		if method == "POST" {
			r.Header.Set("Content-Type", "application/json")
			if strings.Contains(path, "/import?") {
				r.Header.Set("Content-Type", xlsxMediaType)
			}
		}
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		server.ServeHTTP(w, r)
		return w
	}
	send := func(path string, body any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(body)
		return call("POST", path, raw)
	}
	for _, path := range []string{"/api/employees/import/template", "/api/employees/export", "/api/students/export", "/api/reports/class"} {
		if w := call("GET", path, nil); w.Code != 401 {
			t.Fatal("guest", path, w.Code)
		}
	}
	login := send("/api/auth/login", map[string]string{"username": "qa", "password": "test report password"})
	if login.Code != 200 {
		t.Fatal(login.Body)
	}
	cookie = login.Result().Cookies()[0]
	for i := 1; i <= 21; i++ {
		if err = insertPerson(ctx, db, fmt.Sprintf("Murid %02d", i), fmt.Sprintf("000%02d", i), "murid", "9", studentProfile{NISN: fmt.Sprintf("000000%04d", i), ClassParallel: "3"}); err != nil {
			t.Fatal(err)
		}
		if err = insertPerson(ctx, db, fmt.Sprintf("Guru %02d", i), fmt.Sprintf("000G%02d", i), "guru", "Pengajar", studentProfile{}, "guru"); err != nil {
			t.Fatal(err)
		}
	}
	if err = insertPerson(ctx, db, "=Staf Contoh", "000S01", "guru", "Administrasi RS", studentProfile{}, "staf"); err != nil {
		t.Fatal(err)
	}
	// Staff holidays follow their own category and preserve previously recorded attendance.
	cfg := defaults
	cfg.Weekly = legacySchedule(cfg)
	cfg.Weekly[6].Staff.Active = false
	body := map[string]any{}
	raw, _ := json.Marshal(cfg)
	json.Unmarshal(raw, &body)
	body["action"] = "settings"
	if w := send("/api/hadir", body); w.Code != 200 {
		t.Fatal(w.Body)
	}
	reportPath := "/api/reports/class?class=9&parallel=3&from=2026-12-13&to=2026-12-13"
	read := func(path string) classReport {
		w := call("GET", path, nil)
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body)
		}
		var result classReport
		if err = json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	t.Run("participant pages and compatibility", func(t *testing.T) {
		a, b := read(reportPath+"&page=1"), read(reportPath+"&page=2")
		if a.Total != 21 || len(a.Rows) != 20 || len(b.Rows) != 1 || a.Rows[19].Person.ID == b.Rows[0].Person.ID {
			t.Fatalf("pages %+v %+v", a, b)
		}
		if len(read(reportPath).Rows) != 21 || len(read(strings.Replace(reportPath, "class=9", "class=8", 1)+"&page=1").Rows) != 0 {
			t.Fatal("legacy or empty report")
		}
		if read(reportPath+"&page=99").Page != 2 {
			t.Fatal("page not clamped")
		}
		for _, suffix := range []string{"&page=0", "&kind=all", "&format=pdf"} {
			if w := call("GET", reportPath+suffix, nil); w.Code != 400 {
				t.Fatal(suffix, w.Code)
			}
		}
		if _, err = db.Exec(`UPDATE people SET group_name='20' WHERE number='00021'`); err != nil {
			t.Fatal(err)
		}
		exact := read(reportPath + "&page=1")
		if exact.Total != 20 || len(exact.Rows) != 20 {
			t.Fatal("20-row boundary")
		}
		db.Exec(`UPDATE people SET group_name='9' WHERE number='00021'`)
	})
	employeePath := "/api/reports/class?kind=guru&from=2026-12-13&to=2026-12-13"
	t.Run("employee categories departments schedules", func(t *testing.T) {
		all := read(employeePath + "&page=1")
		if all.Total != 22 || len(all.Rows) != 20 {
			t.Fatal("employee page")
		}
		staff := read(employeePath + "&employee_category=staf&group=Administrasi+RS")
		if staff.Total != 1 || staff.Rows[0].Statuses[0] != "Libur" {
			t.Fatalf("staff report %+v", staff)
		}
		if read(employeePath+"&employee_category=guru").Total != 21 || read(employeePath+"&group=Missing").Total != 0 {
			t.Fatal("employee filter")
		}
	})
	t.Run("exports include all pages and text identifiers", func(t *testing.T) {
		w := call("GET", reportPath+"&page=2&format=xlsx", nil)
		book, err := excelize.OpenReader(w.Body)
		if err != nil {
			t.Fatal(w.Code, err)
		}
		defer book.Close()
		rows, err := book.GetRows("Rekap Kelas")
		if err != nil || len(rows) != 22 {
			t.Fatal("export rows", len(rows), err)
		}
		value, _ := book.GetCellValue("Rekap Kelas", "B2")
		if value != "00001" {
			t.Fatal("leading zero", value)
		}
		csvBody := call("GET", reportPath+"&page=2&format=csv", nil)
		records, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(csvBody.Body.String(), "\ufeff"))).ReadAll()
		if err != nil || len(records) != 22 {
			t.Fatal("csv", len(records), err)
		}
		if records[1][9] != "0" || records[1][2] != "'00001" {
			t.Fatal("CSV numeric totals or text identity", records[1])
		}
		master := call("GET", "/api/students/export?group=9&parallel=3", nil)
		students, issues, err := readStudentWorkbook(master.Body)
		if err != nil || len(issues) > 0 || len(students) != 21 {
			t.Fatal("student export roundtrip", len(students), issues, err)
		}
		master = call("GET", "/api/employees/export?employee_category=staf", nil)
		employees, issues, err := readEmployeeWorkbook(master.Body.Bytes())
		if err != nil || len(issues) > 0 || len(employees) != 1 || employees[0].number != "000S01" || employees[0].name != "=Staf Contoh" {
			t.Fatal("employee export roundtrip", employees, issues, err)
		}
	})
	workbook := func(rows ...[]string) []byte {
		book := excelize.NewFile()
		defer book.Close()
		book.SetSheetName("Sheet1", "Guru & Staf")
		if err := writeStringSheet(book, "Guru & Staf", employeeColumns, rows); err != nil {
			t.Fatal(err)
		}
		buf, err := book.WriteToBuffer()
		if err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	t.Run("employee preview retry atomic validation", func(t *testing.T) {
		data := workbook([]string{"000New01", "Guru Baru", "guru", "Pengajar"}, []string{"000New02", "Staf Baru", "staf", "RS"})
		w := call("POST", "/api/employees/import?mode=preview", data)
		var result studentImportResult
		json.Unmarshal(w.Body.Bytes(), &result)
		if w.Code != 200 || result.New != 2 || result.Added != 0 {
			t.Fatal(w.Body)
		}
		w = call("POST", "/api/employees/import?mode=commit", data)
		json.Unmarshal(w.Body.Bytes(), &result)
		if w.Code != 200 || result.Added != 2 {
			t.Fatal(w.Body)
		}
		w = call("POST", "/api/employees/import?mode=commit", data)
		json.Unmarshal(w.Body.Bytes(), &result)
		if w.Code != 200 || result.Added != 0 || len(result.Skipped) != 2 {
			t.Fatal(w.Body)
		}
		invalid := workbook([]string{"000NoCommit", "Valid", "guru", "Bagian"}, []string{"00001", "Konflik murid", "staf", "RS"}, []string{"BadCat", "Invalid", "lain", "Bagian"})
		if w = call("POST", "/api/employees/import?mode=commit", invalid); w.Code != 422 {
			t.Fatal(w.Code, w.Body)
		}
		var count int
		db.QueryRow(`SELECT count(*) FROM people WHERE number='000NoCommit'`).Scan(&count)
		if count != 0 {
			t.Fatal("partial import")
		}
		bad := workbook([]string{"DUP", "Dua", "guru", "Bagian"}, []string{"DUP", "Tiga", "guru", "Bagian"})
		_, issues, err := readEmployeeWorkbook(bad)
		if err != nil || len(issues) == 0 {
			t.Fatal("duplicate workbook")
		}
		book, _ := excelize.OpenReader(bytes.NewReader(data))
		book.SetCellInt("Guru & Staf", "A2", 123)
		buf, _ := book.WriteToBuffer()
		book.Close()
		_, issues, err = readEmployeeWorkbook(buf.Bytes())
		if err != nil || len(issues) == 0 {
			t.Fatal("numeric NIP")
		}
		book, _ = excelize.OpenReader(bytes.NewReader(data))
		book.SetCellFormula("Guru & Staf", "B2", "1+1")
		buf, _ = book.WriteToBuffer()
		book.Close()
		_, issues, err = readEmployeeWorkbook(buf.Bytes())
		if err != nil || len(issues) == 0 {
			t.Fatal("formula cell")
		}
	})
	t.Run("concurrent repeated employee import", func(t *testing.T) {
		data := workbook([]string{"CONCURRENT", "Concurrent", "staf", "RS"})
		var wg sync.WaitGroup
		responses := make(chan *httptest.ResponseRecorder, 2)
		for i := 0; i < 2; i++ {
			wg.Add(1)
			go func() { defer wg.Done(); responses <- call("POST", "/api/employees/import?mode=commit", data) }()
		}
		wg.Wait()
		close(responses)
		added, skipped := 0, 0
		for w := range responses {
			var result studentImportResult
			json.Unmarshal(w.Body.Bytes(), &result)
			if w.Code != 200 {
				t.Fatal(w.Code, w.Body)
			}
			added += result.Added
			skipped += len(result.Skipped)
		}
		if added != 1 || skipped != 1 {
			t.Fatal("concurrent identity", added, skipped)
		}
	})
	t.Run("admin and gate permissions", func(t *testing.T) {
		for _, role := range []string{"operator", "petugas"} {
			w := send("/api/users", map[string]string{"action": "create", "name": "QA Role", "username": "qa-" + role, "role": role, "password": "test report password"})
			if w.Code != http.StatusCreated {
				t.Fatal(w.Body)
			}
			adminCookie := cookie
			cookie = nil
			w = send("/api/auth/login", map[string]string{"username": "qa-" + role, "password": "test report password"})
			if w.Code != 200 {
				t.Fatal(w.Body)
			}
			cookie = w.Result().Cookies()[0]
			expected := 200
			if role == "petugas" {
				expected = 403
			}
			for _, path := range []string{reportPath, "/api/employees/export", "/api/students/export", "/api/employees/import/template"} {
				if w = call("GET", path, nil); w.Code != expected {
					t.Fatal(role, path, w.Code, w.Body)
				}
			}
			if role == "petugas" {
				if w = call("POST", "/api/employees/import?mode=commit", workbook([]string{"ROLE", "Role", "guru", "Bagian"})); w.Code != 403 {
					t.Fatal(w.Code)
				}
			}
			cookie = adminCookie
		}
	})
}
