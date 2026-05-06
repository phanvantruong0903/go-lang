package httpserver

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/sync/errgroup"
	"vantruong.com/hoc-golang/pkg/logger"
)

const (
	_defaultAddr            = ":8080"
	_defaultReadTimeout     = 5 * time.Second
	_defaultWriteTimeout    = 5 * time.Second
	_defaultShutdownTimeout = 5 * time.Second
)

type Server struct {
	c  context.Context
	eg *errgroup.Group // Go Routine

	Engine     *gin.Engine
	httpServer *http.Server
	notify     chan error

	address         string
	prefork         bool
	readTimeout     time.Duration
	writeTimeout    time.Duration
	shutdownTimeout time.Duration

	logger logger.Interface
}

func New(l logger.Interface, opts ...Option) *Server {
	group, ctx := errgroup.WithContext(context.Background())
	group.SetLimit(1) // set GoRoutine chỉ chạy 1 tránh máy thành Lambo

	// Khởi tạo 1 Server và gán cái địa chỉ của Server đó vào biến sv
	sv := &Server{
		c:  ctx,
		eg: group,

		Engine:     nil,
		httpServer: nil,
		notify:     make(chan error, 1),

		address:         _defaultAddr,
		readTimeout:     _defaultReadTimeout,
		writeTimeout:    _defaultWriteTimeout,
		shutdownTimeout: _defaultShutdownTimeout,

		logger: l,
	}

	for _, opt := range opts {
		opt(sv)
	}

	handler := gin.Default()
	sv.Engine = handler

	sv.httpServer = &http.Server{
		Addr:         sv.address,
		Handler:      handler,
		ReadTimeout:  sv.readTimeout,
		WriteTimeout: sv.writeTimeout,
	}

	return sv
}
