package programme

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"sabree/internal/middleware"
	"sabree/internal/shared/apperror"
	"sabree/internal/shared/pagination"
	"sabree/internal/shared/response"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) CreateRevision(c *gin.Context) {
	var req CreateRevisionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	rev, err := h.svc.CreateRevision(c.Request.Context(), c.Param("projectId"), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Created(c, "revision created", rev)
}

func (h *Handler) ListRevisions(c *gin.Context) {
	var status *string
	if v := strings.TrimSpace(c.Query("status")); v != "" {
		status = &v
	}

	p := pagination.FromGin(c)
	items, meta, err := h.svc.ListRevisions(c.Request.Context(), c.Param("projectId"), status, p)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Paginated(c, "ok", items, meta)
}

func (h *Handler) GetCurrentRevision(c *gin.Context) {
	rev, err := h.svc.GetCurrentRevision(c.Request.Context(), c.Param("projectId"))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "ok", rev)
}

func (h *Handler) GetRevision(c *gin.Context) {
	rev, err := h.svc.GetRevision(c.Request.Context(), c.Param("projectId"), c.Param("revisionId"))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "ok", rev)
}

func (h *Handler) IssueRevision(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("unauthorized"))
		return
	}

	var req IssueRevisionRequest
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, err)
			return
		}
	}

	rev, err := h.svc.IssueRevision(c.Request.Context(), c.Param("projectId"), c.Param("revisionId"), req, actor)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "revision issued", rev)
}

func (h *Handler) UpsertWBS(c *gin.Context) {
	var req BulkCreateWBSRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	groups, err := h.svc.UpsertWBS(c.Request.Context(), c.Param("projectId"), c.Param("revisionId"), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "wbs groups saved", groups)
}

func (h *Handler) UpsertActivities(c *gin.Context) {
	var req BulkCreateActivitiesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	activities, err := h.svc.UpsertActivities(c.Request.Context(), c.Param("projectId"), c.Param("revisionId"), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "activities saved", activities)
}

func (h *Handler) UpsertRelationships(c *gin.Context) {
	var req BulkCreateRelationshipsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}

	rels, err := h.svc.UpsertRelationships(c.Request.Context(), c.Param("projectId"), c.Param("revisionId"), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "relationships saved", rels)
}

func (h *Handler) GetGantt(c *gin.Context) {
	filter := GanttFilter{
		Search: strings.TrimSpace(c.Query("search")),
	}

	if v := strings.TrimSpace(c.Query("status")); v != "" {
		filter.Status = &v
	}
	if v := strings.TrimSpace(c.Query("critical")); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			response.Error(c, apperror.BadRequest("critical must be true or false"))
			return
		}
		filter.Critical = &b
	}
	if v := strings.TrimSpace(c.Query("max_float")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			response.Error(c, apperror.BadRequest("max_float must be an integer"))
			return
		}
		filter.MaxFloat = &n
	}

	data, err := h.svc.GetGantt(c.Request.Context(), c.Param("projectId"), c.Param("revisionId"), filter)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "ok", data)
}

func (h *Handler) GetDrivingPath(c *gin.Context) {
	items, err := h.svc.GetDrivingPath(c.Request.Context(), c.Param("projectId"), c.Param("revisionId"))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "ok", items)
}

func (h *Handler) GetMovement(c *gin.Context) {
	fromRev := strings.TrimSpace(c.Query("from"))
	toRev := strings.TrimSpace(c.Query("to"))
	onlyMoved := !strings.EqualFold(c.Query("only_moved"), "false")

	items, err := h.svc.GetMovement(c.Request.Context(), c.Param("projectId"), fromRev, toRev, onlyMoved)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "ok", items)
}

func (h *Handler) GetActivityHistory(c *gin.Context) {
	items, err := h.svc.GetActivityHistory(c.Request.Context(), c.Param("projectId"), c.Param("activityCode"))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "ok", items)
}
