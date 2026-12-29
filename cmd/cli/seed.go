package main

import (
	"encoding/json"
	"errors"
	"regexp"

	"github.com/spf13/cobra"

	"github.com/charmingruby/gliscor/internal/ledger/repository"
	"github.com/charmingruby/gliscor/internal/ledger/usecase"
)

var runIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,80}$`)

func seed(command *cobra.Command, args []string) error {
	runID := args[0]
	if !runIDPattern.MatchString(runID) {
		return errors.New("run ID must contain 1 to 80 letters, digits, hyphens or underscores")
	}

	ctx := command.Context()
	db, err := connect(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()

	outcome, err := usecase.New(repository.NewTransactionManager(db)).Seed(ctx, runID)
	if err != nil {
		return err
	}
	return json.NewEncoder(command.OutOrStdout()).Encode(outcome)
}
