package app

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

var employeeColumns = []string{"NIP", "NAMA", "KATEGORI", "BAGIAN"}

type employeeImportRow struct {
	line                          int
	number, name, category, group string
}

func (s *Server) downloadEmployeeTemplate(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireUser(w, r, "pengelola", "operator"); !ok {
		return
	}
	book := excelize.NewFile()
	defer book.Close()
	book.SetSheetName("Sheet1", "Guru & Staf")
	book.NewSheet("Contoh")
	for _, sheet := range []string{"Guru & Staf", "Contoh"} {
		if err := writeStringSheet(book, sheet, employeeColumns, nil); err != nil {
			s.fail(w, err)
			return
		}
	}
	examples := [][]string{{"00001234", "Contoh Guru", "guru", "Guru Matematika"}, {"00001235", "Contoh Staf", "staf", "Administrasi RS"}}
	if err := writeStringSheet(book, "Contoh", employeeColumns, examples); err != nil {
		s.fail(w, err)
		return
	}
	if err := sendWorkbook(w, book, "contoh-impor-guru-staf.xlsx"); err != nil {
		s.fail(w, err)
	}
}

func readEmployeeWorkbook(body []byte) ([]employeeImportRow, []studentImportIssue, error) {
	book, err := excelize.OpenReader(bytes.NewReader(body), excelize.Options{RawCellValue: true, UnzipSizeLimit: 16 << 20, UnzipXMLSizeLimit: 16 << 20})
	if err != nil {
		return nil, nil, errors.New("File Excel tidak dapat dibaca. Gunakan .xlsx yang valid.")
	}
	defer book.Close()
	const sheet = "Guru & Staf"
	if !slices.Contains(book.GetSheetList(), sheet) {
		return nil, nil, errors.New("Sheet Guru & Staf tidak ditemukan. Gunakan contoh Excel dari aplikasi.")
	}
	rows, err := book.Rows(sheet)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	result := []employeeImportRow{}
	issues := []studentImportIssue{}
	seen := map[string]int{}
	for line := 1; rows.Next(); line++ {
		if line > maxImportRows+1 {
			return nil, nil, fmt.Errorf("Gunakan maksimal %d baris data per file.", maxImportRows)
		}
		values, err := rows.Columns()
		if err != nil {
			return nil, nil, err
		}
		for i := range values {
			values[i] = strings.TrimSpace(values[i])
		}
		for len(values) > 0 && values[len(values)-1] == "" {
			values = values[:len(values)-1]
		}
		if line == 1 {
			for i := range values {
				values[i] = strings.ToUpper(values[i])
			}
			if !slices.Equal(values, employeeColumns) {
				return nil, nil, errors.New("Judul kolom harus NIP, NAMA, KATEGORI, BAGIAN sesuai contoh.")
			}
			continue
		}
		if len(values) == 0 {
			continue
		}
		if len(values) > 4 {
			issues = append(issues, studentImportIssue{line, "Kolom", "Gunakan empat kolom sesuai contoh."})
			continue
		}
		for len(values) < 4 {
			values = append(values, "")
		}
		row := employeeImportRow{line: line, number: values[0], name: values[1], category: strings.ToLower(values[2]), group: values[3]}
		column, message := validatePersonIdentity(row.name, row.number, row.group)
		column = map[string]string{"NAMA SISWA": "NAMA", "NIS LOKAL": "NIP", "KLS": "BAGIAN"}[column]
		if message != "" {
			issues = append(issues, studentImportIssue{line, column, message})
			continue
		}
		if row.category != "guru" && row.category != "staf" {
			issues = append(issues, studentImportIssue{line, "KATEGORI", "Isi guru atau staf."})
			continue
		}
		cellType, err := book.GetCellType(sheet, fmt.Sprintf("A%d", line))
		if err != nil {
			return nil, nil, err
		}
		if cellType != excelize.CellTypeSharedString && cellType != excelize.CellTypeInlineString {
			issues = append(issues, studentImportIssue{line, "NIP", "Atur sel sebagai Teks, lalu salin ulang nomor dari sumber aslinya."})
			continue
		}
		if previous, found := seen[row.number]; found {
			issues = append(issues, duplicateWorkbookIssue(line, "NIP", previous))
			continue
		}
		seen[row.number] = line
		for i := range values {
			cell, _ := excelize.CoordinatesToCellName(i+1, line)
			formula, err := book.GetCellFormula(sheet, cell)
			if err != nil {
				return nil, nil, err
			}
			if formula != "" || strings.ContainsRune(values[i], 0) {
				issues = append(issues, studentImportIssue{line, employeeColumns[i], "Gunakan teks biasa pada kolom ini."})
			}
		}
		result = append(result, row)
	}
	if err = rows.Error(); err != nil {
		return nil, nil, err
	}
	if len(result) == 0 && len(issues) == 0 {
		return nil, nil, errors.New("Sheet Guru & Staf belum berisi data.")
	}
	return result, issues, nil
}

