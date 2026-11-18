package handlers_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/thanawat-c/order-pulse/backend/internal/config"
	"github.com/thanawat-c/order-pulse/backend/internal/handlers"
	"github.com/thanawat-c/order-pulse/backend/internal/routes"
	"github.com/thanawat-c/order-pulse/backend/internal/services"
)

func setupTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	tmpFile := fmt.Sprintf("test_http_%s.db", t.Name())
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

	aiExtractor := services.NewAIExtractorService()
	orderService := services.NewOrderService(db, aiExtractor)
	apiHandler := handlers.NewAPIHandler(orderService)

	return routes.SetupRouter(apiHandler)
}

func loginAndGetToken(t *testing.T, router *gin.Engine) string {
	t.Helper()
	loginPayload := map[string]string{
		"email":    "admin@orderpulse.co.th",
		"password": "OrderPulse@2026",
	}
	bodyBytes, _ := json.Marshal(loginPayload)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from /api/v1/auth/login, got %d: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil || resp.Token == "" {
		t.Fatalf("failed to extract JWT token from login response: %v", err)
	}
	return resp.Token
}

func TestHealthAndStatsEndpoints(t *testing.T) {
	router := setupTestRouter(t)

	// 1. GET /health (Public) + Verify Security Headers
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on /health, got %d", w.Code)
	}
	if w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("expected X-Content-Type-Options=nosniff security header")
	}

	var healthResp map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &healthResp)
	if healthResp["database"] != "connected" {
		t.Errorf("expected database=connected, got %v", healthResp["database"])
	}

	// 2. GET /api/v1/stats without token -> 401 Unauthorized
	wUnauth := httptest.NewRecorder()
	reqUnauth, _ := http.NewRequest("GET", "/api/v1/stats", nil)
	router.ServeHTTP(wUnauth, reqUnauth)
	if wUnauth.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized on /api/v1/stats without token, got %d", wUnauth.Code)
	}

	// 3. POST /api/v1/auth/login with wrong password -> 401 Unauthorized
	wBadLogin := httptest.NewRecorder()
	reqBadLogin, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewReader([]byte(`{"email":"admin@orderpulse.co.th","password":"wrong"}`)))
	reqBadLogin.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(wBadLogin, reqBadLogin)
	if wBadLogin.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized on wrong password, got %d", wBadLogin.Code)
	}

	// 4. GET /api/v1/stats with valid JWT token -> 200 OK
	token := loginAndGetToken(t, router)
	w2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("GET", "/api/v1/stats", nil)
	req2.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(w2, req2)

	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on /api/v1/stats, got %d", w2.Code)
	}
}

