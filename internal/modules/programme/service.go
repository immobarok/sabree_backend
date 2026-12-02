package programme

import (
	"context"
	"errors"
	"strings"

	"sabree/internal/infrastructure/parser"
	"sabree/internal/middleware"
	"sabree/internal/shared/apperror"
	"sabree/internal/shared/pagination"
	"sabree/pkg/utils"
)

type Service struct {
	repo   *Repository
	parser parser.ProgrammeParser
}

func NewService(repo *Repository, programmeParser parser.ProgrammeParser) *Service {
	return &Service{repo: repo, parser: programmeParser}
}

func (s *Service) CreateRevision(ctx context.Context, projectID string, req CreateRevisionRequest) (*Revision, error) {
	req.Code = strings.TrimSpace(req.Code)
	req.Title = strings.TrimSpace(req.Title)

	rev, err := s.repo.CreateRevision(ctx, projectID, req)
	if err != nil {
		if errors.Is(err, ErrConflict) {
			return nil, apperror.Conflict("revision code or revision number already exists for this project")
		}
		if errors.Is(err, ErrForeignKey) {
			return nil, apperror.BadRequest("invalid project_id, previous_revision_id, or source_file_upload_id")
		}
		return nil, apperror.Internal(err)
	}
	return rev, nil
}

func (s *Service) ListRevisions(ctx context.Context, projectID string, status *string, p pagination.Params) ([]Revision, pagination.Meta, error) {
	if status != nil {
		switch *status {
		case "draft", "issued", "superseded":
		default:
			return nil, pagination.Meta{}, apperror.BadRequest("status must be one of: draft, issued, superseded")
		}
	}

	items, total, err := s.repo.ListRevisions(ctx, projectID, status, p.Limit, p.Offset())
	if err != nil {
		return nil, pagination.Meta{}, apperror.Internal(err)
	}
	return items, pagination.NewMeta(p.Page, p.Limit, total), nil
}

