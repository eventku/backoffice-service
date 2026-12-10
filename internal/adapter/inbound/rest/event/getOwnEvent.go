package event

import (
	"errors"
	baseEntity "go-projects/backoffice-service/internal/adapter/inbound/rest/entity"
	"go-projects/backoffice-service/internal/adapter/inbound/rest/event/entity"
	ucEntity "go-projects/backoffice-service/internal/service/entity/event"
	eventService "go-projects/backoffice-service/internal/service/event"
	"go-projects/backoffice-service/pkg/token"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

// viewerFrom membaca identitas yang ditaruh middleware Auth. Tanpa middleware
// hasilnya Viewer kosong, yang tidak memiliki event apa pun.
func viewerFrom(fctx *fiber.Ctx) ucEntity.Viewer {
	userID, _ := fctx.Locals("user-id").(int64)
	role, _ := fctx.Locals("role").(string)
	return ucEntity.Viewer{UserID: userID, IsAdmin: role == token.RoleAdmin}
}

// GetOwnListEvent: author hanya melihat event miliknya, admin melihat semua.
func (h *Handler) GetOwnListEvent(fctx *fiber.Ctx) error {
	var request entity.GetListEventRequest
	ucRequest := request.ToUcEntity()
	if viewer := viewerFrom(fctx); !viewer.IsAdmin {
		ucRequest.OwnerID = &viewer.UserID
	}

	resp, err := h.Service.Event.GetListEvent(fctx.Context(), ucRequest)
	if err != nil {
		return err
	}
	return fctx.Status(fiber.StatusOK).JSON(
		baseEntity.BaseResponse{}.ToResponse("Event Fetched Successfully", fiber.StatusOK, resp, nil),
	)
}

func (h *Handler) GetOwnEvent(fctx *fiber.Ctx) error {
	return h.owned(fctx, "Event Fetched Successfully", func(id int64, viewer ucEntity.Viewer) (any, error) {
		return h.Service.Event.GetOwnEvent(fctx.Context(), id, viewer)
	})
}

func (h *Handler) GetOwnEventForm(fctx *fiber.Ctx) error {
	return h.owned(fctx, "Event Form Retrieved Successfully", func(id int64, viewer ucEntity.Viewer) (any, error) {
		return h.Service.Event.GetOwnEventForm(fctx.Context(), id, viewer)
	})
}

func (h *Handler) owned(fctx *fiber.Ctx, message string, load func(int64, ucEntity.Viewer) (any, error)) error {
	id, err := strconv.ParseInt(fctx.Params("id"), 10, 64)
	if err != nil {
		return fctx.Status(fiber.StatusBadRequest).JSON(
			baseEntity.BaseResponse{}.ToResponse("event id tidak valid", fiber.StatusBadRequest, nil, nil),
		)
	}

	resp, err := load(id, viewerFrom(fctx))
	if errors.Is(err, eventService.ErrEventNotFound) {
		return fctx.Status(fiber.StatusNotFound).JSON(
			baseEntity.BaseResponse{}.ToResponse(err.Error(), fiber.StatusNotFound, nil, nil),
		)
	}
	if err != nil {
		return err
	}
	return fctx.Status(fiber.StatusOK).JSON(
		baseEntity.BaseResponse{}.ToResponse(message, fiber.StatusOK, resp, nil),
	)
}
