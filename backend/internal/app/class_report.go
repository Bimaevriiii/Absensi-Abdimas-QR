package app

import (
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

type classReportRow struct {
	Person   Person         `json:"person"`
	Statuses []string       `json:"statuses"`
	Totals   map[string]int `json:"totals"`
}
type classReport struct {
	Class            string           `json:"class"`
	Parallel         string           `json:"parallel"`
	Kind             string           `json:"kind"`
	EmployeeCategory string           `json:"employee_category"`
	Group            string           `json:"group"`
	From             string           `json:"from"`
	To               string           `json:"to"`
	Days             []string         `json:"days"`
	Rows             []classReportRow `json:"rows"`
	Total            int              `json:"total"`
	Page             int              `json:"page"`
	PageSize         int              `json:"page_size"`
}

var reportStatuses = []string{"Tepat waktu", "Terlambat", "Izin", "Sakit", "Alpa", "Belum absen", "Libur"}

func (s *Server) classReportGet(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireUser(w, r, "pengelola", "operator"); !ok {
		return
	}
	q := r.URL.Query()
	result := classReport{Class: q.Get("class"), Parallel: q.Get("parallel"), Kind: q.Get("kind"), EmployeeCategory: q.Get("employee_category"), Group: q.Get("group"), From: q.Get("from"), To: q.Get("to"), Days: []string{}, Rows: []classReportRow{}, Page: 1}
	if result.Kind == "" {
		result.Kind = "murid"
	}
	if result.EmployeeCategory == "" {
		result.EmployeeCategory = "all"
	}
	from, e1 := time.Parse(time.DateOnly, result.From)
	to, e2 := time.Parse(time.DateOnly, result.To)
	cfg, err := readSettings(r.Context(), s.db)
	if err != nil {
		s.fail(w, err)
		return
	}
	today, _, err := dayAndMinutes(s.now(), cfg.Timezone)
	if err != nil {
		s.fail(w, err)
		return
	}
	if e1 != nil || e2 != nil || from.After(to) || result.To > today || to.Sub(from) > 365*24*time.Hour || len(result.Class) > 60 || len(result.Parallel) > 60 || len(result.Group) > 60 || (result.Kind != "murid" && result.Kind != "guru") || (result.Kind == "murid" && result.Class == "") || (result.EmployeeCategory != "all" && result.EmployeeCategory != "guru" && result.EmployeeCategory != "staf") {
		writeJSON(w, 400, map[string]string{"error": "Pilih kategori, kelas dan periode valid sampai hari ini, maksimal 366 hari."})
		return
	}
	format := q.Get("format")
	if format != "" && format != "xlsx" && format != "csv" {
		writeJSON(w, 400, map[string]string{"error": "Format ekspor tidak dikenal."})
		return
	}
	if q.Has("page") {
		result.Page, err = strconv.Atoi(q.Get("page"))
		if err != nil || result.Page < 1 || result.Page > 1000000 {
			writeJSON(w, 400, map[string]string{"error": "Halaman tidak valid."})
			return
		}
		result.PageSize = 20
	}
	for day := from; !day.After(to); day = day.AddDate(0, 0, 1) {
		result.Days = append(result.Days, day.Format(time.DateOnly))
	}
	tx, err := s.db.BeginTx(r.Context(), &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		s.fail(w, err)
		return
	}
	defer tx.Rollback()
	filter := ` FROM people p WHERE p.role=$3
 AND ($3<>'murid' OR (p.group_name=$4 AND ($5='*' OR p.class_parallel=$5)))
 AND ($3<>'guru' OR (($6='all' OR p.employee_category=$6) AND ($7='' OR p.group_name=$7)))
 AND (p.active OR EXISTS(SELECT 1 FROM attendance a WHERE a.person_id=p.id AND a.day BETWEEN $1 AND $2))`
	args := []any{result.From, result.To, result.Kind, result.Class, result.Parallel, result.EmployeeCategory, result.Group}
	if err = tx.QueryRowContext(r.Context(), `SELECT count(*)`+filter, args...).Scan(&result.Total); err != nil {
		s.fail(w, err)
		return
	}
	limit, offset := result.Total, 0
	if result.PageSize > 0 && format == "" {
		lastPage := max(1, (result.Total+result.PageSize-1)/result.PageSize)
		result.Page = min(result.Page, lastPage)
		limit = result.PageSize
		offset = (result.Page - 1) * result.PageSize
	}
	args = append(args, limit, offset)
	rows, err := tx.QueryContext(r.Context(), `WITH selected AS (SELECT p.*`+filter+` ORDER BY p.name,p.number,p.id LIMIT $8 OFFSET $9)
 SELECT p.id,p.name,p.number,p.role,p.employee_category,p.group_name,p.class_parallel,p.active,a.day::text,a.status,a.arrived,a.departed,a.note,a.source,a.late_minutes
 FROM selected p LEFT JOIN attendance a ON a.person_id=p.id AND a.day BETWEEN $1 AND $2 ORDER BY p.name,p.number,p.id,a.day`, args...)
	if err != nil {
		s.fail(w, err)
		return
	}
	indices := map[string]int{}
	records := map[string]map[string]Attendance{}
	for rows.Next() {
		var p Person
		var active bool
		var day, status, note, source sql.NullString
		var arrived, departed sql.NullTime
		var late sql.NullInt64
		if err = rows.Scan(&p.ID, &p.Name, &p.Number, &p.Role, &p.EmployeeCategory, &p.GroupName, &p.ClassParallel, &active, &day, &status, &arrived, &departed, &note, &source, &late); err != nil {
			break
		}
		if _, found := indices[p.ID]; !found {
			p.Active = boolInt(active)
			indices[p.ID] = len(result.Rows)
			result.Rows = append(result.Rows, classReportRow{Person: p, Statuses: []string{}, Totals: map[string]int{}})
			records[p.ID] = map[string]Attendance{}
		}
		if day.Valid {
			a := Attendance{Day: day.String, Status: status.String, Note: note.String, Source: source.String, LateMinutes: int(late.Int64)}
			if arrived.Valid {
				a.Arrived = &arrived.Time
			}
			if departed.Valid {
				a.Departed = &departed.Time
			}
			records[p.ID][day.String] = a
		}
	}
	if err == nil {
		err = rows.Err()
	}
	rows.Close()
	if err != nil {
		s.fail(w, err)
		return
	}
	history, err := tx.QueryContext(r.Context(), `SELECT effective_from::text,schedule FROM weekly_schedules WHERE settings_id='main' AND effective_from<=$1 ORDER BY effective_from`, result.To)
	if err != nil {
		s.fail(w, err)
		return
	}
	type version struct {
		day  string
		week []ScheduleDay
	}
	versions := []version{}
	for history.Next() {
		var v version
		var raw []byte
		if err = history.Scan(&v.day, &raw); err != nil {
			break
		}
		if err = json.Unmarshal(raw, &v.week); err != nil {
			break
		}
		versions = append(versions, v)
	}
	if err == nil {
		err = history.Err()
	}
	history.Close()
	if err != nil {
		s.fail(w, err)
		return
	}
	daily := cfg
	daily.Weekly = legacySchedule(cfg)
	next := 0
	for _, day := range result.Days {
		for next < len(versions) && versions[next].day <= day {
			daily.Weekly = versions[next].week
			next++
		}
		for i := range result.Rows {
			row := &result.Rows[i]
			category := row.Person.Role
			if category == "guru" {
				category = row.Person.EmployeeCategory
			}
			status := records[row.Person.ID][day].Status
			if status == "" {
				status = "Belum absen"
				if !hoursFor(daily, day, category).Active {
					status = "Libur"
				}
			}
			row.Statuses = append(row.Statuses, status)
			row.Totals[status]++
		}
	}
	if err = tx.Commit(); err != nil {
		s.fail(w, err)
		return
	}
	if format == "csv" {
		writeReportCSV(w, result, records, cfg.Timezone)
		return
	}
	if format == "xlsx" {
		if err = writeReportWorkbook(w, result); err != nil {
			s.fail(w, err)
		}
		return
	}
	writeJSON(w, 200, result)
}

func writeReportWorkbook(w http.ResponseWriter, result classReport) error {
	book := excelize.NewFile()
	defer book.Close()
	sheet := "Rekap Kelas"
	headers := []string{"Nama siswa", "NIS Lokal", "Kelas", "Kelas Paralel"}
	if result.Kind == "guru" {
		sheet = "Rekap Pegawai"
		headers = []string{"Nama", "NIP", "Bagian", "Kategori"}
	}
	if err := book.SetSheetName("Sheet1", sheet); err != nil {
		return err
	}
	headers = append(headers, result.Days...)
	headers = append(headers, reportStatuses...)
	if err := book.SetSheetRow(sheet, "A1", &headers); err != nil {
		return err
	}
	for i, row := range result.Rows {
		last := row.Person.ClassParallel
		if result.Kind == "guru" {
			last = row.Person.EmployeeCategory
		}
		values := []string{row.Person.Name, row.Person.Number, row.Person.GroupName, last}
		values = append(values, row.Statuses...)
		for j, value := range values {
			cell, _ := excelize.CoordinatesToCellName(j+1, i+2)
			if err := book.SetCellStr(sheet, cell, value); err != nil {
				return err
			}
		}
		for j, status := range reportStatuses {
			cell, _ := excelize.CoordinatesToCellName(len(values)+j+1, i+2)
			if err := book.SetCellInt(sheet, cell, int64(row.Totals[status])); err != nil {
				return err
			}
		}
	}
	book.SetColWidth(sheet, "A", "A", 28)
	book.SetColWidth(sheet, "B", "D", 18)
	last, _ := excelize.ColumnNumberToName(len(headers))
	book.SetColWidth(sheet, "E", last, 16)
	book.SetPanes(sheet, &excelize.Panes{Freeze: true, XSplit: 4, YSplit: 1, TopLeftCell: "E2", ActivePane: "bottomRight"})
	buf, err := book.WriteToBuffer()
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", xlsxMediaType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="rekap-%s-%s.xlsx"`, result.From, result.To))
	_, err = w.Write(buf.Bytes())
	return err
}

func csvText(value string) string {
	if value == "" {
		return value
	}
	trimmed := strings.TrimLeft(value, " ")
	if trimmed != "" && strings.ContainsAny(trimmed[:1], "=+@-\t\r\n") {
		return "'" + value
	}
	return value
}

func writeReportCSV(w http.ResponseWriter, result classReport, records map[string]map[string]Attendance, timezone string) {
	location, _ := time.LoadLocation(timezone)
	clock := func(t *time.Time) string {
		if t == nil {
			return ""
		}
		return t.In(location).Format("15:04")
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="detail-absensi-%s-%s.csv"`, result.From, result.To))
	w.Write([]byte{0xef, 0xbb, 0xbf})
	writer := csv.NewWriter(w)
	defer writer.Flush()
	writer.Write([]string{"Tanggal", "Nama", "Nomor induk", "Jenis", "Kelas / bagian", "Kelas Paralel", "Masuk", "Pulang", "Status", "Terlambat (menit)", "Keterangan", "Sumber"})
	for _, row := range result.Rows {
		for i, day := range result.Days {
			a := records[row.Person.ID][day]
			kind := "Murid"
			if row.Person.Role == "guru" {
				kind = "Guru"
				if row.Person.EmployeeCategory == "staf" {
					kind = "Staf"
				}
			}
			values := []string{day, row.Person.Name, row.Person.Number, kind, row.Person.GroupName, row.Person.ClassParallel, clock(a.Arrived), clock(a.Departed), row.Statuses[i], strconv.Itoa(a.LateMinutes), a.Note, map[string]string{"scan": "Pindai", "manual": "Manual", "correction": "Koreksi"}[a.Source]}
			for j, value := range values {
				values[j] = csvText(value)
			}
			if strings.HasPrefix(row.Person.Number, "0") {
				values[2] = "'" + row.Person.Number
			}
			writer.Write(values)
		}
	}
}
