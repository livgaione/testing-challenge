package stub

import (
	"app/internal"
	"errors"
)

type ProductRepositoryStub struct {
	products     map[int]internal.Product
	shouldError  bool
	errorMessage string
}

func NewProductRepositoryStub() *ProductRepositoryStub {
	return &ProductRepositoryStub{
		products: make(map[int]internal.Product),
	}
}

func (s *ProductRepositoryStub) WithProducts(products map[int]internal.Product) *ProductRepositoryStub {
	s.products = products
	return s
}

func (s *ProductRepositoryStub) WithError(message string) *ProductRepositoryStub {
	s.shouldError = true
	s.errorMessage = message
	return s
}

func (s *ProductRepositoryStub) SearchProducts(query internal.ProductQuery) (map[int]internal.Product, error) {
	if s.shouldError {
		return nil, errors.New(s.errorMessage)
	}

	result := make(map[int]internal.Product)
	for k, v := range s.products {
		if query.Id == 0 || query.Id == v.Id {
			result[k] = v
		}
	}
	return result, nil
}