func TestParseConfirmAndCancelHTTPFlow(t *testing.T) {
	router := setupTestRouter(t)
	token := loginAndGetToken(t, router)

	// 1. POST /api/v1/orders/parse
	parseBody := map[string]string{
		"raw_chat_text": "คุณสมชาย บจก. ไทยซัพพลาย โทร 081-234-5678 สั่ง สายแลน cat6 10 เมตร 3 เส้น ขอใบกำกับภาษี เลขผู้เสียภาษี 0105561234567",
	}
	rawBytes, _ := json.Marshal(parseBody)
	wParse := httptest.NewRecorder()
	reqParse, _ := http.NewRequest("POST", "/api/v1/orders/parse", bytes.NewReader(rawBytes))
	reqParse.Header.Set("Content-Type", "application/json")
	reqParse.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(wParse, reqParse)

	if wParse.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from /orders/parse, got %d: %s", wParse.Code, wParse.Body.String())
	}

	var parsed services.ParseOrderResult
	if err := json.Unmarshal(wParse.Body.Bytes(), &parsed); err != nil {
		t.Fatalf("failed to decode parse response: %v", err)
	}
	if len(parsed.Items) == 0 {
		t.Fatalf("expected at least 1 matched item from parse endpoint")
	}

	firstProdID := parsed.Items[0].MatchedProduct.ID

	// 2. POST /api/v1/orders/confirm (First request -> 201 Created)
	confirmPayload := services.ConfirmOrderRequest{
		CustomerName:    parsed.CustomerName,
		CustomerCompany: parsed.CustomerCompany,
		CustomerPhone:   parsed.CustomerPhone,
		TaxID:           parsed.TaxID,
		NeedsTaxInvoice: parsed.NeedsTaxInvoice,
		Items: []services.ConfirmOrderItemInput{
			{
				ProductID: firstProdID,
				Quantity:  3,
			},
		},
	}
	confirmBytes, _ := json.Marshal(confirmPayload)

	wConfirm1 := httptest.NewRecorder()
	reqConfirm1, _ := http.NewRequest("POST", "/api/v1/orders/confirm", bytes.NewReader(confirmBytes))
	reqConfirm1.Header.Set("Content-Type", "application/json")
	reqConfirm1.Header.Set("Authorization", "Bearer "+token)
	reqConfirm1.Header.Set("Idempotency-Key", "http-test-idem-001")
	router.ServeHTTP(wConfirm1, reqConfirm1)

	if wConfirm1.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created on first confirm, got %d: %s", wConfirm1.Code, wConfirm1.Body.String())
	}

	// 3. POST /api/v1/orders/confirm with same Idempotency-Key -> 200 OK (idempotent_hit: true)
	wConfirm2 := httptest.NewRecorder()
	reqConfirm2, _ := http.NewRequest("POST", "/api/v1/orders/confirm", bytes.NewReader(confirmBytes))
	reqConfirm2.Header.Set("Content-Type", "application/json")
	reqConfirm2.Header.Set("Authorization", "Bearer "+token)
	reqConfirm2.Header.Set("Idempotency-Key", "http-test-idem-001")
	router.ServeHTTP(wConfirm2, reqConfirm2)

	if wConfirm2.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on idempotent replay, got %d", wConfirm2.Code)
	}

	var confirmResp struct {
		Order struct {
			ID     uint   `json:"id"`
			Status string `json:"status"`
		} `json:"order"`
		IdempotentHit bool `json:"idempotent_hit"`
	}
	_ = json.Unmarshal(wConfirm2.Body.Bytes(), &confirmResp)
	if !confirmResp.IdempotentHit {
		t.Errorf("expected idempotent_hit=true on replay")
	}

	// 4. POST /api/v1/orders/:id/cancel -> 200 OK
	cancelURL := fmt.Sprintf("/api/v1/orders/%d/cancel", confirmResp.Order.ID)
	wCancel1 := httptest.NewRecorder()
	reqCancel1, _ := http.NewRequest("POST", cancelURL, bytes.NewReader([]byte(`{"reason":"Test HTTP cancel"}`)))
	reqCancel1.Header.Set("Content-Type", "application/json")
	reqCancel1.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(wCancel1, reqCancel1)

	if wCancel1.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on cancel, got %d: %s", wCancel1.Code, wCancel1.Body.String())
	}

	// 5. Second cancel -> 409 Conflict
	wCancel2 := httptest.NewRecorder()
	reqCancel2, _ := http.NewRequest("POST", cancelURL, bytes.NewReader([]byte(`{}`)))
	reqCancel2.Header.Set("Content-Type", "application/json")
	reqCancel2.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(wCancel2, reqCancel2)

	if wCancel2.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict on duplicate cancel, got %d", wCancel2.Code)
	}
}

