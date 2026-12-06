package cmd

import (
	"github.com/spf13/cobra"

	"github.com/0funct0ry/clawhammer/internal/app"
	"github.com/0funct0ry/clawhammer/internal/config"
	"github.com/0funct0ry/clawhammer/internal/flagreg"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// dumpCmd writes a backup archive of the database, Repositories and blobs.
var dumpCmd = &cobra.Command{
	Use:   "dump",
	Short: "Write a backup archive (database, Repositories, release assets, config)",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return app.WithStore(cmd.Context(), cfgFile, cmd.Flags(), true, func(cfg *config.Config, st *store.Store) error {
			out, _ := cmd.Flags().GetString("output")
			arts, _ := cmd.Flags().GetBool("include-artifacts")
			key, _ := cmd.Flags().GetBool("include-master-key")
			return app.Dump(cmd.Context(), cfg, st, app.DumpOptions{Output: out, IncludeArtifacts: arts, IncludeMasterKey: key, Version: Version},
				cmd.OutOrStdout(), cmd.ErrOrStderr())
		})
	},
}

func init() {
	rootCmd.AddCommand(dumpCmd)
	f := dumpCmd.Flags()
	flagreg.String(f, "data-dir", config.DataDirHelp())
	flagreg.String(f, "database", "Database URL (default: sqlite://<data-dir>/clawhammer.db)")
	flagreg.String(f, "output", "Output file or directory (default: clawhammer-dump-<timestamp>.tar.zst)")
	flagreg.Bool(f, "include-artifacts", "Include Artifacts and Job logs, not only release assets")
	flagreg.Bool(f, "include-master-key", "Include master.key (anyone holding the archive can then decrypt Secrets)")
}
