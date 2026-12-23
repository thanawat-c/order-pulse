package config

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/thanawat-c/order-pulse/backend/internal/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// ConnectDatabase initializes the database connection (PostgreSQL primary with connection pooling,
// or embedded SQLite for isolated tests/fallback), runs schema migrations, and seeds initial B2B catalog data.
func ConnectDatabase() (*gorm.DB, error) {
	dsn := os.Getenv("DATABASE_URL")
	sqlitePath := os.Getenv("SQLITE_PATH")

	var db *gorm.DB
	var err error
	gormCfg := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	}

	if dsn != "" {
		log.Println("🐘 Connecting to PostgreSQL database...")
		db, err = gorm.Open(postgres.Open(dsn), gormCfg)
		if err != nil {
			return nil, fmt.Errorf("failed to connect PostgreSQL: %w", err)
		}
	} else if sqlitePath != "" {
		log.Printf("⚡ Connecting to embedded SQLite database (%s)...", sqlitePath)
		db, err = gorm.Open(sqlite.Open(sqlitePath), gormCfg)
		if err != nil {
			return nil, fmt.Errorf("failed to connect SQLite: %w", err)
		}
	} else {
		// Try default local PostgreSQL first before falling back to embedded SQLite
		defaultDSN := "postgres://localhost:5432/order_pulse?sslmode=disable"
		pgDB, pgErr := gorm.Open(postgres.Open(defaultDSN), gormCfg)
		if pgErr == nil {
			if sqlDB, dbErr := pgDB.DB(); dbErr == nil && sqlDB.Ping() == nil {
				log.Println("🐘 Connected to local PostgreSQL database (order_pulse)")
				db = pgDB
			}
		}
		if db == nil {
			log.Println("⚡ Local PostgreSQL not reachable; falling back to embedded SQLite (orderpulse.db)...")
			db, err = gorm.Open(sqlite.Open("orderpulse.db"), gormCfg)
			if err != nil {
				return nil, fmt.Errorf("failed to connect fallback database: %w", err)
			}
		}
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to acquire underlying sql.DB: %w", err)
	}

	if db.Dialector.Name() == "postgres" {
		sqlDB.SetMaxOpenConns(25)
		sqlDB.SetMaxIdleConns(10)
		sqlDB.SetConnMaxLifetime(5 * time.Minute)
		sqlDB.SetConnMaxIdleTime(2 * time.Minute)
	} else {
		// SQLite best practice: serialize writes at connection pool level
		sqlDB.SetMaxOpenConns(1)
		sqlDB.SetMaxIdleConns(1)
	}

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("database ping failed: %w", err)
	}

	if err := db.AutoMigrate(
		&models.Product{},
		&models.Order{},
		&models.OrderItem{},
		&models.StockMovement{},
		&models.ChatMessage{},
		&models.User{},
		&models.RolePermission{},
		&models.AuditLog{},
		&models.AgentTrace{},
	); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	if err := SeedInitialData(db, false); err != nil {
		return nil, fmt.Errorf("failed to seed initial data: %w", err)
	}

	// Sanitize legacy English stock movement reasons to clean Thai business terms
	_ = db.Model(&models.StockMovement{}).Where("reason = ? OR reason = ?", "Order Confirmed", "order confirmed").Updates(map[string]interface{}{
		"doc_type": "ORDER_DEDUCTION",
		"reason":   "ตัดสต็อกจากการยืนยันคำสั่งซื้อ",
	}).Error

	return db, nil
}

