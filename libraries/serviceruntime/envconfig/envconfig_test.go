package envconfig_test

import (
	"testing"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/serviceruntime/envconfig"
)

func fixedEnv(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestString(t *testing.T) {
	getenv := fixedEnv(map[string]string{"SET": " value ", "BLANK": "  "})
	if got := envconfig.String(getenv, "SET", "fallback"); got != "value" {
		t.Errorf("SET = %q, want %q", got, "value")
	}
	if got := envconfig.String(getenv, "BLANK", "fallback"); got != "fallback" {
		t.Errorf("BLANK = %q, want fallback", got)
	}
	if got := envconfig.String(getenv, "MISSING", "fallback"); got != "fallback" {
		t.Errorf("MISSING = %q, want fallback", got)
	}
}

func TestRequired(t *testing.T) {
	getenv := fixedEnv(map[string]string{"SET": " value ", "BLANK": "  "})
	if got, err := envconfig.Required(getenv, "SET"); err != nil || got != "value" {
		t.Errorf("SET = %q, %v", got, err)
	}
	if _, err := envconfig.Required(getenv, "BLANK"); err == nil {
		t.Error("BLANK: expected error")
	}
	if _, err := envconfig.Required(getenv, "MISSING"); err == nil {
		t.Error("MISSING: expected error")
	}
}

func TestPositiveInt(t *testing.T) {
	getenv := fixedEnv(map[string]string{"OK": "7", "ZERO": "0", "BAD": "x"})
	if got, err := envconfig.PositiveInt(getenv, "OK", 1); err != nil || got != 7 {
		t.Errorf("OK = %d, %v", got, err)
	}
	if got, err := envconfig.PositiveInt(getenv, "MISSING", 3); err != nil || got != 3 {
		t.Errorf("MISSING = %d, %v", got, err)
	}
	if _, err := envconfig.PositiveInt(getenv, "ZERO", 1); err == nil {
		t.Error("ZERO: expected error")
	}
	if _, err := envconfig.PositiveInt(getenv, "BAD", 1); err == nil {
		t.Error("BAD: expected error")
	}
}

func TestPositiveInt64(t *testing.T) {
	getenv := fixedEnv(map[string]string{"OK": "1024", "NEG": "-1", "BAD": "x"})
	if got, err := envconfig.PositiveInt64(getenv, "OK", 1); err != nil || got != 1024 {
		t.Errorf("OK = %d, %v", got, err)
	}
	if got, err := envconfig.PositiveInt64(getenv, "MISSING", 5); err != nil || got != 5 {
		t.Errorf("MISSING = %d, %v", got, err)
	}
	if _, err := envconfig.PositiveInt64(getenv, "NEG", 1); err == nil {
		t.Error("NEG: expected error")
	}
	if _, err := envconfig.PositiveInt64(getenv, "BAD", 1); err == nil {
		t.Error("BAD: expected error")
	}
}

func TestShare(t *testing.T) {
	getenv := fixedEnv(map[string]string{"OK": "0.05", "WHOLE": "1", "NEG": "-0.1", "BAD": "x"})
	if got, err := envconfig.Share(getenv, "OK", 0.5); err != nil || got != 0.05 {
		t.Errorf("OK = %v, %v", got, err)
	}
	if got, err := envconfig.Share(getenv, "MISSING", 0.5); err != nil || got != 0.5 {
		t.Errorf("MISSING = %v, %v", got, err)
	}
	if _, err := envconfig.Share(getenv, "WHOLE", 0.5); err == nil {
		t.Error("WHOLE: expected error")
	}
	if _, err := envconfig.Share(getenv, "NEG", 0.5); err == nil {
		t.Error("NEG: expected error")
	}
	if _, err := envconfig.Share(getenv, "BAD", 0.5); err == nil {
		t.Error("BAD: expected error")
	}
}

func TestDuration(t *testing.T) {
	getenv := fixedEnv(map[string]string{"OK": "30s", "ZERO": "0s", "BAD": "x"})
	if got, err := envconfig.Duration(
		getenv,
		"OK",
		time.Second,
	); err != nil ||
		got != 30*time.Second {
		t.Errorf("OK = %v, %v", got, err)
	}
	if got, err := envconfig.Duration(
		getenv,
		"MISSING",
		time.Minute,
	); err != nil ||
		got != time.Minute {
		t.Errorf("MISSING = %v, %v", got, err)
	}
	if _, err := envconfig.Duration(getenv, "ZERO", time.Second); err == nil {
		t.Error("ZERO: expected error")
	}
	if _, err := envconfig.Duration(getenv, "BAD", time.Second); err == nil {
		t.Error("BAD: expected error")
	}
}

func TestNonNegativeDuration(t *testing.T) {
	getenv := fixedEnv(map[string]string{"OK": "0s", "POS": "5s", "NEG": "-1s", "BAD": "x"})
	if got, err := envconfig.NonNegativeDuration(
		getenv,
		"OK",
		time.Minute,
	); err != nil ||
		got != 0 {
		t.Errorf("OK = %v, %v", got, err)
	}
	if got, err := envconfig.NonNegativeDuration(
		getenv,
		"POS",
		time.Minute,
	); err != nil ||
		got != 5*time.Second {
		t.Errorf("POS = %v, %v", got, err)
	}
	if got, err := envconfig.NonNegativeDuration(getenv, "MISSING", 0); err != nil || got != 0 {
		t.Errorf("MISSING = %v, %v", got, err)
	}
	if got, err := envconfig.NonNegativeDuration(
		getenv,
		"MISSING",
		time.Minute,
	); err != nil ||
		got != time.Minute {
		t.Errorf("MISSING with fallback = %v, %v", got, err)
	}
	if _, err := envconfig.NonNegativeDuration(getenv, "NEG", time.Minute); err == nil {
		t.Error("NEG: expected error")
	}
	if _, err := envconfig.NonNegativeDuration(getenv, "BAD", time.Minute); err == nil {
		t.Error("BAD: expected error")
	}
}

func TestInt(t *testing.T) {
	getenv := fixedEnv(map[string]string{"OK": "-4", "BAD": "x"})
	if got, err := envconfig.Int(getenv, "OK", 1); err != nil || got != -4 {
		t.Errorf("OK = %d, %v", got, err)
	}
	if got, err := envconfig.Int(getenv, "MISSING", 9); err != nil || got != 9 {
		t.Errorf("MISSING = %d, %v", got, err)
	}
	if _, err := envconfig.Int(getenv, "BAD", 1); err == nil {
		t.Error("BAD: expected error")
	}
}

func TestNonNegativeInt(t *testing.T) {
	getenv := fixedEnv(map[string]string{"OK": "0", "NEG": "-1", "BAD": "x"})
	if got, err := envconfig.NonNegativeInt(getenv, "OK", 1); err != nil || got != 0 {
		t.Errorf("OK = %d, %v", got, err)
	}
	if got, err := envconfig.NonNegativeInt(getenv, "MISSING", 2); err != nil || got != 2 {
		t.Errorf("MISSING = %d, %v", got, err)
	}
	if _, err := envconfig.NonNegativeInt(getenv, "NEG", 1); err == nil {
		t.Error("NEG: expected error")
	}
	if _, err := envconfig.NonNegativeInt(getenv, "BAD", 1); err == nil {
		t.Error("BAD: expected error")
	}
}

func TestBool(t *testing.T) {
	getenv := fixedEnv(map[string]string{"OK": "true", "BAD": "maybe"})
	if got, err := envconfig.Bool(getenv, "OK", false); err != nil || !got {
		t.Errorf("OK = %v, %v", got, err)
	}
	if got, err := envconfig.Bool(getenv, "MISSING", true); err != nil || !got {
		t.Errorf("MISSING = %v, %v", got, err)
	}
	if _, err := envconfig.Bool(getenv, "BAD", false); err == nil {
		t.Error("BAD: expected error")
	}
}

func TestList(t *testing.T) {
	getenv := fixedEnv(map[string]string{"OK": " a , ,b ,c ", "BLANK": "  "})
	got := envconfig.List(getenv, "OK")
	want := []string{"a", "b", "c"}
	if len(got) != len(want) {
		t.Fatalf("OK = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("OK[%d] = %q, want %q", i, got[i], want[i])
		}
	}
	if envconfig.List(getenv, "BLANK") != nil {
		t.Error("BLANK: want nil")
	}
	if envconfig.List(getenv, "MISSING") != nil {
		t.Error("MISSING: want nil")
	}
}

func TestRequiredHTTPURL(t *testing.T) {
	parsed, err := envconfig.RequiredHTTPURL(
		fixedEnv(map[string]string{"PROXY": "http://proxy:3128"}), "PROXY",
	)
	if err != nil {
		t.Fatalf("required http url: %v", err)
	}
	if parsed.Host != "proxy:3128" {
		t.Errorf("host = %q, want proxy:3128", parsed.Host)
	}
}

func TestRequiredHTTPURLRejectsWhatIsNotAWebAddress(t *testing.T) {
	rejected := map[string]string{
		"unset":        "",
		"other scheme": "ftp://proxy:3128",
		"missing host": "http://",
		"unparsable":   "http://[::1",
	}
	for name, raw := range rejected {
		if _, err := envconfig.RequiredHTTPURL(
			fixedEnv(map[string]string{"PROXY": raw}), "PROXY",
		); err == nil {
			t.Errorf("%s should be rejected", name)
		}
	}
}

func TestOptionalHTTPURL(t *testing.T) {
	getenv := fixedEnv(map[string]string{"SIGNER": "http://signer:80", "BAD": "ftp://signer"})

	if parsed, err := envconfig.OptionalHTTPURL(getenv, "SIGNER"); err != nil ||
		parsed.String() != "http://signer:80" {
		t.Errorf("SIGNER = %v, %v", parsed, err)
	}
	if parsed, err := envconfig.OptionalHTTPURL(getenv, "MISSING"); err != nil || parsed != nil {
		t.Errorf("MISSING = %v, %v, want none", parsed, err)
	}
	if _, err := envconfig.OptionalHTTPURL(getenv, "BAD"); err == nil {
		t.Error("BAD: expected error")
	}
}

func TestOptionalTime(t *testing.T) {
	getenv := fixedEnv(map[string]string{"BUILT": "2026-12-23T01:43:30Z", "BAD": "yesterday"})

	want := time.Date(2026, time.December, 23, 1, 43, 30, 0, time.UTC)
	if parsed, err := envconfig.OptionalTime(getenv, "BUILT"); err != nil || !parsed.Equal(want) {
		t.Errorf("BUILT = %v, %v, want %v", parsed, err, want)
	}
	if parsed, err := envconfig.OptionalTime(getenv, "MISSING"); err != nil || !parsed.IsZero() {
		t.Errorf("MISSING = %v, %v, want none", parsed, err)
	}
	if _, err := envconfig.OptionalTime(getenv, "BAD"); err == nil {
		t.Error("BAD: expected error")
	}
}

func TestByteSize(t *testing.T) {
	units := []struct {
		raw  string
		want int64
	}{
		{"1B", 1},
		{"2KB", 2 << 10},
		{"3MB", 3 << 20},
		{"4GB", 4 << 30},
		{"1TB", 1 << 40},
		{" 5 MB ", 5 << 20},
		{"0B", 0},
	}
	for _, unit := range units {
		getenv := fixedEnv(map[string]string{"QUOTA": unit.raw})
		if got, err := envconfig.ByteSize(getenv, "QUOTA", "1GB"); err != nil || got != unit.want {
			t.Errorf("%q = %d, %v, want %d", unit.raw, got, err, unit.want)
		}
	}

	blank := fixedEnv(map[string]string{"BLANK": "  "})
	if got, err := envconfig.ByteSize(blank, "BLANK", "2KB"); err != nil || got != 2<<10 {
		t.Errorf("BLANK = %d, %v, want %d", got, err, 2<<10)
	}
	if got, err := envconfig.ByteSize(blank, "MISSING", "1TB"); err != nil || got != 1<<40 {
		t.Errorf("MISSING = %d, %v, want %d", got, err, int64(1)<<40)
	}
	if _, err := envconfig.ByteSize(blank, "MISSING", "nonsense"); err == nil {
		t.Error("bad fallback: expected error")
	}

	for _, raw := range []string{"100", "xxKB", "-1GB"} {
		getenv := fixedEnv(map[string]string{"QUOTA": raw})
		if _, err := envconfig.ByteSize(getenv, "QUOTA", "1GB"); err == nil {
			t.Errorf("%q: expected error", raw)
		}
	}
}
