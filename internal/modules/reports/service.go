package reports

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"time"

	"sabree/internal/infrastructure/excel"
	"sabree/internal/middleware"
	"sabree/internal/shared/apperror"
	"sabree/internal/shared/pagination"
	"sabree/pkg/utils"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, projectID string, req CreateReportRequest, actor *middleware.AuthClaims) (*ReportDetail, error) {
	issuedAt := time.Now().UTC()
	if req.IssuedAt != nil {
		parsed, err := time.Parse(time.RFC3339, *req.IssuedAt)
		if err != nil {
			return nil, apperror.BadRequest("invalid issued_at timestamp")
		}
		issuedAt = parsed
	}

	req.Code = strings.TrimSpace(req.Code)
	req.Title = strings.TrimSpace(req.Title)
	req.PeriodLabel = strings.TrimSpace(req.PeriodLabel)
	req.Format = utils.DefaultString(req.Format, "pdf")
	req.WhatChanged = utils.TrimPtr(req.WhatChanged)
	req.MissingInformation = utils.TrimPtr(req.MissingInformation)

	detail, err := s.repo.Create(ctx, projectID, actor.UserID, req, issuedAt)
	if err != nil {
		if errors.Is(err, ErrConflict) {
			return nil, apperror.Conflict("report code already exists in this project")
		}
		if errors.Is(err, ErrForeignKey) {
			return nil, apperror.BadRequest("invalid project_id, revision_id, or file_upload_id")
		}
		return nil, apperror.Internal(err)
	}
	return detail, nil
}

func (s *Service) List(ctx context.Context, projectID string, filter ListFilter, p pagination.Params) ([]Report, pagination.Meta, error) {
	if filter.ReportType != nil {
		switch *filter.ReportType {
		case "weekly", "update", "register", "narrative":
		default:
			return nil, pagination.Meta{}, apperror.BadRequest("report_type must be weekly, update, register, or narrative")
		}
	}
	if filter.Format != nil {
		switch *filter.Format {
		case "pdf", "xlsx":
		default:
			return nil, pagination.Meta{}, apperror.BadRequest("format must be pdf or xlsx")
		}
	}
	if filter.RevisionID != nil && !utils.IsValidUUID(*filter.RevisionID) {
		return nil, pagination.Meta{}, apperror.BadRequest("invalid revision_id")
	}

	items, total, err := s.repo.List(ctx, projectID, filter, p.Limit, p.Offset())
	if err != nil {
		return nil, pagination.Meta{}, apperror.Internal(err)
	}
	return items, pagination.NewMeta(p.Page, p.Limit, total), nil
}

func (s *Service) GetByID(ctx context.Context, projectID, reportID string) (*ReportDetail, error) {
	if !utils.IsValidUUID(reportID) {
		return nil, apperror.BadRequest("invalid report id")
	}

	rep, err := s.repo.FindByID(ctx, projectID, reportID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if rep == nil {
		return nil, apperror.NotFound("report not found")
	}

	lookahead, err := s.repo.ListLookaheadRows(ctx, reportID)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	return &ReportDetail{
		Report:        rep,
		LookaheadRows: lookahead,
	}, nil
}

func (s *Service) Update(ctx context.Context, projectID, reportID string, req UpdateReportRequest) (*ReportDetail, error) {
	if !utils.IsValidUUID(reportID) {
		return nil, apperror.BadRequest("invalid report id")
	}

	req.Title = utils.TrimPtr(req.Title)
	req.PeriodLabel = utils.TrimPtr(req.PeriodLabel)
	req.WhatChanged = utils.TrimPtr(req.WhatChanged)
	req.MissingInformation = utils.TrimPtr(req.MissingInformation)

	detail, err := s.repo.Update(ctx, projectID, reportID, req)
	if err != nil {
		if errors.Is(err, ErrForeignKey) {
			return nil, apperror.BadRequest("invalid file_upload_id")
		}
		return nil, apperror.Internal(err)
	}
	if detail == nil {
		return nil, apperror.NotFound("report not found")
	}
	return detail, nil
}

func (s *Service) Delete(ctx context.Context, projectID, reportID string) error {
	if !utils.IsValidUUID(reportID) {
		return apperror.BadRequest("invalid report id")
	}

	deleted, err := s.repo.Delete(ctx, projectID, reportID)
	if err != nil {
		return apperror.Internal(err)
	}
	if !deleted {
		return apperror.NotFound("report not found")
	}
	return nil
}

func (s *Service) ExportXLSX(ctx context.Context, projectID, reportID string) (string, *bytes.Buffer, error) {
	detail, err := s.GetByID(ctx, projectID, reportID)
	if err != nil {
		return "", nil, err
	}

	headers := []string{"Activity Code", "Activity Name", "Start Date", "Finish Date", "Sort Order"}
	rows := make([][]any, 0, len(detail.LookaheadRows))
	for _, lr := range detail.LookaheadRows {
		rows = append(rows, []any{
			lr.ActivityCode,
			lr.ActivityName,
			lr.StartDate,
			lr.FinishDate,
			lr.SortOrder,
		})
	}

	buf, err := excel.ExportSheet("Lookahead", headers, rows)
	if err != nil {
		return "", nil, apperror.Internal(err)
	}

	filename := utils.Slugify(detail.Report.Code)
	if filename == "" {
		filename = "report"
	}
	return filename + ".xlsx", buf, nil
}
