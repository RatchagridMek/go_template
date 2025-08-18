package util

import "time"

type ctxKey string

const (
	ReqIdKey ctxKey = "reqId"
)

const (
	GracefulShutdownDuration = 10 * time.Second
	ServerReadHeaderTimeout  = 5 * time.Second
	ServerReadTimeout        = 5 * time.Second
	ServerWriteTimeout       = 10 * time.Second // request hangup after this durations
	HandlerTimeout           = ServerWriteTimeout - (time.Millisecond * 100)
)
