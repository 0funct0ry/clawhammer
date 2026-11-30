package app

import (
	"bufio"
	"context"
	"fmt"
	"github.com/0funct0ry/clawhammer/internal/output"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/spf13/pflag"

	"github.com/0funct0ry/clawhammer/internal/config"
	"github.com/0funct0ry/clawhammer/internal/service/principal"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// WithStore loads config, opens the database (optionally migrating) and runs
// fn; it backs the offline CLI commands (migrate, admin).
func WithStore(ctx context.Context, cfgFile string, flags *pflag.FlagSet, migrate bool, fn func(*config.Config, *store.Store) error) error {
	cfg, err := config.Load(cfgFile, flags)
	if err != nil {
		return err
	}
	st, err := OpenStore(ctx, cfg, migrate)
	if err != nil {
		return err
	}
	defer st.Close()
	return fn(cfg, st)
}

// ReadPasswordLine reads one line (the password) from r, without the newline.
func ReadPasswordLine(r io.Reader) (string, error) {
	line, err := bufio.NewReader(r).ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}
	line = strings.TrimRight(line, "\r\n")
	if line == "" {
		return "", fmt.Errorf("no password on stdin")
	}
	return line, nil
}

func svc(cfg *config.Config, st *store.Store) *principal.Service {
	return principal.New(st, cfg.Auth.Registration, cfg.Auth.PasswordMin)
}

// Bootstrap performs first-run setup headlessly (SPEC §4.4).
func Bootstrap(ctx context.Context, cfg *config.Config, st *store.Store, username, email, password string, out io.Writer) error {
	u, err := svc(cfg, st).CompleteSetup(ctx, username, email, password, cfg.Server.URL)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Set up clawhammer; created site admin %q\n", u.Username)
	return nil
}

// CreateUser creates a User from the CLI.
func CreateUser(ctx context.Context, cfg *config.Config, st *store.Store, username, email, password string, admin bool, out io.Writer) error {
	u, err := svc(cfg, st).AdminCreateUser(ctx, "", username, email, password, admin)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Created user %q\n", u.Username)
	return nil
}

// UserRow is one User as printed by `admin user list` (also its --json form).
type UserRow struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	Status   string `json:"status"`
}

// ListUsers prints all Users as a table, or as JSON / through --jq.
func ListUsers(ctx context.Context, cfg *config.Config, st *store.Store, out io.Writer, o output.Options) error {
	us, err := svc(cfg, st).ListUsers(ctx)
	if err != nil {
		return err
	}
	rows := make([]UserRow, 0, len(us))
	for _, u := range us {
		r := UserRow{Username: u.Username, Email: u.Email, Role: "user", Status: "active"}
		if u.IsSiteAdmin {
			r.Role = "admin"
		}
		if u.DisabledAt != nil {
			r.Status = "disabled"
		}
		rows = append(rows, r)
	}
	return output.Print(out, o, map[string]any{"users": rows}, func(w io.Writer) {
		tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
		fmt.Fprintln(tw, "USERNAME\tEMAIL\tROLE\tSTATUS")
		for _, r := range rows {
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", r.Username, r.Email, r.Role, r.Status)
		}
		_ = tw.Flush()
	})
}

// DisableUser disables a User.
func DisableUser(ctx context.Context, cfg *config.Config, st *store.Store, username string, out io.Writer) error {
	if err := svc(cfg, st).SetDisabled(ctx, "", username, true); err != nil {
		return err
	}
	fmt.Fprintf(out, "Disabled %q\n", username)
	return nil
}

// PromoteUser makes a User a site admin.
func PromoteUser(ctx context.Context, cfg *config.Config, st *store.Store, username string, out io.Writer) error {
	if err := svc(cfg, st).Promote(ctx, "", username); err != nil {
		return err
	}
	fmt.Fprintf(out, "Promoted %q to site admin\n", username)
	return nil
}

// MigrateStatus prints migration status.
func MigrateStatus(ctx context.Context, st *store.Store, out io.Writer) error {
	ms, err := st.MigrationStatus(ctx)
	if err != nil {
		return err
	}
	tw := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "VERSION\tNAME\tSTATUS")
	for _, m := range ms {
		s := "pending"
		if m.Applied {
			s = "applied " + m.AppliedAt.Format("2006-01-02 15:04:05Z")
		}
		fmt.Fprintf(tw, "%04d\t%s\t%s\n", m.Version, m.Name, s)
	}
	return tw.Flush()
}

// MigrateUp applies pending migrations.
func MigrateUp(ctx context.Context, st *store.Store, out io.Writer) error {
	applied, err := st.Up(ctx)
	if err != nil {
		return err
	}
	if len(applied) == 0 {
		fmt.Fprintln(out, "Database is up to date")
		return nil
	}
	fmt.Fprintf(out, "Applied %d migration(s)\n", len(applied))
	return nil
}
