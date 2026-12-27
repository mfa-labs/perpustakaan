package handlers

import (
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"perpus/internal/auth"
	"perpus/internal/httpx"
	"perpus/internal/models"
	"perpus/internal/store"
)

const maxImportBytes = 10 << 20 // 10 MB

// BookImportTemplate streams a CSV template for the book importer.
func (h *Handler) BookImportTemplate(w http.ResponseWriter, r *http.Request) {
	writer := h.csvWriter(w, "template-import-buku.csv")
	_ = writer.Write([]string{"title", "author", "publisher", "year", "isbn", "page_count", "stock", "synopsis", "category"})
	_ = writer.Write([]string{
		"Laskar Pelangi", "Andrea Hirata", "Bentang", "2005",
		"978-602-290-078-9", "529", "30", "Novel inspiratif anak-anak Belitong", "Novel",
	})
	writer.Flush()
}

// StudentImportTemplate streams a CSV template for the student importer.
func (h *Handler) StudentImportTemplate(w http.ResponseWriter, r *http.Request) {
	writer := h.csvWriter(w, "template-import-siswa.csv")
	_ = writer.Write([]string{"nisn", "name", "email", "password"})
	_ = writer.Write([]string{"0081234003", "Budi Santoso", "budi@siswa.sch.id", "password"})
	writer.Flush()
}

// ImportBooks processes a CSV of books, creating categories as needed.
func (h *Handler) ImportBooks(w http.ResponseWriter, r *http.Request) {
	headers, records, ok := h.readImportCSV(w, r)
	if !ok {
		return
	}

	ctx := r.Context()
	success := 0
	var problems []string

	for index, record := range records {
		line := index + 2
		row := mapRow(headers, record)
		title := row.get("title", "judul")
		author := row.get("author", "pengarang")
		if title == "" || author == "" {
			problems = append(problems, fmt.Sprintf("Baris %d: Judul dan Pengarang wajib diisi.", line))
			continue
		}

		stock := 1
		if raw := row.get("stock", "stok"); raw != "" {
			if parsed, err := strconv.Atoi(raw); err == nil {
				stock = parsed
			}
		}
		year := 0
		if raw := row.get("year", "tahun"); raw != "" {
			if parsed, err := strconv.Atoi(raw); err == nil {
				year = parsed
			}
		}

		var pageCount *int
		if raw := row.get("page_count", "halaman", "jumlah_halaman", "jumlah halaman"); raw != "" {
			if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
				pageCount = &parsed
			}
		}

		categoryID, err := h.store(r).CategoryIDByName(ctx, row.get("category", "kategori"))
		if err != nil {
			h.internalError(w)
			return
		}
		if categoryID == 0 {
			categoryID, err = h.store(r).CategoryIDByName(ctx, "Lainnya")
			if err != nil {
				h.internalError(w)
				return
			}
		}

		_, err = h.store(r).CreateBook(ctx, store.BookParams{
			CategoryID: categoryID,
			Title:      title,
			Author:     author,
			Publisher:  row.get("publisher", "penerbit"),
			Year:       year,
			ISBN:       row.get("isbn"),
			Language:   "Indonesia",
			PageCount:  pageCount,
			Synopsis:   strPtr(row.get("synopsis", "sinopsis")),
			Stock:      stock,
		})
		if err != nil {
			problems = append(problems, fmt.Sprintf("Baris %d: %v", line, err))
			continue
		}
		success++
	}

	h.respondImport(w, success, len(records), problems)
}

