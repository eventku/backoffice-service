package event

import (
	"context"
	"errors"
	baseEntity "go-projects/backoffice-service/internal/adapter/inbound/rest/entity"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// GetEventInternal dipakai order-service lewat internal API (bukan untuk
// publik/frontend), lihat middleware.InternalOnly di api.go.
func (h *Handler) GetEventInternal(fctx *fiber.Ctx) error {
	ctx := context.Background()

	id, err := strconv.ParseInt(fctx.Params("id"), 10, 64)
	if err != nil {
		return fctx.Status(fiber.StatusBadRequest).JSON(
			baseEntity.BaseResponse{}.ToResponse("event id tidak valid", fiber.StatusBadRequest, nil, nil),
		)
	}

	resp, err := h.Service.Event.GetEventInternal(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fctx.Status(fiber.StatusNotFound).JSON(
				baseEntity.BaseResponse{}.ToResponse("event tidak ditemukan", fiber.StatusNotFound, nil, nil),
			)
		}
		return err
	}

	return fctx.Status(fiber.StatusOK).JSON(resp)
}
