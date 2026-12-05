package services

import (
	"errors"
	"fmt"
	"github.com/thanawat-c/order-pulse/backend/internal/models"
	"strings"
	"time"
)

func (s *OrderService) GetDashboardStats() (*DashboardStats, error) {
	stats := &DashboardStats{}

	s.db.Model(&models.Order{}).Where("status = ?", "CONFIRMED").Count(&stats.TotalOrders)
	s.db.Model(&models.Product{}).Count(&stats.TotalProducts)
	s.db.Model(&models.Product{}).Where("stock > 0 AND stock <= min_stock").Count(&stats.LowStockCount)
	s.db.Model(&models.Product{}).Where("stock <= 0").Count(&stats.OutOfStockCount)

	var orders []models.Order
	s.db.Preload("Items").Where("status = ?", "CONFIRMED").Find(&orders)

	var totalLatency int64
	var confSum float64
	var itemCount int64

	for _, o := range orders {
		stats.TotalRevenue += o.GrandTotal
		totalLatency += o.ExtractionLatency
		for _, item := range o.Items {
			confSum += item.MatchConfidence
			itemCount++
		}
	}

	if len(orders) > 0 {
		stats.AvgLatencyMs = totalLatency / int64(len(orders))
	}
	if itemCount > 0 {
		stats.AvgConfidence = float64(int((confSum/float64(itemCount))*1000+0.5)) / 1000.0
	} else {
		stats.AvgConfidence = 0.97
	}

	// Each automated B2B chat order saves ~7 minutes of manual SKU lookup & ERP entry
	stats.EstimatedMinutesSaved = stats.TotalOrders * 7

	s.db.Order("created_at DESC, id DESC").Limit(50).Find(&stats.RecentMovements)
	return stats, nil
}

// GetRolePermissions returns the granular permission settings for all roles.
func (s *OrderService) GetRolePermissions() ([]models.RolePermission, error) {
	var perms []models.RolePermission
	if err := s.db.Order("role ASC").Find(&perms).Error; err != nil {
		return nil, err
	}
	return perms, nil
}

// GetPermissionsForRole returns effective permissions for a single role.
func (s *OrderService) GetPermissionsForRole(role string) models.RolePermission {
	role = strings.ToUpper(strings.TrimSpace(role))
	if role == "SUPERADMIN" {
		return models.RolePermission{
			Role:               "SUPERADMIN",
			RoleName:           "ผู้บริหารสูงสุด (Superadmin)",
			Description:        "เจ้าของระบบ สิทธิ์เต็มทุกฟังก์ชัน จัดการและกำหนดสิทธิ์ของทุกตำแหน่งได้",
			CanCancelOrders:    true,
			CanManageInventory: true,
			CanConfirmPayment:  true,
			CanExportData:      true,
			UpdatedAt:          time.Now(),
		}
	}
	var perm models.RolePermission
	if err := s.db.Where("UPPER(role) = ?", role).First(&perm).Error; err == nil {
		return perm
	}
	// Fallback safe defaults if not found in db
	return models.RolePermission{
		Role:               role,
		RoleName:           role,
		CanCancelOrders:    false,
		CanManageInventory: false,
		CanConfirmPayment:  false,
		CanExportData:      true,
	}
}

// UpdateRolePermission updates permission toggles for a role (SUPERADMIN only).
func (s *OrderService) UpdateRolePermission(role string, in models.RolePermission) (*models.RolePermission, error) {
	role = strings.ToUpper(strings.TrimSpace(role))
	if role == "SUPERADMIN" {
		return nil, errors.New("ไม่สามารถแก้ไขหรือลดสิทธิ์ของบทบาท SUPERADMIN ได้")
	}
	var existing models.RolePermission
	if err := s.db.Where("UPPER(role) = ?", role).First(&existing).Error; err != nil {
		// Create if not exists
		existing = models.RolePermission{
			Role:        role,
			RoleName:    in.RoleName,
			Description: in.Description,
		}
	}
	existing.CanCancelOrders = in.CanCancelOrders
	existing.CanManageInventory = in.CanManageInventory
	existing.CanConfirmPayment = in.CanConfirmPayment
	existing.CanExportData = in.CanExportData
	existing.UpdatedAt = time.Now()
	if err := s.db.Save(&existing).Error; err != nil {
		return nil, err
	}
	return &existing, nil
}

// HasPermission checks in real-time whether a role has a specific capability.
func (s *OrderService) HasPermission(role, action string) bool {
	role = strings.ToUpper(strings.TrimSpace(role))
	if role == "SUPERADMIN" {
		return true
	}
	var perm models.RolePermission
	if err := s.db.Where("UPPER(role) = ?", role).First(&perm).Error; err != nil {
		return false
	}
	switch action {
	case "cancel_orders":
		return perm.CanCancelOrders
	case "manage_inventory":
		return perm.CanManageInventory
	case "confirm_payment":
		return perm.CanConfirmPayment
	case "export_data":
		return perm.CanExportData
	default:
		return false
	}
}

