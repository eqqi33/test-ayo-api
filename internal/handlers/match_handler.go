package handlers

import (
	"log"
	"net/http"

	"test-ayo/internal/domain/entities"
	"test-ayo/internal/models"
	"test-ayo/internal/services"

	"github.com/gin-gonic/gin"
)

type MatchHandler struct {
	matchService services.MatchService
}

func NewMatchHandler(matchService services.MatchService) *MatchHandler {
	return &MatchHandler{matchService: matchService}
}

func toMatchScheduleResponse(m *entities.Match) *models.MatchScheduleResponse {
	resp := &models.MatchScheduleResponse{
		ID:         m.ID,
		MatchDate:  m.MatchDate.UTC().Format("2006-01-02"),
		MatchTime:  m.MatchDate.UTC().Format("15:04"),
		HomeTeamID: m.HomeTeamID,
		AwayTeamID: m.AwayTeamID,
		Status:     m.Status,
		CreatedAt:  m.CreatedAt,
		UpdatedAt:  m.UpdatedAt,
	}
	if m.HomeTeam.ID != 0 {
		homeTeam := m.HomeTeam
		resp.HomeTeam = &homeTeam
	}
	if m.AwayTeam.ID != 0 {
		awayTeam := m.AwayTeam
		resp.AwayTeam = &awayTeam
	}
	return resp
}

// Create godoc
// @Summary      Buat jadwal pertandingan
// @Description  Membuat jadwal pertandingan baru antara dua tim
// @Tags         Matches
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      models.CreateMatchRequest     true  "Data jadwal"
// @Success      201   {object}  models.SwaggerMatchResponse
// @Failure      400   {object}  models.ErrorResponse  "Data tidak valid atau tim sama"
// @Failure      401   {object}  models.ErrorResponse
// @Failure      404   {object}  models.ErrorResponse  "Tim tidak ditemukan"
// @Failure      500   {object}  models.ErrorResponse
// @Router       /matches [post]
func (h *MatchHandler) Create(c *gin.Context) {
	var req models.CreateMatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.Error("invalid request: "+err.Error()))
		return
	}

	match, err := h.matchService.Create(c.Request.Context(), &req)
	if err != nil {
		if containsSubstring(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, models.Error(err.Error()))
			return
		} else if containsSubstring(err.Error(), "invalid match_date") || containsSubstring(err.Error(), "must be different") {
			c.JSON(http.StatusBadRequest, models.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] Match.Create: %v", err)
		c.JSON(http.StatusInternalServerError, models.Error("internal server error"))
		return
	}

	c.JSON(http.StatusCreated, models.Success("match scheduled successfully", toMatchScheduleResponse(match)))
}

// GetAll godoc
// @Summary      Ambil semua pertandingan
// @Description  Mengembalikan daftar jadwal pertandingan dengan paginasi dan filter
// @Tags         Matches
// @Produce      json
// @Security     BearerAuth
// @Param        page    query     int     false  "Halaman (default: 1)"
// @Param        limit   query     int     false  "Jumlah per halaman, maks 50 (default: 20)"
// @Param        status  query     string  false  "Filter status: scheduled, completed"
// @Param        search  query     string  false  "Cari berdasarkan nama tim"
// @Success      200  {object}  models.SwaggerPaginatedMatchResponse
// @Failure      401  {object}  models.ErrorResponse
// @Failure      500  {object}  models.ErrorResponse
// @Router       /matches [get]
func (h *MatchHandler) GetAll(c *gin.Context) {
	var q models.MatchListQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, models.Error("invalid query params: "+err.Error()))
		return
	}
	q.Normalize()

	matches, total, err := h.matchService.GetAll(c.Request.Context(), q.Offset(), q.Limit, q.Status, q.Search)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Error("failed to fetch matches"))
		return
	}

	responses := make([]*models.MatchScheduleResponse, 0, len(matches))
	for _, m := range matches {
		responses = append(responses, toMatchScheduleResponse(m))
	}

	c.JSON(http.StatusOK, models.SuccessPaginated("matches retrieved successfully", responses,
		models.NewPaginationMeta(q.Page, q.Limit, total)))
}

// GetByID godoc
// @Summary      Ambil pertandingan berdasarkan ID
// @Description  Mengembalikan detail satu jadwal pertandingan
// @Tags         Matches
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "Match ID"
// @Success      200  {object}  models.SwaggerMatchResponse
// @Failure      400  {object}  models.ErrorResponse
// @Failure      401  {object}  models.ErrorResponse
// @Failure      404  {object}  models.ErrorResponse
// @Router       /matches/{id} [get]
func (h *MatchHandler) GetByID(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, models.Error("invalid match ID"))
		return
	}

	match, err := h.matchService.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, models.Error(err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.Success("match retrieved successfully", toMatchScheduleResponse(match)))
}

