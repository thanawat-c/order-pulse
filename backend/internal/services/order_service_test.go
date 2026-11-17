package services_test

import (
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/thanawat-c/order-pulse/backend/internal/config"
	"github.com/thanawat-c/order-pulse/backend/internal/models"
	"github.com/thanawat-c/order-pulse/backend/internal/services"
)

func setupTestService(t *testing.T) *services.OrderService {
	t.Helper()
	tmpFile := fmt.Sprintf("test_%s.db", t.Name())
	_ = os.Remove(tmpFile)
	t.Cleanup(func() {
		_ = os.Remove(tmpFile)
	})
	_ = os.Setenv("SQLITE_PATH", tmpFile)
	_ = os.Setenv("DATABASE_URL", "")
	_ = os.Setenv("GEMINI_API_KEY", "")

	db, err := config.ConnectDatabase()
	if err != nil {
		t.Fatalf("failed to connect test db: %v", err)
	}
	extractor := services.NewAIExtractorService()
	return services.NewOrderService(db, extractor)
}

func TestParseChatOrder_WithOutOfStockSubstitute(t *testing.T) {
	svc := setupTestService(t)

	rawChat := `คุณวิชัย บริษัท ไทยเทคโซลูชั่น จำกัด โทร 081-999-8888
เลขผู้เสียภาษี 0105559991234
พี่ครับ สั่งกระดาษ A4 Double A 3 กล่อง กับ สายแลน cat6 10 เมตร 5 เส้น
ขอใบกำกับภาษีด้วย ส่งที่อาคารสาทรสแควร์`

	res, err := svc.ParseChatOrder(rawChat)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}

	if !res.NeedsTaxInvoice || res.TaxID != "0105559991234" {
		t.Errorf("expected NeedsTaxInvoice=true and TaxID=0105559991234, got %v / %s", res.NeedsTaxInvoice, res.TaxID)
	}

	if len(res.Items) != 2 {
		t.Fatalf("expected 2 parsed items, got %d", len(res.Items))
	}

	var foundOutPaper bool
	for _, item := range res.Items {
		if item.MatchedProduct.SKU == "OFC-A4-80G-BOX" {
			foundOutPaper = true
			if item.StockStatus != "OUT_OF_STOCK" {
				t.Errorf("expected Double A paper to be OUT_OF_STOCK, got %s", item.StockStatus)
			}
			if item.SubstituteProduct == nil || item.SubstituteProduct.SKU != "OFC-A4-IDEA-BOX" {
				t.Errorf("expected substitute OFC-A4-IDEA-BOX, got %+v", item.SubstituteProduct)
			}
		}
	}

	if !foundOutPaper {
		t.Errorf("expected OFC-A4-80G-BOX to be matched from chat")
	}
}

func TestConfirmOrder_IdempotencyKeyPreventsDoubleDeduction(t *testing.T) {
	svc := setupTestService(t)

	products, _ := svc.GetProducts("NET-CAT6-10M", "")
	if len(products) == 0 {
		t.Fatal("expected NET-CAT6-10M in seeded catalog")
	}
	initialStock := products[0].Stock

	req := services.ConfirmOrderRequest{
		IdempotencyKey:  "idem-key-test-999",
		CustomerName:    "คุณนภา",
		CustomerCompany: "บจก. นภาซัพพลาย",
		Items: []services.ConfirmOrderItemInput{
			{
				ProductID: products[0].ID,
				Quantity:  5,
			},
		},
	}

	order1, hit1, err := svc.ConfirmOrder(req)
	if err != nil || hit1 {
		t.Fatalf("first confirmation failed: err=%v, hit=%v", err, hit1)
	}

	order2, hit2, err := svc.ConfirmOrder(req)
	if err != nil || !hit2 {
		t.Fatalf("second confirmation should be idempotent hit: err=%v, hit=%v", err, hit2)
	}

	if order1.OrderNumber != order2.OrderNumber {
		t.Errorf("expected identical order number %s, got %s", order1.OrderNumber, order2.OrderNumber)
	}

	updatedProds, _ := svc.GetProducts("NET-CAT6-10M", "")
	expectedStock := initialStock - 5
	if updatedProds[0].Stock != expectedStock {
		t.Errorf("stock deducted twice! expected %d, got %d", expectedStock, updatedProds[0].Stock)
	}
}