// DefaultProducts returns the canonical B2B wholesale catalog with rich Thai/English chat aliases.
func DefaultProducts() []models.Product {
	return []models.Product{
		{
			SKU:         "NET-CAT6-10M",
			Name:        "สายแลน UTP Cat6 ยาว 10 เมตร (Link แท้ เข้าหัวสำเร็จ)",
			Category:    "Network & Cabling",
			Unit:        "เส้น",
			UnitPrice:   185.00,
			Stock:       45,
			MinStock:    10,
			Aliases:     "สายแลน cat6 10 เมตร,สายแลน 10m,สาย lan cat6 10 เมตร,cat6 10m,สายเน็ต 10 เมตร",
			Description: "สายแลนมาตรฐาน Gigabit Ethernet หุ้มฉนวน PVC ทนทานสำหรับสำนักงาน",
		},
		{
			SKU:         "NET-CAT6-305M",
			Name:        "สายแลน UTP Cat6 ยกกล่อง 305 เมตร (Link US-9106A)",
			Category:    "Network & Cabling",
			Unit:        "กล่อง",
			UnitPrice:   3890.00,
			Stock:       8,
			MinStock:    3,
			Aliases:     "สายแลนยกกล่อง,สายแลน 305 เมตร,cat6 ยกกล่อง,สาย lan กล่องใหญ่,link 305m",
			Description: "สายแลน Cat6 สำหรับเดินสายภายในอาคาร ยาว 305 เมตร/กล่อง",
		},
		{
			SKU:         "NET-RJ45-100",
			Name:        "หัวแลน RJ45 Cat6 (แพ็ค 100 หัว) พร้อมปลอกหุ้ม",
			Category:    "Network & Cabling",
			Unit:        "แพ็ค",
			UnitPrice:   420.00,
			Stock:       22,
			MinStock:    5,
			Aliases:     "หัวแลน,หัว rj45,หัวแลน cat6,หัวสายแลน,rj45 แพ็ค 100",
			Description: "หัว RJ45 ชุบทอง 50 ไมครอน ลดสัญญาณรบกวน แพ็คละ 100 ชิ้น",
		},
		{
			SKU:         "PWR-SURGE-5M",
			Name:        "ปลั๊กพ่วงนิรภัย 6 ช่อง กันไฟกระชาก ยาว 5 เมตร (มอก.)",
			Category:    "Power & Electrical",
			Unit:        "อัน",
			UnitPrice:   650.00,
			Stock:       18,
			MinStock:    5,
			Aliases:     "ปลั๊กพ่วง,ปลั๊กพ่วงกันไฟกระชาก,รางปลั๊กไฟ,ปลั๊กสามตา 5 เมตร,ปลั๊กไฟมีมอก",
			Description: "รางปลั๊กไฟมาตรฐาน มอก. 2432-2555 พร้อมเบรกเกอร์ตัดไฟอัตโนมัติ",
		},
		{
			SKU:         "PWR-UPS-1000VA",
			Name:        "เครื่องสำรองไฟ UPS Syndome 1000VA / 600W (หน้าจอ LCD)",
			Category:    "Power & Electrical",
			Unit:        "เครื่อง",
			UnitPrice:   2790.00,
			Stock:       6,
			MinStock:    2,
			Aliases:     "เครื่องสำรองไฟ,ups,ups 1000va,ยูพีเอส,หม้อสำรองไฟคอม",
			Description: "เครื่องสำรองไฟระบบ Line Interactive ป้องกันไฟตก-ไฟกระชาก",
		},
		{
			SKU:         "OFC-A4-80G-BOX",
			Name:        "กระดาษถ่ายเอกสาร Double A A4 80 แกรม (ยกกล่อง 5 รีม)",
			Category:    "Office Supplies",
			Unit:        "กล่อง",
			UnitPrice:   625.00,
			Stock:       0, // Intentionally 0 to demonstrate Out-of-Stock + AI Substitute Recommendation!
			MinStock:    10,
			Aliases:     "กระดาษ a4 double a,กระดาษ a4 ยกกล่อง,ดับเบิ้ลเอ a4,กระดาษถ่ายเอกสาร 80 แกรม,กระดาษ a4 5 รีม",
			Description: "กระดาษถ่ายเอกสารคุณภาพสูง 80 แกรม บรรจุ 5 รีม/กล่อง (500 แผ่น/รีม)",
		},
		{
			SKU:         "OFC-A4-IDEA-BOX",
			Name:        "กระดาษถ่ายเอกสาร Idea Work A4 80 แกรม (ยกกล่อง 5 รีม)",
			Category:    "Office Supplies",
			Unit:        "กล่อง",
			UnitPrice:   590.00,
			Stock:       34,
			MinStock:    10,
			Aliases:     "กระดาษ idea work,กระดาษ a4 idea,กระดาษสำรอง a4,idea work 80 แกรม",
			Description: "กระดาษถ่ายเอกสาร 80 แกรม เนื้อกระดาษขาวสว่าง ไม่ติดเครื่องพิมพ์ (รุ่นทดแทน Double A)",
		},
		{
			SKU:         "OFC-THERM-80",
			Name:        "กระดาษความร้อนใบเสร็จ Thermal 80x80mm (แพ็ค 10 ม้วน)",
			Category:    "Office Supplies",
			Unit:        "แพ็ค",
			UnitPrice:   350.00,
			Stock:       28,
			MinStock:    8,
			Aliases:     "กระดาษใบเสร็จ,กระดาษความร้อน,สลิปใบเสร็จ 80mm,กระดาษเครื่องปริ้นใบเสร็จ,thermal 80x80",
			Description: "กระดาษความร้อนสำหรับเครื่องพิมพ์ใบเสร็จ POS กว้าง 80 มม. ตัวอักษรคมชัด",
		},
		{
			SKU:         "PRN-TONER-85A",
			Name:        "ตลับหมึกเลเซอร์ HP 85A (CE285A) สีดำ ของแท้",
			Category:    "Printer & Consumables",
			Unit:        "ตลับ",
			UnitPrice:   1450.00,
			Stock:       4, // Low stock item
			MinStock:    5,
			Aliases:     "หมึก hp 85a,ตลับหมึก 85a,โทนเนอร์ 85a,หมึกเลเซอร์ hp,ce285a",
			Description: "ตลับหมึกเลเซอร์สีดำสำหรับ HP LaserJet Pro P1102 / M1212nf พิมพ์ได้ 1,600 แผ่น",
		},
		{
			SKU:         "CLEAN-ALC-5L",
			Name:        "แอลกอฮอล์ทำความสะอาด 75% Food Grade (แกลลอน 5 ลิตร)",
			Category:    "Facility & Cleaning",
			Unit:        "แกลลอน",
			UnitPrice:   320.00,
			Stock:       25,
			MinStock:    6,
			Aliases:     "แอลกอฮอล์แกลลอน,แอลกอฮอล์ 5 ลิตร,น้ำยาฆ่าเชื้อ 5 ลิตร,แอลกอฮอล์ล้างมือแกลลอน",
			Description: "แอลกอฮอล์ 75% ชนิดน้ำใส แห้งไว ไม่เหนียวเหนอะหนะ ขนาดแกลลอนเติม 5 ลิตร",
		},
		{
			SKU:         "CLEAN-GLOVE-L",
			Name:        "ถุงมือไนไตรไร้แป้ง สีฟ้า ไซส์ L (กล่อง 100 ชิ้น)",
			Category:    "Facility & Cleaning",
			Unit:        "กล่อง",
			UnitPrice:   195.00,
			Stock:       40,
			MinStock:    10,
			Aliases:     "ถุงมือไซส์ l,ถุงมือไนไตร,ถุงมือยางสีฟ้า,ถุงมือทำความสะอาด,ถุงมือกล่องสีฟ้า",
			Description: "ถุงมือไนไตรสังเคราะห์ ทนสารเคมี ไม่ก่อให้เกิดอาการแพ้ บรรจุ 100 ชิ้น/กล่อง",
		},
		{
			SKU:         "HW-SCAN-2D",
			Name:        "เครื่องยิงบาร์โค้ดไร้สาย 2D/QR Code พร้อมแท่นชาร์จ",
			Category:    "POS Hardware",
			Unit:        "เครื่อง",
			UnitPrice:   1590.00,
			Stock:       11,
			MinStock:    3,
			Aliases:     "เครื่องยิงบาร์โค้ด,ที่สแกนบาร์โค้ด,สแกนเนอร์ 2d,ตัวอ่านคิวอาร์โค้ด",
			Description: "เครื่องอ่านบาร์โค้ด 1D/2D อ่านหน้าจอมือถือได้ เชื่อมต่อไร้สาย 2.4GHz และ USB",
		},
	}
}

