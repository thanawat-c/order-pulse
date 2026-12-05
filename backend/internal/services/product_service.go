package services

import (
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/thanawat-c/order-pulse/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"strings"
	"time"
)

func (s *OrderService) GetProducts(search, category string) ([]models.Product, error) {
	var products []models.Product
	q := s.db.Model(&models.Product{}).Order("category ASC, sku ASC")

	if category != "" && category != "ALL" {
		q = q.Where("category = ?", category)
	}
	if search != "" {
		like := "%" + strings.TrimSpace(search) + "%"
		q = q.Where("sku LIKE ? OR name LIKE ? OR aliases LIKE ?", like, like, like)
	}

	if err := q.Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}

type CreateProductInput struct {
	SKU           string  `json:"sku"`
	Name          string  `json:"name" binding:"required"`
	Category      string  `json:"category"`
	Unit          string  `json:"unit"`
	UnitPrice     float64 `json:"unit_price" binding:"required,min=1"`
	CostPrice     float64 `json:"cost_price"`
	Barcode       string  `json:"barcode"`
	Supplier      string  `json:"supplier"`
	SubstituteSKU string  `json:"substitute_sku"`
	Stock         int     `json:"stock"`
	MinStock      int     `json:"min_stock"`
	Aliases       string  `json:"aliases"`
	Description   string  `json:"description"`
}

func (s *OrderService) CreateProduct(in CreateProductInput) (*models.Product, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, errors.New("กรุณาระบุชื่อสินค้า")
	}
	sku := strings.ToUpper(strings.TrimSpace(in.SKU))
	if sku == "" {
		sku = fmt.Sprintf("SKU-%s", strings.ToUpper(uuid.NewString()[:6]))
	}
	var existingSKU models.Product
	if err := s.db.Where("UPPER(sku) = ?", sku).First(&existingSKU).Error; err == nil {
		return nil, fmt.Errorf("รหัสสินค้า %s มีอยู่ในคลังแล้ว", sku)
	}
	cat := strings.TrimSpace(in.Category)
	if cat == "" {
		cat = "General Supplies"
	}
	unit := strings.TrimSpace(in.Unit)
	if unit == "" {
		unit = "ชิ้น"
	}
	minStock := in.MinStock
	if minStock <= 0 {
		minStock = 5
	}
	initialStock := in.Stock
	if initialStock < 0 {
		initialStock = 0
	}
	aliases := strings.TrimSpace(in.Aliases)
	if aliases == "" {
		aliases = strings.ToLower(name)
	} else if !strings.Contains(strings.ToLower(aliases), strings.ToLower(name)) {
		aliases = strings.ToLower(name) + ", " + aliases
	}

	prod := models.Product{
		SKU:           sku,
		Name:          name,
		Category:      cat,
		Unit:          unit,
		UnitPrice:     in.UnitPrice,
		CostPrice:     in.CostPrice,
		Barcode:       strings.TrimSpace(in.Barcode),
		Supplier:      strings.TrimSpace(in.Supplier),
		SubstituteSKU: strings.ToUpper(strings.TrimSpace(in.SubstituteSKU)),
		Stock:         initialStock,
		MinStock:      minStock,
		Aliases:       aliases,
		Description:   strings.TrimSpace(in.Description),
		UpdatedAt:     time.Now(),
	}
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&prod).Error; err != nil {
			return err
		}
		if initialStock > 0 {
			mv := models.StockMovement{
				ProductID:    prod.ID,
				SKU:          prod.SKU,
				ProductName:  prod.Name,
				ChangeQty:    initialStock,
				BalanceAfter: initialStock,
				CostPrice:    in.CostPrice,
				Supplier:     strings.TrimSpace(in.Supplier),
				DocType:      "INITIAL_INVENTORY",
				Reason:       "รับสต็อกตั้งต้น (เพิ่มสินค้าใหม่)",
				ReferenceID:  fmt.Sprintf("INIT-%s-%s", time.Now().Format("150405"), strings.ToUpper(uuid.NewString()[:4])),
				CreatedAt:    time.Now(),
			}
			if err := tx.Create(&mv).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &prod, nil
}

