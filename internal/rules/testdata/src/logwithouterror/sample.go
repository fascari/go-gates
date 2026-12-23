package logwithouterror

import (
	"context"
	"errors"
	"log"
	"log/slog"
)

var errStorage = errors.New("storage")

func lost(logger *slog.Logger, err error) error {
	if err != nil {
		logger.Error("list loans", "reason", "storage") // want "failure logged without its error"
		return errStorage
	}
	return nil
}

func lostWithContext(ctx context.Context, err error, loud bool) {
	if err != nil && loud {
		slog.WarnContext(ctx, "list loans") // want "failure logged without its error"
	}
}

func lostInABranch(logger *slog.Logger, err error, loud bool) {
	if err != nil {
		if loud {
			logger.Warn("list loans") // want "failure logged without its error"
		}
	}
}

func kept(logger *slog.Logger, err error) {
	if err != nil {
		logger.Error("list loans", "error", err)
	}
}

func keptByText(logger *slog.Logger, err error) {
	if err != nil {
		logger.Error("list loans: " + err.Error())
	}
}

func returned(logger *slog.Logger, err error) error {
	if err != nil {
		logger.Error("list loans")
		return err
	}
	return nil
}

func progress(logger *slog.Logger, err error) {
	if err != nil {
		logger.Info("falling back to the default fee")
		log.Print("falling back to the default fee")
	}
}

func another(logger *slog.Logger, err error, retry func() error) {
	if err != nil {
		if again := retry(); again != nil {
			logger.Error("retry", "error", again)
		}
	}
}

func succeeded(logger *slog.Logger, err error) {
	if err == nil {
		logger.Warn("no failure to add")
	}
}