func TestConfirmOrder_ConcurrentStockProtection(t *testing.T) {
	svc := setupTestService(t)

	// PWR-UPS-1000VA has initial stock = 6
	products, _ := svc.GetProducts("PWR-UPS-1000VA", "")
	if len(products) == 0 {
		t.Fatal("expected PWR-UPS-1000VA in catalog")
	}
	ups := products[0]
	if ups.Stock != 6 {
		t.Fatalf("expected initial stock 6, got %d", ups.Stock)
	}

	// Launch 15 concurrent buyers each requesting 2 units (only 3 can succeed!)
	const workers = 15
	var successCount int32
	var failCount int32
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, _, err := svc.ConfirmOrder(services.ConfirmOrderRequest{
				IdempotencyKey: fmt.Sprintf("concurrent-buyer-%d", idx),
				CustomerName:   fmt.Sprintf("Buyer %d", idx),
				Items: []services.ConfirmOrderItemInput{
					{
						ProductID: ups.ID,
						Quantity:  2,
					},
				},
			})
			if err == nil {
				atomic.AddInt32(&successCount, 1)
			} else {
				atomic.AddInt32(&failCount, 1)
			}
		}(i)
	}

	wg.Wait()

	if successCount != 3 {
		t.Errorf("expected exactly 3 successful orders from stock of 6 (2 each), got %d", successCount)
	}
	if failCount != 12 {
		t.Errorf("expected 12 rejected orders due to insufficient stock, got %d", failCount)
	}

	var afterProd models.Product
	afterList, _ := svc.GetProducts("PWR-UPS-1000VA", "")
	afterProd = afterList[0]
	if afterProd.Stock != 0 {
		t.Errorf("expected final stock to be 0 (never negative), got %d", afterProd.Stock)
	}
}

func TestCancelOrder_ReversesStockAndPreventsDoubleCancel(t *testing.T) {
	svc := setupTestService(t)

	products, _ := svc.GetProducts("NET-RJ45-100", "")
	if len(products) == 0 {
		t.Fatal("expected NET-RJ45-100 in catalog")
	}
	initialStock := products[0].Stock

	order, _, err := svc.ConfirmOrder(services.ConfirmOrderRequest{
		IdempotencyKey: "cancel-test-001",
		CustomerName:   "คุณธนวัฒน์",
		Items: []services.ConfirmOrderItemInput{
			{
				ProductID: products[0].ID,
				Quantity:  4,
			},
		},
	})
	if err != nil {
		t.Fatalf("ConfirmOrder failed: %v", err)
	}

	afterDeduct, _ := svc.GetProducts("NET-RJ45-100", "")
	if afterDeduct[0].Stock != initialStock-4 {
		t.Fatalf("expected stock %d after deduction, got %d", initialStock-4, afterDeduct[0].Stock)
	}

	cancelled, err := svc.CancelOrder(order.ID, "ลูกค้าขอยกเลิกเพื่อเปลี่ยนสเปค")
	if err != nil {
		t.Fatalf("CancelOrder failed: %v", err)
	}
	if cancelled.Status != "CANCELLED" {
		t.Errorf("expected order status CANCELLED, got %s", cancelled.Status)
	}

	afterCancel, _ := svc.GetProducts("NET-RJ45-100", "")
	if afterCancel[0].Stock != initialStock {
		t.Errorf("expected stock restored to %d after cancel, got %d", initialStock, afterCancel[0].Stock)
	}

	// Second cancel must fail with ErrOrderAlreadyCancelled and not double-restore stock
	_, err = svc.CancelOrder(order.ID, "กดยกเลิกซ้ำ")
	if err != services.ErrOrderAlreadyCancelled {
		t.Errorf("expected ErrOrderAlreadyCancelled on second cancel, got %v", err)
	}
}

func TestReceiveWebhookMessage_MergesIntoExistingPendingChat(t *testing.T) {
	svc := setupTestService(t)

	// First LINE message from customer creates a PENDING chat
	msg1, err := svc.ReceiveWebhookMessage("คุณกิตติ (บจก. สยามซัพพลาย)", "LINE OA", "สั่งสายแลน cat6 10 เมตร 2 เส้น")
	if err != nil {
		t.Fatalf("ReceiveWebhookMessage 1 failed: %v", err)
	}

	// Second follow-up LINE message from the SAME customer while chat is still PENDING must merge into msg1
	msg2, err := svc.ReceiveWebhookMessage("คุณกิตติ (บจก. สยามซัพพลาย)", "LINE OA", "เพิ่มหัวแลน rj45 1 แพ็คครับ")
	if err != nil {
		t.Fatalf("ReceiveWebhookMessage 2 failed: %v", err)
	}

	if msg1.ID != msg2.ID {
		t.Fatalf("expected follow-up LINE message to merge into same PENDING chat ID %d, got new ID %d", msg1.ID, msg2.ID)
	}

	parsed, err := svc.ParseChatOrder(msg2.RawText)
	if err != nil {
		t.Fatalf("ParseChatOrder failed on merged chat: %v", err)
	}
	if len(parsed.Items) != 2 {
		t.Fatalf("expected 2 items in merged order, got %d", len(parsed.Items))
	}
}

