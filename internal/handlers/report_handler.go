package handlers

import (
	"log"
	"net/http"

	"test-ayo/internal/models"
	"test-ayo/internal/services"

	"github.com/gin-gonic/gin"
)

type ReportHandler struct {
	reportService services.ReportService
}

func NewReportHandler(reportService services.ReportService) *ReportHandler {
	return &ReportHandler{reportService: reportService}
}

// GetAll godoc
// @Summary      Laporan semua pertandingan selesai
// @Description  Mengembalikan laporan lengkap pertandingan completed dengan paginasi, urut dari terbaru
// @Tags         Reports
// @Produce      json
// @Security     BearerAuth
// @Param        page   query     int  false  "Halaman (default: 1)"
// @Param        limit  query     int  false  "Jumlah per halaman, maks 50 (default: 20)"
// @Success      200  {object}  models.SwaggerPaginatedReportResponse
// @Failure      401  {object}  models.ErrorResponse
// @Failure      500  {object}  models.ErrorResponse
// @Router       /reports/matches [get]
func (h *ReportHandler) GetAll(c *gin.Context) {
	var q models.ReportListQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, models.Error("invalid query params: "+err.Error()))
		return
	}
	q.Normalize()

	reports, total, err := h.reportService.GetMatchReports(c.Request.Context(), q.Offset(), q.Limit)
	if err != nil {
		log.Printf("[ERROR] Report.GetAll: %v", err)
		c.JSON(http.StatusInternalServerError, models.Error("failed to fetch reports"))
		return
	}

	c.JSON(http.StatusOK, models.SuccessPaginated("match reports retrieved successfully", reports,
		models.NewPaginationMeta(q.Page, q.Limit, total)))
}

// GetByMatchID godoc
// @Summary      Laporan satu pertandingan
// @Description  Mengembalikan laporan lengkap satu pertandingan termasuk top scorer, akumulasi kemenangan, dan detail gol
// @Tags         Reports
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "Match ID"
// @Success      200  {object}  models.SwaggerMatchReportResponse
// @Failure      400  {object}  models.ErrorResponse
// @Failure      401  {object}  models.ErrorResponse
// @Failure      404  {object}  models.ErrorResponse  "Pertandingan tidak ditemukan atau hasil belum dilaporkan"
// @Failure      500  {object}  models.ErrorResponse
// @Router       /reports/matches/{id} [get]
func (h *ReportHandler) GetByMatchID(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, models.Error("invalid match ID"))
		return
	}

	report, err := h.reportService.GetMatchReport(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "match not found" || err.Error() == "match result not reported yet" {
			c.JSON(http.StatusNotFound, models.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] Report.GetByMatchID: %v", err)
		c.JSON(http.StatusInternalServerError, models.Error("internal server error"))
		return
	}

	c.JSON(http.StatusOK, models.Success("match report retrieved successfully", report))
}