// Update godoc
// @Summary      Update jadwal pertandingan
// @Description  Memperbarui jadwal pertandingan. Tidak bisa mengubah pertandingan yang sudah completed.
// @Tags         Matches
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int                           true  "Match ID"
// @Param        body  body      models.UpdateMatchRequest     true  "Field yang ingin diupdate"
// @Success      200   {object}  models.SwaggerMatchResponse
// @Failure      400   {object}  models.ErrorResponse  "Match sudah completed"
// @Failure      401   {object}  models.ErrorResponse
// @Failure      404   {object}  models.ErrorResponse
// @Failure      500   {object}  models.ErrorResponse
// @Router       /matches/{id} [put]
func (h *MatchHandler) Update(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, models.Error("invalid match ID"))
		return
	}

	var req models.UpdateMatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.Error("invalid request: "+err.Error()))
		return
	}

	match, err := h.matchService.Update(c.Request.Context(), id, &req)
	if err != nil {
		if containsSubstring(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, models.Error(err.Error()))
			return
		} else if containsSubstring(err.Error(), "cannot update") || containsSubstring(err.Error(), "invalid match_date") || containsSubstring(err.Error(), "must be different") {
			c.JSON(http.StatusBadRequest, models.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] Match.Update: %v", err)
		c.JSON(http.StatusInternalServerError, models.Error("internal server error"))
		return
	}

	c.JSON(http.StatusOK, models.Success("match updated successfully", toMatchScheduleResponse(match)))
}

// Delete godoc
// @Summary      Hapus pertandingan
// @Description  Soft delete jadwal pertandingan
// @Tags         Matches
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "Match ID"
// @Success      200  {object}  models.SwaggerDeleteResponse
// @Failure      400  {object}  models.ErrorResponse
// @Failure      401  {object}  models.ErrorResponse
// @Failure      404  {object}  models.ErrorResponse
// @Failure      500  {object}  models.ErrorResponse
// @Router       /matches/{id} [delete]
func (h *MatchHandler) Delete(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, models.Error("invalid match ID"))
		return
	}

	if err := h.matchService.Delete(c.Request.Context(), id); err != nil {
		if err.Error() == "match not found" {
			c.JSON(http.StatusNotFound, models.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] Match.Delete: %v", err)
		c.JSON(http.StatusInternalServerError, models.Error("internal server error"))
		return
	}

	c.JSON(http.StatusOK, models.Success("match deleted successfully", nil))
}

// ReportResult godoc
// @Summary      Laporkan hasil pertandingan
// @Description  Melaporkan hasil akhir pertandingan beserta detail gol. home_score harus sama dengan jumlah gol dari pemain tim home. Bisa di-report ulang untuk koreksi.
// @Tags         Matches
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int                          true  "Match ID"
// @Param        body  body      models.MatchResultRequest    true  "Hasil pertandingan"
// @Success      200   {object}  models.SwaggerMatchResultResponse
// @Failure      400   {object}  models.ErrorResponse  "Skor tidak konsisten atau pemain bukan dari tim ini"
// @Failure      401   {object}  models.ErrorResponse
// @Failure      404   {object}  models.ErrorResponse
// @Failure      500   {object}  models.ErrorResponse
// @Router       /matches/{id}/result [post]
func (h *MatchHandler) ReportResult(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, models.Error("invalid match ID"))
		return
	}

	var req models.MatchResultRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.Error("invalid request: "+err.Error()))
		return
	}

	result, err := h.matchService.ReportResult(c.Request.Context(), id, &req)
	if err != nil {
		if containsSubstring(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, models.Error(err.Error()))
			return
		} else if containsSubstring(err.Error(), "does not belong") || containsSubstring(err.Error(), "does not match") {
			c.JSON(http.StatusBadRequest, models.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] Match.ReportResult: %v", err)
		c.JSON(http.StatusInternalServerError, models.Error("internal server error"))
		return
	}

	c.JSON(http.StatusOK, models.Success("match result reported successfully", result))
}

// GetResult godoc
// @Summary      Ambil hasil pertandingan
// @Description  Mengembalikan hasil akhir pertandingan beserta detail gol. final_status: Tim Home Menang | Tim Away Menang | Draw
// @Tags         Matches
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "Match ID"
// @Success      200  {object}  models.SwaggerMatchResultResponse
// @Failure      400  {object}  models.ErrorResponse
// @Failure      401  {object}  models.ErrorResponse
// @Failure      404  {object}  models.ErrorResponse  "Hasil belum dilaporkan"
// @Router       /matches/{id}/result [get]
func (h *MatchHandler) GetResult(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, models.Error("invalid match ID"))
		return
	}

	result, err := h.matchService.GetResult(c.Request.Context(), id)
	if err != nil {
		status := http.StatusNotFound
		c.JSON(status, models.Error(err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.Success("match result retrieved successfully", result))
}
