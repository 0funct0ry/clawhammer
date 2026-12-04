package cmd

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/client"
	"github.com/0funct0ry/clawhammer/internal/cliexit"
)

// releaseCmd groups Release commands.
var releaseCmd = &cobra.Command{
	Use:   "release",
	Short: "Create, edit, upload to, download and delete Releases",
}

// releaseExit maps API answers to the documented exit codes: 4 not found, 5 forbidden.
func releaseExit(cmd *cobra.Command, err error) error {
	var api *client.APIError
	if errors.As(err, &api) && (api.Status == 404 || api.Status == 403) {
		cmd.PrintErrln(err)
		code := 4
		if api.Status == 403 {
			code = 5
		}
		return &cliexit.Error{Code: code}
	}
	return err
}

func init() { rootCmd.AddCommand(releaseCmd) }
