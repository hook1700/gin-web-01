package service

import (
	"fmt"
	"math/rand"
	"time"

	"gin-web-01/internal/model"
	"gin-web-01/internal/repository"
	"gin-web-01/pkg/response"

	"gorm.io/gorm"
)

var (
	ErrOrderNotFound      = response.NewBizError(response.CodeOrderNotFound, "order not found")
	ErrStockNotEnough     = response.NewBizError(response.CodeProductStockNotEnough, "product stock not enough")
	ErrProductOffline     = response.NewBizError(response.CodeProductNotFound, "product is offline")
	ErrOrderStatusInvalid = response.NewBizError(response.CodeBadRequest, "order status invalid for this operation")
)

type OrderService struct {
	orderRepo   *repository.OrderRepository
	productRepo *repository.ProductRepository
}

func NewOrderService(orderRepo *repository.OrderRepository, productRepo *repository.ProductRepository) *OrderService {
	return &OrderService{orderRepo: orderRepo, productRepo: productRepo}
}

// Create 下单：事务 + 扣库存
func (s *OrderService) Create(userID uint64, req *model.CreateOrderRequest) (*model.Order, error) {
	// 收集商品 ID
	ids := make([]uint64, 0, len(req.Items))
	qtyMap := make(map[uint64]int, len(req.Items))
	for _, it := range req.Items {
		ids = append(ids, it.ProductID)
		qtyMap[it.ProductID] += it.Quantity
	}

	products, err := s.productRepo.GetByIDs(ids)
	if err != nil {
		return nil, err
	}
	if len(products) != len(qtyMap) {
		return nil, ErrProductNotFound
	}

	productMap := make(map[uint64]model.Product, len(products))
	for _, p := range products {
		if p.Status != 1 {
			return nil, fmt.Errorf("%w: %s", ErrProductOffline, p.Name)
		}
		productMap[p.ID] = p
	}

	order := &model.Order{
		OrderNo: generateOrderNo(),
		UserID:  userID,
		Status:  model.OrderStatusPending,
		Remark:  req.Remark,
	}

	var total float64
	items := make([]model.OrderItem, 0, len(req.Items))
	for _, it := range req.Items {
		p := productMap[it.ProductID]
		subtotal := p.Price * float64(it.Quantity)
		total += subtotal
		items = append(items, model.OrderItem{
			ProductID:   p.ID,
			ProductName: p.Name,
			Price:       p.Price,
			Quantity:    it.Quantity,
			Subtotal:    subtotal,
		})
	}
	order.TotalAmount = total

	// 事务：扣库存 + 创建订单 + 明细
	err = s.orderRepo.DB().Transaction(func(tx *gorm.DB) error {
		for pid, qty := range qtyMap {
			if err := s.productRepo.DeductStock(tx, pid, qty); err != nil {
				return fmt.Errorf("%w: product_id=%d", ErrStockNotEnough, pid)
			}
		}
		if err := tx.Create(order).Error; err != nil {
			return err
		}
		for i := range items {
			items[i].OrderID = order.ID
		}
		if err := tx.Create(&items).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	order.Items = items
	return order, nil
}

func (s *OrderService) GetByID(id, userID uint64) (*model.Order, error) {
	o, err := s.orderRepo.GetByID(id, true)
	if err != nil {
		return nil, err
	}
	if o == nil || o.UserID != userID {
		return nil, ErrOrderNotFound
	}
	return o, nil
}

// Pay 支付：Pending -> Paid
func (s *OrderService) Pay(id, userID uint64) error {
	o, err := s.orderRepo.GetByID(id, false)
	if err != nil {
		return err
	}
	if o == nil || o.UserID != userID {
		return ErrOrderNotFound
	}
	if o.Status != model.OrderStatusPending {
		return ErrOrderStatusInvalid
	}
	now := time.Now()
	return s.orderRepo.DB().Model(&model.Order{}).
		Where("id = ? AND status = ?", id, model.OrderStatusPending).
		Updates(map[string]interface{}{
			"status":  model.OrderStatusPaid,
			"paid_at": now,
		}).Error
}

// Cancel 取消：Pending -> Canceled (同时回滚库存)
func (s *OrderService) Cancel(id, userID uint64) error {
	o, err := s.orderRepo.GetByID(id, true)
	if err != nil {
		return err
	}
	if o == nil || o.UserID != userID {
		return ErrOrderNotFound
	}
	if o.Status != model.OrderStatusPending {
		return ErrOrderStatusInvalid
	}

	return s.orderRepo.DB().Transaction(func(tx *gorm.DB) error {
		for _, it := range o.Items {
			if err := tx.Model(&model.Product{}).
				Where("id = ?", it.ProductID).
				UpdateColumn("stock", gorm.Expr("stock + ?", it.Quantity)).Error; err != nil {
				return err
			}
		}
		return tx.Model(&model.Order{}).
			Where("id = ? AND status = ?", id, model.OrderStatusPending).
			Update("status", model.OrderStatusCanceled).Error
	})
}

// UpdateStatus 管理端调状态(发货/完成)
func (s *OrderService) UpdateStatus(id uint64, status int8) error {
	o, err := s.orderRepo.GetByID(id, false)
	if err != nil {
		return err
	}
	if o == nil {
		return ErrOrderNotFound
	}
	return s.orderRepo.UpdateStatus(id, status)
}

func (s *OrderService) Delete(id, userID uint64) error {
	o, err := s.orderRepo.GetByID(id, false)
	if err != nil {
		return err
	}
	if o == nil || o.UserID != userID {
		return ErrOrderNotFound
	}
	return s.orderRepo.Delete(id)
}

func (s *OrderService) ListByUser(userID uint64, req *model.OrderListRequest) ([]model.Order, int64, error) {
	return s.orderRepo.ListByUser(userID, req)
}

// generateOrderNo 生成订单号: yyyyMMddHHmmss + 6位随机
func generateOrderNo() string {
	return fmt.Sprintf("%s%06d", time.Now().Format("20060102150405"), rand.Intn(1000000))
}
