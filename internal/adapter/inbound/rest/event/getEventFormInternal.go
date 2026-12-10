package event

import (
	"context"
	baseEntity "go-projects/backoffice-service/internal/adapter/inbound/rest/entity"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// GetEventFormInternal sama seperti GetEventForm, tapi respons tidak dibungkus
// BaseResponse — dipakai order-service lewat internal API (lihat
// externals/event client di order-service, yang decode JSON langsung tanpa
// unwrap "data").
func (h *Handler) GetEventFormInternal(fctx *fiber.Ctx) error {
	ctx := context.Background()

	eventID, err := strconv.ParseInt(fctx.Params("id"), 10, 64)
	if err != nil {
		return fctx.Status(fiber.StatusBadRequest).JSON(
			baseEntity.BaseResponse{}.ToResponse("event id tidak valid", fiber.StatusBadRequest, nil, nil),
		)
	}

	form, err := h.Service.Event.GetEventForm(ctx, eventID)
	if err != nil {
		return err
	}

	return fctx.Status(fiber.StatusOK).JSON(form)
}
