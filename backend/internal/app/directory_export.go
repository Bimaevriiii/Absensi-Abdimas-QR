package app

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/xuri/excelize/v2"
)

func writeStringSheet(book *excelize.File, sheet string, headers []string, rows [][]string) error {
	style, err := book.NewStyle(&excelize.Style{NumFmt: 49})
	if err != nil {
		return err
	}
	last, _ := excelize.ColumnNumberToName(len(headers))
	if err = book.SetColStyle(sheet, "A:"+last, style); err != nil {
		return err
	}
	if err = book.SetSheetRow(sheet, "A1", &headers); err != nil {
		return err
	}
	for i, row := range rows {
		for j, value := range row {
			cell, _ := excelize.CoordinatesToCellName(j+1, i+2)
			if err = book.SetCellStr(sheet, cell, value); err != nil {
				return err
			}
		}
	}
	book.SetColWidth(sheet, "A", last, 24)
	return book.SetPanes(sheet, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"})
}
func sendWorkbook(w http.ResponseWriter, book *excelize.File, filename string) error {
	buf, err := book.WriteToBuffer()
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", xlsxMediaType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	_, err = w.Write(buf.Bytes())
	return err
}

func (s *Server) directoryExport(w http.ResponseWriter, r *http.Request, role string) {
	if _, ok := s.requireUser(w, r, "pengelola", "operator"); !ok {
		return
	}
	q := r.URL.Query()
	search := strings.ToLower(strings.TrimSpace(q.Get("q")))
	group := q.Get("group")
	parallel := q.Get("parallel")
	if !q.Has("parallel") {
		parallel = "*"
	}
	category := q.Get("employee_category")
	if len(search) > 200 || len(group) > 60 || len(parallel) > 60 || (category != "" && category != "all" && category != "guru" && category != "staf") {
		writeJSON(w, 400, map[string]string{"error": "Filter ekspor tidak valid."})
		return
	}
	rows, err := s.db.QueryContext(r.Context(), `SELECT number,nisn,name,gender,group_name,class_parallel,birth_place,COALESCE(to_char(birth_date,'YYYY-MM-DD'),''),nik,home_address,employee_category
 FROM people WHERE role=$1 AND ($2='' OR strpos(lower(name||' '||number||' '||group_name||' '||nisn),$2)>0)
 AND ($3='' OR group_name=$3) AND ($4='*' OR class_parallel=$4) AND ($5='' OR $5='all' OR employee_category=$5) ORDER BY name,number,id`, role, search, group, parallel, category)
	if err != nil {
		s.fail(w, err)
		return
	}
	defer rows.Close()
	data := [][]string{}
	for rows.Next() {
		var number, nisn, name, gender, groupName, parallelName, place, birth, nik, address, employeeCategory string
		if err = rows.Scan(&number, &nisn, &name, &gender, &groupName, &parallelName, &place, &birth, &nik, &address, &employeeCategory); err != nil {
			s.fail(w, err)
			return
		}
		birthLabel := birth
		if place != "" {
			birthLabel = place
			if birth != "" {
				birthLabel += ", " + birth
			}
		}
		values := []string{number, nisn, name, gender, groupName, parallelName, birthLabel, nik, address}
		if role == "guru" {
			values = []string{number, name, employeeCategory, groupName}
		}
		data = append(data, values)
	}
	if err = rows.Err(); err != nil {
		s.fail(w, err)
		return
	}
	sheet, filename, headers := "Murid", "data-murid.xlsx", studentColumns[:]
	if role == "guru" {
		sheet = "Guru & Staf"
		filename = "data-guru-staf.xlsx"
		headers = employeeColumns
	}
	book := excelize.NewFile()
	defer book.Close()
	book.SetSheetName("Sheet1", sheet)
	if err = writeStringSheet(book, sheet, headers, data); err != nil {
		s.fail(w, err)
		return
	}
	if err = sendWorkbook(w, book, filename); err != nil {
		s.fail(w, err)
	}
}
