package createproduct

import "context"

type Service interface {
	Execute(ctx context.Context, request *Request) (*Response, error)
}

type Request struct {
	Name        string   `json:"name"`
	Description *string  `json:"description"`
	SalePrice   *float64 `json:"sale_price"`
	Price       *float64 `json:"price"`
}

type Response struct {
	Data1 string `json:"data1"`
	Data2 string `json:"data2"`
}