// DefaultInboxMessages returns the initial incoming customer chat messages received via webhook.
func DefaultInboxMessages() []models.ChatMessage {
	now := time.Now()
	return []models.ChatMessage{
		{
			SenderName: "คุณสมชาย (บจก. สยามลอจิสติกส์)",
			Channel:    "LINE OA",
			RawText: `คุณสมชาย บริษัท สยามลอจิสติกส์ จำกัด โทร 081-234-5678
รบกวนสั่งของเข้าออฟฟิศบางนาด่วนครับ:
- สายแลน cat6 10 เมตร 5 เส้น
- ปลั๊กพ่วงกันไฟกระชาก 3 อัน
- สลิปใบเสร็จ 80mm 4 แพ็ค
ส่งที่ 88/9 ถ.เทพรัตน แขวงบางนาเหนือ เขตบางนา กรุงเทพฯ 10260
ขอใบกำกับภาษีด้วยครับ เลขผู้เสียภาษี 0105561234567`,
			Status:    "PENDING",
			CreatedAt: now.Add(-2 * time.Minute),
		},
		{
			SenderName: "คุณนภา (บจก. เอเพ็กซ์ โซลูชั่น)",
			Channel:    "LINE OA",
			RawText: `คุณนภา บริษัท เอเพ็กซ์ โซลูชั่น จำกัด โทร 089-998-7766
สั่งวัสดุสำนักงานเข้าสาขาอโศกค่ะ:
- กระดาษ a4 double a 5 กล่อง
- หมึก hp 85a 6 ตลับ
- หัวแลน rj45 2 แพ็ค
จัดส่ง 199 อาคารเอ็กเชนจ์ทาวเวอร์ ชั้น 12 สุขุมวิท คลองเตย กทม.
ออกใบกำกับภาษี เลขผู้เสียภาษี 0105559876543 ส่งช่วงเช้าก่อน 10 โมงนะคะ`,
			Status:    "PENDING",
			CreatedAt: now.Add(-8 * time.Minute),
		},
		{
			SenderName: "คุณกิตติ (ร้านมินิมาร์ท โฮมพลัส)",
			Channel:    "Facebook Page",
			RawText: `คุณกิตติ ร้านมินิมาร์ท โฮมพลัส โทร 086-555-4321
เอา เครื่องยิงบาร์โค้ด 2 เครื่อง
กระดาษความร้อน 6 แพ็ค
แอลกอฮอล์ 5 ลิตร 4 แกลลอน
ถุงมือไนไตร 5 กล่อง
ส่ง ซอยจุฬา 9 แขวงวังใหม่ เขตปทุมวัน กรุงเทพฯ ด่วนภายในวันนี้ครับ`,
			Status:    "PENDING",
			CreatedAt: now.Add(-15 * time.Minute),
		},
	}
}

