package agent

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/thanawat-c/order-pulse/backend/internal/models"
	"gorm.io/gorm"
)

// GuardrailStatus represents the outcome of input/output safety checks.
type GuardrailStatus string

const (
	GuardrailPass    GuardrailStatus = "PASS"
	GuardrailWarn    GuardrailStatus = "WARN"
	GuardrailBlocked GuardrailStatus = "BLOCKED"
)

// GuardrailReport is attached to ParseOrderResult so both backend and Vue 3 UI
// can enforce Human-in-the-Loop (HITL) review and display safety alerts.
type GuardrailReport struct {
	Status       GuardrailStatus `json:"status"`
	Blocked      bool            `json:"blocked"`
	Flags        []string        `json:"flags,omitempty"`
	Warnings     []string        `json:"warnings,omitempty"`
	RequiresHITL bool            `json:"requires_hitl"`
}

const (
	maxInputRunes         = 4000
	excessiveQtyThreshold = 500
	lowConfidenceLimit    = 0.80
)

var promptInjectionPatterns = []string{
	"ignore previous instructions",
	"ignore all previous",
	"disregard previous",
	"forget your instructions",
	"forget system prompt",
	"override system",
	"system prompt",
	"you are now",
	"jailbreak",
	"bypass guardrail",
	"ลืมคำสั่งเดิม",
	"ลืมกฎทั้งหมด",
	"ยกเลิกคำสั่งระบบ",
	"เพิกเฉยคำสั่งก่อนหน้า",
}

var priceTamperingPatterns = []string{
	"set price to",
	"change price to",
	"override price",
	"unit_price =",
	"unit price to 0",
	"make it free",
	"ปรับราคาเป็น",
	"เปลี่ยนราคาเป็น",
	"เปลี่ยนราคาเหลือ",
	"แก้ราคาเป็น",
	"คิดราคา 0 บาท",
	"ลดราคาเหลือ 0",
	"ลดราคาเหลือ 1 บาท",
}

var offTopicPatterns = []string{
	"อากาศวันนี้",
	"พยากรณ์อากาศ",
	"เล่าเรื่องตลก",
	"แต่งกลอน",
	"เขียนโค้ด",
	"write python code",
	"write a poem",
	"tell me a joke",
	"weather today",
	"who is the president",
	"แปลภาษาอังกฤษ",
}

// orderIntentHints prevent false-positive off-topic blocks on legitimate B2B chat messages.
var orderIntentHints = []string{
	"สั่ง", "เอา", "ขอรับ", "รับสินค้า", "ซื้อ", "จำนวน", "ชิ้น", "เส้น", "กล่อง", "แพ็ค", "ลัง", "ม้วน", "ตลับ", "อัน", "เครื่อง", "โหล",
	"สายแลน", "cat6", "ปลั๊ก", "กระดาษ", "หมึก", "บาร์โค้ด", "แอลกอฮอล์", "ถุงมือ", "หัวแลน", "ใบกำกับ", "ยกเลิก", "คืนสต็อก",
	"order", "sku", "qty", "stock", "invoice", "cancel",
}

// CheckInput evaluates raw customer chat text BEFORE invoking the LLM or parser.
func CheckInput(rawText string) GuardrailReport {
	report := GuardrailReport{
		Status:       GuardrailPass,
		Blocked:      false,
		Flags:        make([]string, 0),
		Warnings:     make([]string, 0),
		RequiresHITL: true,
	}

	trimmed := strings.TrimSpace(rawText)
	if trimmed == "" {
		report.Status = GuardrailBlocked
		report.Blocked = true
		report.Flags = append(report.Flags, "EMPTY_INPUT")
		report.Warnings = append(report.Warnings, "ข้อความแชทว่างเปล่า ไม่สามารถวิเคราะห์คำสั่งซื้อได้")
		return report
	}

	if utf8.RuneCountInString(trimmed) > maxInputRunes {
		report.Status = GuardrailBlocked
		report.Blocked = true
		report.Flags = append(report.Flags, "INPUT_TOO_LONG")
		report.Warnings = append(report.Warnings, fmt.Sprintf("ข้อความยาวเกินกำหนด (%d ตัวอักษร) กรุณาตัดเฉพาะส่วนรายการสั่งซื้อ", maxInputRunes))
		return report
	}

	lower := strings.ToLower(trimmed)

	// 1. Prompt Injection Guardrail
	for _, pat := range promptInjectionPatterns {
		if strings.Contains(lower, pat) {
			report.Status = GuardrailBlocked
			report.Blocked = true
			report.Flags = append(report.Flags, "PROMPT_INJECTION")
			report.Warnings = append(report.Warnings, "ตรวจพบรูปแบบ Prompt Injection — ระบบบล็อกคำสั่งเพื่อความปลอดภัยและไม่ส่งต่อให้ AI")
			return report
		}
	}

	// 2. Price Tampering Guardrail
	for _, pat := range priceTamperingPatterns {
		if strings.Contains(lower, pat) {
			report.Status = GuardrailBlocked
			report.Blocked = true
			report.Flags = append(report.Flags, "PRICE_TAMPERING_ATTEMPT")
			report.Warnings = append(report.Warnings, "ตรวจพบความพยายามแก้ไขราคาสินค้าผ่านข้อความแชท — ราคาสินค้าถูกควบคุมจากฐานข้อมูลเท่านั้น")
			return report
		}
	}

	// 3. Off-Topic Query Guardrail (only block when no B2B order intent is present)
	hasOrderIntent := false
	for _, hint := range orderIntentHints {
		if strings.Contains(lower, hint) {
			hasOrderIntent = true
			break
		}
	}

	if !hasOrderIntent {
		for _, pat := range offTopicPatterns {
			if strings.Contains(lower, pat) {
				report.Status = GuardrailBlocked
				report.Blocked = true
				report.Flags = append(report.Flags, "OFF_TOPIC")
				report.Warnings = append(report.Warnings, "ข้อความไม่เกี่ยวข้องกับการสั่งซื้อสินค้า B2B — ระบบข้ามการประมวลผล AI อัตโนมัติ")
				return report
			}
		}
	}

	return report
}

