package event

import (
	"context"
	"errors"
	baseEntity "go-projects/backoffice-service/internal/adapter/inbound/rest/entity"
	"go-projects/backoffice-service/internal/adapter/inbound/rest/event/entity"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// IncrementQuota dipakai order-service lewat internal API sebagai kompensasi
// saga saat DecrementQuota sukses tapi penerbitan tiket di order-service
// gagal setelahnya.
func (h *Handler) IncrementQuota(fctx *fiber.Ctx) error {
	ctx := context.Background()

	id, err := strconv.ParseInt(fctx.Params("id"), 10, 64)
	if err != nil {
		return fctx.Status(fiber.StatusBadRequest).JSON(
			baseEntity.BaseResponse{}.ToResponse("event id tidak valid", fiber.StatusBadRequest, nil, nil),
		)
	}

	var req entity.QuotaRequest
	if err := fctx.BodyParser(&req); err != nil {
		return err
	}
	// quantity <= 0 akan membalik arah perubahan kuota.
	if req.Quantity <= 0 {
		return fctx.Status(fiber.StatusBadRequest).JSON(
			baseEntity.BaseResponse{}.ToResponse("quantity harus lebih dari 0", fiber.StatusBadRequest, nil, nil),
		)
	}

	if err := h.Service.Event.IncrementQuota(ctx, id, req.Quantity, req.Reference); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fctx.Status(fiber.StatusNotFound).JSON(
				baseEntity.BaseResponse{}.ToResponse("event tidak ditemukan", fiber.StatusNotFound, nil, nil),
			)
		}
		return err
	}

	return fctx.SendStatus(fiber.StatusOK)
}
