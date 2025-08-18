package model

import (
	"fmt"
	"log/slog"

	"github.com/gin-gonic/gin"

	"github.com/RatchagridMek/go_template/app"
)

var (
	InvalidStatusCd         = "OOO001"
	InvalidStatusDesc       = "Invalid request body"
	InternalErrorStatusCd   = "OOO003"
	InternalErrorStatusDesc = "System Error"
	SuccessStatusCd         = "000000"
	SuccessStatusDesc       = "Success"
)

type ErrorStruct struct {
	Code string `json:"code"`
	Desc string `json:"desc"`
}

type Response struct {
	HeaderResp HeaderResp `json:"headerResp"`
	Content    any        `json:"content,omitempty"`
}

func ResponseSuccess(c *gin.Context, response any) Response {
	slog.Info("Response",
		slog.Any("content", response),
		slog.String("statusCode", SuccessStatusCd),
		slog.String("statusDesc", SuccessStatusDesc),
		slog.String("reqId", app.GetReqId(c.Request.Context())),
	)

	return Response{
		HeaderResp: HeaderResp{
			ReqId:      app.GetReqId(c.Request.Context()),
			StatusCd:   SuccessStatusCd,
			StatusDesc: SuccessStatusDesc,
		},
		Content: response,
	}
}

type HeaderResp struct {
	ReqId      string `json:"reqId"`
	StatusCd   string `json:"statusCd"`
	StatusDesc string `json:"statusDesc"`
}

func ResponseError(c *gin.Context, statusCd, statusDesc string, err error) Response {
	slog.ErrorContext(c.Request.Context(),
		statusCd,
		"error", err.Error(),
		"StatusDesc", statusDesc,
		"reqId", app.GetReqId(c.Request.Context()),
	)
	return Response{
		HeaderResp: HeaderResp{
			ReqId:      app.GetReqId(c.Request.Context()),
			StatusCd:   statusCd,
			StatusDesc: statusDesc,
		},
	}
}

func (err Response) Error() string {
	return fmt.Sprintf("%s: %s", err.HeaderResp.ReqId, err.HeaderResp.StatusDesc)
}