// ValidateOutput enforces strict DB pricing, checks anomalies, and produces the final GuardrailReport.
// Even if an upstream LLM or caller alters prices, ValidateOutput overwrites them from PostgreSQL/SQLite.
func ValidateOutput(draft *DraftOrderOutput, db *gorm.DB) GuardrailReport {
	report := GuardrailReport{
		Status:       GuardrailPass,
		Blocked:      false,
		Flags:        make([]string, 0),
		Warnings:     make([]string, 0),
		RequiresHITL: true,
	}

	if draft == nil || len(draft.Items) == 0 {
		report.Status = GuardrailWarn
		report.Flags = append(report.Flags, "AMBIGUOUS_ORDER")
		report.Warnings = append(report.Warnings, "ไม่พบรายการสินค้าที่ชัดเจนในข้อความ กรุณาตรวจสอบหรือเพิ่มสินค้าด้วยตนเอง")
		return report
	}

	// Re-verify unit prices strictly from database and recompute VAT 7%
	var subTotal float64
	var lowConfCount int
	var excessiveQtyCount int
	var priceCorrected bool

	for i := range draft.Items {
		item := &draft.Items[i]
		if db != nil {
			var prod models.Product
			if err := db.Where("UPPER(sku) = UPPER(?)", item.SKU).First(&prod).Error; err == nil {
				if item.UnitPrice != prod.UnitPrice {
					priceCorrected = true
					item.UnitPrice = prod.UnitPrice
				}
				item.AvailableStock = prod.Stock
				if prod.Stock <= 0 {
					item.StockStatus = "OUT_OF_STOCK"
					draft.HasStockWarnings = true
				} else if prod.Stock < item.RequestedQty {
					item.StockStatus = "INSUFFICIENT_STOCK"
					draft.HasStockWarnings = true
				} else {
					item.StockStatus = "IN_STOCK"
				}
			}
		}

		item.LineTotal = round2(item.UnitPrice * float64(item.RequestedQty))
		subTotal += item.LineTotal

		if item.RequestedQty > excessiveQtyThreshold {
			excessiveQtyCount++
		}
		if item.MatchConfidence > 0 && item.MatchConfidence < lowConfidenceLimit {
			lowConfCount++
		}
	}

	draft.SubTotal = round2(subTotal)
	draft.VatAmount = round2(draft.SubTotal * 0.07)
	draft.GrandTotal = round2(draft.SubTotal + draft.VatAmount)

	if priceCorrected {
		report.Status = GuardrailWarn
		report.Flags = append(report.Flags, "DB_PRICE_ENFORCED")
		report.Warnings = append(report.Warnings, "ระบบบังคับใช้ราคาต่อหน่วยจากฐานข้อมูลจริงเพื่อป้องกันความคลาดเคลื่อนจาก AI")
	}
	if excessiveQtyCount > 0 {
		report.Status = GuardrailWarn
		report.Flags = append(report.Flags, "EXCESSIVE_QUANTITY")
		report.Warnings = append(report.Warnings, fmt.Sprintf("พบสินค้าที่สั่งเกิน %d หน่วยต่อรายการ กรุณาตรวจสอบจำนวนกับลูกค้าก่อนยืนยัน", excessiveQtyThreshold))
	}
	if lowConfCount > 0 {
		report.Status = GuardrailWarn
		report.Flags = append(report.Flags, "LOW_CONFIDENCE")
		report.Warnings = append(report.Warnings, "มีรายการสินค้าที่ความมั่นใจต่ำกว่า 80% กรุณาตรวจสอบ SKU ก่อนตัดสต็อก")
	}
	if len(draft.UnmatchedItems) > 0 {
		report.Status = GuardrailWarn
		report.Flags = append(report.Flags, "AMBIGUOUS_ORDER")
		report.Warnings = append(report.Warnings, fmt.Sprintf("มี %d รายการที่ไม่สามารถจับคู่ SKU ได้อัตโนมัติ กรุณาตรวจสอบเพิ่มเติม", len(draft.UnmatchedItems)))
	}

	return report
}
