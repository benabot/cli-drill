package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/benabot/cli-drill/internal/chapter"
	"github.com/benabot/cli-drill/internal/storage"
	"github.com/benabot/cli-drill/internal/xdg"
)

type preferences struct {
	Version           int                `json:"version"`
	EnabledTools      []string           `json:"enabled_tools"`
	DefaultDifficulty chapter.Difficulty `json:"default_difficulty"`
	snapshot          storage.Snapshot
	recognized        bool
	Language          string `json:"language,omitempty"` // Empty means no saved choice.
}

var errInvalidLanguage = errors.New("language must be en or fr")

func defaultPreferences() preferences {
	return preferences{Version: 1, EnabledTools: []string{}, DefaultDifficulty: chapter.DifficultyBeginner}
}

func validLanguage(language string) bool {
	return language == "en" || language == "fr"
}

func (p preferences) effectiveLanguage() string {
	if p.Language == "" {
		return "en"
	}
	return p.Language
}

func validDefaultDifficulty(level chapter.Difficulty) bool {
	switch level {
	case chapter.DifficultyBeginner, chapter.DifficultyIntermediate, chapter.DifficultyAdvanced:
		return true
	default:
		return false
	}
}

func loadPreferences(path string) (preferences, error) {
	if path == "" {
		return defaultPreferences(), xdg.ErrDataHome
	}
	state, err := readPreferences(path)
	if err != nil {
		return defaultPreferences(), &os.PathError{Op: "load preferences", Path: path, Err: err}
	}
	return state, nil
}

const maxPreferencesBytes = 64 << 10

func readPreferences(path string) (preferences, error) {
	data, snapshot, err := storage.Read(path, maxPreferencesBytes)
	state := defaultPreferences()
	if err != nil {
		return state, err
	}
	state.snapshot = snapshot
	if !snapshot.Exists() {
		state.EnabledTools = []string{"git"}
		return state, nil
	}
	fields, err := storage.Object(data)
	if err != nil {
		return state, err
	}
	var version *int
	if json.Unmarshal(fields["version"], &version) != nil || version == nil || *version != state.Version {
		return state, storage.ErrFormat
	}
	for name := range fields {
		switch name {
		case "version", "enabled_tools", "default_difficulty", "language":
		default:
			return state, storage.ErrFormat
		}
	}
	// The v1 readers historically supplied defaults for omitted fields.
	// An object containing just a generic version does not authorize writes.
	state.recognized = len(fields) > 1

	if raw, present := fields["enabled_tools"]; present {
		var tools []*string
		if err := json.Unmarshal(raw, &tools); err != nil || tools == nil {
			return state, storage.ErrFormat
		}
		for _, tool := range tools {
			if tool == nil {
				return state, storage.ErrFormat
			}
			state.EnabledTools = append(state.EnabledTools, *tool)
		}
	}
	if raw, present := fields["default_difficulty"]; present {
		state.DefaultDifficulty = ""
		if err := json.Unmarshal(raw, &state.DefaultDifficulty); err != nil {
			return state, storage.ErrFormat
		}
	}
	if raw, present := fields["language"]; present {
		// A present field must contain a choice, including when JSON null decodes to an empty string.
		if err := json.Unmarshal(raw, &state.Language); err != nil || !validLanguage(state.Language) {
			return state, storage.ErrFormat
		}
	}
	if err := state.validate(); err != nil {
		return state, storage.ErrFormat
	}
	return state, nil
}

func (p preferences) validate() error {
	if p.Version != 1 {
		return fmt.Errorf("unsupported version %d (expected 1)", p.Version)
	}
	if !validDefaultDifficulty(p.DefaultDifficulty) {
		return errors.New("default_difficulty must be beginner, intermediate or advanced")
	}
	if p.Language != "" && !validLanguage(p.Language) {
		return errInvalidLanguage
	}
	seen := make(map[string]bool, len(p.EnabledTools))
	for _, tool := range p.EnabledTools {
		if strings.TrimSpace(tool) == "" || seen[tool] {
			return errors.New("enabled_tools must contain non-empty, unique identifiers")
		}
		seen[tool] = true
	}
	return nil
}

func samePreferences(a, b preferences) bool {
	return a.Version == b.Version &&
		a.DefaultDifficulty == b.DefaultDifficulty &&
		a.Language == b.Language &&
		slices.Equal(a.EnabledTools, b.EnabledTools)
}

// Save against the snapshot used to compute the edit, including when its
// decoded value was identical to the defaults or another file on disk.
func savePreferences(path string, original, state preferences, protected string) (preferences, error) {
	saved, err := writePreferences(original, state, protected)
	if err != nil {
		return saved, &os.PathError{Op: "save preferences", Path: path, Err: err}
	}
	return saved, nil
}

func writePreferences(original, state preferences, protected string) (preferences, error) {
	if err := state.validate(); err != nil {
		return preferences{}, err
	}
	if original.snapshot.Exists() && !original.recognized {
		return preferences{}, storage.ErrFormat
	}
	if state.EnabledTools == nil {
		state.EnabledTools = []string{}
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return preferences{}, storage.ErrFormat
	}
	snapshot, err := original.snapshot.Replace(append(data, '\n'), 0o700, protected)
	if err != nil && !storage.WasPublished(err) {
		return preferences{}, err
	}
	state.snapshot, state.recognized = snapshot, true
	return state, err
}
