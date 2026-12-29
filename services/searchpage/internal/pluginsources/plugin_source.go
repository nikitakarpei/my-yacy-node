// Package pluginsources searches a source through its plugin. The plugin plans the requests of a
// search step by step, the endpoint of the source answers them, and the plugin reads the answers.
// A source that asks for a pause is not asked again before the pause ends.
package pluginsources

import (
	"context"
	"encoding/json"
	"net/url"
	"sync"
	"time"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pluginacceptance"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchqueries"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchresults"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourcecontract"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourceendpoints"
)

const (
	stepLimit       = 10
	requestLimit    = 20
	answerByteLimit = 2 << 20
)

type SourceEndpoint interface {
	AnswerTo(
		ctx context.Context,
		request sourcecontract.Request,
		allowance *sourceendpoints.SearchAllowance,
	) sourcecontract.Answer
}

type Clock interface {
	Now() time.Time
}

type Observer interface {
	SourceFailed(ctx context.Context, failure string)
	SourceGaveOnlyPart(ctx context.Context, failure string)
	ResultsDropped(ctx context.Context, count int)
}

type Configuration struct {
	Address         string
	CredentialNames sourcecontract.CredentialNames
	Settings        json.RawMessage
	Depth           int
	Deadline        time.Duration
}

type PluginSource struct {
	pauseEnd      time.Time
	program       pluginacceptance.PluginProgram
	endpoint      SourceEndpoint
	clock         Clock
	observer      Observer
	configuration Configuration
	pauseMutex    sync.Mutex
}

func New(
	program pluginacceptance.PluginProgram,
	endpoint SourceEndpoint,
	configuration Configuration,
	clock Clock,
	observer Observer,
) *PluginSource {
	return &PluginSource{
		program:       program,
		endpoint:      endpoint,
		configuration: configuration,
		clock:         clock,
		observer:      observer,
	}
}

func (s *PluginSource) AcceptPlugin(ctx context.Context) error {
	return pluginacceptance.Accept(
		ctx,
		s.program,
		pluginacceptance.Contract{
			Kind:     sourcecontract.Kind,
			Versions: []int{sourcecontract.Version},
		},
		sourcecontract.Configuration{
			Address:         s.configuration.Address,
			Settings:        s.configuration.Settings,
			CredentialNames: s.configuration.CredentialNames,
		},
	)
}

func (s *PluginSource) ReportFor(
	ctx context.Context,
	search searchqueries.Search,
) searchresults.SourceReport {
	if pauseEnd, paused := s.currentPause(); paused {
		return searchresults.SourceReport{State: searchresults.SourcePause, PauseEnd: pauseEnd}
	}
	progress, answered := s.answeredProgressOf(ctx, search)
	if !answered {
		return searchresults.SourceReport{State: searchresults.SourceFailure}
	}
	var findings sourcecontract.Findings
	if !s.program.Run(ctx, sourcecontract.ReadAnswersCommand, progress, &findings) {
		return searchresults.SourceReport{State: searchresults.SourceFailure}
	}
	return s.reportFrom(ctx, findings)
}

func (s *PluginSource) currentPause() (time.Time, bool) {
	s.pauseMutex.Lock()
	defer s.pauseMutex.Unlock()
	return s.pauseEnd, s.clock.Now().Before(s.pauseEnd)
}

func (s *PluginSource) answeredProgressOf(
	ctx context.Context,
	search searchqueries.Search,
) (sourcecontract.SearchProgress, bool) {
	ctx, cancel := context.WithTimeout(ctx, s.configuration.Deadline)
	defer cancel()
	allowance := sourceendpoints.SearchAllowanceOf(requestLimit, answerByteLimit)
	progress := sourcecontract.SearchProgress{
		Address:  s.configuration.Address,
		Settings: s.configuration.Settings,
		Search:   sourcecontract.Search{Words: search.Words, Language: search.Language},
		Depth:    s.configuration.Depth,
		Answers:  [][]sourcecontract.Answer{},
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

func (s *PluginSource) answersTo(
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

func (s *PluginSource) reportFrom(
	ctx context.Context,
	findings sourcecontract.Findings,
) searchresults.SourceReport {
	results := s.usableResultsOf(ctx, findings)
	switch {
	case findings.Failure == "":
		return searchresults.SourceReport{State: searchresults.AllResults, Results: results}
	case len(results) > 0:
		s.observer.SourceGaveOnlyPart(ctx, findings.Failure)
		return searchresults.SourceReport{State: searchresults.PartOfResults, Results: results}
	default:
		s.observer.SourceFailed(ctx, findings.Failure)
		s.pauseFor(time.Duration(findings.RetryAfter) * time.Second)
		return searchresults.SourceReport{State: searchresults.SourceFailure}
	}
}

func (s *PluginSource) usableResultsOf(
	ctx context.Context,
	findings sourcecontract.Findings,
) []searchresults.Result {
	results := make([]searchresults.Result, 0, len(findings.Results))
	for _, result := range findings.Results {
		if isWebAddress(result.Address) {
			results = append(results, searchresults.Result(result))
		}
	}
	if dropped := len(findings.Results) - len(results); dropped > 0 {
		s.observer.ResultsDropped(ctx, dropped)
	}
	return results[:min(len(results), s.configuration.Depth)]
}

func isWebAddress(address string) bool {
	parsedAddress, err := url.Parse(address)
	return err == nil && parsedAddress.Host != "" &&
		(parsedAddress.Scheme == "http" || parsedAddress.Scheme == "https")
}

func (s *PluginSource) pauseFor(duration time.Duration) {
	s.pauseMutex.Lock()
	defer s.pauseMutex.Unlock()
	s.pauseEnd = s.clock.Now().Add(duration)
}
