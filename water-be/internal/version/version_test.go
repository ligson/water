package version

import "testing"

func TestReleasesParsesVersionDateAndChanges(t *testing.T) {
	original := Changelog
	t.Cleanup(func() { Changelog = original })
	Changelog = "## [Unreleased]\n\n## [1.2.3] - 2026-12-03\n\n- 第一项\n- 第二项\n\n## [1.2.2] - 2026-11-30\n\n- 修复问题\n"

	items := Releases()
	if len(items) != 2 {
		t.Fatalf("expected two releases, got %#v", items)
	}
	if items[0].Version != "1.2.3" || items[0].Date != "2026-12-03" {
		t.Fatalf("unexpected first release %#v", items[0])
	}
	if len(items[0].Changes) != 2 || items[0].Changes[1] != "第二项" {
		t.Fatalf("unexpected first release changes %#v", items[0].Changes)
	}
}
