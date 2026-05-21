package handler

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	orderpb "github.com/asssoygo/pharmacy-proto/gen/go/order"
)

type OrderHandler struct {
	client orderpb.OrderServiceClient
}

func NewOrderHandler(client orderpb.OrderServiceClient) *OrderHandler {
	return &OrderHandler{client: client}
}

func (h *OrderHandler) RegisterRoutes(r gin.IRouter) {
	r.GET("/history", h.GetOrderHistory)
	r.GET("/customer/:customer_id", h.GetOrdersByCustomer)
	r.GET("/status/:status", h.GetOrdersByStatus)
	r.POST("/", h.CreateOrder)
	r.GET("/", h.GetOrders)
	r.GET("/:id", h.GetOrder)
	r.PUT("/:id/status", h.UpdateOrderStatus)
	r.POST("/:id/cancel", h.CancelOrder)
	r.POST("/:id/items", h.AddOrderItem)
	r.DELETE("/:id/items/:item_id", h.RemoveOrderItem)
	r.GET("/:id/items", h.GetOrderItems)
	r.GET("/:id/total", h.GetOrderTotal)
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var body struct {
		CustomerId string `json:"customer_id"`
		Items      []struct {
			ProductId string  `json:"product_id"`
			Quantity  int32   `json:"quantity"`
			UnitPrice float64 `json:"unit_price"`
		} `json:"items"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	items := make([]*orderpb.OrderItem, 0, len(body.Items))
	for _, it := range body.Items {
		items = append(items, &orderpb.OrderItem{
			ProductId: it.ProductId,
			Quantity:  it.Quantity,
			UnitPrice: it.UnitPrice,
		})
	}

	resp, err := h.client.CreateOrder(context.Background(), &orderpb.CreateOrderRequest{
		CustomerId: body.CustomerId,
		Items:      items,
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusCreated, resp)
}

func (h *OrderHandler) GetOrders(c *gin.Context) {
	page, _ := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 32)
	pageSize, _ := strconv.ParseInt(c.DefaultQuery("limit", "20"), 10, 32)
	resp, err := h.client.GetOrders(context.Background(), &orderpb.GetOrdersRequest{
		Page:     int32(page),
		PageSize: int32(pageSize),
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *OrderHandler) GetOrder(c *gin.Context) {
	resp, err := h.client.GetOrder(context.Background(), &orderpb.GetOrderRequest{
		Id: c.Param("id"),
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *OrderHandler) UpdateOrderStatus(c *gin.Context) {
	var body struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}
	statusVal, ok := orderpb.OrderStatus_value[body.Status]
	if !ok {
		respondError(c, http.StatusBadRequest, "invalid status: use PENDING, CONFIRMED, PAID, or CANCELLED")
		return
	}
	resp, err := h.client.UpdateOrderStatus(context.Background(), &orderpb.UpdateOrderStatusRequest{
		Id:     c.Param("id"),
		Status: orderpb.OrderStatus(statusVal),
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *OrderHandler) CancelOrder(c *gin.Context) {
	var body struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&body)
	resp, err := h.client.CancelOrder(context.Background(), &orderpb.CancelOrderRequest{
		Id:     c.Param("id"),
		Reason: body.Reason,
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *OrderHandler) GetOrdersByCustomer(c *gin.Context) {
	page, _ := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 32)
	pageSize, _ := strconv.ParseInt(c.DefaultQuery("limit", "20"), 10, 32)
	resp, err := h.client.GetOrdersByCustomer(context.Background(), &orderpb.GetOrdersByCustomerRequest{
		CustomerId: c.Param("customer_id"),
		Page:       int32(page),
		PageSize:   int32(pageSize),
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *OrderHandler) GetOrdersByStatus(c *gin.Context) {
	statusVal, ok := orderpb.OrderStatus_value[c.Param("status")]
	if !ok {
		respondError(c, http.StatusBadRequest, "invalid status: use PENDING, CONFIRMED, PAID, or CANCELLED")
		return
	}
	page, _ := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 32)
	pageSize, _ := strconv.ParseInt(c.DefaultQuery("limit", "20"), 10, 32)
	resp, err := h.client.GetOrdersByStatus(context.Background(), &orderpb.GetOrdersByStatusRequest{
		Status:   orderpb.OrderStatus(statusVal),
		Page:     int32(page),
		PageSize: int32(pageSize),
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *OrderHandler) AddOrderItem(c *gin.Context) {
	var body struct {
		ProductId string `json:"product_id"`
		Quantity  int32  `json:"quantity"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}
	resp, err := h.client.AddOrderItem(context.Background(), &orderpb.AddOrderItemRequest{
		OrderId:   c.Param("id"),
		ProductId: body.ProductId,
		Quantity:  body.Quantity,
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusCreated, resp)
}

func (h *OrderHandler) RemoveOrderItem(c *gin.Context) {
	resp, err := h.client.RemoveOrderItem(context.Background(), &orderpb.RemoveOrderItemRequest{
		OrderId: c.Param("id"),
		ItemId:  c.Param("item_id"),
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *OrderHandler) GetOrderItems(c *gin.Context) {
	resp, err := h.client.GetOrderItems(context.Background(), &orderpb.GetOrderItemsRequest{
		OrderId: c.Param("id"),
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *OrderHandler) GetOrderTotal(c *gin.Context) {
	resp, err := h.client.GetOrderTotal(context.Background(), &orderpb.GetOrderTotalRequest{
		Id: c.Param("id"),
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *OrderHandler) GetOrderHistory(c *gin.Context) {
	resp, err := h.client.GetOrderHistory(context.Background(), &orderpb.GetOrderHistoryRequest{
		CustomerId: c.Query("customer_id"),
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}
