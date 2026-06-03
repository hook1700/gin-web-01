package model

import "time"

// 订单状态
const (
	OrderStatusPending   int8 = 1 // 待支付
	OrderStatusPaid      int8 = 2 // 已支付
	OrderStatusShipped   int8 = 3 // 已发货
	OrderStatusCompleted int8 = 4 // 已完成
	OrderStatusCanceled  int8 = 5 // 已取消
)

// Order 订单实体
type Order struct {
	BaseModel
	OrderNo     string      `gorm:"column:order_no;type:varchar(32);uniqueIndex;not null" json:"order_no"`
	UserID      uint64      `gorm:"column:user_id;not null;index" json:"user_id"`
	TotalAmount float64     `gorm:"column:total_amount;type:decimal(12,2);not null;default:0" json:"total_amount"`
	Status      int8        `gorm:"column:status;type:tinyint;not null;default:1" json:"status"`
	Remark      string      `gorm:"column:remark;type:varchar(255)" json:"remark"`
	PaidAt      *time.Time  `gorm:"column:paid_at" json:"paid_at"`
	Items       []OrderItem `gorm:"foreignKey:OrderID" json:"items,omitempty"`
}

func (Order) TableName() string { return "t_order" }

// OrderItem 订单明细
type OrderItem struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	OrderID     uint64    `gorm:"column:order_id;not null;index" json:"order_id"`
	ProductID   uint64    `gorm:"column:product_id;not null;index" json:"product_id"`
	ProductName string    `gorm:"column:product_name;type:varchar(100);not null" json:"product_name"`
	Price       float64   `gorm:"column:price;type:decimal(10,2);not null" json:"price"`
	Quantity    int       `gorm:"column:quantity;type:int;not null" json:"quantity"`
	Subtotal    float64   `gorm:"column:subtotal;type:decimal(12,2);not null" json:"subtotal"`
	CreatedAt   time.Time `gorm:"column:created_at;not null" json:"created_at"`
}

func (OrderItem) TableName() string { return "t_order_item" }

// -------- 请求 DTO --------

type CreateOrderItemRequest struct {
	ProductID uint64 `json:"product_id" binding:"required"`
	Quantity  int    `json:"quantity" binding:"required,min=1"`
}

type CreateOrderRequest struct {
	Remark string                   `json:"remark" binding:"max=255"`
	Items  []CreateOrderItemRequest `json:"items" binding:"required,min=1,dive"`
}

type OrderListRequest struct {
	Page     int    `form:"page,default=1" binding:"min=1"`
	PageSize int    `form:"page_size,default=10" binding:"min=1,max=100"`
	Status   *int8  `form:"status"`
	OrderNo  string `form:"order_no"`
}

type UpdateOrderStatusRequest struct {
	Status int8 `json:"status" binding:"required,oneof=1 2 3 4 5"`
}
