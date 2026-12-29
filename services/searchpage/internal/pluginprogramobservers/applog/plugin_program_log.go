// Package applog reports to the service log the runs of plugin programs that failed and what the
// programs write about themselves.
package applog

import (
	"context"
	"log/slog"
)

const (
	msgRunFailed          = "plugin run failed"
	msgDiagnosticsWritten = "plugin wrote diagnostics"
	msgUnknownFieldGiven  = "plugin gave a field that searchpage does not know"
)

type PluginProgramLog struct{}

func (PluginProgramLog) RunFailed(
	ctx context.Context,
	program string,
	command string,
	err error,
) {
	slog.WarnContext(ctx, msgRunFailed,
		slog.String("plugin", program), slog.String("command", command), slog.Any("error", err))
}

func (PluginProgramLog) DiagnosticsWritten(
	ctx context.Context,
	program string,
	command string,
	diagnostics string,
) {
	slog.DebugContext(ctx, msgDiagnosticsWritten,
		slog.String("plugin", program), slog.String("command", command),
		slog.String("diagnostics", diagnostics))
}

func (PluginProgramLog) UnknownFieldGiven(
	ctx context.Context,
	program string,
	command string,
	err error,
) {
	slog.WarnContext(ctx, msgUnknownFieldGiven,
		slog.String("plugin", program), slog.String("command", command), slog.Any("error", err))
}
