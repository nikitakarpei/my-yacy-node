// Package sourceentries reads the sources that a search page offers from two JSON lists: the
// sources built into the program around searchpage, and the sources of the operator. An operator
// entry with the shortcut of a built-in one changes the fields that it gives, or replaces the
// built-in entry when it names another plugin.
package sourceentries

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourceendpoints"
)

const (
	defaultDepth    = 50
	defaultDeadline = "12s"
)

var (
	errRepeatedShortcut = errors.New("two entries have this shortcut")
	errTextAfterList    = errors.New("there is text after the list")
	errShortcut         = errors.New("shortcut must be lowercase letters and digits")
	errNoName           = errors.New("name is empty")
	errNoPlugin         = errors.New("plugin is empty")
	errAddress          = errors.New("address must be an HTTP URL without user information")
	errDepth            = errors.New("depth must be at least 1")
	errDeadline         = errors.New("deadline must be a positive duration such as 12s")
	errEmptyCredential  = errors.New("credential is empty")
)

var shortcutPattern = regexp.MustCompile(`^[a-z0-9]+$`)

type SourceEntry struct {
	Address     *url.URL
	Credentials sourceendpoints.Credentials
	Shortcut    string
	Name        string
	Plugin      string
	Settings    json.RawMessage
	Depth       int
	Deadline    time.Duration
	Explicit    bool
	Disabled    bool
}

type entryWireForm struct {
	Credentials sourceendpoints.Credentials `json:"credentials"`
	Shortcut    string                      `json:"shortcut"`
	Name        string                      `json:"name"`
	Plugin      string                      `json:"plugin"`
	Address     string                      `json:"address"`
	Deadline    string                      `json:"deadline"`
	Settings    json.RawMessage             `json:"settings"`
	Depth       int                         `json:"depth"`
	Explicit    bool                        `json:"explicit"`
	Disabled    bool                        `json:"disabled"`
}

func EntriesFrom(builtInList string, operatorList string) ([]SourceEntry, error) {
	builtInForms, err := wireFormsFrom(builtInList, nil)
	if err != nil {
		return nil, err
	}
	operatorForms, err := wireFormsFrom(operatorList, builtInForms)
	if err != nil {
		return nil, err
	}
	forms := mergedFrom(builtInForms, operatorForms)
	entries := make([]SourceEntry, 0, len(forms))
	for _, form := range forms {
		entry, err := entryFrom(form)
		if err != nil {
			return nil, fmt.Errorf("source %q: %w", form.Shortcut, err)
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func wireFormsFrom(list string, builtInForms []entryWireForm) ([]entryWireForm, error) {
	if strings.TrimSpace(list) == "" {
		return nil, nil
	}
	var documents []json.RawMessage
	if err := decodeStrictly([]byte(list), &documents); err != nil {
		return nil, err
	}
	forms := make([]entryWireForm, 0, len(documents))
	for _, document := range documents {
		form, err := wireFormFrom(document, builtInForms)
		if err != nil {
			return nil, err
		}
		if slices.ContainsFunc(forms, form.sharesShortcutWith) {
			return nil, fmt.Errorf("source %q: %w", form.Shortcut, errRepeatedShortcut)
		}
		forms = append(forms, form)
	}
	return forms, nil
}

func wireFormFrom(document []byte, builtInForms []entryWireForm) (entryWireForm, error) {
	form := entryWireForm{Depth: defaultDepth, Deadline: defaultDeadline}
	if err := decodeStrictly(document, &form); err != nil {
		return entryWireForm{}, err
	}
	index := slices.IndexFunc(builtInForms, form.sharesShortcutWith)
	if index < 0 || (form.Plugin != "" && form.Plugin != builtInForms[index].Plugin) {
		return form, nil
	}
	changedForm := builtInForms[index]
	return changedForm, decodeStrictly(document, &changedForm)
}

func decodeStrictly(document []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(document))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("read the sources: %w", err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return errTextAfterList
	}
	return nil
}

func (f entryWireForm) sharesShortcutWith(other entryWireForm) bool {
	return f.Shortcut == other.Shortcut
}

func mergedFrom(builtInForms []entryWireForm, operatorForms []entryWireForm) []entryWireForm {
	forms := slices.Clone(builtInForms)
	for _, form := range operatorForms {
		if index := slices.IndexFunc(forms, form.sharesShortcutWith); index >= 0 {
			forms[index] = form
			continue
		}
		forms = append(forms, form)
	}
	return forms
}

func entryFrom(form entryWireForm) (SourceEntry, error) {
	address, addressErr := url.Parse(form.Address)
	deadline, deadlineErr := time.ParseDuration(form.Deadline)
	switch {
	case !shortcutPattern.MatchString(form.Shortcut):
		return SourceEntry{}, errShortcut
	case form.Name == "":
		return SourceEntry{}, errNoName
	case form.Plugin == "":
		return SourceEntry{}, errNoPlugin
	case addressErr != nil || !isHTTPAddress(address):
		return SourceEntry{}, errAddress
	case form.Depth < 1:
		return SourceEntry{}, errDepth
	case deadlineErr != nil || deadline <= 0:
		return SourceEntry{}, errDeadline
	case hasEmptyValue(form.Credentials.Headers) || hasEmptyValue(form.Credentials.Query):
		return SourceEntry{}, errEmptyCredential
	}
	return SourceEntry{
		Shortcut:    form.Shortcut,
		Name:        form.Name,
		Plugin:      form.Plugin,
		Address:     address,
		Depth:       form.Depth,
		Deadline:    deadline,
		Settings:    form.Settings,
		Credentials: form.Credentials,
		Explicit:    form.Explicit,
		Disabled:    form.Disabled,
	}, nil
}

func isHTTPAddress(address *url.URL) bool {
	return (address.Scheme == "http" || address.Scheme == "https") &&
		address.Host != "" && address.User == nil
}

func hasEmptyValue(credentials map[string]string) bool {
	for _, value := range credentials {
		if value == "" {
			return true
		}
	}
	return false
}
