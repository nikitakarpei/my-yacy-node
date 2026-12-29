package sourceentries_test

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourceentries"
)

const (
	crawledPages = `{"shortcut":"ct","name":"your crawled pages","plugin":"corpustext",` +
		`"url":"http://corpustext"}`
	network = `{"shortcut":"ya","name":"the YaCy network","plugin":"yacysearch",` +
		`"url":"http://yacydhtsearch","deadline":"20s"}`
	brave = `{"shortcut":"br","name":"Brave Search","plugin":"brave","url":"https://b.example",` +
		`"result_limit":20,"settings":{"country":"DE"},"explicit":true,` +
		`"credentials":{"headers":{"X-Token":"key"}}}`
)

func TestEntriesFromReadsEachFieldAndFillsTheDefaults(t *testing.T) {
	entries := entriesFrom(t, "", "["+crawledPages+","+brave+"]")

	if len(entries) != 2 {
		t.Fatalf("entries = %+v, want two", entries)
	}
	if entries[0].ResultLimit != 50 || entries[0].Deadline != 12*time.Second ||
		entries[0].Explicit {
		t.Errorf("entry = %+v, want the defaults", entries[0])
	}
	if entry := entries[1]; entry.Shortcut != "br" || entry.Name != "Brave Search" ||
		entry.Plugin != "brave" || entry.URL.String() != "https://b.example" ||
		entry.ResultLimit != 20 || string(entry.Settings) != `{"country":"DE"}` || !entry.Explicit ||
		entry.Credentials.Headers["X-Token"] != "key" {
		t.Errorf("entry = %+v, want the given fields", entry)
	}
}

func TestEntriesFromLetsAnOperatorEntryChangeABuiltInOne(t *testing.T) {
	builtIn := "[" + crawledPages + "," + network + "]"

	entries := entriesFrom(t, builtIn, `[{"shortcut":"ya","disabled":true},`+brave+`]`)

	shortcuts := make([]string, 0, len(entries))
	for _, entry := range entries {
		shortcuts = append(shortcuts, entry.Shortcut)
	}
	if !reflect.DeepEqual(shortcuts, []string{"ct", "ya", "br"}) {
		t.Fatalf("shortcuts = %v, want the built-in ones first", shortcuts)
	}
	if entries[0].Disabled || !entries[1].Disabled ||
		entries[1].Plugin != "yacysearch" || entries[1].Deadline != 20*time.Second {
		t.Errorf("entries = %+v, want only ya disabled and otherwise unchanged", entries)
	}
}

func TestEntriesFromLetsAnotherPluginReplaceABuiltInEntry(t *testing.T) {
	_, err := sourceentries.EntriesFrom("["+network+"]", `[{"shortcut":"ya","plugin":"other"}]`)
	if err == nil || !strings.Contains(err.Error(), "name") {
		t.Errorf("EntriesFrom = %v, want nothing kept from the built-in entry", err)
	}
}

func TestEntriesFromRefusesWhatItCannotUse(t *testing.T) {
	valid := `"shortcut":"a","name":"A","plugin":"p","url":"http://a"`
	for text, list := range map[string]string{
		"read the sources":  `{}`,
		"after the list":    `[] []`,
		"unknown field":     `[{` + valid + `,"color":"red"}]`,
		"two entries":       `[{` + valid + `},{` + valid + `}]`,
		"shortcut must":     `[{"shortcut":"a b"}]`,
		"name is empty":     `[{"shortcut":"a"}]`,
		"plugin is empty":   `[{"shortcut":"a","name":"A"}]`,
		"url must":          `[{` + valid + `,"url":"http://user:key@a"}]`,
		"result_limit must": `[{` + valid + `,"result_limit":0}]`,
		"deadline must":     `[{` + valid + `,"deadline":"0s"}]`,
		"credential is":     `[{` + valid + `,"credentials":{"query":{"key":""}}}]`,
	} {
		t.Run(text, func(t *testing.T) {
			_, err := sourceentries.EntriesFrom("", list)
			if err == nil || !strings.Contains(err.Error(), text) {
				t.Errorf("EntriesFrom = %v, want an error with %q", err, text)
			}
			if _, err := sourceentries.EntriesFrom(list, ""); err == nil {
				t.Error("the built-in list was accepted")
			}
		})
	}
}

func entriesFrom(t *testing.T, builtIn, operator string) []sourceentries.SourceEntry {
	t.Helper()
	entries, err := sourceentries.EntriesFrom(builtIn, operator)
	if err != nil {
		t.Fatalf("EntriesFrom: %v", err)
	}
	return entries
}
