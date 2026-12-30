package plugin_test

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

	resultsourcesplugin "github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/resultsources/plugin"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourceendpoints"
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

func (p pagedPlugin) NextRequestsFor(
	progress sourcecontract.SearchProgress,
) []sourcecontract.Request {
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
				findings.Results, sourcecontract.Result{URL: string(answer.Body)},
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

type recordingObserver struct{ reports []string }

func (o *recordingObserver) SourceFailed(_ context.Context, failure string) {
	o.reports = append(o.reports, "failed: "+failure)
}

func (o *recordingObserver) SourceGaveOnlyPart(_ context.Context, failure string) {
	o.reports = append(o.reports, "part: "+failure)
}

func (o *recordingObserver) ResultsDropped(_ context.Context, amount int) {
	o.reports = append(o.reports, fmt.Sprintf("dropped: %d", amount))
}

type sourceSetup struct {
	endpoint resultsourcesplugin.SourceEndpoint
	observer recordingObserver
}

func (s *sourceSetup) sourceWith(plugin pagedPlugin) *resultsourcesplugin.ResultSource {
	return resultsourcesplugin.New(
		goProgram{commands: sourceprogram.CommandsOf(plugin)},
		s.endpoint,
		resultsourcesplugin.Configuration{ResultLimit: 3, Deadline: time.Minute},
		&s.observer,
	)
}

var search = searchqueries.Search{Words: []string{"word"}}

func urlsOf(report searchresults.SourceReport) []string {
	urls := make([]string, 0, len(report.Results))
	for _, result := range report.Results {
		urls = append(urls, result.URL)
	}
	return urls
}

func TestReportForAsksStepByStepAndKeepsTheOrder(t *testing.T) {
	setup := &sourceSetup{endpoint: webEndpoint{}}

	report := setup.sourceWith(pagedPlugin{pagesOfStep: []int{1, 3}}).
		ReportFor(t.Context(), search)

	want := []string{
		"https://web.example/word/0/0", "https://web.example/word/1/0",
		"https://web.example/word/1/1", "https://web.example/word/1/2",
	}
	if !reflect.DeepEqual(urlsOf(report), want) || report.State != searchresults.SourceComplete {
		t.Errorf("report = %+v, want %v", report, want)
	}
}

type searchEchoingPlugin struct{ pagedPlugin }

func (searchEchoingPlugin) FindingsFrom(
	progress sourcecontract.SearchProgress,
) sourcecontract.Findings {
	search := progress.Search
	return sourcecontract.Findings{Results: []sourcecontract.Result{{
		URL: "https://" + search.Site + "/" + search.Language + "/" + search.Text(),
	}}}
}

func TestReportForTellsThePluginTheWholeSearch(t *testing.T) {
	source := resultsourcesplugin.New(
		goProgram{commands: sourceprogram.CommandsOf(searchEchoingPlugin{})},
		webEndpoint{},
		resultsourcesplugin.Configuration{ResultLimit: 3, Deadline: time.Minute},
		&recordingObserver{},
	)

	report := source.ReportFor(
		t.Context(), searchqueries.SearchFrom("word site:docs.example.com :de", "", nil),
	)

	if want := []string{"https://docs.example.com/de/word"}; !slices.Equal(urlsOf(report), want) {
		t.Errorf("the plugin got the search %v, want %v", urlsOf(report), want)
	}
}

func TestReportForKeepsTheResultsFromBeforeTheDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setup := &sourceSetup{endpoint: webEndpoint{silentPath: "/word/1/0"}}

		report := setup.sourceWith(pagedPlugin{pagesOfStep: []int{1, 1, 1}}).
			ReportFor(t.Context(), search)

		if report.State != searchresults.SourceIncomplete || len(report.Results) != 1 ||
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

func TestReportForDropsResultsWithoutAWebURL(t *testing.T) {
	setup := &sourceSetup{}

	report := setup.sourceWith(pagedPlugin{findings: sourcecontract.Findings{
		Results: []sourcecontract.Result{
			{URL: "/relative"}, {URL: "ftp://a.example/"}, {URL: "http://b.example/"},
		},
	}}).ReportFor(t.Context(), search)

	if !reflect.DeepEqual(urlsOf(report), []string{"http://b.example/"}) ||
		!reflect.DeepEqual(setup.observer.reports, []string{"dropped: 2"}) {
		t.Errorf("report = %+v, observed %v", report, setup.observer.reports)
	}
}

func TestReportForGivesThePauseThatAFailedSourceAsksFor(t *testing.T) {
	setup := &sourceSetup{}

	report := setup.sourceWith(pagedPlugin{
		findings: sourcecontract.Findings{Failure: "quota", PauseSeconds: 30},
	}).ReportFor(t.Context(), search)

	if report.State != searchresults.SourceFailed || report.AskedPause != 30*time.Second ||
		!reflect.DeepEqual(setup.observer.reports, []string{"failed: quota"}) {
		t.Errorf("report = %+v, observed %v", report, setup.observer.reports)
	}
}

func TestReportForFailsWhenTheSearchEndsBeforeTheFirstAnswer(t *testing.T) {
	source := (&sourceSetup{}).sourceWith(pagedPlugin{pagesOfStep: []int{1}})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if report := source.ReportFor(ctx, search); report.State != searchresults.SourceFailed {
		t.Errorf("report = %+v, want a failure", report)
	}
}
