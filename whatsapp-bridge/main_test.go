package main

import "testing"

func TestSafePathComponent(t *testing.T) {
	cases := []struct{ in, fallback, want string }{
		{"report.pdf", "document", "report.pdf"},
		{"../../etc/passwd", "document", "_.._etc_passwd"},
		{"..", "document", "document"},
		{".", "image", "image"},
		{"", "image", "image"},
		{"a\\b/c.jpg", "image", "a_b_c.jpg"},
		{"3EB0ABCDEF0123456789", "message", "3EB0ABCDEF0123456789"},
	}
	for _, c := range cases {
		if got := safePathComponent(c.in, c.fallback); got != c.want {
			t.Errorf("safePathComponent(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
