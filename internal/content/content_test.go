package content_test

import (
	"testing"

	"perpus/internal/content"
)

func TestParseOrganizationNestsByIndentation(t *testing.T) {
	raw := "Kepala Sekolah | Mufriza, S.Pd\n" +
		"  Pembina | Nurjannah\n" +
		"  Kepala Perpustakaan | Siti Aisyah\n" +
		"    Pelayanan Teknik | M. Jalil\n" +
		"    Layanan Pemustaka | Arfiah\n"

	roots := content.ParseOrganization(raw)
	if len(roots) != 1 {
		t.Fatalf("roots = %d, want 1", len(roots))
	}
	root := roots[0]
	if root.Position != "Kepala Sekolah" || root.Name != "Mufriza, S.Pd" {
		t.Errorf("root = %+v", root)
	}
	if len(root.Children) != 2 {
		t.Fatalf("children = %d, want 2", len(root.Children))
	}
	if root.Children[0].Position != "Pembina" || root.Children[1].Position != "Kepala Perpustakaan" {
		t.Errorf("children = %+v", root.Children)
	}
	sub := root.Children[1].Children
	if len(sub) != 2 || sub[0].Name != "M. Jalil" || sub[1].Name != "Arfiah" {
		t.Errorf("grandchildren = %+v", sub)
	}
	if len(root.Children[0].Children) != 0 {
		t.Errorf("leaf should have no children: %+v", root.Children[0])
	}
}

func TestParseOrganizationSiblingsAndReturnToRoot(t *testing.T) {
	raw := "A | 1\n  B | 2\nC | 3\n"

	roots := content.ParseOrganization(raw)
	if len(roots) != 2 {
		t.Fatalf("roots = %d, want 2", len(roots))
	}
	if roots[0].Position != "A" || len(roots[0].Children) != 1 {
		t.Errorf("first root = %+v", roots[0])
	}
	if roots[1].Position != "C" || len(roots[1].Children) != 0 {
		t.Errorf("second root = %+v", roots[1])
	}
}

func TestParseOrganizationHandlesUnevenIndentAndTabs(t *testing.T) {
	// A jump of more than one level attaches to the nearest open parent, and a
	// tab counts as two spaces.
	raw := "A | 1\n\t\t\tB | 2\n\tC | 3\n"

	roots := content.ParseOrganization(raw)
	if len(roots) != 1 {
		t.Fatalf("roots = %d, want 1", len(roots))
	}
	if len(roots[0].Children) != 2 {
		t.Fatalf("children = %d, want 2", len(roots[0].Children))
	}
	if roots[0].Children[0].Position != "B" || roots[0].Children[1].Position != "C" {
		t.Errorf("children = %+v", roots[0].Children)
	}
}

func TestParseOrganizationSeparatorsAndBlankLines(t *testing.T) {
	raw := "\n" +
		"Kepala Sekolah: Mufriza\n" +
		"\n" +
		"  Pengguna\n"

	roots := content.ParseOrganization(raw)
	if len(roots) != 1 {
		t.Fatalf("roots = %d, want 1", len(roots))
	}
	if roots[0].Position != "Kepala Sekolah" || roots[0].Name != "Mufriza" {
		t.Errorf("colon separator not handled: %+v", roots[0])
	}
	if len(roots[0].Children) != 1 {
		t.Fatalf("children = %d, want 1", len(roots[0].Children))
	}
	child := roots[0].Children[0]
	if child.Position != "Pengguna" || child.Name != "" {
		t.Errorf("line without separator = %+v, want position only", child)
	}
}

func TestParseOrganizationEmpty(t *testing.T) {
	for _, raw := range []string{"", "\n\n", "   \n\t\n"} {
		roots := content.ParseOrganization(raw)
		if roots == nil {
			t.Errorf("ParseOrganization(%q) = nil, want empty slice", raw)
		}
		if len(roots) != 0 {
			t.Errorf("ParseOrganization(%q) = %d roots, want 0", raw, len(roots))
		}
	}
}
