package app

import (
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

type classReportRow struct {
	Person   Person         `json:"person"`
	Statuses []string       `json:"statuses"`
	Totals   map[string]int `json:"totals"`
	Entries  []Attendance   `json:"entries,omitempty"`
}
type classReport struct {
	Mode             string           `json:"mode,omitempty"`
	Month            string           `json:"month,omitempty"`
	Timezone         string           `json:"timezone"`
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
	mode := q.Get("mode")
	personID := q.Get("person_id")
	if mode != "person" {
		personID = ""
	}
	if mode != "" && mode != "daily" && mode != "person" && mode != "monthly" {
		writeJSON(w, 400, map[string]string{"error": "Jenis rekap tidak valid."})
		return
	}
	if mode == "person" && (personID == "" || len(personID) > 64) {
		writeJSON(w, 400, map[string]string{"error": "Pilih peserta untuk rekap per orang."})
		return
	}
	result := classReport{Class: q.Get("class"), Parallel: q.Get("parallel"), Kind: q.Get("kind"), EmployeeCategory: q.Get("employee_category"), Group: q.Get("group"), From: q.Get("from"), To: q.Get("to"), Days: []string{}, Rows: []classReportRow{}, Page: 1}
	if result.Kind == "" {
		result.Kind = "murid"
	}
	if result.EmployeeCategory == "" {
		result.EmployeeCategory = "all"
	}
	result.Mode = mode
	result.Month = q.Get("month")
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
	result.Timezone = cfg.Timezone
	if mode == "monthly" {
		month, monthErr := time.Parse("2006-01", result.Month)
		if monthErr != nil || result.Month > today[:7] || month.Year() < 1 {
			writeJSON(w, 400, map[string]string{"error": "Pilih bulan sampai bulan berjalan."})
			return
		}
		result.From = month.Format(time.DateOnly)
		result.To = min(month.AddDate(0, 1, -1).Format(time.DateOnly), today)
	}
	from, e1 := time.Parse(time.DateOnly, result.From)
	to, e2 := time.Parse(time.DateOnly, result.To)
	if mode == "daily" && result.From != result.To {
		writeJSON(w, 400, map[string]string{"error": "Rekap harian menggunakan satu tanggal."})
		return
	}
	if e1 != nil || e2 != nil || from.After(to) || result.To > today || to.Sub(from) > 365*24*time.Hour || len(result.Class) > 60 || len(result.Parallel) > 60 || len(result.Group) > 60 || (result.Kind != "murid" && result.Kind != "guru") || (result.Kind == "murid" && result.Class == "" && mode != "person") || (result.EmployeeCategory != "all" && result.EmployeeCategory != "guru" && result.EmployeeCategory != "staf") {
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
 AND ($8<>'' OR $3<>'murid' OR (p.group_name=$4 AND ($5='*' OR p.class_parallel=$5)))
 AND ($8<>'' OR $3<>'guru' OR (($6='all' OR p.employee_category=$6) AND ($7='' OR p.group_name=$7)))
 AND ($8='' OR p.id=$8)
 AND ($8<>'' OR p.active OR EXISTS(SELECT 1 FROM attendance a WHERE a.person_id=p.id AND a.day BETWEEN $1 AND $2))`
	args := []any{result.From, result.To, result.Kind, result.Class, result.Parallel, result.EmployeeCategory, result.Group, personID}
	if err = tx.QueryRowContext(r.Context(), `SELECT count(*)`+filter, args...).Scan(&result.Total); err != nil {
		s.fail(w, err)
		return
	}
	if mode == "person" && result.Total == 0 {
		writeJSON(w, 404, map[string]string{"error": "Peserta tidak ditemukan."})
		return
	}
	limit, offset := result.Total, 0
	if result.PageSize > 0 && format == "" && mode != "person" {
		lastPage := max(1, (result.Total+result.PageSize-1)/result.PageSize)
		result.Page = min(result.Page, lastPage)
		limit = result.PageSize
		offset = (result.Page - 1) * result.PageSize
	}
	args = append(args, limit, offset)
	rows, err := tx.QueryContext(r.Context(), `WITH selected AS (SELECT p.*`+filter+` ORDER BY p.name,p.number,p.id LIMIT $9 OFFSET $10)
 SELECT p.id,p.name,p.number,p.role,p.employee_category,p.group_name,p.class_parallel,p.active,a.day::text,a.status,a.arrived,a.departed,a.note,a.source,a.late_minutes,a.id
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
		var day, status, note, source, attendanceID sql.NullString
		var arrived, departed sql.NullTime
		var late sql.NullInt64
		if err = rows.Scan(&p.ID, &p.Name, &p.Number, &p.Role, &p.EmployeeCategory, &p.GroupName, &p.ClassParallel, &active, &day, &status, &arrived, &departed, &note, &source, &late, &attendanceID); err != nil {
			break
		}
		if _, found := indices[p.ID]; !found {
			p.Active = boolInt(active)
			indices[p.ID] = len(result.Rows)
			result.Rows = append(result.Rows, classReportRow{Person: p, Statuses: []string{}, Totals: map[string]int{}})
			records[p.ID] = map[string]Attendance{}
		}
		if day.Valid {
			a := Attendance{ID: attendanceID.String, PersonID: p.ID, Day: day.String, Status: status.String, Note: note.String, Source: source.String, LateMinutes: int(late.Int64)}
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
			if mode == "daily" || mode == "person" {
				entry := records[row.Person.ID][day]
				entry.PersonID = row.Person.ID
				entry.Day = day
				entry.Status = status
				row.Entries = append(row.Entries, entry)
			}
			row.Statuses = append(row.Statuses, status)
			row.Totals[status]++
		}
	}
	for i := range result.Rows {
		if mode != "" {
			result.Rows[i].Totals["Hadir"] = result.Rows[i].Totals["Tepat waktu"] + result.Rows[i].Totals["Terlambat"]
		}
	}
	if mode == "person" {
		result.Total = len(result.Days)
		// Person history uses newest school dates first and paginates dates, not identities.
		slices.Reverse(result.Days)
		for i := range result.Rows {
			slices.Reverse(result.Rows[i].Entries)
			slices.Reverse(result.Rows[i].Statuses)
		}
		if result.PageSize > 0 && format == "" {
			result.Page = min(result.Page, max(1, (result.Total+result.PageSize-1)/result.PageSize))
			start := (result.Page - 1) * result.PageSize
			end := min(start+result.PageSize, result.Total)
			result.Days = result.Days[start:end]
			for i := range result.Rows {
				result.Rows[i].Entries = result.Rows[i].Entries[start:end]
				result.Rows[i].Statuses = result.Rows[i].Statuses[start:end]
			}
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
		if mode == "daily" || mode == "person" {
			err = writeDetailedWorkbook(w, result, records, cfg.Timezone)
		} else if mode == "monthly" {
			err = writeMonthlyWorkbook(w, result)
		} else {
			err = writeReportWorkbook(w, result)
		}
		if err != nil {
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
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="detail-absensi-%s-%s.csv"`, result.From, result.To))
	w.Write([]byte{0xef, 0xbb, 0xbf})
	writer := csv.NewWriter(w)
	defer writer.Flush()
	writer.Write(reportDetailColumns)
	for _, values := range reportDetailRows(result, records, timezone) {
		for i, value := range values {
			values[i] = csvText(value)
		}
		if strings.HasPrefix(values[2], "0") {
			values[2] = "'" + values[2]
		}
		writer.Write(values)
	}
}

var reportDetailColumns = []string{"Tanggal", "Nama", "Nomor induk", "Jenis", "Kelas / bagian", "Kelas Paralel", "Masuk", "Pulang", "Status", "Terlambat (menit)", "Keterangan", "Sumber"}

func reportDetailRows(result classReport, records map[string]map[string]Attendance, timezone string) [][]string {
	location, _ := time.LoadLocation(timezone)
	clock := func(t *time.Time) string {
		if t == nil {
			return ""
		}
		return t.In(location).Format("15:04")
	}
	rows := [][]string{}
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
			rows = append(rows, values)
		}
	}
	return rows
}

func writeDetailedWorkbook(w http.ResponseWriter, result classReport, records map[string]map[string]Attendance, timezone string) error {
	book := excelize.NewFile()
	defer book.Close()
	sheet := "Rekap Harian"
	if result.Mode == "person" {
		sheet = "Rekap Per Orang"
	}
	if err := book.SetSheetName("Sheet1", sheet); err != nil {
		return err
	}
	rows := reportDetailRows(result, records, timezone)
	if err := writeStringSheet(book, sheet, reportDetailColumns, rows); err != nil {
		return err
	}
	for i, row := range rows {
		minutes, _ := strconv.Atoi(row[9])
		if err := book.SetCellInt(sheet, fmt.Sprintf("J%d", i+2), int64(minutes)); err != nil {
			return err
		}
	}
	return sendWorkbook(w, book, "rekap-"+result.Mode+"-"+result.From+"-"+result.To+".xlsx")
}

func writeMonthlyWorkbook(w http.ResponseWriter, result classReport) error {
	book := excelize.NewFile()
	defer book.Close()
	const sheet = "Rekap Bulanan"
	if err := book.SetSheetName("Sheet1", sheet); err != nil {
		return err
	}
	totals := []string{"Hadir", "Terlambat", "Izin", "Sakit", "Alpa", "Belum absen", "Libur"}
	headers := append([]string{"Nama", "Nomor induk", "Kelas / bagian", "Paralel / kategori"}, totals...)
	rows := [][]string{}
	for _, row := range result.Rows {
		detail := row.Person.ClassParallel
		if row.Person.Role == "guru" {
			detail = row.Person.EmployeeCategory
		}
		values := []string{row.Person.Name, row.Person.Number, row.Person.GroupName, detail}
		for _, key := range totals {
			values = append(values, strconv.Itoa(row.Totals[key]))
		}
		rows = append(rows, values)
	}
	if err := writeStringSheet(book, sheet, headers, rows); err != nil {
		return err
	}
	for i, row := range result.Rows {
		for j, key := range totals {
			cell, _ := excelize.CoordinatesToCellName(j+5, i+2)
			if err := book.SetCellInt(sheet, cell, int64(row.Totals[key])); err != nil {
				return err
			}
		}
	}
	return sendWorkbook(w, book, "rekap-bulanan-"+result.Month+".xlsx")
}
