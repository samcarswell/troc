package core

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"syscall"

	"github.com/samcarswell/troc/data"
)

// This is written to handle multiple, but this really shouldn't happen
// anymore since the trigger added in the one_running_row migration.
// This can still occur if a run has been SIGKILL'd, but it should only ever
// be one.
func CleanUpOrphanedRuns(
	ctx context.Context,
	queries *data.Queries,
	logger *slog.Logger,
	name string,
) (bool, error) {
	runs, err := queries.GetRunningJobRuns(ctx, name)
	if err != nil {
		return false, err
	}

	if len(runs) == 0 {
		return true, nil
	}

	logger.Info("found " + strconv.Itoa(len(runs)) + " 'Running' runs")

	errs := []error{}
	for _, r := range runs {
		if !r.Run.Pid.Valid {
			// A run with no PID. This shouldn't happen occur with old runs
			// In a later release I should make PID required and default
			// old runs to 0
			err := TermRun(ctx, queries, logger, r.Run.ID)
			if err != nil {
				errs = append(errs, err)
			}
			continue
		}
		pid := r.Run.Pid.Int64
		p, err := os.FindProcess(int(pid))
		if err != nil {
			errs = append(errs, errors.New("unable to find process "+strconv.FormatInt(r.Run.Pid.Int64, 10)+"for run "+strconv.FormatInt(r.Run.ID, 10)))
			continue
		}

		err = p.Signal(syscall.Signal(0))
		if err != nil {
			logger.Warn("run " + strconv.FormatInt(r.Run.ID, 10) + " does not have a pid that exists")
			err := TermRun(ctx, queries, logger, r.Run.ID)
			if err != nil {
				errs = append(errs, err)
			}
		} else {
			logger.Warn("run " + strconv.FormatInt(r.Run.ID, 10) + " still appears to be running")
			return false, nil
		}
	}

	if len(errs) > 0 {
		return false, errors.Join(errs...)
	}
	return true, nil
}

func TermRun(
	ctx context.Context,
	queries *data.Queries,
	logger *slog.Logger,
	runId int64,
) error {

	runRow, err := queries.GetRun(context.Background(), runId)
	if err != nil {
		if err == sql.ErrNoRows {
			return errors.New("run " + strconv.FormatInt(runId, 10) + " not found")
		} else {
			return err
		}
	}
	if runRow.Run.Status != string(RunStatusRunning) {
		return errors.New("run must be in a running state to manually terminate")
	}
	logger.Info("terminating run " + runRow.Job.Name + ":" + strconv.FormatInt(runId, 10))
	err = queries.EndRun(ctx, data.EndRunParams{
		Status: string(RunStatusTerminated),
		ID:     runId,
	})
	if err != nil {
		return err
	}

	LogRunManuallyTerminated(logger, runId, runRow.Job.Name)
	return nil
}

func ArchiveRun(
	ctx context.Context,
	queries *data.Queries,
	run data.Run,
	logger *slog.Logger,
) error {

	runIdStr := strconv.Itoa(int(run.ID))
	logger.Info("Archiving run " + runIdStr)
	err := queries.ArchiveRun(ctx, run.ID)
	if err != nil {
		return fmt.Errorf("failed to archive run: %w", err)
	}
	logErr := os.Remove(run.LogFile)
	if logErr != nil {
		logger.Error("Failed to delete run log file", "err", logErr)
	}
	sysLogErr := os.Remove(run.ExecLogFile)
	if sysLogErr != nil {
		logger.Error("Failed to delete run system log file", "err", sysLogErr)
	}
	if logErr != nil || sysLogErr != nil {
		logger.Warn("Run " + runIdStr + " was archived, but failed to remove some logs")
	} else {
		logger.Info("Run " + runIdStr + " successfully archived.")
	}
	return nil
}
