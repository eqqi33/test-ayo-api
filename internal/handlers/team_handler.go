package handlers

import (
	"log"
	"net/http"
	"strconv"

	"test-ayo/internal/models"
	"test-ayo/internal/services"

	"github.com/gin-gonic/gin"
)

type TeamHandler struct {
	teamService services.TeamService
}

func NewTeamHandler(teamService services.TeamService) *TeamHandler {
	return &TeamHandler{teamService: teamService}
}

// Create godoc
// @Summary      Buat tim baru
// @Description  Membuat tim sepak bola baru
// @Tags         Teams
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      models.CreateTeamRequest     true  "Data tim"
// @Success      201   {object}  models.SwaggerTeamResponse
// @Failure      400   {object}  models.ErrorResponse
// @Failure      401   {object}  models.ErrorResponse
// @Failure      409   {object}  models.ErrorResponse  "Nama tim sudah ada"
// @Failure      500   {object}  models.ErrorResponse
// @Router       /teams [post]
func (h *TeamHandler) Create(c *gin.Context) {
	var req models.CreateTeamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.Error("invalid request: "+err.Error()))
		return
	}

	team, err := h.teamService.Create(c.Request.Context(), &req)
	if err != nil {
		if err.Error() == "team name already exists" {
			c.JSON(http.StatusConflict, models.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] Team.Create: %v", err)
		c.JSON(http.StatusInternalServerError, models.Error("internal server error"))
		return
	}

	c.JSON(http.StatusCreated, models.Success("team created successfully", team))
}

// GetAll godoc
// @Summary      Ambil semua tim
// @Description  Mengembalikan daftar tim dengan paginasi dan pencarian
// @Tags         Teams
// @Produce      json
// @Security     BearerAuth
// @Param        page    query     int     false  "Halaman (default: 1)"
// @Param        limit   query     int     false  "Jumlah per halaman, maks 50 (default: 20)"
// @Param        search  query     string  false  "Cari berdasarkan nama atau kota"
// @Success      200  {object}  models.SwaggerPaginatedTeamResponse
// @Failure      401  {object}  models.ErrorResponse
// @Failure      500  {object}  models.ErrorResponse
// @Router       /teams [get]
func (h *TeamHandler) GetAll(c *gin.Context) {
	var q models.TeamListQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, models.Error("invalid query params: "+err.Error()))
		return
	}
	q.Normalize()

	teams, total, err := h.teamService.GetAll(c.Request.Context(), q.Offset(), q.Limit, q.Search)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Error("failed to fetch teams"))
		return
	}

	c.JSON(http.StatusOK, models.SuccessPaginated("teams retrieved successfully", teams,
		models.NewPaginationMeta(q.Page, q.Limit, total)))
}

// GetByID godoc
// @Summary      Ambil tim berdasarkan ID
// @Description  Mengembalikan detail satu tim
// @Tags         Teams
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "Team ID"
// @Success      200  {object}  models.SwaggerTeamResponse
// @Failure      400  {object}  models.ErrorResponse
// @Failure      401  {object}  models.ErrorResponse
// @Failure      404  {object}  models.ErrorResponse
// @Router       /teams/{id} [get]
func (h *TeamHandler) GetByID(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, models.Error("invalid team ID"))
		return
	}

	team, err := h.teamService.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, models.Error(err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.Success("team retrieved successfully", team))
}

// Update godoc
// @Summary      Update tim
// @Description  Memperbarui data tim. Semua field opsional.
// @Tags         Teams
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int                          true  "Team ID"
// @Param        body  body      models.UpdateTeamRequest     true  "Field yang ingin diupdate"
// @Success      200   {object}  models.SwaggerTeamResponse
// @Failure      400   {object}  models.ErrorResponse
// @Failure      401   {object}  models.ErrorResponse
// @Failure      404   {object}  models.ErrorResponse
// @Failure      409   {object}  models.ErrorResponse
// @Failure      500   {object}  models.ErrorResponse
// @Router       /teams/{id} [put]
func (h *TeamHandler) Update(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, models.Error("invalid team ID"))
		return
	}

	var req models.UpdateTeamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.Error("invalid request: "+err.Error()))
		return
	}

	team, err := h.teamService.Update(c.Request.Context(), id, &req)
	if err != nil {
		if err.Error() == "team not found" {
			c.JSON(http.StatusNotFound, models.Error(err.Error()))
			return
		} else if err.Error() == "team name already exists" {
			c.JSON(http.StatusConflict, models.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] Team.Update: %v", err)
		c.JSON(http.StatusInternalServerError, models.Error("internal server error"))
		return
	}

	c.JSON(http.StatusOK, models.Success("team updated successfully", team))
}

// Delete godoc
// @Summary      Hapus tim
// @Description  Soft delete tim berdasarkan ID
// @Tags         Teams
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "Team ID"
// @Success      200  {object}  models.SwaggerDeleteResponse
// @Failure      400  {object}  models.ErrorResponse
// @Failure      401  {object}  models.ErrorResponse
// @Failure      404  {object}  models.ErrorResponse
// @Failure      500  {object}  models.ErrorResponse
// @Router       /teams/{id} [delete]
func (h *TeamHandler) Delete(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, models.Error("invalid team ID"))
		return
	}

	if err := h.teamService.Delete(c.Request.Context(), id); err != nil {
		if err.Error() == "team not found" {
			c.JSON(http.StatusNotFound, models.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] Team.Delete: %v", err)
		c.JSON(http.StatusInternalServerError, models.Error("internal server error"))
		return
	}

	c.JSON(http.StatusOK, models.Success("team deleted successfully", nil))
}

// parseUintParam parses a URL parameter as uint
func parseUintParam(c *gin.Context, key string) (uint, error) {
	val, err := strconv.ParseUint(c.Param(key), 10, 64)
	return uint(val), err
}
