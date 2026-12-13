package app

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/xuri/excelize/v2"
)

type classReportRow struct {
	Person   Person         `json:"person"`
	Statuses []string       `json:"statuses"`
	Totals   map[string]int `json:"totals"`
}
type classReport struct {
	Class    string           `json:"class"`
	Parallel string           `json:"parallel"`
	From     string           `json:"from"`
	To       string           `json:"to"`
	Days     []string         `json:"days"`
	Rows     []classReportRow `json:"rows"`
}

var reportStatuses = []string{"Tepat waktu", "Terlambat", "Izin", "Sakit", "Alpa", "Belum absen", "Libur"}

func (s *Server) classReportGet(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireUser(w, r, "pengelola", "operator"); !ok {
		return
	}
	query := r.URL.Query()
	result := classReport{Class: query.Get("class"), Parallel: query.Get("parallel"), From: query.Get("from"), To: query.Get("to"), Days: []string{}, Rows: []classReportRow{}}
	from, e1 := time.Parse("2006-01-02", result.From)
	to, e2 := time.Parse("2006-01-02", result.To)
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
	if e1 != nil || e2 != nil || from.After(to) || result.To > today || to.Sub(from) > 365*24*time.Hour || result.Class == "" || len(result.Class) > 60 || len(result.Parallel) > 60 {
		writeJSON(w, 400, map[string]string{"error": "Pilih kelas dan periode valid sampai hari ini, maksimal 366 hari."})
		return
	}
	for day := from; !day.After(to); day = day.AddDate(0, 0, 1) {
		result.Days = append(result.Days, day.Format("2006-01-02"))
	}
	// Each response uses one database snapshot for participants, records and schedule history.
	tx, err := s.db.BeginTx(r.Context(), &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		s.fail(w, err)
		return
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(r.Context(), `SELECT p.id,p.name,p.number,p.group_name,p.class_parallel,p.active,a.day::text,a.status
 FROM people p LEFT JOIN attendance a ON a.person_id=p.id AND a.day BETWEEN $1 AND $2
 WHERE p.role='murid' AND p.group_name=$3 AND ($4='*' OR p.class_parallel=$4)
 AND (p.active OR a.id IS NOT NULL) ORDER BY p.name,p.number,a.day`, result.From, result.To, result.Class, result.Parallel)
	if err != nil {
		s.fail(w, err)
		return
	}
	indices := map[string]int{}
	records := map[string]map[string]string{}
	for rows.Next() {
		var p Person
		var active bool
		var day, status sql.NullString
		if err = rows.Scan(&p.ID, &p.Name, &p.Number, &p.GroupName, &p.ClassParallel, &active, &day, &status); err != nil {
			break
		}
		if _, found := indices[p.ID]; !found {
			p.Role = "murid"
			p.Active = boolInt(active)
			indices[p.ID] = len(result.Rows)
			result.Rows = append(result.Rows, classReportRow{Person: p, Statuses: []string{}, Totals: map[string]int{}})
			records[p.ID] = map[string]string{}
		}
		if day.Valid {
			records[p.ID][day.String] = status.String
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
	open := make([]bool, len(result.Days))
	daily := cfg
	daily.Weekly = legacySchedule(cfg)
	next := 0
	for i, day := range result.Days {
		for next < len(versions) && versions[next].day <= day {
			daily.Weekly = versions[next].week
			next++
		}
		open[i] = hoursFor(daily, day, "murid").Active
	}
	for i := range result.Rows {
		row := &result.Rows[i]
		for j, day := range result.Days {
			status := records[row.Person.ID][day]
			if status == "" {
				status = "Belum absen"
				if !open[j] {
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
	if query.Get("format") != "xlsx" {
		writeJSON(w, 200, result)
		return
	}
	book := excelize.NewFile()
	defer book.Close()
	sheet := "Rekap Kelas"
	book.SetSheetName("Sheet1", sheet)
	headers := []string{"Nama siswa", "NIS Lokal", "Kelas", "Kelas Paralel"}
	headers = append(headers, result.Days...)
	headers = append(headers, reportStatuses...)
	if err = book.SetSheetRow(sheet, "A1", &headers); err != nil {
		s.fail(w, err)
		return
	}
	// Explicit string cells preserve leading zeroes and prevent spreadsheet formulas.
	for i, row := range result.Rows {
		values := []string{row.Person.Name, row.Person.Number, row.Person.GroupName, row.Person.ClassParallel}
		values = append(values, row.Statuses...)
		for j, value := range values {
			cell, _ := excelize.CoordinatesToCellName(j+1, i+2)
			if err = book.SetCellStr(sheet, cell, value); err != nil {
				s.fail(w, err)
				return
			}
		}
		for j, status := range reportStatuses {
			cell, _ := excelize.CoordinatesToCellName(len(values)+j+1, i+2)
			if err = book.SetCellInt(sheet, cell, int64(row.Totals[status])); err != nil {
				s.fail(w, err)
				return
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
		s.fail(w, err)
		return
	}
	w.Header().Set("Content-Type", xlsxMediaType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="rekap-kelas-%s-%s.xlsx"`, result.From, result.To))
	w.Write(buf.Bytes())
}
