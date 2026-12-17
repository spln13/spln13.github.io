package httpapi

import "testing"

func TestValidatePostInput(t *testing.T) {
	valid := postInput{Slug: "a-useful-post", Title: "Useful", Status: "published"}
	if message := validatePostInput(&valid); message != "" {
		t.Fatalf("valid input rejected: %s", message)
	}
	invalid := postInput{Slug: "../../etc/passwd", Title: "Unsafe", Status: "published"}
	if message := validatePostInput(&invalid); message == "" {
		t.Fatal("unsafe slug accepted")
	}
	scheduled := postInput{Slug: "later", Title: "Later", Status: "scheduled"}
	if message := validatePostInput(&scheduled); message == "" {
		t.Fatal("scheduled post without time accepted")
	}
}

func TestSlugify(t *testing.T) {
	if got := slugify("Machine Learning"); got != "machine-learning" {
		t.Fatalf("unexpected slug: %s", got)
	}
	if got := slugify("机器学习"); got == "" {
		t.Fatal("expected deterministic fallback slug")
	}
}

func TestUniqueNames(t *testing.T) {
	got := uniqueNames([]string{" Go ", "Go", "", "Python"})
	if len(got) != 2 || got[0] != "Go" || got[1] != "Python" {
		t.Fatalf("unexpected values: %#v", got)
	}
}
