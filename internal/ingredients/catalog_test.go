package ingredients

import "testing"

// TestAMooerFileNamesItsOwnUnit: the Mooer family names several units with
// catalogs of their own, so the catalog a file belongs to comes from the file
// rather than from its extension.
func TestAMooerFileNamesItsOwnUnit(t *testing.T) {
	catalog, err := CatalogOf("mooer", "../../internal/mooer/testdata/ge200-lead.mo")
	if err != nil {
		t.Fatalf("read which Mooer model the file belongs to: %v", err)
	}

	if catalog != "ge200" {
		t.Errorf("the file is a GE200 preset, filed against %q", catalog)
	}
}

// TestEveryOtherDeviceNamesItsOwnCatalog: a device with one catalog is the
// catalog, so nothing is detected twice.
func TestEveryOtherDeviceNamesItsOwnCatalog(t *testing.T) {
	catalog, err := CatalogOf("gp200", "../../internal/gp200/testdata/factory-50s-plexi.prst")
	if err != nil {
		t.Fatalf("a GP-200 file needs no detection: %v", err)
	}

	if catalog != "gp200" {
		t.Errorf("the extension names the catalog, got %q", catalog)
	}
}
