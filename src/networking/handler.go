package networking

import (
	"Clavis/src/command"
	"Clavis/src/resp"
	"time"
)

type Handler struct {
	resp        *resp.RespSVC
	Dispatch    *command.Service
	ReadTimeout time.Duration
}

func NewHandler(limit int64, snapshotPath string, snapshotInterval time.Duration, readTimeout time.Duration) *Handler {
	return &Handler{
		resp:        resp.NewRespService(),
		Dispatch:    command.NewService(limit, snapshotPath, snapshotInterval),
		ReadTimeout: readTimeout,
	}
}