func (s *Server) importEmployees(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireUser(w, r, "pengelola", "operator"); !ok {
		return
	}
	mode := r.URL.Query().Get("mode")
	if mode != "preview" && mode != "commit" {
		writeJSON(w, 400, map[string]string{"error": "Pilih mode preview atau commit."})
		return
	}
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != xlsxMediaType {
		writeJSON(w, 415, map[string]string{"error": "Pilih file Excel .xlsx."})
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxStudentUpload))
	if err != nil {
		var sizeError *http.MaxBytesError
		if errors.As(err, &sizeError) {
			writeJSON(w, 413, map[string]string{"error": "Ukuran file maksimal 1 MiB."})
		} else {
			writeJSON(w, 400, map[string]string{"error": "Unggahan gagal dibaca."})
		}
		return
	}
	employees, issues, err := readEmployeeWorkbook(body)
	if err != nil {
		writeJSON(w, 422, map[string]string{"error": err.Error()})
		return
	}
	result := studentImportResult{Skipped: []studentImportIssue{}, Errors: issues}
	ctx, cancel := context.WithTimeout(r.Context(), 18*time.Second)
	defer cancel()
	var query studentImportQuerier = s.db
	var tx *sql.Tx
	if mode == "commit" && len(issues) == 0 {
		tx, err = s.db.BeginTx(ctx, nil)
		if err != nil {
			s.fail(w, err)
			return
		}
		defer tx.Rollback()
		if _, err = tx.ExecContext(ctx, "LOCK TABLE people IN SHARE ROW EXCLUSIVE MODE"); err != nil {
			s.fail(w, err)
			return
		}
		query = tx
	}
	numbers := []string{}
	for _, employee := range employees {
		numbers = append(numbers, employee.number)
	}
	rows, err := query.QueryContext(ctx, `SELECT number,role FROM people WHERE number=ANY($1::text[])`, numbers)
	if err != nil {
		s.fail(w, err)
		return
	}
	existing := map[string]string{}
	for rows.Next() {
		var number, role string
		if err = rows.Scan(&number, &role); err != nil {
			break
		}
		existing[number] = role
	}
	if err == nil {
		err = rows.Err()
	}
	rows.Close()
	if err != nil {
		s.fail(w, err)
		return
	}
	pending := []employeeImportRow{}
	for _, employee := range employees {
		switch existing[employee.number] {
		case "murid":
			result.Errors = append(result.Errors, studentImportIssue{employee.line, "NIP", "Nomor ini sudah digunakan sebagai NIS Lokal murid."})
		case "guru":
			result.Skipped = append(result.Skipped, studentImportIssue{employee.line, "NIP", "Guru/staf dengan NIP ini sudah terdaftar."})
		default:
			pending = append(pending, employee)
		}
	}
	result.New = len(pending)
	if mode == "preview" {
		writeJSON(w, 200, result)
		return
	}
	if len(result.Errors) > 0 {
		writeJSON(w, 422, struct {
			studentImportResult
			Error string `json:"error"`
		}{result, "Perbaiki baris yang bermasalah sebelum menyimpan."})
		return
	}
	for _, employee := range pending {
		if err = insertPerson(ctx, tx, employee.name, employee.number, "guru", employee.group, studentProfile{}, employee.category); err != nil {
			s.fail(w, err)
			return
		}
	}
	if err = tx.Commit(); err != nil {
		s.fail(w, err)
		return
	}
	result.Added = len(pending)
	writeJSON(w, 200, result)
}
