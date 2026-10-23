package store

import (
	"context"
	"database/sql"

	"perpus/internal/models"
	"perpus/internal/timeutil"
)

const announcementColumns = `id, title, content, is_published, published_at, created_at, updated_at`

func scanAnnouncement(sc rowScanner) (*models.Announcement, error) {
	var (
		a           models.Announcement
		publishedAt sql.NullString
	)
	if err := sc.Scan(
		&a.ID, &a.Title, &a.Content, &a.IsPublished, &publishedAt, &a.CreatedAt, &a.UpdatedAt,
	); err != nil {
		return nil, err
	}
	a.PublishedAt = nullString(publishedAt)
	return &a, nil
}

// AnnouncementFilter narrows an announcement listing.
type AnnouncementFilter struct {
	Search    string
	Published *bool
	Limit     int
	Offset    int
}

// ListAnnouncements returns a page of announcements and the total.
func (s *Store) ListAnnouncements(ctx context.Context, f AnnouncementFilter) ([]models.Announcement, int, error) {
	where := ""
	var args []any
	if f.Search != "" {
		where = " WHERE title LIKE ? OR content LIKE ?"
		like := "%" + f.Search + "%"
		args = append(args, like, like)
	}
	if f.Published != nil {
		clause := "is_published = ?"
		if where == "" {
			where = " WHERE " + clause
		} else {
			where += " AND " + clause
		}
		args = append(args, boolToInt(*f.Published))
	}

	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM announcements`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := s.db.QueryContext(ctx,
		`SELECT `+announcementColumns+` FROM announcements`+where+
			` ORDER BY published_at DESC, id DESC LIMIT ? OFFSET ?`,
		append(args, f.Limit, f.Offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var announcements []models.Announcement
	for rows.Next() {
		item, err := scanAnnouncement(rows)
		if err != nil {
			return nil, 0, err
		}
		announcements = append(announcements, *item)
	}
	return announcements, total, rows.Err()
}

// AnnouncementByID returns an announcement, or sql.ErrNoRows.
func (s *Store) AnnouncementByID(ctx context.Context, id int64) (*models.Announcement, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+announcementColumns+` FROM announcements WHERE id = ?`, id)
	return scanAnnouncement(row)
}

// AnnouncementParams are the writable fields of an announcement.
type AnnouncementParams struct {
	Title       string
	Content     string
	IsPublished bool
}

// CreateAnnouncement inserts an announcement.
func (s *Store) CreateAnnouncement(ctx context.Context, p AnnouncementParams) (*models.Announcement, error) {
	now := timeutil.NowString()
	var published any
	if p.IsPublished {
		published = now
	}
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO announcements (title, content, is_published, published_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		p.Title, p.Content, boolToInt(p.IsPublished), published, now, now,
	)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.AnnouncementByID(ctx, id)
}

// UpdateAnnouncement updates an announcement.
func (s *Store) UpdateAnnouncement(ctx context.Context, id int64, p AnnouncementParams) (*models.Announcement, error) {
	now := timeutil.NowString()
	if _, err := s.db.ExecContext(ctx, `
		UPDATE announcements SET
		  title = ?, content = ?, is_published = ?,
		  published_at = CASE WHEN ? = 1 AND published_at IS NULL THEN ? ELSE published_at END,
		  updated_at = ?
		WHERE id = ?`,
		p.Title, p.Content, boolToInt(p.IsPublished), boolToInt(p.IsPublished), now, now, id,
	); err != nil {
		return nil, err
	}
	return s.AnnouncementByID(ctx, id)
}

// ToggleAnnouncementPublish flips the published flag.
func (s *Store) ToggleAnnouncementPublish(ctx context.Context, id int64) (*models.Announcement, error) {
	now := timeutil.NowString()
	if _, err := s.db.ExecContext(ctx, `
		UPDATE announcements SET
		  is_published = CASE WHEN is_published = 1 THEN 0 ELSE 1 END,
		  published_at = CASE WHEN is_published = 0 THEN COALESCE(published_at, ?) ELSE published_at END,
		  updated_at = ?
		WHERE id = ?`, now, now, id); err != nil {
		return nil, err
	}
	return s.AnnouncementByID(ctx, id)
}

// DeleteAnnouncement removes an announcement.
func (s *Store) DeleteAnnouncement(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM announcements WHERE id = ?`, id)
	return err
}