func TestParseChatOrder_FollowUpCancellationAndNoSubstitute(t *testing.T) {
	svc := setupTestService(t)

	// 1. "ถ้าไม่มีไม่เอา" on an out-of-stock item should suppress substitute_product
	rawNoSub := "สั่งกระดาษ A4 Double A 3 กล่อง ถ้าไม่มีไม่เอา"
	res1, err := svc.ParseChatOrder(rawNoSub)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res1.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(res1.Items))
	}
	if res1.Items[0].SubstituteProduct != nil {
		t.Errorf("expected SubstituteProduct to be nil when customer specifies 'ถ้าไม่มีไม่เอา', got %+v", res1.Items[0].SubstituteProduct)
	}

	// 2. Follow-up cancellation line ("งั้นไม่เอา Double A แล้วครับ") removes the item from the order
	rawCancelFollowUp := "สั่งกระดาษ A4 Double A 3 กล่อง\nสายแลน cat6 10 เมตร 2 เส้น\n- งั้นไม่เอา Double A แล้วครับ"
	res2, err := svc.ParseChatOrder(rawCancelFollowUp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res2.Items) != 1 || res2.Items[0].MatchedProduct.SKU != "NET-CAT6-10M" {
		t.Fatalf("expected only NET-CAT6-10M remaining after follow-up cancellation, got %+v", res2.Items)
	}
}

func TestConfirmOrder_PreventsDoubleBillingProcessedInboxChat(t *testing.T) {
	svc := setupTestService(t)

	msg, err := svc.ReceiveWebhookMessage("คุณสมศรี", "LINE OA", "สั่งสายแลน cat6 10 เมตร 1 เส้น")
	if err != nil {
		t.Fatalf("failed to create webhook msg: %v", err)
	}
	products, _ := svc.GetProducts("NET-CAT6-10M", "")

	// First confirmation marks msg.ID as PROCESSED
	_, _, err = svc.ConfirmOrder(services.ConfirmOrderRequest{
		IdempotencyKey: "chat-bill-1",
		InboxMessageID: msg.ID,
		CustomerName:   "คุณสมศรี",
		Items: []services.ConfirmOrderItemInput{
			{ProductID: products[0].ID, Quantity: 1},
		},
	})
	if err != nil {
		t.Fatalf("first confirm failed: %v", err)
	}

	// Second confirmation with a DIFFERENT IdempotencyKey but the SAME InboxMessageID must be rejected
	_, _, err = svc.ConfirmOrder(services.ConfirmOrderRequest{
		IdempotencyKey: "chat-bill-2",
		InboxMessageID: msg.ID,
		CustomerName:   "คุณสมศรี",
		Items: []services.ConfirmOrderItemInput{
			{ProductID: products[0].ID, Quantity: 1},
		},
	})
	if err == nil {
		t.Fatalf("expected error when attempting to double-bill an already PROCESSED chat")
	}
}

