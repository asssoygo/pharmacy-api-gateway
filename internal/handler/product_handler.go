package handler

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"google.golang.org/protobuf/types/known/timestamppb"

	productpb "github.com/asssoygo/pharmacy-proto/gen/go/product"
)

type ProductHandler struct {
	client productpb.ProductServiceClient
}

func NewProductHandler(client productpb.ProductServiceClient) *ProductHandler {
	return &ProductHandler{client: client}
}

func (h *ProductHandler) RegisterRoutes(r gin.IRouter) {
	r.GET("/search", h.SearchProducts)
	r.GET("/low-stock", h.GetLowStockProducts)
	r.GET("/expired", h.GetExpiredProducts)
	r.GET("/categories", h.GetCategories)
	r.POST("/categories", h.CreateCategory)
	r.GET("/category/:id", h.GetProductsByCategory)
	r.POST("/", h.CreateProduct)
	r.GET("/", h.GetProducts)
	r.GET("/:id", h.GetProduct)
	r.PUT("/:id", h.UpdateProduct)
	r.DELETE("/:id", h.DeleteProduct)
	r.PUT("/:id/stock", h.UpdateStock)
}

func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var body struct {
		Name          string  `json:"name"`
		Description   string  `json:"description"`
		Price         float64 `json:"price"`
		Quantity      int32   `json:"quantity"`
		CategoryId    string  `json:"category_id"`
		MinStockLevel int32   `json:"min_stock_level"`
		ExpiryDate    string  `json:"expiry_date"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	req := &productpb.CreateProductRequest{
		Name:          body.Name,
		Description:   body.Description,
		Price:         body.Price,
		Quantity:      body.Quantity,
		CategoryId:    body.CategoryId,
		MinStockLevel: body.MinStockLevel,
	}
	if body.ExpiryDate != "" {
		t, err := time.Parse(time.RFC3339, body.ExpiryDate)
		if err != nil {
			respondError(c, http.StatusBadRequest, "expiry_date must be RFC3339 format")
			return
		}
		req.ExpiryDate = timestamppb.New(t)
	}

	resp, err := h.client.CreateProduct(context.Background(), req)
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusCreated, resp)
}

func (h *ProductHandler) GetProducts(c *gin.Context) {
	page, _ := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 32)
	pageSize, _ := strconv.ParseInt(c.DefaultQuery("limit", "20"), 10, 32)
	resp, err := h.client.GetProducts(context.Background(), &productpb.GetProductsRequest{
		Page:     int32(page),
		PageSize: int32(pageSize),
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *ProductHandler) GetProduct(c *gin.Context) {
	resp, err := h.client.GetProduct(context.Background(), &productpb.GetProductRequest{
		Id: c.Param("id"),
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	var body struct {
		Name          string  `json:"name"`
		Description   string  `json:"description"`
		Price         float64 `json:"price"`
		Quantity      int32   `json:"quantity"`
		CategoryId    string  `json:"category_id"`
		MinStockLevel int32   `json:"min_stock_level"`
		ExpiryDate    string  `json:"expiry_date"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	req := &productpb.UpdateProductRequest{
		Id:            c.Param("id"),
		Name:          body.Name,
		Description:   body.Description,
		Price:         body.Price,
		Quantity:      body.Quantity,
		CategoryId:    body.CategoryId,
		MinStockLevel: body.MinStockLevel,
	}
	if body.ExpiryDate != "" {
		t, err := time.Parse(time.RFC3339, body.ExpiryDate)
		if err != nil {
			respondError(c, http.StatusBadRequest, "expiry_date must be RFC3339 format")
			return
		}
		req.ExpiryDate = timestamppb.New(t)
	}

	resp, err := h.client.UpdateProduct(context.Background(), req)
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	resp, err := h.client.DeleteProduct(context.Background(), &productpb.DeleteProductRequest{
		Id: c.Param("id"),
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *ProductHandler) SearchProducts(c *gin.Context) {
	page, _ := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 32)
	pageSize, _ := strconv.ParseInt(c.DefaultQuery("limit", "20"), 10, 32)
	resp, err := h.client.SearchProducts(context.Background(), &productpb.SearchProductsRequest{
		Query:    c.Query("query"),
		Page:     int32(page),
		PageSize: int32(pageSize),
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *ProductHandler) GetLowStockProducts(c *gin.Context) {
	resp, err := h.client.GetLowStockProducts(context.Background(), &productpb.GetLowStockProductsRequest{})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *ProductHandler) GetExpiredProducts(c *gin.Context) {
	resp, err := h.client.GetExpiredProducts(context.Background(), &productpb.GetExpiredProductsRequest{})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *ProductHandler) UpdateStock(c *gin.Context) {
	var body struct {
		Quantity int32 `json:"quantity"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}
	resp, err := h.client.UpdateStock(context.Background(), &productpb.UpdateStockRequest{
		Id:       c.Param("id"),
		Quantity: body.Quantity,
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *ProductHandler) GetProductsByCategory(c *gin.Context) {
	page, _ := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 32)
	pageSize, _ := strconv.ParseInt(c.DefaultQuery("limit", "20"), 10, 32)
	resp, err := h.client.GetProductsByCategory(context.Background(), &productpb.GetProductsByCategoryRequest{
		CategoryId: c.Param("id"),
		Page:       int32(page),
		PageSize:   int32(pageSize),
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}

func (h *ProductHandler) CreateCategory(c *gin.Context) {
	var body struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}
	resp, err := h.client.CreateCategory(context.Background(), &productpb.CreateCategoryRequest{
		Name:        body.Name,
		Description: body.Description,
	})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusCreated, resp)
}

func (h *ProductHandler) GetCategories(c *gin.Context) {
	resp, err := h.client.GetCategories(context.Background(), &productpb.GetCategoriesRequest{})
	if err != nil {
		respondGRPCError(c, err)
		return
	}
	respondSuccess(c, http.StatusOK, resp)
}
