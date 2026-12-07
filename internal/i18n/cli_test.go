package i18n

import (
	"reflect"
	"strings"
	"testing"
)

func TestCLICatalogCompletenessAndParameters(t *testing.T) {
	for _, lang := range []string{"en", "fr"} {
		c := New(lang)
		texts := reflect.ValueOf(c.CLI())
		for i := range texts.NumField() {
			value := texts.Field(i).Interface()
			switch v := value.(type) {
			case string:
				if v == "" {
					t.Errorf("%s: empty %s", lang, texts.Type().Field(i).Name)
				}
			case CommandText:
				if v.Short == "" {
					t.Errorf("%s: empty command description", lang)
				}
			}
		}
		for kind := UnknownCommand; kind <= CaptureNotAvailable; kind++ {
			got := c.Diagnostic(kind, "literal-%s-42", "chapter-7")
			if got == "" || strings.Contains(got, "%!") {
				t.Errorf("%s diagnostic %d: %s", lang, kind, got)
			}
		}
		for _, tc := range []struct {
			kind Diagnostic
			want []string
		}{
			{UnknownCommand, []string{"literal-%s-42", "chapter-7"}},
			{InvalidFlagValue, []string{"literal-%s-42", "chapter-7"}},
			{EmptySelection, []string{"literal-%s-42", "chapter-7", "--difficulty", "cli-drill prefs"}},
			{CaptureInterrupted, []string{"literal-%s-42"}},
		} {
			for _, fragment := range tc.want {
				if got := c.Diagnostic(tc.kind, "literal-%s-42", "chapter-7"); !strings.Contains(got, fragment) {
					t.Errorf("%s diagnostic %d lost %q: %s", lang, tc.kind, fragment, got)
				}
			}
		}
		for _, got := range []string{
			c.RemovedModule("retired-cli"), c.AllAcquired("Unix"), c.MissingModules([]string{"fd + fzf", "rg"}, "fd"),
			c.Statistics("advanced", 2, 8, 11, 3, 4), c.CompletionFor("zsh"), c.ExerciseCount(1), c.ExerciseCount(2),
		} {
			if got == "" || strings.Contains(got, "%!") {
				t.Errorf("%s: %s", lang, got)
			}
		}
		if got := c.Statistics("advanced", 2, 8, 11, 3, 4); !strings.Contains(got, "2/8") || !strings.Contains(got, "11") || !strings.Contains(got, "advanced") {
			t.Fatal(got)
		}
		if got := c.MissingModules([]string{"fd + fzf", "rg"}, "fd"); !strings.Contains(got, "fd + fzf") || !strings.Contains(got, "cli-drill prefs --enable fd") {
			t.Fatal(got)
		}
	}
	for kind := UnknownCommand; kind <= CaptureNotAvailable; kind++ {
		if New("fr").Diagnostic(kind, "value", "context") == New("en").Diagnostic(kind, "value", "context") {
			t.Errorf("diagnostic %d has identical EN and FR text", kind)
		}
	}
	en, fr := reflect.ValueOf(New("en").CLI()), reflect.ValueOf(New("fr").CLI())
	for i := range en.NumField() {
		if command, ok := en.Field(i).Interface().(CommandText); ok {
			translated := fr.Field(i).Interface().(CommandText)
			if (strings.TrimSpace(command.Long) == "") != (strings.TrimSpace(translated.Long) == "") {
				t.Errorf("%s long help missing in one language", en.Type().Field(i).Name)
			}
		}
	}
	if (Catalog{}).CLI() != New("en").CLI() {
		t.Fatal("default CLI is not English")
	}
}
