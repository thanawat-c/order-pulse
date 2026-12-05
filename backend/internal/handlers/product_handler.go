package handlers

import (
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/thanawat-c/order-pulse/backend/internal/services"
	"net/http"
	"strconv"
)

func (h *APIHandler) GetProducts(c *gin.Context) {
	search := c.Query("search")
	category := c.Query("category")
	products, err := h.orderService.GetProducts(search, category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"products": products})
}

func (h *APIHandler) CreateProduct(c *gin.Context) {
	var req services.CreateProductInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "กรุณาระบุชื่อสินค้าและราคาต่อหน่วยให้ถูกต้อง"})
		return
	}
	prod, err := h.orderService.CreateProduct(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	h.recordAudit(c, "CREATE_PRODUCT", "เพิ่มสินค้าใหม่", "PRODUCT", prod.SKU, "สร้างสินค้าใหม่ SKU: "+prod.SKU+" ("+prod.Name+") ราคา: ฿"+formatMoney(prod.UnitPrice))
	c.JSON(http.StatusCreated, gin.H{"product": prod})
}

func (h *APIHandler) UpdateProduct(c *gin.Context) {
	idVal, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}
	var req services.CreateProductInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "กรุณาระบุข้อมูลสินค้าให้ถูกต้อง"})
		return
	}
	prod, err := h.orderService.UpdateProduct(uint(idVal), req)
	if err != nil {
		if errors.Is(err, services.ErrProductNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	h.recordAudit(c, "UPDATE_PRODUCT", "แก้ไขข้อมูลสินค้า", "PRODUCT", prod.SKU, "แก้ไขข้อมูลสินค้า SKU: "+prod.SKU+" ("+prod.Name+") ราคา: ฿"+formatMoney(prod.UnitPrice))
	c.JSON(http.StatusOK, gin.H{"product": prod})
}

type restockRequest struct {
	Quantity    int     `json:"quantity"`
	AddQuantity int     `json:"add_quantity"` // backward compatibility
	CostPrice   float64 `json:"cost_price"`
	Supplier    string  `json:"supplier"`
	PONumber    string  `json:"po_number"`
	BatchNo     string  `json:"batch_no"`
	Inspector   string  `json:"inspector"`
	Reason      string  `json:"reason"`
}

func (h *APIHandler) AdjustProductStock(c *gin.Context) {
	idVal, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}

	var req restockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	qty := req.Quantity
	if qty == 0 && req.AddQuantity != 0 {
		qty = req.AddQuantity
	}
	if qty == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "กรุณาระบุจำนวนสินค้าที่ต้องการรับเข้าหรือปรับยอด"})
		return
	}

	product, err := h.orderService.AdjustProductStock(uint(idVal), services.RestockInput{
		Quantity:  qty,
		CostPrice: req.CostPrice,
		Supplier:  req.Supplier,
		PONumber:  req.PONumber,
		BatchNo:   req.BatchNo,
		Inspector: req.Inspector,
		Reason:    req.Reason,
	})
	if err != nil {
		if errors.Is(err, services.ErrProductNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.recordAudit(c, "RESTOCK_INVENTORY", "รับสต็อกสินค้าเข้าคลัง", "INVENTORY", product.SKU, "รับเข้าคลัง SKU: "+product.SKU+" ("+product.Name+") จำนวน +"+strconv.Itoa(qty)+" "+product.Unit+" (สต็อกคงเหลือ: "+strconv.Itoa(product.Stock)+") โดย "+req.Inspector)
	c.JSON(http.StatusOK, gin.H{"product": product})
}
