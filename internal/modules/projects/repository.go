package projects

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sabree/pkg/utils"
)

var (
	ErrSlugConflict = errors.New("project slug already exists in organization")
	ErrForeignKey   = errors.New("referenced record not found")
)

const projectColumns = `
	p.id,
	p.organization_id,
	p.code,
	p.name,
	p.slug,
	p.package_tier,
	p.planning_software,
	p.timezone,
	p.working_week,
	p.reporting_cutoff_day,
	p.language_code,
	to_char(p.contract_start_date, 'YYYY-MM-DD'),
	to_char(p.contract_completion_date, 'YYYY-MM-DD'),
	p.lead_planner_user_id,
	p.current_revision_id,
	p.inbound_email,
	p.monthly_analysis_limit,
	p.monthly_deep_analysis_limit,
	p.deep_analysis_enabled,
	p.archived_at,
	p.created_at,
	p.updated_at
`

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, req CreateRequest, slug string, cutoffDay int16) (*Project, error) {
	var p Project
	err := r.db.QueryRow(ctx, `
		INSERT INTO projects (
			organization_id,
			code,
			name,
			slug,
			package_tier,
			planning_software,
			timezone,
			working_week,
			reporting_cutoff_day,
			language_code,
			contract_start_date,
			contract_completion_date,
			lead_planner_user_id,
			inbound_email,
			monthly_analysis_limit,
			monthly_deep_analysis_limit,
			deep_analysis_enabled
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11::date, $12::date, $13, $14, COALESCE($15, 100), COALESCE($16, 10), COALESCE($17, false))
		RETURNING
			id,
			organization_id,
			code,
			name,
			slug,
			package_tier,
			planning_software,
			timezone,
			working_week,
			reporting_cutoff_day,
			language_code,
			to_char(contract_start_date, 'YYYY-MM-DD'),
			to_char(contract_completion_date, 'YYYY-MM-DD'),
			lead_planner_user_id,
			current_revision_id,
			inbound_email,
			monthly_analysis_limit,
			monthly_deep_analysis_limit,
			deep_analysis_enabled,
			archived_at,
			created_at,
			updated_at
	`,
		req.OrganizationID,
		req.Code,
		req.Name,
		slug,
		req.PackageTier,
		req.PlanningSoftware,
		req.Timezone,
		req.WorkingWeek,
		cutoffDay,
		req.LanguageCode,
		req.ContractStartDate,
		req.ContractCompletionDate,
		req.LeadPlannerUserID,
		req.InboundEmail,
		req.MonthlyAnalysisLimit,
		req.MonthlyDeepAnalysisLimit,
		req.DeepAnalysisEnabled,
	).Scan(
		&p.ID,
		&p.OrganizationID,
		&p.Code,
		&p.Name,
		&p.Slug,
		&p.PackageTier,
		&p.PlanningSoftware,
		&p.Timezone,
		&p.WorkingWeek,
		&p.ReportingCutoffDay,
		&p.LanguageCode,
		&p.ContractStartDate,
		&p.ContractCompletionDate,
		&p.LeadPlannerUserID,
		&p.CurrentRevisionID,
		&p.InboundEmail,
		&p.MonthlyAnalysisLimit,
		&p.MonthlyDeepAnalysisLimit,
		&p.DeepAnalysisEnabled,
		&p.ArchivedAt,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	if err != nil {
		return nil, mapPgError(err)
	}
	return &p, nil
}

func (r *Repository) ListAll(ctx context.Context, orgID *string, includeArchived bool, limit, offset int) ([]Project, int64, error) {
	var total int64
	err := r.db.QueryRow(ctx, `
		SELECT count(*)
		FROM projects p
		WHERE ($1::uuid IS NULL OR p.organization_id = $1)
		  AND ($2::boolean OR p.archived_at IS NULL)
	`, orgID, includeArchived).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT `+projectColumns+`
		FROM projects p
		WHERE ($1::uuid IS NULL OR p.organization_id = $1)
		  AND ($2::boolean OR p.archived_at IS NULL)
		ORDER BY p.created_at DESC
		LIMIT $3 OFFSET $4
	`, orgID, includeArchived, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items, err := scanProjects(rows)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *Repository) ListByUser(ctx context.Context, userID string, orgID *string, includeArchived bool, limit, offset int) ([]Project, int64, error) {
	var total int64
	err := r.db.QueryRow(ctx, `
		SELECT count(*)
		FROM projects p
		JOIN project_members pm ON pm.project_id = p.id
		WHERE pm.user_id = $1
		  AND pm.status = 'active'
		  AND ($2::uuid IS NULL OR p.organization_id = $2)
		  AND ($3::boolean OR p.archived_at IS NULL)
	`, userID, orgID, includeArchived).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT `+projectColumns+`
		FROM projects p
		JOIN project_members pm ON pm.project_id = p.id
		WHERE pm.user_id = $1
		  AND pm.status = 'active'
		  AND ($2::uuid IS NULL OR p.organization_id = $2)
		  AND ($3::boolean OR p.archived_at IS NULL)
		ORDER BY p.created_at DESC
		LIMIT $4 OFFSET $5
	`, userID, orgID, includeArchived, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items, err := scanProjects(rows)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *Repository) FindByID(ctx context.Context, id string) (*Project, error) {
	var p Project
	err := r.db.QueryRow(ctx, `
		SELECT `+projectColumns+`
		FROM projects p
		WHERE p.id = $1
	`, id).Scan(
		&p.ID,
		&p.OrganizationID,
		&p.Code,
		&p.Name,
		&p.Slug,
		&p.PackageTier,
		&p.PlanningSoftware,
		&p.Timezone,
		&p.WorkingWeek,
		&p.ReportingCutoffDay,
		&p.LanguageCode,
		&p.ContractStartDate,
		&p.ContractCompletionDate,
		&p.LeadPlannerUserID,
		&p.CurrentRevisionID,
		&p.InboundEmail,
		&p.MonthlyAnalysisLimit,
		&p.MonthlyDeepAnalysisLimit,
		&p.DeepAnalysisEnabled,
		&p.ArchivedAt,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func (r *Repository) Update(ctx context.Context, id string, req UpdateRequest) (*Project, error) {
	var p Project
	err := r.db.QueryRow(ctx, `
		UPDATE projects
		SET code = COALESCE($2, code),
		    name = COALESCE($3, name),
		    package_tier = COALESCE($4, package_tier),
		    planning_software = COALESCE($5, planning_software),
		    timezone = COALESCE($6, timezone),
		    working_week = COALESCE($7, working_week),
		    reporting_cutoff_day = COALESCE($8, reporting_cutoff_day),
		    language_code = COALESCE($9, language_code),
		    contract_start_date = COALESCE($10::date, contract_start_date),
		    contract_completion_date = COALESCE($11::date, contract_completion_date),
		    lead_planner_user_id = COALESCE($12, lead_planner_user_id),
		    inbound_email = COALESCE($13, inbound_email),
		    monthly_analysis_limit = COALESCE($14, monthly_analysis_limit),
		    monthly_deep_analysis_limit = COALESCE($15, monthly_deep_analysis_limit),
		    deep_analysis_enabled = COALESCE($16, deep_analysis_enabled),
		    archived_at = CASE
		      WHEN $17::boolean IS TRUE THEN COALESCE(archived_at, now())
		      WHEN $17::boolean IS FALSE THEN NULL
		      ELSE archived_at
		    END
		WHERE id = $1
		RETURNING
			id,
			organization_id,
			code,
			name,
			slug,
			package_tier,
			planning_software,
			timezone,
			working_week,
			reporting_cutoff_day,
			language_code,
			to_char(contract_start_date, 'YYYY-MM-DD'),
			to_char(contract_completion_date, 'YYYY-MM-DD'),
			lead_planner_user_id,
			current_revision_id,
			inbound_email,
			monthly_analysis_limit,
			monthly_deep_analysis_limit,
			deep_analysis_enabled,
			archived_at,
			created_at,
			updated_at
	`,
		id,
		req.Code,
		req.Name,
		req.PackageTier,
		req.PlanningSoftware,
		req.Timezone,
		req.WorkingWeek,
		req.ReportingCutoffDay,
		req.LanguageCode,
		req.ContractStartDate,
		req.ContractCompletionDate,
		req.LeadPlannerUserID,
		req.InboundEmail,
		req.MonthlyAnalysisLimit,
		req.MonthlyDeepAnalysisLimit,
		req.DeepAnalysisEnabled,
		req.Archived,
	).Scan(
		&p.ID,
		&p.OrganizationID,
		&p.Code,
		&p.Name,
		&p.Slug,
		&p.PackageTier,
		&p.PlanningSoftware,
		&p.Timezone,
		&p.WorkingWeek,
		&p.ReportingCutoffDay,
		&p.LanguageCode,
		&p.ContractStartDate,
		&p.ContractCompletionDate,
		&p.LeadPlannerUserID,
		&p.CurrentRevisionID,
		&p.InboundEmail,
		&p.MonthlyAnalysisLimit,
		&p.MonthlyDeepAnalysisLimit,
		&p.DeepAnalysisEnabled,
		&p.ArchivedAt,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, mapPgError(err)
	}
	return &p, nil
}

func (r *Repository) Delete(ctx context.Context, id string) (bool, error) {
	tag, err := r.db.Exec(ctx, `DELETE FROM projects WHERE id = $1`, id)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (r *Repository) GetMembership(ctx context.Context, projectID, userID string) (accessRole string, status string, ok bool, err error) {
	err = r.db.QueryRow(ctx, `
		SELECT access_role, status
		FROM project_members
		WHERE project_id = $1 AND user_id = $2
	`, projectID, userID).Scan(&accessRole, &status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", "", false, nil
		}
		return "", "", false, err
	}
	return accessRole, status, true, nil
}

func (r *Repository) ListMembers(ctx context.Context, projectID string, status *string) ([]Member, error) {
	rows, err := r.db.Query(ctx, `
		SELECT
			pm.project_id,
			u.id,
			u.email,
			u.full_name,
			u.job_title,
			pm.project_role,
			pm.access_role,
			pm.status,
			pm.invited_by,
			pm.invited_at,
			pm.accepted_at,
			u.is_sabre_staff
		FROM project_members pm
		JOIN users u ON u.id = pm.user_id
		WHERE pm.project_id = $1
		  AND ($2::membership_status IS NULL OR pm.status = $2)
		ORDER BY pm.invited_at ASC
	`, projectID, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	members := make([]Member, 0)
	for rows.Next() {
		var m Member
		if err := rows.Scan(
			&m.ProjectID,
			&m.UserID,
			&m.Email,
			&m.FullName,
			&m.JobTitle,
			&m.ProjectRole,
			&m.AccessRole,
			&m.Status,
			&m.InvitedBy,
			&m.InvitedAt,
			&m.AcceptedAt,
			&m.IsSabreStaff,
		); err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, rows.Err()
}

func (r *Repository) UpdateMember(ctx context.Context, projectID, userID string, req UpdateMemberRequest) (*Member, error) {
	var m Member
	err := r.db.QueryRow(ctx, `
		UPDATE project_members pm
		SET project_role = COALESCE($3, pm.project_role),
		    access_role = COALESCE($4, pm.access_role),
		    status = COALESCE($5, pm.status),
		    accepted_at = CASE
		      WHEN $5::membership_status = 'active' THEN COALESCE(pm.accepted_at, now())
		      ELSE pm.accepted_at
		    END
		FROM users u
		WHERE pm.project_id = $1
		  AND pm.user_id = $2
		  AND u.id = pm.user_id
		RETURNING
			pm.project_id,
			u.id,
			u.email,
			u.full_name,
			u.job_title,
			pm.project_role,
			pm.access_role,
			pm.status,
			pm.invited_by,
			pm.invited_at,
			pm.accepted_at,
			u.is_sabre_staff
	`, projectID, userID, req.ProjectRole, req.AccessRole, req.Status).Scan(
		&m.ProjectID,
		&m.UserID,
		&m.Email,
		&m.FullName,
		&m.JobTitle,
		&m.ProjectRole,
		&m.AccessRole,
		&m.Status,
		&m.InvitedBy,
		&m.InvitedAt,
		&m.AcceptedAt,
		&m.IsSabreStaff,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}

func (r *Repository) GetNotificationPrefs(ctx context.Context, projectID, userID string) (*NotificationPrefs, error) {
	var np NotificationPrefs
	err := r.db.QueryRow(ctx, `
		SELECT project_id, user_id, weekly_report, programme_revision, event_change, risk_level, missing_info, updated_at
		FROM user_notification_prefs
		WHERE project_id = $1 AND user_id = $2
	`, projectID, userID).Scan(
		&np.ProjectID,
		&np.UserID,
		&np.WeeklyReport,
		&np.ProgrammeRevision,
		&np.EventChange,
		&np.RiskLevel,
		&np.MissingInfo,
		&np.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &NotificationPrefs{
				ProjectID:         projectID,
				UserID:            userID,
				WeeklyReport:      true,
				ProgrammeRevision: true,
				EventChange:       true,
				RiskLevel:         false,
				MissingInfo:       true,
			}, nil
		}
		return nil, err
	}
	return &np, nil
}

func (r *Repository) UpsertNotificationPrefs(ctx context.Context, projectID, userID string, req UpdateNotificationPrefsRequest) (*NotificationPrefs, error) {
	var np NotificationPrefs
	err := r.db.QueryRow(ctx, `
		INSERT INTO user_notification_prefs (
			project_id,
			user_id,
			weekly_report,
			programme_revision,
			event_change,
			risk_level,
			missing_info
		)
		VALUES (
			$1,
			$2,
			COALESCE($3, true),
			COALESCE($4, true),
			COALESCE($5, true),
			COALESCE($6, false),
			COALESCE($7, true)
		)
		ON CONFLICT (project_id, user_id) DO UPDATE
		SET weekly_report = COALESCE($3, user_notification_prefs.weekly_report),
		    programme_revision = COALESCE($4, user_notification_prefs.programme_revision),
		    event_change = COALESCE($5, user_notification_prefs.event_change),
		    risk_level = COALESCE($6, user_notification_prefs.risk_level),
		    missing_info = COALESCE($7, user_notification_prefs.missing_info)
		RETURNING project_id, user_id, weekly_report, programme_revision, event_change, risk_level, missing_info, updated_at
	`,
		projectID,
		userID,
		req.WeeklyReport,
		req.ProgrammeRevision,
		req.EventChange,
		req.RiskLevel,
		req.MissingInfo,
	).Scan(
		&np.ProjectID,
		&np.UserID,
		&np.WeeklyReport,
		&np.ProgrammeRevision,
		&np.EventChange,
		&np.RiskLevel,
		&np.MissingInfo,
		&np.UpdatedAt,
	)
	if err != nil {
		return nil, mapPgError(err)
	}
	return &np, nil
}

func scanProjects(rows pgx.Rows) ([]Project, error) {
	items := make([]Project, 0)
	for rows.Next() {
		var p Project
		if err := rows.Scan(
			&p.ID,
			&p.OrganizationID,
			&p.Code,
			&p.Name,
			&p.Slug,
			&p.PackageTier,
			&p.PlanningSoftware,
			&p.Timezone,
			&p.WorkingWeek,
			&p.ReportingCutoffDay,
			&p.LanguageCode,
			&p.ContractStartDate,
			&p.ContractCompletionDate,
			&p.LeadPlannerUserID,
			&p.CurrentRevisionID,
			&p.InboundEmail,
			&p.MonthlyAnalysisLimit,
			&p.MonthlyDeepAnalysisLimit,
			&p.DeepAnalysisEnabled,
			&p.ArchivedAt,
			&p.CreatedAt,
			&p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}

func (r *Repository) GetAIUsageSummary(ctx context.Context, projectID string) (*AIUsageSummary, error) {
	var s AIUsageSummary
	err := r.db.QueryRow(ctx, `
		SELECT
			p.id,
			p.deep_analysis_enabled,
			p.monthly_analysis_limit,
			COALESCE((
				SELECT count(*)
				FROM ai_usage_logs l
				WHERE l.project_id = p.id
				  AND l.feature = 'sabre_analysis'
				  AND l.created_at >= date_trunc('month', now())
			), 0),
			p.monthly_deep_analysis_limit,
			COALESCE((
				SELECT count(*)
				FROM ai_usage_logs l
				WHERE l.project_id = p.id
				  AND l.feature = 'deep_analysis'
				  AND l.created_at >= date_trunc('month', now())
			), 0)
		FROM projects p
		WHERE p.id = $1
	`, projectID).Scan(
		&s.ProjectID,
		&s.DeepAnalysisEnabled,
		&s.MonthlyAnalysisLimit,
		&s.MonthlyAnalysisUsed,
		&s.MonthlyDeepAnalysisLimit,
		&s.MonthlyDeepAnalysisUsed,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &s, nil
}

func (r *Repository) GetDashboard(ctx context.Context, projectID, userID string) (*DashboardSummary, error) {
	project, err := r.FindByID(ctx, projectID)
	if err != nil || project == nil {
		return nil, err
	}

	aiUsage, err := r.GetAIUsageSummary(ctx, projectID)
	if err != nil {
		return nil, err
	}

	var counts DashboardCounts
	err = r.db.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM project_events WHERE project_id = $1 AND status = 'open'),
			(SELECT count(*) FROM risks_and_opportunities WHERE project_id = $1 AND status <> 'closed'),
			(SELECT count(*) FROM risks_and_opportunities WHERE project_id = $1 AND status <> 'closed' AND severity = 'high'),
			(SELECT count(*) FROM review_proposals WHERE project_id = $1 AND approval_state = 'pending' AND category = 'ready'),
			(SELECT count(*) FROM review_proposals WHERE project_id = $1 AND approval_state = 'pending' AND category = 'review'),
			(SELECT count(*) FROM review_proposals WHERE project_id = $1 AND approval_state = 'pending' AND category = 'missing'),
			(SELECT count(*) FROM planner_requests WHERE project_id = $1 AND status IN ('open', 'in_review')),
			(SELECT count(*) FROM notifications WHERE user_id = $2 AND read_at IS NULL)
	`, projectID, userID).Scan(
		&counts.OpenEvents,
		&counts.OpenRisks,
		&counts.HighSeverityRisks,
		&counts.PendingProposalsReady,
		&counts.PendingProposalsReview,
		&counts.PendingProposalsMissing,
		&counts.OpenPlannerRequests,
		&counts.UnreadNotifications,
	)
	if err != nil {
		return nil, err
	}

	var currentRev *DashboardRevision
	drivingPath := make([]DashboardDrivingStep, 0)

	var rev DashboardRevision
	err = r.db.QueryRow(ctx, `
		SELECT
			id,
			code,
			revision_number,
			to_char(data_date, 'YYYY-MM-DD'),
			to_char(contract_completion_date, 'YYYY-MM-DD'),
			to_char(forecast_completion_date, 'YYYY-MM-DD'),
			variance_vs_prev_days,
			variance_vs_contract_days,
			driving_path_float_days,
			overall_progress_pct,
			milestones_total,
			milestones_completed,
			activities_total,
			activities_moved_count
		FROM programme_revisions
		WHERE project_id = $1 AND is_current = true
		LIMIT 1
	`, projectID).Scan(
		&rev.ID,
		&rev.Code,
		&rev.RevisionNumber,
		&rev.DataDate,
		&rev.ContractCompletionDate,
		&rev.ForecastCompletionDate,
		&rev.VarianceVsPrevDays,
		&rev.VarianceVsContractDays,
		&rev.DrivingPathFloatDays,
		&rev.OverallProgressPct,
		&rev.MilestonesTotal,
		&rev.MilestonesCompleted,
		&rev.ActivitiesTotal,
		&rev.ActivitiesMovedCount,
	)
	if err == nil {
		currentRev = &rev
		rows, qErr := r.db.Query(ctx, `
			SELECT
				activity_code,
				name,
				sub_location,
				to_char(forecast_finish, 'YYYY-MM-DD'),
				total_float_days,
				driving_path_step
			FROM programme_activities
			WHERE revision_id = $1 AND is_driving_path = true
			ORDER BY driving_path_step ASC NULLS LAST, sort_order ASC
			LIMIT 15
		`, rev.ID)
		if qErr != nil {
			return nil, qErr
		}
		defer rows.Close()

		for rows.Next() {
			var step DashboardDrivingStep
			if sErr := rows.Scan(
				&step.ActivityCode,
				&step.Name,
				&step.SubLocation,
				&step.ForecastFinish,
				&step.TotalFloatDays,
				&step.DrivingPathStep,
			); sErr != nil {
				return nil, sErr
			}
			drivingPath = append(drivingPath, step)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	return &DashboardSummary{
		Project:         project,
		CurrentRevision: currentRev,
		DrivingPath:     drivingPath,
		Counts:          counts,
		AIUsage:         aiUsage,
	}, nil
}

func mapPgError(err error) error {
	switch {
	case utils.IsUniqueViolation(err):
		return ErrSlugConflict
	case utils.IsForeignKeyViolation(err):
		return ErrForeignKey
	default:
		return err
	}
}
