package model

type Req[T any] struct {
	HeaderReq HeaderReq `json:"headerReq" binding:"required"`
	Body      T         `json:"content"`
}

type HeaderReq struct {
	ReqID string `json:"reqId" binding:"required"`
}
