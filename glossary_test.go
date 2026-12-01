package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestParseGlossary(t *testing.T) {
	text := "# comment\n\n  пулл-реквест  \nKubernetes\n   # indented comment\nпулл-реквест\nкассационная жалоба\n"
	want := []string{"пулл-реквест", "Kubernetes", "кассационная жалоба"}
	if got := parseGlossary(text); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestGlossaryTemplate_isEmpty(t *testing.T) {
	if got := parseGlossary(glossaryTemplate); len(got) != 0 {
		t.Fatalf("template must have no active terms, got %q", got)
	}
}

func TestEnsureGlossaryFile_createsOnceNeverOverwrites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", glossaryFileName)
	created, err := ensureGlossaryFile(path)
	if err != nil || !created {
		t.Fatalf("created=%v err=%v", created, err)
	}
	if got, _ := os.ReadFile(path); string(got) != glossaryTemplate {
		t.Fatal("new file must contain the template")
	}
	if err := os.WriteFile(path, []byte("my term\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	created, err = ensureGlossaryFile(path)
	if err != nil || created {
		t.Fatalf("second call: created=%v err=%v", created, err)
	}
	if got, _ := os.ReadFile(path); string(got) != "my term\n" {
		t.Fatalf("user file overwritten: %q", got)
	}
}

func TestLoadGlossary(t *testing.T) {
	dir := t.TempDir()
	if terms, err := loadGlossary(filepath.Join(dir, "missing.txt")); err != nil || terms != nil {
		t.Fatalf("missing: %q %v", terms, err)
	}
	path := filepath.Join(dir, glossaryFileName)
	_ = os.WriteFile(path, []byte("# c\nзамёрджить\n"), 0o600)
	if terms, err := loadGlossary(path); err != nil || !reflect.DeepEqual(terms, []string{"замёрджить"}) {
		t.Fatalf("got %q %v", terms, err)
	}
}

func TestGlossaryForSTT_wholeTermsWithinBudget(t *testing.T) {
	terms := []string{"замёрджить", "запушить", "заребейзить"}
	if got := glossaryForSTT(terms, 200); got != "замёрджить, запушить, заребейзить" {
		t.Fatalf("got %q", got)
	}
	// "замёрджить, запушить" is 20 runes; the third term does not fit in 25.
	if got := glossaryForSTT(terms, 25); got != "замёрджить, запушить" {
		t.Fatalf("got %q", got)
	}
	if got := glossaryForSTT(nil, 200); got != "" {
		t.Fatalf("got %q", got)
	}
	if got := glossaryForSTT([]string{"слишком-длинный-термин"}, 5); got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestGlossaryForCorrector(t *testing.T) {
	if got := glossaryForCorrector([]string{"a", "b c"}); got != "a, b c" {
		t.Fatalf("got %q", got)
	}
}

func TestBuildSTTPrompt_keepsGlossaryWithLongScreen(t *testing.T) {
	gl := glossaryForSTT([]string{"замёрджить", "запушить"}, sttGlossaryMaxRunes)
	screen := "НАЧАЛО " + repeatWords("термин", 200) + " КОНЕЦ"
	got := buildSTTPrompt(gl, screen)
	if utf8.RuneCountInString(got) > sttPromptMaxRunes {
		t.Fatalf("too long: %d", utf8.RuneCountInString(got))
	}
	if got[:len(gl)+1] != gl+"\n" {
		t.Fatalf("glossary not kept at start: %q", got[:60])
	}
	if got[len(got)-len("КОНЕЦ"):] != "КОНЕЦ" {
		t.Fatal("screen end not kept")
	}
}

func repeatWords(w string, n int) string {
	s := w
	for i := 1; i < n; i++ {
		s += " " + w
	}
	return s
}

func TestGlossaryTemplate_explainsMultilingualUse(t *testing.T) {
	if !strings.Contains(glossaryTemplate, "Anna Petrovna") {
		t.Fatal("template must show a name in both spellings for multilingual users")
	}
}
