package tenant

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"perpus/internal/database"
)

// ensureSeedTemplate makes sure a frozen seed database and uploads snapshot
// exist. On first upgrade the legacy DB_PATH/UPLOAD_DIR become the template;
// otherwise a freshly seeded database is created. An existing template is
// never overwritten.
func (m *Manager) ensureSeedTemplate() error {
	seedDB := m.cfg.SeedDBPath()
	seedUploads := m.cfg.SeedUploadDir()

	if _, err := os.Stat(seedDB); err == nil {
		if err := os.MkdirAll(seedUploads, 0o755); err != nil {
			return err
		}
		db, err := database.Open(seedDB)
		if err != nil {
			return err
		}
		defer db.Close()
		return database.Migrate(db)
	}

	if _, err := os.Stat(m.cfg.DBPath); err == nil {
		if err := snapshotDatabase(m.cfg.DBPath, seedDB); err != nil {
			return err
		}
		if err := copyDirIfExists(m.cfg.UploadDir, seedUploads); err != nil {
			return err
		}
		db, err := database.Open(seedDB)
		if err != nil {
			return err
		}
		defer db.Close()
		if err := database.Migrate(db); err != nil {
			return err
		}
		return database.SeedIfEmpty(db, m.cfg)
	}

	if err := os.MkdirAll(filepath.Dir(seedDB), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(seedUploads, 0o755); err != nil {
		return err
	}
	db, err := database.Open(seedDB)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := database.Migrate(db); err != nil {
		return err
	}
	return database.SeedIfEmpty(db, m.cfg)
}

// cloneSeedTo replaces dbPath and uploadDir with a fresh copy of the seed
// template and applies any pending migrations to the clone.
func (m *Manager) cloneSeedTo(dbPath, uploadDir string) error {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return err
	}
	removeSQLiteFiles(dbPath)
	if err := snapshotDatabase(m.cfg.SeedDBPath(), dbPath); err != nil {
		return err
	}
	if err := os.RemoveAll(uploadDir); err != nil {
		return err
	}
	if err := copyDirIfExists(m.cfg.SeedUploadDir(), uploadDir); err != nil {
		return err
	}
	db, err := database.Open(dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	return database.Migrate(db)
}

// snapshotDatabase writes a consistent single-file copy of src to dst using
// SQLite's VACUUM INTO, so WAL sidecar files are never missed.
func snapshotDatabase(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	tmp := dst + ".tmp"
	_ = os.Remove(tmp)

	db, err := database.OpenReadOnly(src)
	if err != nil {
		return err
	}
	escaped := strings.ReplaceAll(tmp, "'", "''")
	_, execErr := db.Exec("VACUUM INTO '" + escaped + "'")
	closeErr := db.Close()
	if execErr != nil {
		_ = os.Remove(tmp)
		return execErr
	}
	if closeErr != nil {
		_ = os.Remove(tmp)
		return closeErr
	}
	return os.Rename(tmp, dst)
}

// copyDirIfExists recursively copies src into dst, creating dst when src does
// not exist.
func copyDirIfExists(src, dst string) error {
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	info, err := os.Stat(src)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if !info.IsDir() {
		return nil
	}
	srcAbs, err := filepath.Abs(src)
	if err != nil {
		return err
	}
	dstAbs, err := filepath.Abs(dst)
	if err != nil {
		return err
	}
	if srcAbs == dstAbs {
		return nil
	}
	return filepath.WalkDir(src, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		return copyFile(path, target)
	})
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		_ = os.Remove(dst)
		return err
	}
	return out.Close()
}

func removeSQLiteFiles(dbPath string) {
	_ = os.Remove(dbPath)
	_ = os.Remove(dbPath + "-wal")
	_ = os.Remove(dbPath + "-shm")
}