// DefaultRolePermissions returns the granular capability matrix for each role.
func DefaultRolePermissions() []models.RolePermission {
	now := time.Now()
	return []models.RolePermission{
		{
			Role:               "SUPERADMIN",
			RoleName:           "ผู้บริหารสูงสุด (Superadmin)",
			Description:        "เจ้าของระบบ สิทธิ์เต็มทุกฟังก์ชัน จัดการและกำหนดสิทธิ์ของทุกตำแหน่งได้",
			CanCancelOrders:    true,
			CanManageInventory: true,
			CanConfirmPayment:  true,
			CanExportData:      true,
			UpdatedAt:          now,
		},
		{
			Role:               "ADMIN",
			RoleName:           "ผู้จัดการฝ่ายขาย (Admin/Manager)",
			Description:        "จัดการออเดอร์ ยืนยันรับเงิน ยกเลิกบิล และปรับสต็อกสินค้าได้",
			CanCancelOrders:    true,
			CanManageInventory: true,
			CanConfirmPayment:  true,
			CanExportData:      true,
			UpdatedAt:          now,
		},
		{
			Role:               "STAFF",
			RoleName:           "พนักงานปฏิบัติการ (Staff/Sales)",
			Description:        "รับแชทลูกค้าและออกบิลเบื้องต้นได้ แต่ไม่มีสิทธิ์ยกเลิกออเดอร์และไม่สามารถปรับสต็อก",
			CanCancelOrders:    false,
			CanManageInventory: false,
			CanConfirmPayment:  false,
			CanExportData:      true,
			UpdatedAt:          now,
		},
		{
			Role:               "VIEWER",
			RoleName:           "ผู้ตรวจดูข้อมูล (Viewer)",
			Description:        "ดูข้อมูลในระบบได้อย่างเดียว ไม่สามารถกดยืนยัน ปรับสต็อก หรือแก้ไขใดๆ",
			CanCancelOrders:    false,
			CanManageInventory: false,
			CanConfirmPayment:  false,
			CanExportData:      false,
			UpdatedAt:          now,
		},
	}
}

