package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// maxCoverBytes is the 2 MB limit the original application enforced.
const maxCoverBytes = 2 << 20

// coverUpload is the outcome of handling a coverImage form field.
type coverUpload struct {
	// Path is the relative path to store in the database ("covers/xxx.jpg").
	Path string
	// Provided is true when a file was sent with the request.
	Provided bool
	// Problem is a user-facing validation message for an invalid upload.
	Problem string
}

// readCover validates and stores an uploaded cover image.
func (h *Handler) readCover(r *http.Request) (coverUpload, error) {
	file, header, err := r.FormFile("coverImage")
	if err != nil {
		return coverUpload{}, nil
	}
	defer file.Close()

	if header.Size > maxCoverBytes {
		return coverUpload{Provided: true, Problem: "Ukuran gambar maksimal 2 MB."}, nil
	}

	head := make([]byte, 512)
	n, err := io.ReadFull(file, head)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		return coverUpload{}, err
	}
	head = head[:n]

	contentType := http.DetectContentType(head)
	if !strings.HasPrefix(contentType, "image/") {
		return coverUpload{Provided: true, Problem: "Berkas harus berupa gambar."}, nil
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return coverUpload{}, err
	}

	name, err := randomName(header.Filename)
	if err != nil {
		return coverUpload{}, err
	}
	if err := os.MkdirAll(h.coverDir(r), 0o755); err != nil {
		return coverUpload{}, err
	}
	destination := filepath.Join(h.coverDir(r), name)
	out, err := os.Create(destination)
	if err != nil {
		return coverUpload{}, err
	}
	defer out.Close()

	if _, err := io.Copy(out, file); err != nil {
		return coverUpload{}, err
	}
	return coverUpload{Path: "covers/" + name, Provided: true}, nil
}

// removeCover deletes a stored cover, ignoring missing files.
func (h *Handler) removeCover(r *http.Request, relPath string) {
	if relPath == "" {
		return
	}
	_ = os.Remove(filepath.Join(h.uploadDir(r), relPath))
}

// randomName builds a unique filename preserving the original extension.
func randomName(original string) (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	ext := strings.ToLower(filepath.Ext(original))
	if len(ext) > 10 {
		ext = ""
	}
	return hex.EncodeToString(buf) + ext, nil
}
