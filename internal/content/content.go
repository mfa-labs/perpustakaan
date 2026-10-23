// Package content parses the lightweight markup stored in the settings table
// for the public SOP and profile pages. It mirrors the original application's
// line-based parser: "### Heading" starts a section, "## Heading" is ignored,
// and every other non-empty line becomes an item.
package content

import "strings"

// Section is one parsed block of a settings page.
type Section struct {
	Title string   `json:"title"`
	Type  string   `json:"type,omitempty"`
	Icon  string   `json:"icon"`
	Items []string `json:"items"`
}

// ParseSOP parses the SOP content into sections with keyword icons.
func ParseSOP(raw string) []Section {
	return parse(raw, nil, sopIcon)
}

// ParseAbout parses the profile content into typed sections with icons.
func ParseAbout(raw string) []Section {
	return parse(raw, aboutType, aboutIcon)
}

func parse(raw string, classify func(string) string, icon func(string) string) []Section {
	sections := []Section{}
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "### ") {
			title := strings.TrimSpace(strings.TrimPrefix(line, "### "))
			section := Section{Title: title, Icon: icon(title)}
			if classify != nil {
				section.Type = classify(title)
			}
			sections = append(sections, section)
			continue
		}
		if strings.HasPrefix(line, "## ") || len(sections) == 0 {
			continue
		}
		sections[len(sections)-1].Items = append(sections[len(sections)-1].Items, line)
	}
	return sections
}

func sopIcon(title string) string {
	lower := strings.ToLower(title)
	switch {
	case strings.Contains(lower, "peminjaman"):
		return "📖"
	case strings.Contains(lower, "pengembalian"):
		return "🔄"
	case strings.Contains(lower, "perpanjangan"):
		return "📅"
	case strings.Contains(lower, "denda"):
		return "💰"
	case strings.Contains(lower, "tata tertib"):
		return "📋"
	case strings.Contains(lower, "jam") || strings.Contains(lower, "operasional"):
		return "🕐"
	default:
		return "📌"
	}
}

func aboutType(title string) string {
	lower := strings.ToLower(title)
	switch {
	case strings.Contains(lower, "visi"):
		return "visi"
	case strings.Contains(lower, "misi"):
		return "misi"
	case strings.Contains(lower, "sejarah"):
		return "sejarah"
	case strings.Contains(lower, "fasilit"):
		return "fasilitas"
	case strings.Contains(lower, "koleksi"):
		return "koleksi"
	case strings.Contains(lower, "staf"):
		return "staf"
	case strings.Contains(lower, "kontak"):
		return "kontak"
	default:
		return "other"
	}
}

func aboutIcon(title string) string {
	switch aboutType(title) {
	case "visi":
		return "🎯"
	case "misi":
		return "🚀"
	case "sejarah":
		return "📜"
	case "fasilitas":
		return "🏢"
	case "koleksi":
		return "📚"
	case "staf":
		return "👥"
	case "kontak":
		return "📞"
	default:
		return "📌"
	}
}
