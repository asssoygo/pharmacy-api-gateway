package handler

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"google.golang.org/protobuf/types/known/timestamppb"

	paymentpb "github.com/asssoygo/pharmacy-proto/gen/go/payment"
)

type PaymentHandler struct {
	client paymentpb.PaymentServiceClient
}

func NewPaymentHandler(client paymentpb.PaymentServiceClient) *PaymentHandler {
	return &PaymentHandler{client: client}
}

func (h *PaymentHandler) RegisterRoutes(r gin.IRouter) {
	r.GET("/stats", h.GetPaymentStats)
	r.GET("/daily-revenue", h.GetDailyRevenue)
	r.GET("/history", h.GetPaymentHistory)
	r.GET("/date-range", h.GetPaymentsByDateRange)
	r.GET("/status/:status", h.GetPaymentsByStatus)
	r.GET("/order/:order_id", h.GetPaymentByOrder)
	r.POST("/validate", h.ValidatePayment)
	r.POST("/", h.ProcessPayment)
	r.GET("/", h.GetPayments)
	r.GET("/:id", h.GetPayment)
	r.POST("/:id/refund", h.RefundPayment)
	r.PUT("/:id/status", h.UpdatePaymentStatus)
}

func (h *PaymentHandler) ProcessPayment(c *gin.Context) {
	var body struct {
		OrderId       string  `json:"order_id"`
		Amount        float64 `json:"amount"`
		PaymentMethod string  `json:"payment_method"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}
	resp, err := h.client.ProcessPayment(context.Background(), &paymentpb.ProcessPaymentRequest{
		OrderId:       body.OrderId,
		Amount:        body.Amount,
		PaymentMethod: body.PaymentMethod,
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusCreated, resp)
}

func (h *PaymentHandler) GetPayments(c *gin.Context) {
	page, _ := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 32)
	pageSize, _ := strconv.ParseInt(c.DefaultQuery("limit", "20"), 10, 32)
	resp, err := h.client.GetPayments(context.Background(), &paymentpb.GetPaymentsRequest{
		Page:     int32(page),
		PageSize: int32(pageSize),
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *PaymentHandler) GetPayment(c *gin.Context) {
	resp, err := h.client.GetPayment(context.Background(), &paymentpb.GetPaymentRequest{
		Id: c.Param("id"),
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *PaymentHandler) GetPaymentByOrder(c *gin.Context) {
	resp, err := h.client.GetPaymentByOrder(context.Background(), &paymentpb.GetPaymentByOrderRequest{
		OrderId: c.Param("order_id"),
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *PaymentHandler) RefundPayment(c *gin.Context) {
	var body struct {
		Amount float64 `json:"amount"`
		Reason string  `json:"reason"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}
	resp, err := h.client.RefundPayment(context.Background(), &paymentpb.RefundPaymentRequest{
		PaymentId: c.Param("id"),
		Amount:    body.Amount,
		Reason:    body.Reason,
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *PaymentHandler) GetPaymentStats(c *gin.Context) {
	resp, err := h.client.GetPaymentStats(context.Background(), &paymentpb.GetPaymentStatsRequest{})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *PaymentHandler) GetPaymentsByStatus(c *gin.Context) {
	statusVal, ok := paymentpb.PaymentStatus_value[c.Param("status")]
	if !ok {
		respondError(c, http.StatusBadRequest, "invalid status: use PENDING, AUTHORIZED, DECLINED, or REFUNDED")
		return
	}
	page, _ := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 32)
	pageSize, _ := strconv.ParseInt(c.DefaultQuery("limit", "20"), 10, 32)
	resp, err := h.client.GetPaymentsByStatus(context.Background(), &paymentpb.GetPaymentsByStatusRequest{
		Status:   paymentpb.PaymentStatus(statusVal),
		Page:     int32(page),
		PageSize: int32(pageSize),
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *PaymentHandler) GetDailyRevenue(c *gin.Context) {
	dateStr := c.Query("date")
	req := &paymentpb.GetDailyRevenueRequest{}
	if dateStr != "" {
		t, err := time.Parse(time.RFC3339, dateStr)
		if err != nil {
			respondError(c, http.StatusBadRequest, "date must be RFC3339 format")
			return
		}
		req.Date = timestamppb.New(t)
	}
	resp, err := h.client.GetDailyRevenue(context.Background(), req)
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *PaymentHandler) GetPaymentHistory(c *gin.Context) {
	resp, err := h.client.GetPaymentHistory(context.Background(), &paymentpb.GetPaymentHistoryRequest{
		OrderId: c.Query("order_id"),
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *PaymentHandler) UpdatePaymentStatus(c *gin.Context) {
	var body struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}
	statusVal, ok := paymentpb.PaymentStatus_value[body.Status]
	if !ok {
		respondError(c, http.StatusBadRequest, "invalid status: use PENDING, AUTHORIZED, DECLINED, or REFUNDED")
		return
	}
	resp, err := h.client.UpdatePaymentStatus(context.Background(), &paymentpb.UpdatePaymentStatusRequest{
		Id:     c.Param("id"),
		Status: paymentpb.PaymentStatus(statusVal),
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *PaymentHandler) ValidatePayment(c *gin.Context) {
	var body struct {
		PaymentId string `json:"payment_id"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}
	resp, err := h.client.ValidatePayment(context.Background(), &paymentpb.ValidatePaymentRequest{
		PaymentId: body.PaymentId,
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *PaymentHandler) GetPaymentsByDateRange(c *gin.Context) {
	req := &paymentpb.GetPaymentsByDateRangeRequest{
		Page:     1,
		PageSize: 20,
	}
	if s := c.Query("start"); s != "" {
		t, err := time.Parse(time.RFC3339, s)
		if err != nil {
			respondError(c, http.StatusBadRequest, "start must be RFC3339 format")
			return
		}
		req.From = timestamppb.New(t)
	}
	if e := c.Query("end"); e != "" {
		t, err := time.Parse(time.RFC3339, e)
		if err != nil {
			respondError(c, http.StatusBadRequest, "end must be RFC3339 format")
			return
		}
		req.To = timestamppb.New(t)
	}
	if p, err := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 32); err == nil {
		req.Page = int32(p)
	}
	if ps, err := strconv.ParseInt(c.DefaultQuery("limit", "20"), 10, 32); err == nil {
		req.PageSize = int32(ps)
	}

	resp, err := h.client.GetPaymentsByDateRange(context.Background(), req)
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}
