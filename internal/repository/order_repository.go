package repository

import (
	"errors"

	"gin-web-01/internal/model"

	"gorm.io/gorm"
)

type OrderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

// DB 暴露 db 以便 service 使用事务
func (r *OrderRepository) DB() *gorm.DB { return r.db }

func (r *OrderRepository) Create(tx *gorm.DB, o *model.Order) error {
	db := tx
	if db == nil {
		db = r.db
	}
	return db.Create(o).Error
}

func (r *OrderRepository) GetByID(id uint64, withItems bool) (*model.Order, error) {
	var o model.Order
	q := r.db.Where("id = ? AND deleted_at IS NULL", id)
	if withItems {
		q = q.Preload("Items")
	}
	if err := q.First(&o).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &o, nil
}

func (r *OrderRepository) GetByOrderNo(orderNo string, withItems bool) (*model.Order, error) {
	var o model.Order
	q := r.db.Where("order_no = ? AND deleted_at IS NULL", orderNo)
	if withItems {
		q = q.Preload("Items")
	}
	if err := q.First(&o).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &o, nil
}

func (r *OrderRepository) UpdateStatus(id uint64, status int8) error {
	return r.db.Model(&model.Order{}).Where("id = ?", id).
		Update("status", status).Error
}

func (r *OrderRepository) Delete(id uint64) error {
	return r.db.Model(&model.Order{}).Where("id = ?", id).
		Update("deleted_at", gorm.Expr("NOW()")).Error
}

// ListByUser 查询用户订单
func (r *OrderRepository) ListByUser(userID uint64, req *model.OrderListRequest) ([]model.Order, int64, error) {
	var (
		list  []model.Order
		total int64
	)
	q := r.db.Model(&model.Order{}).Where("user_id = ? AND deleted_at IS NULL", userID)

	if req.Status != nil {
		q = q.Where("status = ?", *req.Status)
	}
	if req.OrderNo != "" {
		q = q.Where("order_no = ?", req.OrderNo)
	}

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (req.Page - 1) * req.PageSize
	if err := q.Preload("Items").Order("id DESC").
		Offset(offset).Limit(req.PageSize).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
