package review

import (
	"context"
	"encoding/json"
	"errors"
	"net/netip"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sabree/pkg/utils"
)

var (
	ErrConflict   = errors.New("record already exists")
	ErrForeignKey = errors.New("referenced record not found")
)

const proposalColumns = `
	id,
	project_id,
	target_revision_id,
	evidence_item_id,
	activity_code,
	activity_title,
	category,
	confidence,
	approval_state,
	subtitle,
	proposed_from_label,
	reason_for_variance,
	planner_comment,
	reviewed_by,
	reviewed_at,
	created_at,
	updated_at
`

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, projectID string, req CreateProposalRequest) (*ProposalDetail, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	row := tx.QueryRow(ctx, `
		INSERT INTO review_proposals (
			project_id,
			target_revision_id,
			evidence_item_id,
			activity_code,
			activity_title,
			category,
			confidence,
			subtitle,
			proposed_from_label,
			reason_for_variance
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING `+proposalColumns,
		projectID,
		req.TargetRevisionID,
		req.EvidenceItemID,
		req.ActivityCode,
		req.ActivityTitle,
		req.Category,
		req.Confidence,
		req.Subtitle,
		req.ProposedFromLabel,
		req.ReasonForVariance,
	)

	prop, err := scanProposal(row)
	if err != nil {
		return nil, mapPgError(err)
	}

	fields := make([]ProposalField, 0, len(req.Fields))
	for _, f := range req.Fields {
		var pf ProposalField
		err := tx.QueryRow(ctx, `
			INSERT INTO review_proposal_fields (
				proposal_id,
				field_name,
				current_value,
				proposed_value,
				confidence,
				is_changed,
				sort_order
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (proposal_id, field_name) DO UPDATE
			SET current_value = EXCLUDED.current_value,
			    proposed_value = EXCLUDED.proposed_value,
			    confidence = EXCLUDED.confidence,
			    is_changed = EXCLUDED.is_changed,
			    sort_order = EXCLUDED.sort_order
			RETURNING id, proposal_id, field_name, current_value, proposed_value, approved_value, confidence, is_changed, sort_order
		`, prop.ID, f.FieldName, f.CurrentValue, f.ProposedValue, f.Confidence, f.IsChanged, f.SortOrder).Scan(
			&pf.ID,
			&pf.ProposalID,
			&pf.FieldName,
			&pf.CurrentValue,
			&pf.ProposedValue,
			&pf.ApprovedValue,
			&pf.Confidence,
			&pf.IsChanged,
			&pf.SortOrder,
		)
		if err != nil {
			return nil, mapPgError(err)
		}
		fields = append(fields, pf)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &ProposalDetail{
		Proposal: prop,
		Fields:   fields,
	}, nil
}

func (r *Repository) List(ctx context.Context, projectID string, filter ListFilter, limit, offset int) ([]Proposal, int64, error) {
	var total int64
	err := r.db.QueryRow(ctx, `
		SELECT count(*)
		FROM review_proposals
		WHERE project_id = $1
		  AND ($2::review_queue_category IS NULL OR category = $2)
		  AND ($3::proposal_approval_state IS NULL OR approval_state = $3)
	`, projectID, filter.Category, filter.ApprovalState).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT `+proposalColumns+`
		FROM review_proposals
		WHERE project_id = $1
		  AND ($2::review_queue_category IS NULL OR category = $2)
		  AND ($3::proposal_approval_state IS NULL OR approval_state = $3)
		ORDER BY created_at DESC
		LIMIT $4 OFFSET $5
	`, projectID, filter.Category, filter.ApprovalState, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]Proposal, 0)
	for rows.Next() {
		prop, err := scanProposal(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *prop)
	}
	return items, total, rows.Err()
}

func (r *Repository) Summary(ctx context.Context, projectID string) (*QueueSummary, error) {
	var s QueueSummary
	err := r.db.QueryRow(ctx, `
		SELECT
			count(*) FILTER (WHERE category = 'ready'),
			count(*) FILTER (WHERE category = 'review'),
			count(*) FILTER (WHERE category = 'missing'),
			count(*)
		FROM review_proposals
		WHERE project_id = $1 AND approval_state = 'pending'
	`, projectID).Scan(&s.Ready, &s.Review, &s.Missing, &s.TotalPending)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *Repository) FindByID(ctx context.Context, projectID, proposalID string) (*Proposal, error) {
	row := r.db.QueryRow(ctx, `
		SELECT `+proposalColumns+`
		FROM review_proposals
		WHERE project_id = $1 AND id = $2
	`, projectID, proposalID)

	prop, err := scanProposal(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return prop, nil
}

func (r *Repository) ListFields(ctx context.Context, proposalID string) ([]ProposalField, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, proposal_id, field_name, current_value, proposed_value, approved_value, confidence, is_changed, sort_order
		FROM review_proposal_fields
		WHERE proposal_id = $1
		ORDER BY sort_order ASC, field_name ASC
	`, proposalID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]ProposalField, 0)
	for rows.Next() {
		var pf ProposalField
		if err := rows.Scan(
			&pf.ID,
			&pf.ProposalID,
			&pf.FieldName,
			&pf.CurrentValue,
			&pf.ProposedValue,
			&pf.ApprovedValue,
			&pf.Confidence,
			&pf.IsChanged,
			&pf.SortOrder,
		); err != nil {
			return nil, err
		}
		items = append(items, pf)
	}
	return items, rows.Err()
}