// ImportStudents processes a CSV of students, skipping duplicate NISNs.
func (h *Handler) ImportStudents(w http.ResponseWriter, r *http.Request) {
	headers, records, ok := h.readImportCSV(w, r)
	if !ok {
		return
	}

	ctx := r.Context()
	success := 0
	var problems []string

	for index, record := range records {
		line := index + 2
		row := mapRow(headers, record)
		nisn := row.get("nisn")
		name := row.get("name", "nama")
		if nisn == "" || name == "" {
			problems = append(problems, fmt.Sprintf("Baris %d: NISN dan Nama wajib diisi.", line))
			continue
		}

		exists, err := h.store(r).NISNExists(ctx, nisn, 0)
		if err != nil {
			h.internalError(w)
			return
		}
		if exists {
			problems = append(problems, fmt.Sprintf("Baris %d: NISN %s sudah terdaftar.", line, nisn))
			continue
		}

		email := row.get("email")
		if email == "" {
			email = nisn + "@siswa.sch.id"
		}
		password := row.get("password")
		if password == "" {
			password = "password"
		}
		hash, err := auth.HashPassword(password, h.cfg.BcryptCost)
		if err != nil {
			h.internalError(w)
			return
		}

		nisnValue := nisn
		if _, err := h.store(r).CreateUser(ctx, store.CreateUserParams{
			NISN:         &nisnValue,
			Name:         name,
			Email:        email,
			Role:         models.RoleSiswa,
			PasswordHash: hash,
		}); err != nil {
			problems = append(problems, fmt.Sprintf("Baris %d: %v", line, err))
			continue
		}
		success++
	}

	h.respondImport(w, success, len(records), problems)
}

// readImportCSV validates and parses an uploaded CSV file.
func (h *Handler) readImportCSV(w http.ResponseWriter, r *http.Request) ([]string, [][]string, bool) {
	if err := r.ParseMultipartForm(maxImportBytes); err != nil {
		httpx.Error(w, http.StatusBadRequest, "Format permintaan tidak valid.")
		return nil, nil, false
	}
	file, header, err := r.FormFile("csv_file")
	if err != nil {
		httpx.Validation(w, map[string][]string{"csv_file": {"Berkas CSV wajib diunggah."}})
		return nil, nil, false
	}
	defer file.Close()

	if header.Size > maxImportBytes {
		httpx.Validation(w, map[string][]string{"csv_file": {"Ukuran berkas maksimal 10 MB."}})
		return nil, nil, false
	}
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext != ".csv" && ext != ".txt" {
		httpx.Validation(w, map[string][]string{"csv_file": {"Berkas harus berupa .csv atau .txt."}})
		return nil, nil, false
	}

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	headers, err := reader.Read()
	if err != nil {
		if err == io.EOF {
			httpx.Validation(w, map[string][]string{"csv_file": {"Berkas CSV kosong."}})
			return nil, nil, false
		}
		httpx.Validation(w, map[string][]string{"csv_file": {"Berkas CSV tidak dapat dibaca."}})
		return nil, nil, false
	}
	for i := range headers {
		headers[i] = strings.ToLower(strings.TrimSpace(headers[i]))
	}

	var records [][]string
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			httpx.Validation(w, map[string][]string{"csv_file": {"Berkas CSV tidak dapat dibaca."}})
			return nil, nil, false
		}
		if len(record) != len(headers) {
			continue
		}
		records = append(records, record)
	}
	return headers, records, true
}

// rowLookup resolves a CSV field by its accepted header aliases.
type rowLookup map[string]string

// mapRow zips a header row with a data row.
func mapRow(headers, record []string) rowLookup {
	row := rowLookup{}
	for i, header := range headers {
		if i < len(record) {
			row[header] = strings.TrimSpace(record[i])
		}
	}
	return row
}

// get returns the first non-empty value among the given header names.
func (r rowLookup) get(names ...string) string {
	for _, name := range names {
		if value, ok := r[name]; ok && value != "" {
			return value
		}
	}
	return ""
}

// respondImport returns the standard import summary.
func (h *Handler) respondImport(w http.ResponseWriter, success, total int, problems []string) {
	payload := map[string]any{
		"success_count": success,
		"total_rows":    total,
		"errors":        problems,
		"message":       fmt.Sprintf("Import selesai. Berhasil: %d dari %d baris.", success, total),
	}
	httpx.JSON(w, http.StatusOK, payload)
}
