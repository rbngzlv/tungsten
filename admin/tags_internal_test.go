package admin

import (
	"context"
	"testing"
)

func TestTagPoolsAndSlugs(t *testing.T) {
	for in, want := range map[string]string{"Vegan": "vegan", "  Gift   idea ": "gift-idea", "Çay & Kahve": "çay-kahve", "İstanbul": "istanbul", "ISTANBUL": "istanbul", "--": ""} {
		if got := tagSlug(in); got != want {
			t.Errorf("tagSlug(%q) = %q, want %q", in, got, want)
		}
	}
	// What the slug does not tell apart, the key does.
	for in, want := range map[string]string{" C++ ": "c++", "C#": "c#", "Gift   idea": "gift idea", "gift-idea": "gift-idea", ".NET": ".net", "🍕": "🍕", " ": ""} {
		if got := tagKey(in); got != want {
			t.Errorf("tagKey(%q) = %q, want %q", in, got, want)
		}
	}
	if a, b := tagSlugs("C++"), tagSlugs("c#"); a[0] != b[0] || a[1] == b[1] || a[1] != tagSlugs("c++ ")[1] || len(tagSlugs("🍕")) != 1 {
		t.Errorf("slugs: %q, %q", a, b)
	}
	// Each tenant has a pool of its own, so suggestions never cross.
	base := context.Background()
	london := context.WithValue(base, tenantKey{}, &tenantScope{current: Tenant{ID: "london"}})
	paris := context.WithValue(base, tenantKey{}, &tenantScope{current: Tenant{ID: "paris"}})
	if tagType(base, "topics") != "topics" || tagType(london, "topics") == tagType(paris, "topics") {
		t.Errorf("pools: %q %q %q", tagType(base, "topics"), tagType(london, "topics"), tagType(paris, "topics"))
	}
}