func TestCreateProductAndRestock_LogsStockMovements(t *testing.T) {
	svc := setupTestService(t)

	prod, err := svc.CreateProduct(services.CreateProductInput{
		SKU:       "TEST-MOUSEPAD-01",
		Name:      "แผ่นรองเมาส์เพื่อสุขภาพ",
		Category:  "Office Supplies",
		Unit:      "อัน",
		UnitPrice: 150,
		Stock:     25,
		MinStock:  5,
		Aliases:   "แผ่นรองเมาส์, รองเม้า",
	})
	if err != nil {
		t.Fatalf("CreateProduct failed: %v", err)
	}

	// Duplicate SKU must be rejected
	_, err = svc.CreateProduct(services.CreateProductInput{
		SKU:       "TEST-MOUSEPAD-01",
		Name:      "สินค้าซ้ำ",
		UnitPrice: 100,
	})
	if err == nil {
		t.Fatalf("expected error when creating product with duplicate SKU")
	}

	// Restock twice in same second -> ReferenceIDs must be unique
	_, err = svc.AdjustProductStock(prod.ID, services.RestockInput{Quantity: 10, Reason: "Lot A"})
	if err != nil {
		t.Fatalf("AdjustProductStock 1 failed: %v", err)
	}
	_, err = svc.AdjustProductStock(prod.ID, services.RestockInput{Quantity: 5, Reason: "Lot B"})
	if err != nil {
		t.Fatalf("AdjustProductStock 2 failed: %v", err)
	}

	stats, err := svc.GetDashboardStats()
	if err != nil {
		t.Fatalf("GetDashboardStats failed: %v", err)
	}
	if len(stats.RecentMovements) < 3 {
		t.Fatalf("expected at least 3 stock movements, got %d", len(stats.RecentMovements))
	}
	if stats.RecentMovements[0].ReferenceID == stats.RecentMovements[1].ReferenceID {
		t.Errorf("expected unique ReferenceIDs for consecutive restocks, got identical %s", stats.RecentMovements[0].ReferenceID)
	}
}

func TestParseChatOrder_ThaiNumeralsWordsAndTypos(t *testing.T) {
	svc := setupTestService(t)

	// Add a brand-new product NOT in any hardcoded dictionary to prove scalable phonetic & sliding-window matching
	_, err := svc.CreateProduct(services.CreateProductInput{
		SKU:       "NEW-KBD-BT01",
		Name:      "คีย์บอร์ดไร้สายบลูทูธ",
		Category:  "IT Accessories",
		Unit:      "อัน",
		UnitPrice: 590,
		Stock:     100,
		Aliases:   "คีย์บอร์ดไร้สาย",
	})
	if err != nil {
		t.Fatalf("CreateProduct failed: %v", err)
	}

	// Test compositional Thai numbers ("สองโหล" = 24, "สี่สิบห้า" = 45), Thai digits ("๓"),
	// and phonetic/spelling typos ("สายเเลน", "ปลั้กพ่วง", "แอลกอฮอล", and unseen product "คีบอดไร้สาย")
	raw := "สั่ง สายเเลน cat6 สองโหล กับ ปลั้กพ่วง ๓ อัน และ แอลกอฮอล ห้า แกลลอน กับ คีบอดไร้สาย สี่สิบห้า อัน"
	res, err := svc.ParseChatOrder(raw)
	if err != nil {
		t.Fatalf("ParseChatOrder failed: %v", err)
	}
	if len(res.Items) != 4 {
		t.Fatalf("expected 4 matched items from scalable phonetic/fuzzy engine, got %d (unmatched: %+v)", len(res.Items), res.UnmatchedItems)
	}

	qtyBySKU := make(map[string]int)
	for _, it := range res.Items {
		qtyBySKU[it.MatchedProduct.SKU] = it.RequestedQty
	}
	if qtyBySKU["NET-CAT6-10M"] != 24 {
		t.Errorf("expected NET-CAT6-10M qty=24 ('สองโหล'), got %d", qtyBySKU["NET-CAT6-10M"])
	}
	if qtyBySKU["PWR-SURGE-5M"] != 3 {
		t.Errorf("expected PWR-SURGE-5M qty=3 ('๓'), got %d", qtyBySKU["PWR-SURGE-5M"])
	}
	if qtyBySKU["CLEAN-ALC-5L"] != 5 {
		t.Errorf("expected CLEAN-ALC-5L qty=5 ('ห้า'), got %d", qtyBySKU["CLEAN-ALC-5L"])
	}
	if qtyBySKU["NEW-KBD-BT01"] != 45 {
		t.Errorf("expected dynamically created NEW-KBD-BT01 ('คีบอดไร้สาย สี่สิบห้า อัน') qty=45, got %d", qtyBySKU["NEW-KBD-BT01"])
	}
}

