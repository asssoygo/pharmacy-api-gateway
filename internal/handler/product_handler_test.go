package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	productpb "github.com/asssoygo/pharmacy-proto/gen/go/product"

	"github.com/asssoygo/pharmacy-api-gateway/internal/handler"
)

// mockProductClient implements productpb.ProductServiceClient.
type mockProductClient struct {
	getProductFn func(ctx context.Context, req *productpb.GetProductRequest, opts ...grpc.CallOption) (*productpb.GetProductResponse, error)
}

func unimplemented() error { return status.Error(codes.Unimplemented, "not implemented") }

func (m *mockProductClient) CreateProduct(ctx context.Context, in *productpb.CreateProductRequest, opts ...grpc.CallOption) (*productpb.CreateProductResponse, error) {
	return nil, unimplemented()
}
func (m *mockProductClient) GetProduct(ctx context.Context, in *productpb.GetProductRequest, opts ...grpc.CallOption) (*productpb.GetProductResponse, error) {
	if m.getProductFn != nil {
		return m.getProductFn(ctx, in, opts...)
	}
	return nil, unimplemented()
}
func (m *mockProductClient) GetProducts(ctx context.Context, in *productpb.GetProductsRequest, opts ...grpc.CallOption) (*productpb.GetProductsResponse, error) {
	return nil, unimplemented()
}
func (m *mockProductClient) UpdateProduct(ctx context.Context, in *productpb.UpdateProductRequest, opts ...grpc.CallOption) (*productpb.UpdateProductResponse, error) {
	return nil, unimplemented()
}
func (m *mockProductClient) DeleteProduct(ctx context.Context, in *productpb.DeleteProductRequest, opts ...grpc.CallOption) (*productpb.DeleteProductResponse, error) {
	return nil, unimplemented()
}
func (m *mockProductClient) SearchProducts(ctx context.Context, in *productpb.SearchProductsRequest, opts ...grpc.CallOption) (*productpb.SearchProductsResponse, error) {
	return nil, unimplemented()
}
func (m *mockProductClient) GetLowStockProducts(ctx context.Context, in *productpb.GetLowStockProductsRequest, opts ...grpc.CallOption) (*productpb.GetLowStockProductsResponse, error) {
	return nil, unimplemented()
}
func (m *mockProductClient) UpdateStock(ctx context.Context, in *productpb.UpdateStockRequest, opts ...grpc.CallOption) (*productpb.UpdateStockResponse, error) {
	return nil, unimplemented()
}
func (m *mockProductClient) GetExpiredProducts(ctx context.Context, in *productpb.GetExpiredProductsRequest, opts ...grpc.CallOption) (*productpb.GetExpiredProductsResponse, error) {
	return nil, unimplemented()
}
func (m *mockProductClient) GetProductsByCategory(ctx context.Context, in *productpb.GetProductsByCategoryRequest, opts ...grpc.CallOption) (*productpb.GetProductsByCategoryResponse, error) {
	return nil, unimplemented()
}
func (m *mockProductClient) CreateCategory(ctx context.Context, in *productpb.CreateCategoryRequest, opts ...grpc.CallOption) (*productpb.CreateCategoryResponse, error) {
	return nil, unimplemented()
}
func (m *mockProductClient) GetCategories(ctx context.Context, in *productpb.GetCategoriesRequest, opts ...grpc.CallOption) (*productpb.GetCategoriesResponse, error) {
	return nil, unimplemented()
}

func newProductTestRouter(mock productpb.ProductServiceClient) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := handler.NewProductHandler(mock)
	h.RegisterRoutes(r.Group("/products"))
	return r
}

func TestProductHandler_GetProduct_NotFound(t *testing.T) {
	mock := &mockProductClient{
		getProductFn: func(ctx context.Context, req *productpb.GetProductRequest, opts ...grpc.CallOption) (*productpb.GetProductResponse, error) {
			return nil, status.Error(codes.NotFound, "product not found")
		},
	}

	router := newProductTestRouter(mock)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/products/nonexistent-id", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)

	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, false, body["success"])
	assert.Equal(t, "product not found", body["error"])
}
