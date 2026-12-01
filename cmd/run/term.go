package cmd

import (
	"context"
	"log/slog"

	"github.com/samcarswell/troc/config"
	"github.com/samcarswell/troc/core"
	"github.com/samcarswell/troc/opts"
	"github.com/spf13/cobra"
)

var termCmd = &cobra.Command{
	Use:   "term",
	Short: "Manually terminate a run",
	Long: `
Manually terminate a run.

This command is to handle situations where a run has been killed via SIGKILL.
In this case troc cannot gracefully fail the run, and will be left in a state of 'running'.
	
This does NOT stop the original process if it is still running; 
if it is still running it will update the run again once it completes.

This command will fail if the run is in any other state than 'running'.
`,
	RunE: func(cmd *cobra.Command, args []string) error {
		logger := slog.Default()
		runId := opts.GetInt64OrExit(cmd, "run-id")
		queries := config.GetDatabase(cmd.Context())
		conf := config.GetConfig()

		err := core.TermRun(cmd.Context(), queries, logger, runId)
		if err != nil {
			return err
		}

		updRunRow, err := queries.GetRun(context.Background(), runId)
		if err != nil {
			core.LogErrorAndExit(logger, err)
		}

		data := core.RunShow{
			ID:            updRunRow.Run.ID,
			JobName:       updRunRow.Job.Name,
			StartTime:     core.FormatTime(updRunRow.Run.StartTime, conf.LocalTime),
			EndTime:       core.FormatTime(updRunRow.Run.EndTime.Time, conf.LocalTime),
			LogFile:       updRunRow.Run.LogFile,
			SystemLogFile: updRunRow.Run.ExecLogFile,
			Status:        updRunRow.Run.Status,
			Duration:      core.FormatDuration(updRunRow.Run.StartTime, updRunRow.Run.EndTime.Time),
			Pid:           core.FormatPid(updRunRow.Run.Pid),
		}
		core.PrintJson(data)
		return nil
	},
}

func init() {
	RunCmd.AddCommand(termCmd)

	termCmd.Flags().Int64P("run-id", "r", 0, "Run id")
	if err := termCmd.MarkFlagRequired("run-id"); err != nil {
		core.LogErrorAndExit(slog.Default(), err)
	}
}
