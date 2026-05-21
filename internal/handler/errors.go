package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func respondSuccess(c *gin.Context, httpStatus int, data any) {
	c.JSON(httpStatus, gin.H{"data": data, "success": true})
}

func respondError(c *gin.Context, httpStatus int, msg string) {
	c.JSON(httpStatus, gin.H{"error": msg, "success": false})
}

func respondGRPCError(c *gin.Context, err error) {
	st, ok := status.FromError(err)
	if !ok {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondError(c, grpcCodeToHTTP(st.Code()), st.Message())
}

func grpcCodeToHTTP(code codes.Code) int {
	switch code {
	case codes.NotFound:
		return http.StatusNotFound
	case codes.InvalidArgument:
		return http.StatusBadRequest
	case codes.AlreadyExists:
		return http.StatusConflict
	case codes.Unauthenticated:
		return http.StatusUnauthorized
	case codes.PermissionDenied:
		return http.StatusForbidden
	case codes.Unavailable:
		return http.StatusServiceUnavailable
	case codes.DeadlineExceeded:
		return http.StatusGatewayTimeout
	default:
		return http.StatusInternalServerError
	}
}
