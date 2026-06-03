package repository

import (
	"errors"

	"gin-web-01/internal/model"

	"gorm.io/gorm"
)

type ProductRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) Create(p *model.Product) error {
	return r.db.Create(p).Error
}

func (r *ProductRepository) GetByID(id uint64) (*model.Product, error) {
	var p model.Product
	if err := r.db.Where("id = ? AND deleted_at IS NULL", id).First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

// GetByIDs 批量查询
func (r *ProductRepository) GetByIDs(ids []uint64) ([]model.Product, error) {
	var list []model.Product
	if err := r.db.Where("id IN ? AND deleted_at IS NULL", ids).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *ProductRepository) Update(id uint64, updates map[string]interface{}) error {
	return r.db.Model(&model.Product{}).Where("id = ?", id).Updates(updates).Error
}

func (r *ProductRepository) Delete(id uint64) error {
	return r.db.Model(&model.Product{}).Where("id = ?", id).
		Update("deleted_at", gorm.Expr("NOW()")).Error
}

func (r *ProductRepository) List(req *model.ProductListRequest) ([]model.Product, int64, error) {
	var (
		list  []model.Product
		total int64
	)
	q := r.db.Model(&model.Product{}).Where("deleted_at IS NULL")

	if req.Keyword != "" {
		kw := "%" + req.Keyword + "%"
		q = q.Where("name LIKE ? OR description LIKE ?", kw, kw)
	}
	if req.Category != "" {
		q = q.Where("category = ?", req.Category)
	}
	if req.Status != nil {
		q = q.Where("status = ?", *req.Status)
	}
	if req.MinPrice > 0 {
		q = q.Where("price >= ?", req.MinPrice)
	}
	if req.MaxPrice > 0 {
		q = q.Where("price <= ?", req.MaxPrice)
	}

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (req.Page - 1) * req.PageSize
	if err := q.Order("id DESC").Offset(offset).Limit(req.PageSize).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// DeductStock 扣减库存（乐观锁思路：where stock >= qty）
func (r *ProductRepository) DeductStock(tx *gorm.DB, id uint64, qty int) error {
	db := tx
	if db == nil {
		db = r.db
	}
	result := db.Model(&model.Product{}).
		Where("id = ? AND stock >= ?", id, qty).
		UpdateColumn("stock", gorm.Expr("stock - ?", qty))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("stock not enough")
	}
	return nil
}
