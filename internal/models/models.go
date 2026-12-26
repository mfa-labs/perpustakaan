// Package models defines the domain types shared between the store and HTTP
// layers. JSON tags shape the API responses.
package models

// Roles.
const (
	RoleSiswa      = "siswa"
	RolePustakawan = "pustakawan"
	RoleAdmin      = "admin"
)

// User is an account: siswa (students), pustakawan (librarians) or admin.
type User struct {
	ID              int64   `json:"id"`
	NISN            *string `json:"nisn"`
	Role            string  `json:"role"`
	Name            string  `json:"name"`
	Email           string  `json:"email"`
	EmailVerifiedAt *string `json:"email_verified_at,omitempty"`
	Password        string  `json:"-"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
}

// IsAdmin reports whether the user has the admin role.
func (u User) IsAdmin() bool { return u.Role == RoleAdmin }

// IsPustakawan reports whether the user is a librarian.
func (u User) IsPustakawan() bool { return u.Role == RolePustakawan }

// IsSiswa reports whether the user is a student.
func (u User) IsSiswa() bool { return u.Role == RoleSiswa }

// Category groups books.
type Category struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	BooksCount  int    `json:"books_count,omitempty"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// Book is a catalogue title.
type Book struct {
	ID             int64     `json:"id"`
	CategoryID     int64     `json:"category_id"`
	Title          string    `json:"title"`
	Author         string    `json:"author"`
	Publisher      string    `json:"publisher"`
	Year           int       `json:"year"`
	ISBN           string    `json:"isbn"`
	Edition        *string   `json:"edition"`
	Language       string    `json:"language"`
	PageCount      *int      `json:"page_count"`
	CoverImage     *string   `json:"cover_image"`
	Synopsis       *string   `json:"synopsis"`
	Stock          int       `json:"stock"`
	AvailableStock int       `json:"available_stock"`
	Category       *Category `json:"category,omitempty"`
	CreatedAt      string    `json:"created_at"`
	UpdatedAt      string    `json:"updated_at"`
}

// DigitalBook is an uploaded e-book file grouped into a directory.
type DigitalBook struct {
	ID             int64   `json:"id"`
	Title          string  `json:"title"`
	Author         string  `json:"author"`
	Directory      string  `json:"directory"`
	Description    *string `json:"description"`
	FileName       string  `json:"file_name"`
	FilePath       string  `json:"-"`
	FileSize       int64   `json:"file_size"`
	MimeType       string  `json:"mime_type"`
	URL            string  `json:"url"`
	UploadedBy     *int64  `json:"uploaded_by"`
	UploadedByName *string `json:"uploaded_by_name,omitempty"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
}

// DigitalBookDirectory summarizes one directory of digital books.
type DigitalBookDirectory struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// PublicDigitalBook is the public catalogue projection of a digital book:
// metadata only, without read URLs or file paths.
type PublicDigitalBook struct {
	ID          int64   `json:"id"`
	Title       string  `json:"title"`
	Author      string  `json:"author"`
	Directory   string  `json:"directory"`
	Description *string `json:"description"`
	MimeType    string  `json:"mime_type"`
	FileSize    int64   `json:"file_size"`
	IsLink      bool    `json:"is_link"`
	CreatedAt   string  `json:"created_at"`
}

// Loan statuses.
const (
	LoanActive   = "active"
	LoanReturned = "returned"
	LoanOverdue  = "overdue"
)

// Loan records a borrowing transaction.
type Loan struct {
	ID             int64   `json:"id"`
	UserID         int64   `json:"user_id"`
	BookID         int64   `json:"book_id"`
	LoanDate       string  `json:"loan_date"`
	DueDate        string  `json:"due_date"`
	ReturnDate     *string `json:"return_date"`
	ExtensionCount int     `json:"extension_count"`
	Status         string  `json:"status"`
	IsOverdue      bool    `json:"is_overdue"`
	DaysOverdue    int     `json:"days_overdue"`
	User           *User   `json:"user,omitempty"`
	Book           *Book   `json:"book,omitempty"`
	Fine           *Fine   `json:"fine,omitempty"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
}

// Fine is a late-return penalty attached to a loan.
type Fine struct {
	ID        int64   `json:"id"`
	LoanID    int64   `json:"loan_id"`
	UserID    int64   `json:"user_id"`
	Amount    int     `json:"amount"`
	Paid      bool    `json:"paid"`
	PaidAt    *string `json:"paid_at"`
	User      *User   `json:"user,omitempty"`
	Loan      *Loan   `json:"loan,omitempty"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

// Guest book entry types.
const (
	GuestTypeSaran       = "saran"
	GuestTypeKritik      = "kritik"
	GuestTypeTestimonial = "testimonial"
)

// GuestBook is a message submitted by the public.
type GuestBook struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	SchoolClass *string `json:"school_class"`
	VisitType   string  `json:"visit_type"`
	Message     string  `json:"message"`
	IsApproved  bool    `json:"is_approved"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

// VisitLog records a physical library check-in.
type VisitLog struct {
	ID             int64   `json:"id"`
	Name           string  `json:"name"`
	IdentityNumber *string `json:"identity_number"`
	Institution    *string `json:"institution"`
	NISN           *string `json:"nisn"`
	EntryTime      string  `json:"entry_time"`
	ExitTime       *string `json:"exit_time"`
	Keterangan     *string `json:"keterangan"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
}

// Literary work categories.
const (
	WorkCerpen     = "cerpen"
	WorkPuisi      = "puisi"
	WorkEsai       = "esai"
	WorkReviewBuku = "review_buku"
	WorkArtikel    = "artikel"
	WorkLainnya    = "lainnya"
)

// LiteraryWork is a student-submitted piece of writing.
type LiteraryWork struct {
	ID          int64   `json:"id"`
	UserID      *int64  `json:"user_id"`
	Title       string  `json:"title"`
	AuthorName  string  `json:"author_name"`
	AuthorClass *string `json:"author_class"`
	Category    string  `json:"category"`
	Content     string  `json:"content"`
	Excerpt     *string `json:"excerpt"`
	IsApproved  bool    `json:"is_approved"`
	IsFeatured  bool    `json:"is_featured"`
	PublishedAt *string `json:"published_at"`
	User        *User   `json:"user,omitempty"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

// PageVisit is an automatic website page-view record.
type PageVisit struct {
	ID        int64   `json:"id"`
	Path      string  `json:"path"`
	IPAddress *string `json:"ip_address"`
	UserAgent *string `json:"user_agent"`
	UserID    *int64  `json:"user_id"`
	CreatedAt string  `json:"created_at"`
}

// Announcement is a published notice.
type Announcement struct {
	ID          int64   `json:"id"`
	Title       string  `json:"title"`
	Content     string  `json:"content"`
	IsPublished bool    `json:"is_published"`
	PublishedAt *string `json:"published_at"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

// AuthToken is an opaque bearer token (stored hashed) issued at login.
type AuthToken struct {
	ID         int64   `json:"id"`
	UserID     int64   `json:"user_id"`
	TokenHash  string  `json:"-"`
	Remember   bool    `json:"remember"`
	LastUsedAt *string `json:"last_used_at"`
	ExpiresAt  string  `json:"expires_at"`
	CreatedAt  string  `json:"created_at"`
}