func (s *OrderService) UpdateProduct(id uint, in CreateProductInput) (*models.Product, error) {
	var prod models.Product
	if err := s.db.First(&prod, id).Error; err != nil {
		return nil, ErrProductNotFound
	}
	if name := strings.TrimSpace(in.Name); name != "" {
		prod.Name = name
	}
	if sku := strings.ToUpper(strings.TrimSpace(in.SKU)); sku != "" {
		prod.SKU = sku
	}
	if cat := strings.TrimSpace(in.Category); cat != "" {
		prod.Category = cat
	}
	if unit := strings.TrimSpace(in.Unit); unit != "" {
		prod.Unit = unit
	}
	if in.UnitPrice > 0 {
		prod.UnitPrice = in.UnitPrice
	}
	if in.CostPrice > 0 {
		prod.CostPrice = in.CostPrice
	}
	if barcode := strings.TrimSpace(in.Barcode); barcode != "" {
		prod.Barcode = barcode
	}
	if supplier := strings.TrimSpace(in.Supplier); supplier != "" {
		prod.Supplier = supplier
	}
	prod.SubstituteSKU = strings.ToUpper(strings.TrimSpace(in.SubstituteSKU))
	if desc := strings.TrimSpace(in.Description); desc != "" {
		prod.Description = desc
	}
	if in.MinStock >= 0 {
		prod.MinStock = in.MinStock
	}
	aliases := strings.TrimSpace(in.Aliases)
	if aliases == "" {
		aliases = strings.ToLower(prod.Name)
	}
	prod.Aliases = aliases
	prod.UpdatedAt = time.Now()

	if err := s.db.Save(&prod).Error; err != nil {
		return nil, err
	}
	return &prod, nil
}

type RestockInput struct {
	Quantity  int     `json:"quantity" binding:"required"`
	CostPrice float64 `json:"cost_price"`
	Supplier  string  `json:"supplier"`
	PONumber  string  `json:"po_number"`
	BatchNo   string  `json:"batch_no"`
	Inspector string  `json:"inspector"`
	Reason    string  `json:"reason"`
}

func (s *OrderService) AdjustProductStock(productID uint, in RestockInput) (*models.Product, error) {
	if s.db.Dialector.Name() != "postgres" {
		s.mu.Lock()
		defer s.mu.Unlock()
	}

	var updated models.Product
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&updated, productID).Error; err != nil {
			return ErrProductNotFound
		}
		newStock := updated.Stock + in.Quantity
		if newStock < 0 {
			newStock = 0
		}
		updates := map[string]interface{}{
			"stock": newStock,
		}
		if in.CostPrice > 0 {
			updates["cost_price"] = in.CostPrice
			updated.CostPrice = in.CostPrice
		}
		if err := tx.Model(&updated).Updates(updates).Error; err != nil {
			return err
		}
		updated.Stock = newStock

		reason := strings.TrimSpace(in.Reason)
		if reason == "" {
			if in.Quantity > 0 {
				reason = "รับสินค้าเข้าคลัง (Goods Receipt)"
			} else {
				reason = "ปรับสต็อกสินค้า (Stock Adjustment)"
			}
		}

		refID := strings.TrimSpace(in.PONumber)
		if refID == "" {
			refID = fmt.Sprintf("GR-%s-%s", time.Now().Format("150405"), strings.ToUpper(uuid.NewString()[:4]))
		}

		docType := "GOODS_RECEIPT"
		if in.Quantity < 0 {
			docType = "STOCK_ADJUSTMENT"
		}

		supplier := strings.TrimSpace(in.Supplier)
		if supplier == "" {
			supplier = updated.Supplier
		}

		mv := models.StockMovement{
			ProductID:    updated.ID,
			SKU:          updated.SKU,
			ProductName:  updated.Name,
			ChangeQty:    in.Quantity,
			BalanceAfter: newStock,
			CostPrice:    in.CostPrice,
			Supplier:     supplier,
			BatchNo:      strings.TrimSpace(in.BatchNo),
			Inspector:    strings.TrimSpace(in.Inspector),
			DocType:      docType,
			Reason:       reason,
			ReferenceID:  refID,
			CreatedAt:    time.Now(),
		}
		return tx.Create(&mv).Error
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

func (s *OrderService) AdjustProductStockSimple(productID uint, addQty int, reason string) (*models.Product, error) {
	return s.AdjustProductStock(productID, RestockInput{
		Quantity: addQty,
		Reason:   reason,
	})
}
