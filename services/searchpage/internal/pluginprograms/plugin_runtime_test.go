package pluginprograms_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginprograms"
)

const programName = "testprogram"

var cacheDirectory string

func TestMain(m *testing.M) {
	directory, err := os.MkdirTemp("", programName)
	if err != nil {
		panic(err)
	}
	cacheDirectory = directory
	exitCode := m.Run()
	_ = os.RemoveAll(directory)
	os.Exit(exitCode)
}

type document struct {
	Text string `json:"text"`
}

type recordingObserver struct {
	mutex         sync.Mutex
	failures      []string
	diagnostics   []string
	unknownFields []string
}

func (o *recordingObserver) RunFailed(_ context.Context, program, command string, err error) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.failures = append(o.failures, program+" "+command+": "+err.Error())
}

func (o *recordingObserver) DiagnosticsWritten(_ context.Context, _, _, diagnostics string) {
	o.diagnostics = append(o.diagnostics, diagnostics)
}

func (o *recordingObserver) UnknownFieldGiven(_ context.Context, _, _ string, err error) {
	o.unknownFields = append(o.unknownFields, err.Error())
}

func TestRunGivesTheDocumentThatTheProgramWrites(t *testing.T) {
	observer := &recordingObserver{}
	program := testProgram(t, observer)

	var runs sync.WaitGroup
	for _, text := range []string{"first", "second", "third"} {
		runs.Go(func() {
			var output document
			if ran := program.Run(
				t.Context(),
				"repeat_input",
				document{Text: text},
				&output,
			); !ran ||
				output.Text != text {
				t.Errorf("Run = %+v, %t, want %q", output, ran, text)
			}
		})
	}
	runs.Wait()

	if program.Name() != programName || len(observer.failures) != 0 {
		t.Errorf("program %q reported %v, want no failure", program.Name(), observer.failures)
	}
}

func TestRunReportsAProgramThatGivesNoDocument(t *testing.T) {
	for _, command := range []string{
		"write_no_json", "exit_with_failure", "run_without_end", "write_without_end",
		"fill_memory", "write_nothing",
	} {
		t.Run(command, func(t *testing.T) {
			observer := &recordingObserver{}
			program := testProgram(t, observer)

			var output document
			if program.Run(t.Context(), command, document{}, &output) {
				t.Errorf("Run = %+v, want a failed run", output)
			}

			if len(observer.failures) != 1 ||
				!strings.HasPrefix(observer.failures[0], programName+" "+command) {
				t.Errorf("failures = %v, want one of %s", observer.failures, command)
			}
		})
	}
}

func TestRunReportsAnUnknownFieldAndKeepsTheKnownOnes(t *testing.T) {
	observer := &recordingObserver{}

	var output document
	ran := testProgram(t, observer).Run(t.Context(), "write_unknown_field", document{}, &output)

	if !ran || output.Text != "known" {
		t.Errorf("Run = %+v, %t, want the known field", output, ran)
	}
	if len(observer.unknownFields) != 1 || !strings.Contains(observer.unknownFields[0], "color") {
		t.Errorf("unknown fields = %v, want color", observer.unknownFields)
	}
}

func TestRunReportsWhatTheProgramWritesAboutItself(t *testing.T) {
	observer := &recordingObserver{}

	testProgram(t, observer).Run(t.Context(), "write_diagnostics", document{}, &document{})

	if len(observer.diagnostics) != 1 || observer.diagnostics[0] != "looked around" {
		t.Errorf("diagnostics = %v, want the text of the program", observer.diagnostics)
	}
}

func TestRunGivesTheProgramOnlyARealClockAndRealRandomness(t *testing.T) {
	program := testProgram(t, &recordingObserver{})

	var first, second document
	program.Run(t.Context(), "describe_surroundings", document{}, &first)
	program.Run(t.Context(), "describe_surroundings", document{}, &second)

	if !strings.HasPrefix(first.Text, "environment 0, files false, year true") {
		t.Errorf("surroundings = %q, want a clock and nothing else", first.Text)
	}
	if first.Text == second.Text {
		t.Errorf("both runs drew %q, want different randomness", first.Text)
	}
}

func TestRunReportsAnInputThatItCannotWrite(t *testing.T) {
	observer := &recordingObserver{}

	if testProgram(t, observer).Run(t.Context(), "repeat_input", func() {}, &document{}) {
		t.Error("Run ran with an input that is no document")
	}

	if len(observer.failures) != 1 {
		t.Errorf("failures = %v, want one", observer.failures)
	}
}

func TestProgramFromRefusesAModuleThatIsNotWebAssembly(t *testing.T) {
	_, err := runtimeWith(t, &recordingObserver{}).
		ProgramFrom(t.Context(), "broken", []byte("not a module"))

	if err == nil || !strings.Contains(err.Error(), "broken") {
		t.Errorf("ProgramFrom = %v, want the plugin named", err)
	}
}

func TestNewRefusesACacheDirectoryThatIsAFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatalf("write the file: %v", err)
	}

	if _, err := pluginprograms.New(
		t.Context(), pluginprograms.RunLimits{}, file, &recordingObserver{},
	); err == nil {
		t.Error("New = nil, want the cache directory refused")
	}
}

func runtimeWith(t *testing.T, observer pluginprograms.Observer) *pluginprograms.PluginRuntime {
	t.Helper()
	runtime, err := pluginprograms.New(t.Context(), pluginprograms.RunLimits{
		Duration: 2 * time.Second, MemoryMebibytes: 64, OutputBytes: 1 << 20,
	}, cacheDirectory, observer)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() {
		if err := runtime.Close(context.Background()); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	return runtime
}

func testProgram(t *testing.T, observer pluginprograms.Observer) *pluginprograms.Program {
	t.Helper()
	program, err := runtimeWith(t, observer).ProgramFrom(t.Context(), programName, testModule(t))
	if err != nil {
		t.Fatalf("ProgramFrom: %v", err)
	}
	return program
}

func testModule(t *testing.T) []byte {
	t.Helper()
	path := filepath.Join(t.TempDir(), "module.wasm")
	//nolint:gosec // G204: the only variable part is a temporary path.
	build := exec.CommandContext(
		t.Context(), "go", "build", "-o", path, "./testdata/testprogram",
	)
	build.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm", "GOFLAGS=")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build the test program: %v\n%s", err, output)
	}
	module, err := os.ReadFile(path) //nolint:gosec // G304: the path is a temporary one.
	if err != nil {
		t.Fatalf("read the test program: %v", err)
	}
	return module
}
