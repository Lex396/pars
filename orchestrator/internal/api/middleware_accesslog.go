package api

import (
	"bufio"
	"errors"
	"net"
	"net/http"
	"time"

	"parser/shared/logger"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	n, err := r.ResponseWriter.Write(b)
	r.bytes += n
	return n, err
}

func (r *statusRecorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	h, ok := r.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, errors.New("underlying ResponseWriter does not implement http.Hijacker")
	}
	return h.Hijack()
}

func AccessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		start := time.Now()

		rec := &statusRecorder{
			ResponseWriter: w,
			status:         http.StatusOK,
		}

		next.ServeHTTP(rec, req)

		logger.InfoF("http request",
			logger.FieldF("proto", req.Proto),
			logger.FieldF("method", req.Method),
			logger.FieldF("path", req.URL.Path),
			logger.FieldF("status", rec.status),
			logger.FieldF("bytes", rec.bytes),
			logger.FieldF("ms", time.Since(start).Milliseconds()),
		)
	})
}
