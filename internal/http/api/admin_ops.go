package api

import (
	"encoding/csv"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0funct0ry/clawhammer/internal/domain"
	"github.com/0funct0ry/clawhammer/internal/service/maintenance"
	"github.com/0funct0ry/clawhammer/internal/store"
)

// Site setting keys kept in the settings table (M24).
const (
	settingRegistration = "registration"
	settingOrgCreation  = "org_creation"
	settingAgents       = "agents_enabled"
)

func (d *Deps) auditAdmin(c *gin.Context, action, subject string) {
	_ = d.Store.Tx(c.Request.Context(), func(q *store.Q) error {
		return q.WriteAudit(c.Request.Context(), store.AuditEntry{ActorID: session(c).User.ID, Action: action, Subject: subject}, time.Now())
	})
}

func (d *Deps) adminCancelTask(c *gin.Context) {
	t, err := d.Maintenance.Cancel(c.Request.Context(), c.Param("id"))
	if err != nil {
		d.fail(c, err)
		return
	}
	d.auditAdmin(c, "admin.task.cancel", t.ID)
	c.JSON(http.StatusAccepted, gin.H{"task": t})
}

func (d *Deps) adminRetryTask(c *gin.Context) {
	t, err := d.Maintenance.Retry(c.Request.Context(), c.Param("id"))
	if err != nil {
		d.fail(c, err)
		return
	}
	d.auditAdmin(c, "admin.task.retry", t.ID)
	c.JSON(http.StatusAccepted, gin.H{"task": t})
}

// adminPurgeStorage starts the artifacts.purge task (expired Artifacts and stale caches).
func (d *Deps) adminPurgeStorage(c *gin.Context) {
	t, err := d.Maintenance.Start(c.Request.Context(), maintenance.ArtifactsPurge)
	if err != nil {
		d.fail(c, err)
		return
	}
	d.auditAdmin(c, "admin.storage.purge", t.ID)
	c.JSON(http.StatusAccepted, gin.H{"task": t})
}

type siteSettings struct {
	Registration    string `json:"registration"`
	OrgCreation     string `json:"org_creation"`
	AgentsEnabled   bool   `json:"agents_enabled"`
	RestartRequired bool   `json:"restart_required"`
}

func (d *Deps) loadSettings(c *gin.Context) (siteSettings, error) {
	q := d.Store.Q()
	s := siteSettings{Registration: d.Principal.RegistrationMode(), OrgCreation: "everyone", AgentsEnabled: d.Agents}
	ctx := c.Request.Context()
	if v, ok, err := q.GetSetting(ctx, settingOrgCreation); err != nil {
		return s, err
	} else if ok {
		s.OrgCreation = v
	}
	if v, ok, err := q.GetSetting(ctx, settingAgents); err != nil {
		return s, err
	} else if ok {
		s.AgentsEnabled = v == "true"
		s.RestartRequired = s.AgentsEnabled != d.Agents
	}
	return s, nil
}

func (d *Deps) adminSettings(c *gin.Context) {
	s, err := d.loadSettings(c)
	if err != nil {
		d.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, s)
}

// adminUpdateSettings changes registration and Organization creation at once; the agents switch is stored and
// takes effect at the next start (Agent routes are built at startup and absent while off).
func (d *Deps) adminUpdateSettings(c *gin.Context) {
	var in struct {
		Registration  *string `json:"registration"`
		OrgCreation   *string `json:"org_creation"`
		AgentsEnabled *bool   `json:"agents_enabled"`
	}
	if c.ShouldBindJSON(&in) != nil {
		bad(c)
		return
	}
	if in.Registration != nil {
		switch *in.Registration {
		case "open", "invite", "closed":
		default:
			d.fail(c, domain.Err(domain.ErrInvalid, "settings.registration", "registration must be open, invite or closed"))
			return
		}
	}
	if in.OrgCreation != nil && *in.OrgCreation != "everyone" && *in.OrgCreation != "admins" {
		d.fail(c, domain.Err(domain.ErrInvalid, "settings.org_creation", "org_creation must be everyone or admins"))
		return
	}
	ctx := c.Request.Context()
	err := d.Store.Tx(ctx, func(q *store.Q) error {
		if in.Registration != nil {
			if err := q.SetSetting(ctx, settingRegistration, *in.Registration); err != nil {
				return err
			}
		}
		if in.OrgCreation != nil {
			if err := q.SetSetting(ctx, settingOrgCreation, *in.OrgCreation); err != nil {
				return err
			}
		}
		if in.AgentsEnabled != nil {
			if err := q.SetSetting(ctx, settingAgents, strconv.FormatBool(*in.AgentsEnabled)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		d.fail(c, err)
		return
	}
	if in.Registration != nil {
		d.Principal.SetRegistration(*in.Registration)
	}
	d.auditAdmin(c, "admin.settings.update", "")
	d.adminSettings(c)
}

// orgCreationAllowed enforces the "Organization creation" site setting.
func (d *Deps) orgCreationAllowed(c *gin.Context) bool {
	v, ok, _ := d.Store.Q().GetSetting(c.Request.Context(), settingOrgCreation)
	if ok && v == "admins" && !actor(c).IsSiteAdmin {
		Problem(c, http.StatusForbidden, "org.creation_disabled", "Organization creation is restricted", "Only site administrators can create Organizations on this instance. Ask one to create it for you.")
		return false
	}
	return true
}

// adminAuditExport streams the whole audit log (with the viewer's filters) as NDJSON or CSV.
func (d *Deps) adminAuditExport(c *gin.Context) {
	f := auditFilter(c)
	csvOut := c.Query("format") == "csv"
	name := "clawhammer-audit-" + time.Now().UTC().Format("20060102T150405Z")
	if csvOut {
		c.Header("Content-Type", "text/csv; charset=utf-8")
		name += ".csv"
	} else {
		c.Header("Content-Type", "application/x-ndjson")
		name += ".ndjson"
	}
	c.Header("Content-Disposition", `attachment; filename="`+name+`"`)
	c.Status(http.StatusOK)
	var cw *csv.Writer
	var enc *json.Encoder
	if csvOut {
		cw = csv.NewWriter(c.Writer)
		_ = cw.Write([]string{"id", "at", "actor", "on_behalf_of", "action", "subject", "decision", "rule", "ip"})
	} else {
		enc = json.NewEncoder(c.Writer)
	}
	const page = 500
	for off := 0; off < 5_000_000; off += page {
		rows, err := d.Store.Q().ListAudit(c.Request.Context(), f, page, off)
		if err != nil || len(rows) == 0 {
			break
		}
		for _, r := range rows {
			if csvOut {
				_ = cw.Write([]string{r.ID, r.At.UTC().Format(time.RFC3339), r.Actor, r.OnBehalfOf, r.Action, r.Subject, r.Decision, r.Rule, r.IP})
			} else {
				_ = enc.Encode(r)
			}
		}
		if len(rows) < page {
			break
		}
	}
	if cw != nil {
		cw.Flush()
	}
}