func TestCancelCustomerLatestOrderOrChat_FromLine(t *testing.T) {
	svc := setupTestService(t)

	// 1. Customer sends an order on LINE -> Admin confirms it -> Customer taps "ขอยกเลิกคำสั่งซื้อ" on LINE
	msg, err := svc.ReceiveWebhookMessageWithUser("Kan", "Utestlineuser01", "LINE OA", "สั่งสายแลน cat6 สอง เส้น")
	if err != nil {
		t.Fatalf("ReceiveWebhookMessageWithUser failed: %v", err)
	}

	products, _ := svc.GetProducts("NET-CAT6-10M", "")
	initialStock := products[0].Stock

	ord, _, err := svc.ConfirmOrder(services.ConfirmOrderRequest{
		IdempotencyKey: "line-cancel-test-01",
		InboxMessageID: msg.ID,
		CustomerName:   "Kan",
		Items: []services.ConfirmOrderItemInput{
			{ProductID: products[0].ID, Quantity: 2},
		},
	})
	if err != nil {
		t.Fatalf("ConfirmOrder failed: %v", err)
	}

	reply, err := svc.CancelCustomerLatestOrderOrChat("Kan", "Utestlineuser01")
	if err != nil {
		t.Fatalf("CancelCustomerLatestOrderOrChat failed: %v", err)
	}
	if reply == "" {
		t.Errorf("expected non-empty reply message")
	}

	// Verify order is CANCELLED and stock is restored to initialStock
	updatedOrd, _ := svc.GetOrderByID(ord.ID)
	if updatedOrd.Status != "CANCELLED" {
		t.Errorf("expected order status CANCELLED after customer LINE cancel, got %s", updatedOrd.Status)
	}
	afterProds, _ := svc.GetProducts("NET-CAT6-10M", "")
	if afterProds[0].Stock != initialStock {
		t.Errorf("expected stock restored to %d, got %d", initialStock, afterProds[0].Stock)
	}
}

func TestLineStockResolutionAndSelfConfirmationFlow(t *testing.T) {
	svc := setupTestService(t)

	// 1. Customer orders Double A (which has Stock = 0, Substitute = Idea Work) + Cat6 10M (Stock = 45)
	msg, err := svc.ReceiveWebhookMessageWithUser("Kan", "Utestflow99", "LINE OA", "สั่งกระดาษ A4 Double A 2 กล่อง กับ สายแลน cat6 10 เมตร 3 เส้น")
	if err != nil {
		t.Fatalf("ReceiveWebhookMessageWithUser failed: %v", err)
	}

	// 2. Customer taps "🔄 ใช้สินค้ารุ่นทดแทน" (SWAP_SUBSTITUTE) on LINE
	updatedDraft, fallback, err := svc.ResolveCustomerPendingStockFromLine("Kan", "Utestflow99", "SWAP_SUBSTITUTE")
	if err != nil || updatedDraft == nil {
		t.Fatalf("ResolveCustomerPendingStockFromLine failed: err=%v, fallback=%s", err, fallback)
	}
	if updatedDraft.HasStockWarnings {
		t.Errorf("expected HasStockWarnings=false after swapping out-of-stock item with substitute")
	}

	// 3. Customer taps "✅ ยืนยันตามนี้" on LINE -> automatically confirms order and deducts stock
	confirmReply, isConfirmed, err := svc.ConfirmCustomerPendingChatFromLine("Kan", "Utestflow99")
	if err != nil || !isConfirmed {
		t.Fatalf("ConfirmCustomerPendingChatFromLine failed: isConfirmed=%v, err=%v, reply=%s", isConfirmed, err, confirmReply)
	}

	// 4. Customer uploads slip / notifies payment on LINE -> PaymentStatus becomes SLIP_UPLOADED
	slipReply, err := svc.MarkCustomerOrderSlipUploaded("Kan", "Utestflow99", "แนบรูปสลิปโอนเงินผ่าน LINE")
	if err != nil || slipReply == "" {
		t.Fatalf("MarkCustomerOrderSlipUploaded failed: %v", err)
	}

	orders, _ := svc.GetOrders()
	if len(orders) == 0 || orders[0].PaymentStatus != "SLIP_UPLOADED" {
		t.Fatalf("expected newest order PaymentStatus=SLIP_UPLOADED, got %+v", orders[0])
	}

	// 5. Admin clicks "ยืนยันรับเงิน" -> PaymentStatus becomes PAID
	paidOrd, err := svc.UpdateOrderPayment(orders[0].ID, "PAID", "", "")
	if err != nil || paidOrd.PaymentStatus != "PAID" || paidOrd.PaidAt == nil {
		t.Fatalf("expected PaymentStatus=PAID and PaidAt!=nil, got %+v, err=%v", paidOrd, err)
	}

	// 6. Customer checks order status on LINE ("🔍 เช็คสถานะบิล")
	statusSummary, err := svc.GetCustomerOrderStatusSummary("Kan", "Utestflow99")
	if err != nil || statusSummary == "" {
		t.Fatalf("GetCustomerOrderStatusSummary failed: %v (msg=%d)", err, msg.ID)
	}
}
