package handlers

import (
	"log"
	"net/http"

	"test-ayo/internal/models"
	"test-ayo/internal/services"

	"github.com/gin-gonic/gin"
)

type PlayerHandler struct {
	playerService services.PlayerService
}

func NewPlayerHandler(playerService services.PlayerService) *PlayerHandler {
	return &PlayerHandler{playerService: playerService}
}

// Create godoc
// @Summary      Tambah pemain ke tim
// @Description  Menambahkan pemain baru ke tim tertentu. Posisi valid: penyerang, gelandang, bertahan, penjaga gawang.
// @Tags         Players
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        team_id  path      int                            true  "Team ID"
// @Param        body     body      models.CreatePlayerRequest     true  "Data pemain"
// @Success      201      {object}  models.SwaggerPlayerResponse
// @Failure      400      {object}  models.ErrorResponse  "Input tidak valid atau posisi salah"
// @Failure      401      {object}  models.ErrorResponse
// @Failure      404      {object}  models.ErrorResponse  "Tim tidak ditemukan"
// @Failure      409      {object}  models.ErrorResponse  "Nomor punggung sudah dipakai"
// @Failure      500      {object}  models.ErrorResponse
// @Router       /teams/{team_id}/players [post]
func (h *PlayerHandler) Create(c *gin.Context) {
	teamID, err := parseUintParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, models.Error("invalid team ID"))
		return
	}

	var req models.CreatePlayerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.Error("invalid request: "+err.Error()))
		return
	}

	player, err := h.playerService.Create(c.Request.Context(), teamID, &req)
	if err != nil {
		if err.Error() == "team not found" {
			c.JSON(http.StatusNotFound, models.Error(err.Error()))
			return
		} else if containsSubstring(err.Error(), "already taken") {
			c.JSON(http.StatusConflict, models.Error(err.Error()))
			return
		} else if containsSubstring(err.Error(), "invalid position") {
			c.JSON(http.StatusBadRequest, models.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] Player.Create: %v", err)
		c.JSON(http.StatusInternalServerError, models.Error("internal server error"))
		return
	}

	c.JSON(http.StatusCreated, models.Success("player created successfully", player))
}

// GetByTeam godoc
// @Summary      Semua pemain dalam tim
// @Description  Mengembalikan daftar pemain aktif dalam satu tim dengan paginasi dan filter
// @Tags         Players
// @Produce      json
// @Security     BearerAuth
// @Param        team_id   path      int     true   "Team ID"
// @Param        page      query     int     false  "Halaman (default: 1)"
// @Param        limit     query     int     false  "Jumlah per halaman, maks 50 (default: 20)"
// @Param        search    query     string  false  "Cari berdasarkan nama pemain"
// @Param        position  query     string  false  "Filter posisi: penyerang, gelandang, bertahan, penjaga gawang"
// @Success      200      {object}  models.SwaggerPaginatedPlayerResponse
// @Failure      400      {object}  models.ErrorResponse
// @Failure      401      {object}  models.ErrorResponse
// @Failure      404      {object}  models.ErrorResponse
// @Failure      500      {object}  models.ErrorResponse
// @Router       /teams/{team_id}/players [get]
func (h *PlayerHandler) GetByTeam(c *gin.Context) {
	teamID, err := parseUintParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, models.Error("invalid team ID"))
		return
	}

	var q models.PlayerListQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, models.Error("invalid query params: "+err.Error()))
		return
	}
	q.Normalize()

	players, total, err := h.playerService.GetByTeam(c.Request.Context(), teamID, q.Offset(), q.Limit, q.Search, q.Position)
	if err != nil {
		if err.Error() == "team not found" {
			c.JSON(http.StatusNotFound, models.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] Player.GetByTeam: %v", err)
		c.JSON(http.StatusInternalServerError, models.Error("internal server error"))
		return
	}

	c.JSON(http.StatusOK, models.SuccessPaginated("players retrieved successfully", players,
		models.NewPaginationMeta(q.Page, q.Limit, total)))
}

// GetByID godoc
// @Summary      Ambil pemain berdasarkan ID
// @Description  Mengembalikan detail satu pemain
// @Tags         Players
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "Player ID"
// @Success      200  {object}  models.SwaggerPlayerResponse
// @Failure      400  {object}  models.ErrorResponse
// @Failure      401  {object}  models.ErrorResponse
// @Failure      404  {object}  models.ErrorResponse
// @Router       /players/{id} [get]
func (h *PlayerHandler) GetByID(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, models.Error("invalid player ID"))
		return
	}

	player, err := h.playerService.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, models.Error(err.Error()))
		return
	}

	c.JSON(http.StatusOK, models.Success("player retrieved successfully", player))
}

// Update godoc
// @Summary      Update pemain
// @Description  Memperbarui data pemain. Semua field opsional. Tim tidak bisa diubah.
// @Tags         Players
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int                            true  "Player ID"
// @Param        body  body      models.UpdatePlayerRequest     true  "Field yang ingin diupdate"
// @Success      200   {object}  models.SwaggerPlayerResponse
// @Failure      400   {object}  models.ErrorResponse
// @Failure      401   {object}  models.ErrorResponse
// @Failure      404   {object}  models.ErrorResponse
// @Failure      409   {object}  models.ErrorResponse
// @Failure      500   {object}  models.ErrorResponse
// @Router       /players/{id} [put]
func (h *PlayerHandler) Update(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, models.Error("invalid player ID"))
		return
	}

	var req models.UpdatePlayerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.Error("invalid request: "+err.Error()))
		return
	}

	player, err := h.playerService.Update(c.Request.Context(), id, &req)
	if err != nil {
		if err.Error() == "player not found" {
			c.JSON(http.StatusNotFound, models.Error(err.Error()))
			return
		} else if containsSubstring(err.Error(), "already taken") {
			c.JSON(http.StatusConflict, models.Error(err.Error()))
			return
		} else if containsSubstring(err.Error(), "invalid position") {
			c.JSON(http.StatusBadRequest, models.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] Player.Update: %v", err)
		c.JSON(http.StatusInternalServerError, models.Error("internal server error"))
		return
	}

	c.JSON(http.StatusOK, models.Success("player updated successfully", player))
}

// Delete godoc
// @Summary      Hapus pemain
// @Description  Soft delete pemain berdasarkan ID
// @Tags         Players
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "Player ID"
// @Success      200  {object}  models.SwaggerDeleteResponse
// @Failure      400  {object}  models.ErrorResponse
// @Failure      401  {object}  models.ErrorResponse
// @Failure      404  {object}  models.ErrorResponse
// @Failure      500  {object}  models.ErrorResponse
// @Router       /players/{id} [delete]
func (h *PlayerHandler) Delete(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		c.JSON(http.StatusBadRequest, models.Error("invalid player ID"))
		return
	}

	if err := h.playerService.Delete(c.Request.Context(), id); err != nil {
		if err.Error() == "player not found" {
			c.JSON(http.StatusNotFound, models.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] Player.Delete: %v", err)
		c.JSON(http.StatusInternalServerError, models.Error("internal server error"))
		return
	}

	c.JSON(http.StatusOK, models.Success("player deleted successfully", nil))
}

func containsSubstring(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(s) > 0 && containsRune(s, sub))
}

func containsRune(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
