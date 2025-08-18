package feature1

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/RatchagridMek/go_template/app"
	"github.com/RatchagridMek/go_template/app/model"
)

type FeatureHandler interface {
	DoSomething(c *gin.Context)
}

type featureHandler struct {
	service FeatureService
}

func NewFeatureHandler(service FeatureService) FeatureHandler {
	return &featureHandler{service: service}
}

func (h *featureHandler) DoSomething(c *gin.Context) {
	var req model.Req[model.DoSomethingRequest]
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, model.ResponseError(c, model.InvalidStatusCd, model.InvalidStatusDesc, err))
		return
	}
	app.SetReqId(c, req.HeaderReq.ReqID)
	userData, err := h.service.DoSomething(c.Request.Context(), req)
	if err != nil {
		slog.ErrorContext(c.Request.Context(), err.Error())
		c.JSON(http.StatusOK, model.ResponseError(c, model.InternalErrorStatusCd, model.InternalErrorStatusDesc, err))
		return
	}
	c.JSON(http.StatusOK, model.ResponseSuccess(c, userData))
}
