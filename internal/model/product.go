package model

// Product 商品实体
type Product struct {
	BaseModel
	Name        string  `gorm:"column:name;type:varchar(100);not null;index" json:"name"`
	Description string  `gorm:"column:description;type:varchar(500)" json:"description"`
	Price       float64 `gorm:"column:price;type:decimal(10,2);not null;default:0" json:"price"`
	Stock       int     `gorm:"column:stock;type:int;not null;default:0" json:"stock"`
	Category    string  `gorm:"column:category;type:varchar(50);index" json:"category"`
	Image       string  `gorm:"column:image;type:varchar(255)" json:"image"`
	Status      int8    `gorm:"column:status;type:tinyint;default:1;comment:1-上架 0-下架" json:"status"`
}

func (Product) TableName() string { return "t_product" }

// -------- 请求 DTO --------

type CreateProductRequest struct {
	Name        string  `json:"name" binding:"required,max=100"`
	Description string  `json:"description" binding:"max=500"`
	Price       float64 `json:"price" binding:"required,gte=0"`
	Stock       int     `json:"stock" binding:"gte=0"`
	Category    string  `json:"category" binding:"max=50"`
	Image       string  `json:"image" binding:"max=255"`
	Status      int8    `json:"status" binding:"oneof=0 1"`
}

type UpdateProductRequest struct {
	Name        string   `json:"name" binding:"max=100"`
	Description string   `json:"description" binding:"max=500"`
	Price       *float64 `json:"price" binding:"omitempty,gte=0"`
	Stock       *int     `json:"stock" binding:"omitempty,gte=0"`
	Category    string   `json:"category" binding:"max=50"`
	Image       string   `json:"image" binding:"max=255"`
	Status      *int8    `json:"status" binding:"omitempty,oneof=0 1"`
}

type ProductListRequest struct {
	Page     int     `form:"page,default=1" binding:"min=1"`
	PageSize int     `form:"page_size,default=10" binding:"min=1,max=100"`
	Keyword  string  `form:"keyword"`
	Category string  `form:"category"`
	Status   *int8   `form:"status"`
	MinPrice float64 `form:"min_price"`
	MaxPrice float64 `form:"max_price"`
}

// -------- 响应 VO --------

type ProductResponse struct {
	ID          uint64  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
	Category    string  `json:"category"`
	Image       string  `json:"image"`
	Status      int8    `json:"status"`
}

func ToProductResponse(p *Product) ProductResponse {
	return ProductResponse{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		Price:       p.Price,
		Stock:       p.Stock,
		Category:    p.Category,
		Image:       p.Image,
		Status:      p.Status,
	}
}