func (s *Service) GetRevision(ctx context.Context, projectID, revisionID string) (*Revision, error) {
	if !utils.IsValidUUID(revisionID) {
		return nil, apperror.BadRequest("invalid revision id")
	}

	rev, err := s.repo.FindRevisionByID(ctx, projectID, revisionID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if rev == nil {
		return nil, apperror.NotFound("revision not found")
	}
	return rev, nil
}

func (s *Service) GetCurrentRevision(ctx context.Context, projectID string) (*Revision, error) {
	rev, err := s.repo.FindCurrentRevision(ctx, projectID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if rev == nil {
		return nil, apperror.NotFound("no current issued revision for this project")
	}
	return rev, nil
}

func (s *Service) IssueRevision(ctx context.Context, projectID, revisionID string, req IssueRevisionRequest, actor *middleware.AuthClaims) (*Revision, error) {
	if !utils.IsValidUUID(revisionID) {
		return nil, apperror.BadRequest("invalid revision id")
	}

	rev, err := s.repo.IssueRevision(ctx, projectID, revisionID, actor.UserID, req.PlannerNarrative)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if rev == nil {
		return nil, apperror.NotFound("revision not found")
	}
	return rev, nil
}

func (s *Service) UpsertWBS(ctx context.Context, projectID, revisionID string, req BulkCreateWBSRequest) ([]WBSGroup, error) {
	if !utils.IsValidUUID(revisionID) {
		return nil, apperror.BadRequest("invalid revision id")
	}

	rev, err := s.repo.FindRevisionByID(ctx, projectID, revisionID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if rev == nil {
		return nil, apperror.NotFound("revision not found")
	}

	groups, err := s.repo.BulkUpsertWBS(ctx, projectID, revisionID, req.Groups)
	if err != nil {
		if errors.Is(err, ErrForeignKey) {
			return nil, apperror.BadRequest("invalid parent_id")
		}
		return nil, apperror.Internal(err)
	}
	return groups, nil
}

func (s *Service) UpsertActivities(ctx context.Context, projectID, revisionID string, req BulkCreateActivitiesRequest) ([]Activity, error) {
	if !utils.IsValidUUID(revisionID) {
		return nil, apperror.BadRequest("invalid revision id")
	}

	rev, err := s.repo.FindRevisionByID(ctx, projectID, revisionID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if rev == nil {
		return nil, apperror.NotFound("revision not found")
	}

	activities, err := s.repo.BulkUpsertActivities(ctx, projectID, revisionID, req.Activities)
	if err != nil {
		if errors.Is(err, ErrForeignKey) {
			return nil, apperror.BadRequest("invalid wbs_group_id")
		}
		return nil, apperror.Internal(err)
	}
	return activities, nil
}

func (s *Service) UpsertRelationships(ctx context.Context, projectID, revisionID string, req BulkCreateRelationshipsRequest) ([]Relationship, error) {
	if !utils.IsValidUUID(revisionID) {
		return nil, apperror.BadRequest("invalid revision id")
	}

	rev, err := s.repo.FindRevisionByID(ctx, projectID, revisionID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if rev == nil {
		return nil, apperror.NotFound("revision not found")
	}

	rels, err := s.repo.BulkUpsertRelationships(ctx, revisionID, req.Relationships)
	if err != nil {
		if errors.Is(err, ErrForeignKey) {
			return nil, apperror.BadRequest("invalid predecessor or successor activity id")
		}
		if errors.Is(err, ErrCheck) {
			return nil, apperror.BadRequest("predecessor and successor activity must be different")
		}
		return nil, apperror.Internal(err)
	}
	return rels, nil
}

func (s *Service) GetGantt(ctx context.Context, projectID, revisionID string, filter GanttFilter) (*GanttResponse, error) {
	if !utils.IsValidUUID(revisionID) {
		return nil, apperror.BadRequest("invalid revision id")
	}
	if filter.Status != nil {
		switch *filter.Status {
		case "planned", "on_track", "critical", "completed", "no_info":
		default:
			return nil, apperror.BadRequest("invalid activity status filter")
		}
	}

	rev, err := s.repo.FindRevisionByID(ctx, projectID, revisionID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if rev == nil {
		return nil, apperror.NotFound("revision not found")
	}

	wbs, err := s.repo.ListWBSByRevision(ctx, revisionID)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	activities, err := s.repo.ListActivitiesByRevision(ctx, revisionID, filter)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	relationships, err := s.repo.ListRelationshipsByRevision(ctx, revisionID)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	return &GanttResponse{
		Revision:      rev,
		WBSGroups:     wbs,
		Activities:    activities,
		Relationships: relationships,
	}, nil
}

func (s *Service) GetDrivingPath(ctx context.Context, projectID, revisionID string) ([]Activity, error) {
	if !utils.IsValidUUID(revisionID) {
		return nil, apperror.BadRequest("invalid revision id")
	}

	rev, err := s.repo.FindRevisionByID(ctx, projectID, revisionID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if rev == nil {
		return nil, apperror.NotFound("revision not found")
	}

	items, err := s.repo.ListDrivingPath(ctx, revisionID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return items, nil
}

func (s *Service) GetMovement(ctx context.Context, projectID, fromRevID, toRevID string, onlyMoved bool) ([]ActivityDelta, error) {
	if !utils.IsValidUUID(fromRevID) {
		return nil, apperror.BadRequest("invalid from revision id")
	}
	if !utils.IsValidUUID(toRevID) {
		return nil, apperror.BadRequest("invalid to revision id")
	}

	items, err := s.repo.ListMovementDeltas(ctx, projectID, fromRevID, toRevID, onlyMoved)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return items, nil
}

func (s *Service) GetActivityHistory(ctx context.Context, projectID, activityCode string) ([]ActivityHistoryPoint, error) {
	code := strings.TrimSpace(activityCode)
	if code == "" {
		return nil, apperror.BadRequest("activity code is required")
	}

	items, err := s.repo.ListActivityHistory(ctx, projectID, code)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return items, nil
}

func (s *Service) ImportRevision(ctx context.Context, projectID string, meta ImportRevisionMeta, filename string, fileBytes []byte, actor *middleware.AuthClaims) (*ImportRevisionResponse, error) {
	if s.parser == nil {
		return nil, apperror.New(503, "programme parser is not configured")
	}
	meta.Code = strings.TrimSpace(meta.Code)
	meta.Title = strings.TrimSpace(meta.Title)
	if meta.Code == "" || meta.Title == "" {
		return nil, apperror.BadRequest("code and title are required")
	}
	if meta.RevisionNumber < 0 {
		return nil, apperror.BadRequest("revision_number must be >= 0")
	}
	if meta.PreviousRevisionID != nil && !utils.IsValidUUID(*meta.PreviousRevisionID) {
		return nil, apperror.BadRequest("invalid previous_revision_id")
	}

	parsed, err := s.parser.Parse(ctx, filename, fileBytes)
	if err != nil {
		if errors.Is(err, parser.ErrUnsupportedFormat) {
			return nil, apperror.BadRequest(err.Error())
		}
		if errors.Is(err, parser.ErrMPXJNotConfigured) {
			return nil, apperror.New(503, err.Error())
		}
		return nil, apperror.BadRequest("failed to parse programme file: " + err.Error())
	}

	res, err := s.repo.ImportParsedRevision(ctx, projectID, meta, parsed)
	if err != nil {
		if errors.Is(err, ErrConflict) {
			return nil, apperror.Conflict("revision code or revision number already exists for this project")
		}
		if errors.Is(err, ErrForeignKey) {
			return nil, apperror.BadRequest("invalid project_id or previous_revision_id")
		}
		return nil, apperror.Internal(err)
	}

	if meta.AutoIssue {
		issued, err := s.repo.IssueRevision(ctx, projectID, res.Revision.ID, actor.UserID, nil)
		if err != nil {
			return nil, apperror.Internal(err)
		}
		if issued != nil {
			res.Revision = issued
		}
	}

	return res, nil
}
