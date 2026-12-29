package pluginsources_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginsources"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourceendpoints"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourcepauses"
	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/plugincommands"
	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/sourcecontract"
	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/sourceprogram"
)

type pagedPlugin struct {
	findings    sourcecontract.Findings
	rejection   string
	pagesOfStep []int
}

func (p pagedPlugin) ConfigurationFailureOf(sourcecontract.Configuration) string {
	return p.rejection
}

func (p pagedPlugin) RequestsFor(progress sourcecontract.SearchProgress) []sourcecontract.Request {
	if len(progress.Answers) == len(p.pagesOfStep) {
		return nil
	}
	requests := make([]sourcecontract.Request, p.pagesOfStep[len(progress.Answers)])
	for index := range requests {
		requests[index].Path = fmt.Sprintf(
			"/%s/%d/%d", progress.Search.Text(), len(progress.Answers), index,
		)
	}
	return requests
}

func (p pagedPlugin) FindingsFrom(progress sourcecontract.SearchProgress) sourcecontract.Findings {
	findings := p.findings
	for _, answers := range progress.Answers {
		for _, answer := range answers {
			if answer.NoAnswerReason != "" {
				findings.Failure = answer.NoAnswerReason
				continue
			}
			findings.Results = append(
				findings.Results, sourcecontract.Result{Address: string(answer.Body)},
			)
		}
	}
	return findings
}

type goProgram struct {
	commands map[string]plugincommands.Command
}

func (p goProgram) Run(ctx context.Context, command string, input any, output any) bool {
	var document, answer bytes.Buffer
	return ctx.Err() == nil && json.NewEncoder(&document).Encode(input) == nil &&
		plugincommands.Run(p.commands, []string{command}, &document, &answer) == nil &&
		json.Unmarshal(answer.Bytes(), output) == nil
}

type webEndpoint struct{ silentPath string }

func (e webEndpoint) AnswerTo(
	ctx context.Context,
	request sourcecontract.Request,
	_ *sourceendpoints.SearchAllowance,
) sourcecontract.Answer {
	if request.Path == e.silentPath {
		<-ctx.Done()
		return sourcecontract.Answer{NoAnswerReason: sourcecontract.TimeoutReason}
	}
	return sourcecontract.Answer{Status: 200, Body: []byte("https://web.example" + request.Path)}
}

type countingEndpoint struct{ requests int }

func (e *countingEndpoint) AnswerTo(
	context.Context, sourcecontract.Request, *sourceendpoints.SearchAllowance,
) sourcecontract.Answer {
	e.requests++
	return sourcecontract.Answer{Status: 200}
}

type adjustableClock struct{ now time.Time }

func (c *adjustableClock) Now() time.Time { return c.now }

type recordingObserver struct{ reports []string }

func (o *recordingObserver) SourceFailed(_ context.Context, failure string) {
	o.reports = append(o.reports, "failed: "+failure)
}

func (o *recordingObserver) SourceGaveOnlyPart(_ context.Context, failure string) {
	o.reports = append(o.reports, "part: "+failure)
}

func (o *recordingObserver) ResultsDropped(_ context.Context, count int) {
	o.reports = append(o.reports, fmt.Sprintf("dropped: %d", count))
}

type sourceSetup struct {
	endpoint pluginsources.SourceEndpoint
	clock    adjustableClock
	observer recordingObserver
}

func (s *sourceSetup) sourceWith(plugin pagedPlugin) *pluginsources.PluginSource {
	return pluginsources.New(
		goProgram{commands: sourceprogram.CommandsOf(plugin)},
		s.endpoint,
		pluginsources.Configuration{Depth: 3, Deadline: time.Minute},
		sourcepauses.New(&s.clock),
		&s.observer,
	)
}

var search = searchqueries.Search{Words: []string{"word"}}

func addressesOf(report searchresults.SourceReport) []string {
	addresses := make([]string, 0, len(report.Results))
	for _, result := range report.Results {
		addresses = append(addresses, result.Address)
	}
	return addresses
}

