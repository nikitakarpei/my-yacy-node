// Package sourcecontract holds the vocabulary between searchpage and its source plugins. A plugin
// plans the requests of a search step by step and reads the answers that searchpage got for them.
package sourcecontract

import (
	"encoding/json"
	"strconv"
	"strings"
)

const (
	Kind    = "source"
	Version = 1

	PlanRequestsCommand = "plan_requests"
	ReadAnswersCommand  = "read_answers"
)

const (
	TimeoutReason           = "timeout"
	ConnectionFailureReason = "connection_failure"
	SizeLimitReason         = "size_limit"
	RequestLimitReason      = "request_limit"
)

const (
	GetMethod = "GET"

	statusOK = 200
)

type Configuration struct {
	CredentialNames CredentialNames `json:"credential_names"`
	Address         string          `json:"address"`
	Settings        json.RawMessage `json:"settings,omitempty"`
}

type CredentialNames struct {
	Headers []string `json:"headers"`
	Query   []string `json:"query"`
}

type SearchProgress struct {
	Address  string          `json:"address"`
	Settings json.RawMessage `json:"settings,omitempty"`
	Search   Search          `json:"search"`
	Answers  [][]Answer      `json:"answers"`
	Depth    int             `json:"depth"`
}

type Search struct {
	Language string   `json:"language"`
	Words    []string `json:"words"`
}

type RequestPlan struct {
	Requests []Request `json:"requests"`
}

type Request struct {
	Query   map[string][]string `json:"query,omitempty"`
	Headers map[string][]string `json:"headers,omitempty"`
	Method  string              `json:"method"`
	Path    string              `json:"path"`
	Body    string              `json:"body,omitempty"`
}

type Answer struct {
	Headers        map[string][]string `json:"headers,omitempty"`
	NoAnswerReason string              `json:"no_answer_reason,omitempty"`
	Body           []byte              `json:"body,omitempty"`
	Status         int                 `json:"status,omitempty"`
}

type Findings struct {
	Failure    string   `json:"failure,omitempty"`
	Results    []Result `json:"results"`
	RetryAfter int      `json:"retry_after,omitempty"`
}

type Result struct {
	Title           string `json:"title"`
	Address         string `json:"address"`
	Snippet         string `json:"snippet"`
	PublicationDate string `json:"publication_date,omitempty"`
}

func (s Search) Text() string {
	return strings.Join(s.Words, " ")
}

func (a Answer) Failure() string {
	switch {
	case a.NoAnswerReason != "":
		return a.NoAnswerReason
	case a.Status != statusOK:
		return "status " + strconv.Itoa(a.Status)
	default:
		return ""
	}
}
