package repository

import (
	"app/internal"
	"app/internal/repository/stub"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSearchProducts(t *testing.T) {
	t.Run("should return products when stub has data", func(t *testing.T) {
		// Arrange
		products := map[int]internal.Product{
			1: {
				Id: 1,
				ProductAttributes: internal.ProductAttributes{
					Description: "Stubbed Product 1",
					Price:       15.0,
					SellerId:    1,
				},
			},
			2: {
				Id: 2,
				ProductAttributes: internal.ProductAttributes{
					Description: "Stubbed Product 2",
					Price:       25.0,
					SellerId:    2,
				},
			},
		}

		repositoryStub := stub.NewProductRepositoryStub().WithProducts(products)
		query := internal.ProductQuery{Id: 1}

		result, err := repositoryStub.SearchProducts(query)

		require.NoError(t, err)
		require.Len(t, result, 1)
		require.Equal(t, products[1], result[1])
		require.NotContains(t, result, 2)
	})

	t.Run("should return all products when no filter is applied", func(t *testing.T) {
		products := map[int]internal.Product{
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

		repositoryStub := stub.NewProductRepositoryStub().WithProducts(products)
		query := internal.ProductQuery{Id: 0}

		result, err := repositoryStub.SearchProducts(query)

		require.NoError(t, err)
		require.Len(t, result, 2)
		require.Equal(t, products[1], result[1])
		require.Equal(t, products[2], result[2])
	})

	t.Run("should return empty when no products match filter", func(t *testing.T) {
		// Arrange
		products := map[int]internal.Product{
			1: {
				Id: 1,
				ProductAttributes: internal.ProductAttributes{
					Description: "Product 1",
					Price:       10.0,
					SellerId:    1,
				},
			},
		}

		repositoryStub := stub.NewProductRepositoryStub().WithProducts(products)
		query := internal.ProductQuery{Id: 999}

		result, err := repositoryStub.SearchProducts(query)

		require.NoError(t, err)
		require.Len(t, result, 0)
		require.Empty(t, result)
	})

	t.Run("should return error when stub is configured to fail", func(t *testing.T) {
		repositoryStub := stub.NewProductRepositoryStub().WithError("database connection failed")
		query := internal.ProductQuery{Id: 1}

		result, err := repositoryStub.SearchProducts(query)

		require.Error(t, err)
		require.Equal(t, "database connection failed", err.Error())
		require.Nil(t, result)
	})

	t.Run("should handle empty repository", func(t *testing.T) {
		repositoryStub := stub.NewProductRepositoryStub()
		query := internal.ProductQuery{Id: 1}

		result, err := repositoryStub.SearchProducts(query)

		require.NoError(t, err)
		require.Len(t, result, 0)
		require.Empty(t, result)
	})
}

func TestProductsMapSearchProducts(t *testing.T) {
	t.Run("should return all products when no filter is applied", func(t *testing.T) {
		products := map[int]internal.Product{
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

		repo := NewProductsMap(products)
		query := internal.ProductQuery{Id: 0}

		result, err := repo.SearchProducts(query)

		require.NoError(t, err)
		require.Len(t, result, 2)
		require.Equal(t, products[1], result[1])
		require.Equal(t, products[2], result[2])
	})

	t.Run("should return specific product when filtered by id", func(t *testing.T) {
		products := map[int]internal.Product{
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

		repo := NewProductsMap(products)
		query := internal.ProductQuery{Id: 1}

		result, err := repo.SearchProducts(query)

		require.NoError(t, err)
		require.Len(t, result, 1)
		require.Equal(t, products[1], result[1])
		require.NotContains(t, result, 2)
	})

	t.Run("should return empty map when no products match filter", func(t *testing.T) {
		products := map[int]internal.Product{
			1: {
				Id: 1,
				ProductAttributes: internal.ProductAttributes{
					Description: "Product 1",
					Price:       10.0,
					SellerId:    1,
				},
			},
		}

		repo := NewProductsMap(products)
		query := internal.ProductQuery{Id: 999}

		result, err := repo.SearchProducts(query)

		require.NoError(t, err)
		require.Len(t, result, 0)
		require.Empty(t, result)
	})

	t.Run("should handle empty database", func(t *testing.T) {
		repo := NewProductsMap(nil)
		query := internal.ProductQuery{Id: 1}

		result, err := repo.SearchProducts(query)

		require.NoError(t, err)
		require.Len(t, result, 0)
		require.Empty(t, result)
	})

	t.Run("should handle nil database input", func(t *testing.T) {
		repo := NewProductsMap(nil)
		query := internal.ProductQuery{Id: 0}

		result, err := repo.SearchProducts(query)

		require.NoError(t, err)
		require.Len(t, result, 0)
		require.Empty(t, result)
	})
}
