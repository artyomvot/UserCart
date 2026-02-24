package model

type Cart struct {
	User        int64
	ProductInfo map[int64]*Product
	TotalPrice  int64
}

type Product struct {
	Sku   int64
	Count uint16
	Name  string
	Price int64
}