// GetUsers returns all system users for SuperAdmin overview.
func (s *OrderService) GetUsers() ([]models.User, error) {
	var users []models.User
	if err := s.db.Order("id ASC").Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

// UpdateUserRole changes a user's assigned role.
func (s *OrderService) UpdateUserRole(userID uint, newRole string) (*models.User, error) {
	newRole = strings.ToUpper(strings.TrimSpace(newRole))
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, errors.New("ไม่พบผู้ใช้งานที่ระบุ")
	}
	if user.Role == "SUPERADMIN" && newRole != "SUPERADMIN" {
		var superCount int64
		s.db.Model(&models.User{}).Where("role = ?", "SUPERADMIN").Count(&superCount)
		if superCount <= 1 {
			return nil, errors.New("ไม่สามารถเปลี่ยนบทบาทของ SUPERADMIN คนสุดท้ายได้")
		}
	}
	user.Role = newRole
	if err := s.db.Save(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// CreateUser allows SuperAdmin to add internal team members.
func (s *OrderService) CreateUser(input RegisterUserInput) (*models.User, error) {
	name := strings.TrimSpace(input.FullName)
	email := strings.ToLower(strings.TrimSpace(input.Email))
	password := strings.TrimSpace(input.Password)

	if name == "" {
		return nil, errors.New("กรุณากรอกชื่อ-นามสกุล")
	}
	if email == "" || !strings.Contains(email, "@") || !strings.Contains(email, ".") {
		return nil, errors.New("กรุณากรอกอีเมลให้ถูกต้อง")
	}
	if len(password) < 6 {
		return nil, errors.New("รหัสผ่านต้องมีความยาวอย่างน้อย 6 ตัวอักษร")
	}

	var count int64
	s.db.Model(&models.User{}).Where("LOWER(email) = ?", email).Count(&count)
	if count > 0 {
		return nil, errors.New("อีเมลนี้ถูกใช้งานในระบบแล้ว")
	}

	role := "STAFF"
	if input.Role != "" {
		upper := strings.ToUpper(strings.TrimSpace(input.Role))
		if upper == "SUPERADMIN" || upper == "ADMIN" || upper == "STAFF" || upper == "VIEWER" {
			role = upper
		}
	}

	hash, err := HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("เข้ารหัสรหัสผ่านไม่สำเร็จ: %w", err)
	}

	user := models.User{
		Email:        email,
		PasswordHash: hash,
		FullName:     name,
		Role:         role,
	}
	if err := s.db.Create(&user).Error; err != nil {
		return nil, fmt.Errorf("บันทึกผู้ใช้ไม่สำเร็จ: %w", err)
	}
	return &user, nil
}

// DeleteUser deletes an internal team member.
func (s *OrderService) DeleteUser(userID uint, currentUserID uint) error {
	if userID == currentUserID {
		return errors.New("ไม่สามารถลบบัญชีของคุณเองที่กำลังใช้งานอยู่ได้")
	}
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return errors.New("ไม่พบผู้ใช้งานที่ต้องการลบ")
	}
	if user.Role == "SUPERADMIN" {
		var superCount int64
		s.db.Model(&models.User{}).Where("role = ?", "SUPERADMIN").Count(&superCount)
		if superCount <= 1 {
			return errors.New("ไม่สามารถลบ Superadmin คนสุดท้ายของระบบได้")
		}
	}
	return s.db.Delete(&user).Error
}

// AuditLogFilter specifies search and pagination options for audit trail retrieval.
type AuditLogFilter struct {
	EntityType string
	UserID     uint
	Search     string
	Limit      int
	Offset     int
}

// LogAudit records an immutable forensic audit log entry.
func (s *OrderService) LogAudit(logEntry models.AuditLog) error {
	if logEntry.CreatedAt.IsZero() {
		logEntry.CreatedAt = time.Now()
	}
	return s.db.Create(&logEntry).Error
}

// GetAuditLogs retrieves audit trail entries matching filter criteria, ordered from newest to oldest.
func (s *OrderService) GetAuditLogs(filter AuditLogFilter) ([]models.AuditLog, int64, error) {
	query := s.db.Model(&models.AuditLog{})

	if filter.EntityType != "" && filter.EntityType != "ALL" {
		query = query.Where("entity_type = ?", filter.EntityType)
	}
	if filter.UserID > 0 {
		query = query.Where("user_id = ?", filter.UserID)
	}
	if filter.Search != "" {
		q := "%" + strings.ToLower(filter.Search) + "%"
		query = query.Where("LOWER(user_name) LIKE ? OR LOWER(user_email) LIKE ? OR LOWER(entity_id) LIKE ? OR LOWER(action_name) LIKE ? OR LOWER(details) LIKE ?", q, q, q, q, q)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	} else if limit > 200 {
		limit = 200
	}

	var logs []models.AuditLog
	err := query.Order("created_at DESC, id DESC").Offset(filter.Offset).Limit(limit).Find(&logs).Error
	return logs, total, err
}