// SeedInitialData populates the catalog and sample historical orders.
// When forceReset is true, it resets catalog stock and demo orders back to clean baseline.
func SeedInitialData(db *gorm.DB, forceReset bool) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if forceReset {
			if tx.Dialector.Name() == "postgres" {
				if err := tx.Exec("TRUNCATE TABLE chat_messages, order_items, orders, stock_movements, products RESTART IDENTITY CASCADE").Error; err != nil {
					return err
				}
			} else {
				tx.Exec("DELETE FROM chat_messages")
				tx.Exec("DELETE FROM order_items")
				tx.Exec("DELETE FROM orders")
				tx.Exec("DELETE FROM stock_movements")
				tx.Exec("DELETE FROM products")
				tx.Exec("DELETE FROM sqlite_sequence")
			}
		}

		var permCount int64
		if err := tx.Model(&models.RolePermission{}).Count(&permCount).Error; err != nil {
			return err
		}
		if permCount == 0 {
			defaultPerms := DefaultRolePermissions()
			if err := tx.Create(&defaultPerms).Error; err != nil {
				return err
			}
		}

		var userCount int64
		if err := tx.Model(&models.User{}).Count(&userCount).Error; err != nil {
			return err
		}
		if userCount == 0 || forceReset {
			if forceReset {
				tx.Exec("DELETE FROM users")
			}
			adminPass := strings.TrimSpace(os.Getenv("ADMIN_PASSWORD"))
			if adminPass == "" {
				adminPass = "OrderPulse@2026"
			}
			hashBytes, err := bcrypt.GenerateFromPassword([]byte(adminPass), bcrypt.DefaultCost)
			if err != nil {
				return err
			}
			defaultUsers := []models.User{
				{
					Email:        "admin@orderpulse.co.th",
					PasswordHash: string(hashBytes),
					FullName:     "คุณกันต์ (Superadmin)",
					Role:         "SUPERADMIN",
					CreatedAt:    time.Now(),
				},
				{
					Email:        "manager@orderpulse.co.th",
					PasswordHash: string(hashBytes),
					FullName:     "คุณสมศักดิ์ (ผู้จัดการฝ่ายขาย)",
					Role:         "ADMIN",
					CreatedAt:    time.Now(),
				},
				{
					Email:        "staff@orderpulse.co.th",
					PasswordHash: string(hashBytes),
					FullName:     "น้องพลอย (พนักงานขาย)",
					Role:         "STAFF",
					CreatedAt:    time.Now(),
				},
			}
			if err := tx.Create(&defaultUsers).Error; err != nil {
				return err
			}
		}

		var inboxCount int64
		if err := tx.Model(&models.ChatMessage{}).Count(&inboxCount).Error; err != nil {
			return err
		}
		if inboxCount == 0 {
			inboxMsgs := DefaultInboxMessages()
			if err := tx.Create(&inboxMsgs).Error; err != nil {
				return err
			}
		}

		var count int64
		if err := tx.Model(&models.Product{}).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return nil
		}

		products := DefaultProducts()
		if err := tx.Create(&products).Error; err != nil {
			return err
		}

		// Map SKU -> Product for sample orders
		skuMap := make(map[string]models.Product)
		for _, p := range products {
			skuMap[p.SKU] = p
		}

		cat6 := skuMap["NET-CAT6-10M"]
		surge := skuMap["PWR-SURGE-5M"]
		therm := skuMap["OFC-THERM-80"]

		sampleOrders := []models.Order{
			{
				OrderNumber:       "ORD-20261107-001",
				IdempotencyKey:    "seed-order-001",
				CustomerName:      "คุณสมชาย วงศ์สวัสดิ์ (ฝ่ายจัดซื้อ)",
				CustomerCompany:   "บริษัท สยามลอจิสติกส์ จำกัด (สาขาบางนา)",
				CustomerPhone:     "081-234-5678",
				ShippingAddress:   "88/9 ถ.เทพรัตน แขวงบางนาเหนือ เขตบางนา กรุงเทพฯ 10260",
				TaxID:             "0105561098765",
				NeedsTaxInvoice:   true,
				SourceChannel:     "LINE OA",
				RawChatText:       "พี่ครับ สั่งสายแลน cat6 10 เมตร 5 เส้น กับปลั๊กพ่วงกันไฟกระชาก 2 อัน ส่งออฟฟิศบางนา ขอใบกำกับภาษีด้วยครับ",
				ExtractionEngine:  "Hybrid Semantic Parser v2",
				ExtractionLatency: 42,
				SubTotal:          2225.00,
				VatAmount:         155.75,
				GrandTotal:        2380.75,
				Status:            "CONFIRMED",
				Notes:             "ขอใบกำกับภาษีเต็มรูปแบบ ส่งช่วงเช้า",
				CreatedAt:         time.Now().Add(-3 * time.Hour),
				Items: []models.OrderItem{
					{
						ProductID:       cat6.ID,
						SKU:             cat6.SKU,
						ProductName:     cat6.Name,
						Unit:            cat6.Unit,
						Quantity:        5,
						UnitPrice:       cat6.UnitPrice,
						LineTotal:       5 * cat6.UnitPrice,
						OriginalRawText: "สายแลน cat6 10 เมตร 5 เส้น",
						MatchConfidence: 0.99,
					},
					{
						ProductID:       surge.ID,
						SKU:             surge.SKU,
						ProductName:     surge.Name,
						Unit:            surge.Unit,
						Quantity:        2,
						UnitPrice:       surge.UnitPrice,
						LineTotal:       2 * surge.UnitPrice,
						OriginalRawText: "ปลั๊กพ่วงกันไฟกระชาก 2 อัน",
						MatchConfidence: 0.97,
					},
				},
			},
			{
				OrderNumber:       "ORD-20261107-002",
				IdempotencyKey:    "seed-order-002",
				CustomerName:      "คุณแพรวา (ผู้จัดการร้าน)",
				CustomerCompany:   "Koffee Haus Roastery",
				CustomerPhone:     "089-876-5432",
				ShippingAddress:   "124 ซ.สุขุมวิท 55 (ทองหล่อ) เขตวัฒนา กรุงเทพฯ 10110",
				NeedsTaxInvoice:   false,
				SourceChannel:     "LINE OA",
				RawChatText:       "รับสลิปใบเสร็จ 80mm 4 แพ็คค่ะ ส่งสาขาทองหล่อเหมือนเดิม",
				ExtractionEngine:  "Hybrid Semantic Parser v2",
				ExtractionLatency: 28,
				SubTotal:          1400.00,
				VatAmount:         98.00,
				GrandTotal:        1498.00,
				Status:            "CONFIRMED",
				Notes:             "ฝากไว้ที่เคาน์เตอร์บาริสต้าได้เลย",
				CreatedAt:         time.Now().Add(-1 * time.Hour),
				Items: []models.OrderItem{
					{
						ProductID:       therm.ID,
						SKU:             therm.SKU,
						ProductName:     therm.Name,
						Unit:            therm.Unit,
						Quantity:        4,
						UnitPrice:       therm.UnitPrice,
						LineTotal:       4 * therm.UnitPrice,
						OriginalRawText: "สลิปใบเสร็จ 80mm 4 แพ็ค",
						MatchConfidence: 0.98,
					},
				},
			},
		}

		for i := range sampleOrders {
			if err := tx.Create(&sampleOrders[i]).Error; err != nil {
				return err
			}
		}

		movements := []models.StockMovement{
			{
				ProductID:    cat6.ID,
				SKU:          cat6.SKU,
				ProductName:  cat6.Name,
				ChangeQty:    -5,
				BalanceAfter: cat6.Stock,
				DocType:      "ORDER_DEDUCTION",
				Reason:       "ตัดสต็อกจากการยืนยันคำสั่งซื้อ",
				ReferenceID:  "ORD-20261107-001",
				CreatedAt:    time.Now().Add(-3 * time.Hour),
			},
			{
				ProductID:    surge.ID,
				SKU:          surge.SKU,
				ProductName:  surge.Name,
				ChangeQty:    -2,
				BalanceAfter: surge.Stock,
				DocType:      "ORDER_DEDUCTION",
				Reason:       "ตัดสต็อกจากการยืนยันคำสั่งซื้อ",
				ReferenceID:  "ORD-20261107-001",
				CreatedAt:    time.Now().Add(-3 * time.Hour),
			},
			{
				ProductID:    therm.ID,
				SKU:          therm.SKU,
				ProductName:  therm.Name,
				ChangeQty:    -4,
				BalanceAfter: therm.Stock,
				DocType:      "ORDER_DEDUCTION",
				Reason:       "ตัดสต็อกจากการยืนยันคำสั่งซื้อ",
				ReferenceID:  "ORD-20261107-002",
				CreatedAt:    time.Now().Add(-1 * time.Hour),
			},
		}

		if err := tx.Create(&movements).Error; err != nil {
			return err
		}

		var auditCount int64
		_ = tx.Model(&models.AuditLog{}).Count(&auditCount).Error
		if auditCount == 0 {
			sampleLogs := []models.AuditLog{
				{
					UserID:     1,
					UserName:   "คุณแอดมิน (ผู้ดูแลระบบ)",
					UserEmail:  "admin@orderpulse.co",
					UserRole:   "SUPERADMIN",
					Action:     "LOGIN",
					ActionName: "เข้าสู่ระบบ",
					EntityType: "AUTH",
					EntityID:   "admin@orderpulse.co",
					Details:    "เข้าสู่ระบบสำเร็จผ่านเว็บเบราว์เซอร์",
					IPAddress:  "127.0.0.1",
					CreatedAt:  time.Now().Add(-5 * time.Hour),
				},
				{
					UserID:     1,
					UserName:   "คุณแอดมิน (ผู้ดูแลระบบ)",
					UserEmail:  "admin@orderpulse.co",
					UserRole:   "SUPERADMIN",
					Action:     "RESTOCK_INVENTORY",
					ActionName: "รับสต็อกสินค้าเข้าคลัง",
					EntityType: "INVENTORY",
					EntityID:   "NET-CAT6-10M",
					Details:    "รับสินค้าเข้าคลัง SKU: NET-CAT6-10M จำนวน +50 เส้น (ล็อต B2026-11) โดย คุณแอดมิน",
					IPAddress:  "127.0.0.1",
					CreatedAt:  time.Now().Add(-4 * time.Hour),
				},
				{
					UserID:     1,
					UserName:   "คุณแอดมิน (ผู้ดูแลระบบ)",
					UserEmail:  "admin@orderpulse.co",
					UserRole:   "SUPERADMIN",
					Action:     "CONFIRM_ORDER",
					ActionName: "ยืนยันและออกบิลคำสั่งซื้อ",
					EntityType: "ORDER",
					EntityID:   "ORD-20261107-001",
					Details:    "ยืนยันคำสั่งซื้อ ORD-20261107-001 คุณสมชาย วงศ์สวัสดิ์ ยอดสุทธิ ฿2,380.75 (ตัดสต็อก 2 รายการ)",
					IPAddress:  "127.0.0.1",
					CreatedAt:  time.Now().Add(-3 * time.Hour),
				},
				{
					UserID:     1,
					UserName:   "คุณแอดมิน (ผู้ดูแลระบบ)",
					UserEmail:  "admin@orderpulse.co",
					UserRole:   "SUPERADMIN",
					Action:     "CONFIRM_ORDER",
					ActionName: "ยืนยันและออกบิลคำสั่งซื้อ",
					EntityType: "ORDER",
					EntityID:   "ORD-20261107-002",
					Details:    "ยืนยันคำสั่งซื้อ ORD-20261107-002 คุณแพรวา ยอดสุทธิ ฿1,498.00 (ตัดสต็อก 1 รายการ)",
					IPAddress:  "127.0.0.1",
					CreatedAt:  time.Now().Add(-1 * time.Hour),
				},
			}
			_ = tx.Create(&sampleLogs).Error
		}

		return nil
	})
}
