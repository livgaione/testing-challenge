package handler_test

import (
	"app/internal"
	"app/internal/handler"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
	
	mock "app/internal/repository/mocks"
)

func TestProductsDefault_Get(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	t.Run("should return all products when no id is provided", func(t *testing.T) {
		mockRepo := mock.NewMockRepositoryProducts(ctrl)
		h := handler.NewProductsDefault(mockRepo)

		expectedProducts := map[int]internal.Product{
			1: {
				Id: 1,
				ProductAttributes: internal.ProductAttributes{
					Description: "Product 1",
					Price:       10.0,
					SellerId:    1,
				},
			},
			2: {
				Id: 2,
				ProductAttributes: internal.ProductAttributes{
					Description: "Product 2",
					Price:       20.0,
					SellerId:    2,
				},
			},
		}

		mockRepo.EXPECT().
			SearchProducts(internal.ProductQuery{Id: 0}).
			Return(expectedProducts, nil).
			Times(1)

		req, err := http.NewRequest("GET", "/products", nil)
		require.NoError(t, err)

		rr := httptest.NewRecorder()

		handler := h.Get()
		handler.ServeHTTP(rr, req)

		require.Equal(t, http.StatusOK, rr.Code)
		require.Equal(t, "application/json", rr.Header().Get("Content-Type"))

		var response map[string]interface{}
		err = json.Unmarshal(rr.Body.Bytes(), &response)
		require.NoError(t, err)
		require.Equal(t, "success", response["message"])

		data := response["data"].(map[string]interface{})
		require.Len(t, data, 2)
	})

	t.Run("should return specific product when valid id is provided", func(t *testing.T) {
		mockRepo := mock.NewMockRepositoryProducts(ctrl)
		h := handler.NewProductsDefault(mockRepo)

		expectedProducts := map[int]internal.Product{
			1: {
				Id: 1,
				ProductAttributes: internal.ProductAttributes{
					Description: "Product 1",
					Price:       10.0,
					SellerId:    1,
				},
			},
		}

		mockRepo.EXPECT().
			SearchProducts(internal.ProductQuery{Id: 1}).
			Return(expectedProducts, nil).
			Times(1)

		req, err := http.NewRequest("GET", "/products?id=1", nil)
		require.NoError(t, err)

		rr := httptest.NewRecorder()

		handler := h.Get()
		handler.ServeHTTP(rr, req)

		require.Equal(t, http.StatusOK, rr.Code)
		require.Equal(t, "application/json", rr.Header().Get("Content-Type"))

		var response map[string]interface{}
		err = json.Unmarshal(rr.Body.Bytes(), &response)
		require.NoError(t, err)
		require.Equal(t, "success", response["message"])

		data := response["data"].(map[string]interface{})
		require.Len(t, data, 1)

		product1 := data["1"].(map[string]interface{})
		require.Equal(t, float64(1), product1["id"])
		require.Equal(t, "Product 1", product1["description"])
		require.Equal(t, float64(10.0), product1["price"])
		require.Equal(t, float64(1), product1["seller_id"])
	})

	t.Run("should return bad request when invalid id is provided", func(t *testing.T) {
		h := handler.NewProductsDefault(nil)

		req, err := http.NewRequest("GET", "/products?id=invalid", nil)
		require.NoError(t, err)

		rr := httptest.NewRecorder()

		handler := h.Get()
		handler.ServeHTTP(rr, req)

		require.Equal(t, http.StatusBadRequest, rr.Code)

		var response map[string]interface{}
		err = json.Unmarshal(rr.Body.Bytes(), &response)
		require.NoError(t, err)
		require.Equal(t, "Bad Request", response["status"])
		require.Equal(t, "invalid id", response["message"])
	})

	t.Run("should return internal server error when repository fails", func(t *testing.T) {
		mockRepo := mock.NewMockRepositoryProducts(ctrl)
		h := handler.NewProductsDefault(mockRepo)

		mockRepo.EXPECT().
			SearchProducts(internal.ProductQuery{Id: 0}).
			Return(nil, errors.New("database connection failed")).
			Times(1)

		req, err := http.NewRequest("GET", "/products", nil)
		require.NoError(t, err)

		rr := httptest.NewRecorder()

		handler := h.Get()
		handler.ServeHTTP(rr, req)

		require.Equal(t, http.StatusInternalServerError, rr.Code)

		var response map[string]interface{}
		err = json.Unmarshal(rr.Body.Bytes(), &response)
		require.NoError(t, err)
		require.Equal(t, "Internal Server Error", response["status"])
		require.Equal(t, "internal error", response["message"])
	})

	t.Run("should return empty data when no products found", func(t *testing.T) {
		mockRepo := mock.NewMockRepositoryProducts(ctrl)
		h := handler.NewProductsDefault(mockRepo)

		emptyProducts := make(map[int]internal.Product)

		mockRepo.EXPECT().
			SearchProducts(internal.ProductQuery{Id: 999}).
			Return(emptyProducts, nil).
			Times(1)

		req, err := http.NewRequest("GET", "/products?id=999", nil)
		require.NoError(t, err)

		rr := httptest.NewRecorder()

		handler := h.Get()
		handler.ServeHTTP(rr, req)

		require.Equal(t, http.StatusOK, rr.Code)

		var response map[string]interface{}
		err = json.Unmarshal(rr.Body.Bytes(), &response)
		require.NoError(t, err)
		require.Equal(t, "success", response["message"])

		data := response["data"].(map[string]interface{})
		require.Len(t, data, 0)
	})
}
