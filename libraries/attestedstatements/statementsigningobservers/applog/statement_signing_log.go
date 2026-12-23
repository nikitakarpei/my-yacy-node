// Package applog writes each failure to get an answer from a statement signer to the application
// log.
package applog

import (
	"context"
	"log/slog"
)

const (
	msgStatementNotSigned  = "statement signer gave no signature, statement not signed"
	msgSignatureNotChecked = "statement signer did not check a signature, signature not accepted"
)

type StatementSigningLog struct{}

func (StatementSigningLog) StatementNotSigned(ctx context.Context, cause error) {
	slog.WarnContext(ctx, msgStatementNotSigned, slog.Any("error", cause))
}

func (StatementSigningLog) SignatureNotChecked(ctx context.Context, cause error) {
	slog.WarnContext(ctx, msgSignatureNotChecked, slog.Any("error", cause))
}