func TestLineWebhookAndInboxFlow(t *testing.T) {
	router := setupTestRouter(t)
	token := loginAndGetToken(t, router)

	// 0. Simulate LINE Developers Console "Verify" ping (destination + empty events: [])
	verifyPayload := `{"destination":"Udeadbeefdeadbeefdeadbeefdeadbeef","events":[]}`
	wVerify := httptest.NewRecorder()
	reqVerify, _ := http.NewRequest("POST", "/api/v1/webhooks/line", bytes.NewReader([]byte(verifyPayload)))
	reqVerify.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(wVerify, reqVerify)
	if wVerify.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on LINE webhook Verify ping, got %d: %s", wVerify.Code, wVerify.Body.String())
	}

	// 1. Simulate Official LINE Messaging API Webhook event (Public webhook endpoint)
	linePayload := `{
		"events": [
			{
				"type": "message",
				"message": {
					"type": "text",
					"text": "คุณวิชัย บริษัท ไทยเทค จำกัด โทร 081-111-2222 สั่ง สายแลน cat6 10 เมตร 2 เส้น"
				},
				"source": {
					"userId": "U1234567890abcdef"
				}
			}
		]
	}`
	wWebhook := httptest.NewRecorder()
	reqWebhook, _ := http.NewRequest("POST", "/api/v1/webhooks/line", bytes.NewReader([]byte(linePayload)))
	reqWebhook.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(wWebhook, reqWebhook)

	if wWebhook.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from LINE webhook, got %d: %s", wWebhook.Code, wWebhook.Body.String())
	}

	// 2. GET /api/v1/inbox -> Verify new message is in inbox queue with PENDING status
	wInbox := httptest.NewRecorder()
	reqInbox, _ := http.NewRequest("GET", "/api/v1/inbox", nil)
	reqInbox.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(wInbox, reqInbox)

	if wInbox.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from /api/v1/inbox, got %d", wInbox.Code)
	}

	var inboxResp struct {
		Messages []struct {
			ID         uint   `json:"id"`
			SenderName string `json:"sender_name"`
			Status     string `json:"status"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(wInbox.Body.Bytes(), &inboxResp); err != nil {
		t.Fatalf("failed to unmarshal inbox response: %v", err)
	}
	if len(inboxResp.Messages) < 4 {
		t.Fatalf("expected at least 4 inbox messages (3 seeded + 1 webhook), got %d", len(inboxResp.Messages))
	}
	if inboxResp.Messages[0].Status != "PENDING" {
		t.Errorf("expected newest inbox message status=PENDING, got %s", inboxResp.Messages[0].Status)
	}

	targetID := inboxResp.Messages[0].ID

	// 3. PUT /api/v1/inbox/:id -> Update raw chat text (follow-up or edit)
	wUpdate := httptest.NewRecorder()
	reqUpdate, _ := http.NewRequest("PUT", fmt.Sprintf("/api/v1/inbox/%d", targetID), bytes.NewReader([]byte(`{"raw_text":"คุณวิชัย สั่งสายแลน cat6 10 เมตร 5 เส้น"}`)))
	reqUpdate.Header.Set("Content-Type", "application/json")
	reqUpdate.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(wUpdate, reqUpdate)
	if wUpdate.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from PUT /api/v1/inbox/:id, got %d: %s", wUpdate.Code, wUpdate.Body.String())
	}

	// 4. POST /api/v1/inbox/:id/cancel -> Mark chat as CANCELLED (customer declined)
	wCancel := httptest.NewRecorder()
	reqCancel, _ := http.NewRequest("POST", fmt.Sprintf("/api/v1/inbox/%d/cancel", targetID), nil)
	reqCancel.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(wCancel, reqCancel)
	if wCancel.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from POST /api/v1/inbox/:id/cancel, got %d: %s", wCancel.Code, wCancel.Body.String())
	}

	// 5. POST /api/v1/inbox/:id/reopen -> Reopen CANCELLED chat back to PENDING
	wReopen := httptest.NewRecorder()
	reqReopen, _ := http.NewRequest("POST", fmt.Sprintf("/api/v1/inbox/%d/reopen", targetID), nil)
	reqReopen.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(wReopen, reqReopen)
	if wReopen.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from POST /api/v1/inbox/:id/reopen, got %d: %s", wReopen.Code, wReopen.Body.String())
	}
}

func TestRolePermissionsAndGranularAccessControl(t *testing.T) {
	router := setupTestRouter(t)

	// 1. Login as STAFF
	loginPayload := map[string]string{
		"email":    "staff@orderpulse.co.th",
		"password": "OrderPulse@2026",
	}
	bodyBytes, _ := json.Marshal(loginPayload)
	wLogin := httptest.NewRecorder()
	reqLogin, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewReader(bodyBytes))
	reqLogin.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(wLogin, reqLogin)
	if wLogin.Code != http.StatusOK {
		t.Fatalf("staff login failed: %d %s", wLogin.Code, wLogin.Body.String())
	}
	var staffAuth struct {
		Token       string `json:"token"`
		Permissions struct {
			CanCancelOrders bool `json:"can_cancel_orders"`
		} `json:"permissions"`
	}
	_ = json.Unmarshal(wLogin.Body.Bytes(), &staffAuth)
	if staffAuth.Permissions.CanCancelOrders {
		t.Fatalf("expected staff CanCancelOrders=false by default")
	}

	// 2. Staff tries to cancel order 1 -> MUST be blocked (HTTP 403 Forbidden)
	wCancel := httptest.NewRecorder()
	reqCancel, _ := http.NewRequest("POST", "/api/v1/orders/1/cancel", bytes.NewReader([]byte(`{"reason":"ลูกน้องกดยกเลิก"}`)))
	reqCancel.Header.Set("Content-Type", "application/json")
	reqCancel.Header.Set("Authorization", "Bearer "+staffAuth.Token)
	router.ServeHTTP(wCancel, reqCancel)
	if wCancel.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden when staff tries to cancel order, got %d: %s", wCancel.Code, wCancel.Body.String())
	}

	// 3. Login as SUPERADMIN
	superToken := loginAndGetToken(t, router)

	// 4. SuperAdmin updates permission: allows STAFF to cancel orders!
	wPerm := httptest.NewRecorder()
	permPayload := `{"can_cancel_orders":true,"can_manage_inventory":false,"can_confirm_payment":false,"can_export_data":true}`
	reqPerm, _ := http.NewRequest("PUT", "/api/v1/permissions/STAFF", bytes.NewReader([]byte(permPayload)))
	reqPerm.Header.Set("Content-Type", "application/json")
	reqPerm.Header.Set("Authorization", "Bearer "+superToken)
	router.ServeHTTP(wPerm, reqPerm)
	if wPerm.Code != http.StatusOK {
		t.Fatalf("Superadmin update permission failed: %d %s", wPerm.Code, wPerm.Body.String())
	}

	// 5. Staff tries to cancel order 1 again -> NOW ALLOWED!
	wCancelAllowed := httptest.NewRecorder()
	reqCancelAllowed, _ := http.NewRequest("POST", "/api/v1/orders/1/cancel", bytes.NewReader([]byte(`{"reason":"ลูกค้าร้องขอยกเลิก"}`)))
	reqCancelAllowed.Header.Set("Content-Type", "application/json")
	reqCancelAllowed.Header.Set("Authorization", "Bearer "+staffAuth.Token)
	router.ServeHTTP(wCancelAllowed, reqCancelAllowed)
	if wCancelAllowed.Code != http.StatusOK {
		t.Fatalf("expected 200 OK after SuperAdmin granted permission, got %d: %s", wCancelAllowed.Code, wCancelAllowed.Body.String())
	}

	// 6. Test Goods Receipt Restock with rich audit details
	wRestock := httptest.NewRecorder()
	restockPayload := `{
		"quantity": 25,
		"cost_price": 140.50,
		"supplier": "บจก. อินเตอร์ลิ้งค์ คอมมิวนิเคชั่น",
		"po_number": "PO-2026-TEST01",
		"batch_no": "BATCH-01",
		"inspector": "คุณสมศักดิ์",
		"reason": "รับของเข้าคลังตามใบสั่งซื้อ"
	}`
	reqRestock, _ := http.NewRequest("PATCH", "/api/v1/products/1/stock", bytes.NewReader([]byte(restockPayload)))
	reqRestock.Header.Set("Content-Type", "application/json")
	reqRestock.Header.Set("Authorization", "Bearer "+superToken)
	router.ServeHTTP(wRestock, reqRestock)
	if wRestock.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from restock, got %d: %s", wRestock.Code, wRestock.Body.String())
	}

	// 7. Test Superadmin creating an internal team member (User Creation)
	wCreateUser := httptest.NewRecorder()
	createPayload := `{
		"full_name": "คุณสมปอง ฝ่ายสต็อก",
		"email": "sompong@orderpulse.co.th",
		"password": "Password@1234",
		"role": "STAFF"
	}`
	reqCreateUser, _ := http.NewRequest("POST", "/api/v1/users", bytes.NewReader([]byte(createPayload)))
	reqCreateUser.Header.Set("Content-Type", "application/json")
	reqCreateUser.Header.Set("Authorization", "Bearer "+superToken)
	router.ServeHTTP(wCreateUser, reqCreateUser)
	if wCreateUser.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created from user creation, got %d: %s", wCreateUser.Code, wCreateUser.Body.String())
	}
	var userResp struct {
		User struct {
			Email string `json:"email"`
			Role  string `json:"role"`
		} `json:"user"`
	}
	_ = json.Unmarshal(wCreateUser.Body.Bytes(), &userResp)
	if userResp.User.Email != "sompong@orderpulse.co.th" || userResp.User.Role != "STAFF" {
		t.Fatalf("unexpected create user response: %+v", userResp)
	}

	// Duplicate email creation must fail with 400
	wDup := httptest.NewRecorder()
	reqDup, _ := http.NewRequest("POST", "/api/v1/users", bytes.NewReader([]byte(createPayload)))
	reqDup.Header.Set("Content-Type", "application/json")
	reqDup.Header.Set("Authorization", "Bearer "+superToken)
	router.ServeHTTP(wDup, reqDup)
	if wDup.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request on duplicate create user, got %d", wDup.Code)
	}
}
