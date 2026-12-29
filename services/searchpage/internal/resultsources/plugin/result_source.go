// Package plugin searches a source through its plugin. The plugin plans the requests of a
// search step by step, the endpoint of the source answers them, and the plugin reads the answers.
// A source that asks for a pause is not asked again before the pause ends.
package plugin

import (
	"context"
	"encoding/json"
	"net/url"
	"sync"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourceendpoints"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourcepauses"
	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/sourcecontract"
)

const (
	stepLimit       = 10
	requestLimit    = 20
	answerByteLimit = 2 << 20
)

type PluginProgram interface {
	Run(ctx context.Context, command string, input any, output any) bool
}

type SourceEndpoint interface {
	AnswerTo(
		ctx context.Context,
		request sourcecontract.Request,
		allowance *sourceendpoints.SearchAllowance,
	) sourcecontract.Answer
}

type Observer interface {
	SourceFailed(ctx context.Context, failure string)
	SourceGaveOnlyPart(ctx context.Context, failure string)
	ResultsDropped(ctx context.Context, amount int)
}

type Configuration struct {
	URL         string
	Settings    json.RawMessage
	ResultLimit int
	Deadline    time.Duration
}

type ResultSource struct {
	program       PluginProgram
	endpoint      SourceEndpoint
	pause         *sourcepauses.SourcePause
	observer      Observer
	configuration Configuration
}

func New(
	program PluginProgram,
	endpoint SourceEndpoint,
	configuration Configuration,
	pause *sourcepauses.SourcePause,
	observer Observer,
) *ResultSource {
	return &ResultSource{
		program:       program,
		endpoint:      endpoint,
		configuration: configuration,
		pause:         pause,
		observer:      observer,
	}
}

func (s *ResultSource) ReportFor(
	ctx context.Context,
	search searchqueries.Search,
) searchresults.SourceReport {
	if pauseEnd, paused := s.pause.End(); paused {
		return searchresults.SourceReport{State: searchresults.SourcePaused, PauseEnd: pauseEnd}
	}
	progress, planned := s.progressAfterStepsOf(ctx, search)
	if !planned {
		return searchresults.SourceReport{State: searchresults.SourceFailed}
	}
	var findings sourcecontract.Findings
	if !s.program.Run(ctx, sourcecontract.ReadAnswersCommand, progress, &findings) {
		return searchresults.SourceReport{State: searchresults.SourceFailed}
	}
	return s.reportFrom(ctx, findings)
}

func (s *ResultSource) progressAfterStepsOf(
	ctx context.Context,
	search searchqueries.Search,
) (sourcecontract.SearchProgress, bool) {
	ctx, cancel := context.WithTimeout(ctx, s.configuration.Deadline)
	defer cancel()
	allowance := sourceendpoints.SearchAllowanceFrom(requestLimit, answerByteLimit)
	progress := sourcecontract.SearchProgress{
		URL:         s.configuration.URL,
		Settings:    s.configuration.Settings,
		Search:      sourcecontract.Search{Words: search.Words, Language: search.Language},
		ResultLimit: s.configuration.ResultLimit,
		Answers:     [][]sourcecontract.Answer{},
	}
	for range stepLimit {
		var plan sourcecontract.RequestPlan
		if !s.program.Run(ctx, sourcecontract.PlanRequestsCommand, progress, &plan) {
			return progress, ctx.Err() != nil && len(progress.Answers) > 0
		}
		if len(plan.Requests) == 0 {
			break
		}
		progress.Answers = append(progress.Answers, s.answersTo(ctx, plan.Requests, allowance))
		if ctx.Err() != nil {
			break
		}
	}
	return progress, true
}

func (s *ResultSource) answersTo(
	ctx context.Context,
	requests []sourcecontract.Request,
	allowance *sourceendpoints.SearchAllowance,
) []sourcecontract.Answer {
	answers := make([]sourcecontract.Answer, len(requests))
	var asks sync.WaitGroup
	for index, request := range requests {
		asks.Go(func() { answers[index] = s.endpoint.AnswerTo(ctx, request, allowance) })
	}
	asks.Wait()
	return answers
}

func (s *ResultSource) reportFrom(
	ctx context.Context,
	findings sourcecontract.Findings,
) searchresults.SourceReport {
	results := s.usableResultsOf(ctx, findings)
	switch {
	case findings.Failure == "":
		return searchresults.SourceReport{State: searchresults.SourceComplete, Results: results}
	case len(results) > 0:
		s.observer.SourceGaveOnlyPart(ctx, findings.Failure)
		return searchresults.SourceReport{State: searchresults.SourceIncomplete, Results: results}
	default:
		s.observer.SourceFailed(ctx, findings.Failure)
		s.pause.LastAtLeast(time.Duration(findings.PauseSeconds) * time.Second)
		return searchresults.SourceReport{State: searchresults.SourceFailed}
	}
}

func (s *ResultSource) usableResultsOf(
	ctx context.Context,
	findings sourcecontract.Findings,
) []searchresults.Result {
	results := make([]searchresults.Result, 0, len(findings.Results))
	for _, result := range findings.Results {
		if isWebURL(result.URL) {
			results = append(results, searchresults.Result(result))
		}
	}
	if dropped := len(findings.Results) - len(results); dropped > 0 {
		s.observer.ResultsDropped(ctx, dropped)
	}
	return results[:min(len(results), s.configuration.ResultLimit)]
}

func isWebURL(resultURL string) bool {
	parsedURL, err := url.Parse(resultURL)
	return err == nil && parsedURL.Host != "" &&
		(parsedURL.Scheme == "http" || parsedURL.Scheme == "https")
}