func (r *Repository) Decide(ctx context.Context, projectID, proposalID, reviewedBy, ipStr string, req DecisionRequest) (*ProposalDetail, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	row := tx.QueryRow(ctx, `
		UPDATE review_proposals
		SET approval_state = $3,
		    planner_comment = COALESCE($4, planner_comment),
		    reviewed_by = $5,
		    reviewed_at = now()
		WHERE project_id = $1 AND id = $2
		RETURNING `+proposalColumns,
		projectID, proposalID, req.ApprovalState, req.PlannerComment, reviewedBy,
	)

	prop, err := scanProposal(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	if req.ApprovalState == "approved" {
		if _, err := tx.Exec(ctx, `
			UPDATE review_proposal_fields
			SET approved_value = COALESCE(approved_value, proposed_value)
			WHERE proposal_id = $1
		`, proposalID); err != nil {
			return nil, err
		}
	}

	for _, adj := range req.Adjustments {
		if _, err := tx.Exec(ctx, `
			UPDATE review_proposal_fields
			SET approved_value = $3
			WHERE proposal_id = $1 AND field_name = $2
		`, proposalID, adj.FieldName, adj.ApprovedValue); err != nil {
			return nil, err
		}
	}

	rows, err := tx.Query(ctx, `
		SELECT id, proposal_id, field_name, current_value, proposed_value, approved_value, confidence, is_changed, sort_order
		FROM review_proposal_fields
		WHERE proposal_id = $1
		ORDER BY sort_order ASC, field_name ASC
	`, proposalID)
	if err != nil {
		return nil, err
	}

	fields := make([]ProposalField, 0)
	for rows.Next() {
		var pf ProposalField
		if err := rows.Scan(
			&pf.ID,
			&pf.ProposalID,
			&pf.FieldName,
			&pf.CurrentValue,
			&pf.ProposedValue,
			&pf.ApprovedValue,
			&pf.Confidence,
			&pf.IsChanged,
			&pf.SortOrder,
		); err != nil {
			rows.Close()
			return nil, err
		}
		fields = append(fields, pf)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	var orgID string
	if err := tx.QueryRow(ctx, `SELECT organization_id FROM projects WHERE id = $1`, projectID).Scan(&orgID); err != nil {
		return nil, err
	}

	auditPayload, err := json.Marshal(map[string]any{
		"activity_code":       prop.ActivityCode,
		"evidence_item_id":    prop.EvidenceItemID,
		"proposed_from_label": prop.ProposedFromLabel,
		"confidence":          prop.Confidence,
		"approval_state":      prop.ApprovalState,
		"planner_comment":     prop.PlannerComment,
		"fields":              fields,
	})
	if err != nil {
		return nil, err
	}

	var ipAddr *netip.Addr
	if parsed, err := netip.ParseAddr(ipStr); err == nil {
		ipAddr = &parsed
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (organization_id, project_id, actor_user_id, action, entity_type, entity_id, metadata, ip_address)
		VALUES ($1, $2, $3, $4, 'review_proposal', $5, $6::jsonb, $7)
	`, orgID, projectID, reviewedBy, "proposal."+prop.ApprovalState, prop.ID, string(auditPayload), ipAddr); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &ProposalDetail{
		Proposal: prop,
		Fields:   fields,
	}, nil
}

func (r *Repository) Delete(ctx context.Context, projectID, proposalID string) (bool, error) {
	tag, err := r.db.Exec(ctx, `
		DELETE FROM review_proposals
		WHERE project_id = $1 AND id = $2
	`, projectID, proposalID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanProposal(row rowScanner) (*Proposal, error) {
	var p Proposal
	err := row.Scan(
		&p.ID,
		&p.ProjectID,
		&p.TargetRevisionID,
		&p.EvidenceItemID,
		&p.ActivityCode,
		&p.ActivityTitle,
		&p.Category,
		&p.Confidence,
		&p.ApprovalState,
		&p.Subtitle,
		&p.ProposedFromLabel,
		&p.ReasonForVariance,
		&p.PlannerComment,
		&p.ReviewedBy,
		&p.ReviewedAt,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func mapPgError(err error) error {
	switch {
	case utils.IsUniqueViolation(err):
		return ErrConflict
	case utils.IsForeignKeyViolation(err):
		return ErrForeignKey
	default:
		return err
	}
}
