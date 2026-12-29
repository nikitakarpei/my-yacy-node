package sourcecontract_test

import (
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/sourcecontract"
)

func TestFailureOfAnAnswer(t *testing.T) {
	for name, answer := range map[string]struct {
		failure string
		answer  sourcecontract.Answer
	}{
		"answered":     {"", sourcecontract.Answer{Status: 200}},
		"refused":      {"status 429", sourcecontract.Answer{Status: 429}},
		"not answered": {"timeout", sourcecontract.Answer{NoAnswerReason: "timeout"}},
	} {
		t.Run(name, func(t *testing.T) {
			if failure := answer.answer.Failure(); failure != answer.failure {
				t.Errorf("Failure = %q, want %q", failure, answer.failure)
			}
		})
	}
}
