package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/spf13/viper"
)

const (
	glossaryFileName = "glossary.txt"
	// sttGlossaryMaxRunes is the share of the STT prompt reserved for the
	// glossary; the screen prompt gets the rest.
	sttGlossaryMaxRunes = 200
)

// glossaryTemplate is written next to the config when no glossary exists.
// It must not contain active terms: the app has no default vocabulary.
const glossaryTemplate = `# Personal glossary for shutupandtype.
#
# Terms you often say that speech recognition gets wrong: jargon, product and
# project names, people's names, abbreviations. They prime the recognizer and
# the smart corrector, so they come out spelled exactly as written here.
#
# Format: one term or phrase per line, spelled as it should appear in the text.
# Lines starting with # and blank lines are ignored. Earlier lines win when the
# recognizer's prompt runs out of room, so put the most important terms first.
# Changes apply to the next dictation, no restart needed.
#
# If you dictate in several languages: prefer terms that are spelled the same
# in every language (Terraform, ASP.NET, product codes). If a word or name is
# spelled differently per language, add each form on its own line. Words that
# exist in one language only (slang like "замёрджить") may leak into sentences
# in another language.
#
# You can ask an LLM agent to fill this file for you.
#
# Examples (remove the leading "# " to enable a line):
#
# Software:
# пулл-реквест
# замёрджить
# Kubernetes
#
# Medicine:
# амоксициллин
# ЭКГ
#
# Law:
# кассационная жалоба
# ГПК РФ
#
# Names (both spellings for mixed-language dictation):
# Анна Петровна
# Anna Petrovna
# ООО «Ромашка»
`

// glossaryPath returns the glossary location next to the config file in use,
// or next to the default config path.
func glossaryPath() string {
	viperMu.RLock()
	cfg := viper.ConfigFileUsed()
	viperMu.RUnlock()
	if cfg == "" {
		cfg = shutupandtypeConfigPath()
	}
	if cfg == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(cfg), glossaryFileName)
}

// ensureGlossaryFile writes the template if the file does not exist. An
// existing file is never touched.
func ensureGlossaryFile(path string) (bool, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if _, err := f.WriteString(glossaryTemplate); err != nil {
		f.Close()
		return true, err
	}
	return true, f.Close()
}

// parseGlossary returns the active terms: trimmed, non-comment, deduplicated,
// in file order.
func parseGlossary(text string) []string {
	var terms []string
	seen := map[string]bool{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || seen[line] {
			continue
		}
		seen[line] = true
		terms = append(terms, line)
	}
	return terms
}

// loadGlossary reads the glossary; a missing file means no glossary.
func loadGlossary(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return parseGlossary(string(data)), nil
}

// glossaryForSTT joins whole terms with ", " while they fit into maxRunes.
func glossaryForSTT(terms []string, maxRunes int) string {
	var b strings.Builder
	n := 0
	for _, t := range terms {
		add := utf8.RuneCountInString(t)
		if n > 0 {
			add += 2
		}
		if n+add > maxRunes {
			break
		}
		if n > 0 {
			b.WriteString(", ")
		}
		b.WriteString(t)
		n += add
	}
	return b.String()
}

func glossaryForCorrector(terms []string) string {
	return strings.Join(terms, ", ")
}

// initGlossaryFile creates the template glossary at startup if it is missing.
func initGlossaryFile() {
	path := glossaryPath()
	if path == "" {
		return
	}
	created, err := ensureGlossaryFile(path)
	switch {
	case err != nil:
		eventLogf("glossary: cannot create %s: %v", path, err)
	case created:
		eventLogf("glossary: created template %s", path)
	}
}

// loadGlossaryLogged reads the glossary for one dictation; failures are logged
// and mean "no glossary".
func loadGlossaryLogged() []string {
	path := glossaryPath()
	if path == "" {
		return nil
	}
	terms, err := loadGlossary(path)
	if err != nil {
		eventLogf("glossary: %v", err)
		return nil
	}
	return terms
}