func TestReportForAsksStepByStepAndKeepsTheOrderDownToTheDepth(t *testing.T) {
	setup := &sourceSetup{endpoint: webEndpoint{}}

	report := setup.sourceWith(pagedPlugin{pagesOfStep: []int{1, 3}}).
		ReportFor(t.Context(), search)

	want := []string{
		"https://web.example/word/0/0", "https://web.example/word/1/0",
		"https://web.example/word/1/1",
	}
	if !reflect.DeepEqual(addressesOf(report), want) || report.State != searchresults.AllResults {
		t.Errorf("report = %+v, want %v", report, want)
	}
}

func TestReportForKeepsTheResultsFromBeforeTheDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setup := &sourceSetup{endpoint: webEndpoint{silentPath: "/word/1/0"}}

		report := setup.sourceWith(pagedPlugin{pagesOfStep: []int{1, 1, 1}}).
			ReportFor(t.Context(), search)

		if report.State != searchresults.PartOfResults || len(report.Results) != 1 ||
			!reflect.DeepEqual(setup.observer.reports, []string{"part: timeout"}) {
			t.Errorf("report = %+v, observed %v", report, setup.observer.reports)
		}
	})
}

func TestReportForStopsAPluginThatNeverStopsAsking(t *testing.T) {
	endpoint := &countingEndpoint{}
	source := (&sourceSetup{endpoint: endpoint}).
		sourceWith(pagedPlugin{pagesOfStep: slices.Repeat([]int{1}, 100)})

	source.ReportFor(t.Context(), search)

	if endpoint.requests != 10 {
		t.Errorf("sent %d requests, want one for each of 10 steps", endpoint.requests)
	}
}

func TestReportForDropsResultsWithoutAWebAddress(t *testing.T) {
	setup := &sourceSetup{}

	report := setup.sourceWith(pagedPlugin{findings: sourcecontract.Findings{
		Results: []sourcecontract.Result{
			{Address: "/relative"}, {Address: "ftp://a.example/"}, {Address: "http://b.example/"},
		},
	}}).ReportFor(t.Context(), search)

	if !reflect.DeepEqual(addressesOf(report), []string{"http://b.example/"}) ||
		!reflect.DeepEqual(setup.observer.reports, []string{"dropped: 2"}) {
		t.Errorf("report = %+v, observed %v", report, setup.observer.reports)
	}
}

func TestReportForPausesAFailedSourceForAsLongAsItAsks(t *testing.T) {
	setup := &sourceSetup{clock: adjustableClock{now: time.Unix(1000, 0)}}
	source := setup.sourceWith(pagedPlugin{
		findings: sourcecontract.Findings{Failure: "quota", RetryAfter: 30},
	})

	failure := source.ReportFor(t.Context(), search)
	setup.clock.now = time.Unix(1029, 0)
	pause := source.ReportFor(t.Context(), search)
	setup.clock.now = time.Unix(1030, 0)
	afterPause := source.ReportFor(t.Context(), search)

	if failure.State != searchresults.SourceFailure ||
		pause.State != searchresults.SourcePause || !pause.PauseEnd.Equal(time.Unix(1030, 0)) ||
		afterPause.State != searchresults.SourceFailure {
		t.Errorf("reports = %+v, %+v, %+v", failure, pause, afterPause)
	}
	if !reflect.DeepEqual(setup.observer.reports, []string{"failed: quota", "failed: quota"}) {
		t.Errorf("observed %v, want two failures", setup.observer.reports)
	}
}

func TestReportForFailsWhenTheSearchEndsBeforeTheFirstAnswer(t *testing.T) {
	source := (&sourceSetup{}).sourceWith(pagedPlugin{pagesOfStep: []int{1}})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if report := source.ReportFor(ctx, search); report.State != searchresults.SourceFailure {
		t.Errorf("report = %+v, want a failure", report)
	}
}

func TestAcceptPluginAsksThePluginAboutItsConfiguration(t *testing.T) {
	setup := &sourceSetup{}
	if err := setup.sourceWith(pagedPlugin{}).AcceptPlugin(t.Context()); err != nil {
		t.Errorf("AcceptPlugin = %v, want the plugin accepted", err)
	}
	if err := setup.sourceWith(pagedPlugin{rejection: "no address"}).
		AcceptPlugin(t.Context()); err == nil {
		t.Error("AcceptPlugin = nil, want the rejection")
	}
}
