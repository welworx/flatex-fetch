package portal

import "testing"

func TestNextDesktopSegmentFor(t *testing.T) {
	cases := map[string]string{
		"flatex.at": "next-desktop.at",
		"flatex.de": "next-desktop",
	}
	for domain, want := range cases {
		if got := nextDesktopSegmentFor(domain); got != want {
			t.Errorf("nextDesktopSegmentFor(%q) = %q, want %q", domain, got, want)
		}
	}
}
