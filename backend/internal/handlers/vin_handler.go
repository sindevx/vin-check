package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sinkerd/vin-vehicle/internal/dto"
	"github.com/sinkerd/vin-vehicle/internal/services"
	"github.com/sinkerd/vin-vehicle/pkg/response"
)

type VINHandler struct {
	vinService *services.VINService
}

func NewVINHandler(vs *services.VINService) *VINHandler {
	return &VINHandler{vinService: vs}
}

// POST /api/v1/vin/lookup
func (h *VINHandler) Lookup(c *gin.Context) {
	var req dto.LookupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, map[string]string{
			"error":   "invalid_request",
			"message": err.Error(),
		})
		return
	}

	result, status, err := h.vinService.Lookup(c.Request.Context(), req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, map[string]string{
			"error":   "internal_error",
			"message": err.Error(),
		})
		return
	}

	if status == 400 {
		c.JSON(http.StatusBadRequest, result)
		return
	}
	c.JSON(status, result)
}

// GET /api/v1/vin/jobs/:job_id
func (h *VINHandler) GetJob(c *gin.Context) {
	jobID := c.Param("job_id")
	if jobID == "" {
		response.Error(c, http.StatusBadRequest, map[string]string{
			"error":   "missing_job_id",
			"message": "job_id is required",
		})
		return
	}

	state, err := h.vinService.GetJob(c.Request.Context(), jobID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, map[string]string{
			"error":   "internal_error",
			"message": err.Error(),
		})
		return
	}
	if state == nil {
		response.Error(c, http.StatusNotFound, map[string]string{
			"error":   "not_found",
			"message": "job not found or expired",
		})
		return
	}

	c.JSON(http.StatusOK, state)
}
