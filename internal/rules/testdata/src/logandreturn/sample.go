package sample

import (
	"errors"
	"fmt"
	"log"
	"log/slog"
)

var errRejected = errors.New("rejected")

func bare(err error) error {
	if err != nil {
		slog.Error("find loan", "error", err) // want "error logged and returned"
		return err
	}
	return nil
}

func wrapped(logger *slog.Logger, err error) error {
	if err != nil {
		logger.Warn("find loan", "error", err.Error()) // want "error logged and returned"
		return fmt.Errorf("finding loan: %w", err)
	}
	return nil
}

func printed(err error) error {
	log.Printf("find loan: %v", err) // want "error logged and returned"
	return err
}

func boundary(err error) {
	if err != nil {
		slog.Error("find loan", "error", err)
		return
	}
}

func translated(logger *slog.Logger, err error) error {
	if err != nil {
		logger.Error("find loan", "error", err)
		return errRejected
	}
	return nil
}

func unrelated(err error) error {
	slog.Info("find loan")
	return err
}

type Log interface {
	Error(msg string, args ...any)
}

func throughAnInterface(logger Log, err error) error {
	if err != nil {
		logger.Error("find loan", "error", err) // want "error logged and returned"
		return err
	}
	return nil
}

func wrappedFirst(logger *slog.Logger, err error) error {
	if err != nil {
		failure := fmt.Errorf("finding loan: %w", err)
		logger.Error("find loan", "error", err) // want "error logged and returned"
		return failure
	}
	return nil
}

func insideACondition(logger *slog.Logger, err error, loud bool) error {
	if err != nil {
		if loud {
			logger.Error("find loan", "error", err) // want "error logged and returned"
		}
		return err
	}
	return nil
}

func namedResult(logger *slog.Logger, find func() error) (err error) {
	err = find()
	if err != nil {
		logger.Error("find loan", "error", err) // want "error logged and returned"
		return
	}
	return nil
}

func onItsOwnPath(logger *slog.Logger, err error, known bool) error {
	if known {
		logger.Error("find loan", "error", err)
		return nil
	}
	return err
}

func replaced(logger *slog.Logger, err error, retry func() error) error {
	logger.Warn("find loan", "error", err)
	err = retry()
	return err
}
