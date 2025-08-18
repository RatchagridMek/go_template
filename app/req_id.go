package app

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/RatchagridMek/go_template/util"
)

func ForwardRefIDOption(r *http.Request, ctxs ...context.Context) {
	ctx := context.Background()
	if len(ctxs) > 0 {
		ctx = ctxs[0]
	}

	if refID, ok := ctx.Value(util.ReqIdKey).(string); ok {
		r.Header.Add(string(util.ReqIdKey), refID)
	}
}

func SetReqId(c *gin.Context, reqId string) {
	c.Request = c.Request.WithContext(
		context.WithValue(c.Request.Context(), util.ReqIdKey, reqId),
	)
}

func GetReqId(ctx context.Context) string {
	if ref, ok := ctx.Value(util.ReqIdKey).(string); ok {
		return ref
	}
	return ""
}
