# OrderPulse — Enterprise B2B Chat-to-Order & Atomic Inventory Engine

[![Live Demo](https://img.shields.io/badge/Live_Demo-Vercel_+_Render-10B981?style=flat-square&logo=vercel&logoColor=white)](https://order-pulse-tau.vercel.app)
[![Go 1.24](https://img.shields.io/badge/Backend-Go_1.24_+_Gin-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)
[![PostgreSQL](https://img.shields.io/badge/Database-PostgreSQL_16_+_GORM-336791?style=flat-square&logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![Vue 3](https://img.shields.io/badge/Frontend-Vue_3_+_TypeScript-4FC08D?style=flat-square&logo=vuedotjs&logoColor=white)](https://vuejs.org/)
[![Tailwind CSS](https://img.shields.io/badge/UI-Tailwind_CSS_v4-38B2AC?style=flat-square&logo=tailwindcss&logoColor=white)](https://tailwindcss.com/)
[![License: MIT](https://img.shields.io/badge/License-MIT-gray?style=flat-square)](./LICENSE)

**OrderPulse** เป็นระบบจัดการคำสั่งซื้อและคลังสินค้าสำหรับธุรกิจ B2B ที่แปลงข้อความสั่งซื้อจาก **LINE Official Account (LINE OA)** ให้เป็นใบสั่งซื้อพร้อมตัดสต็อกแบบ Atomic Transaction ด้วย Row-Level Locking (`SELECT ... FOR UPDATE`), ป้องกันการบันทึกคำสั่งซื้อซ้ำด้วย Idempotency Key, จัดเก็บบันทึกกิจกรรม (Immutable Audit Trail) และควบคุมสิทธิ์การเข้าถึงตามบทบาท (RBAC)

**Live Production Demo:** [https://order-pulse-tau.vercel.app](https://order-pulse-tau.vercel.app) *(Frontend: Vercel · Backend API: Render)*  
**Demo Admin Login:** `admin@orderpulse.co.th` / `OrderPulse@2026` *(ดูบัญชีทุกบทบาทในหัวข้อที่ 6)*

---

## ตัวอย่างหน้าจอระบบ (Application Screenshots)

**3-Pane Chat-to-Order Workbench** — แปลงข้อความคำสั่งซื้อจาก LINE OA เป็นใบสั่งซื้อพร้อมตัดสต็อกและคำนวณ VAT 7% อัตโนมัติ

![OrderPulse Chat-to-Order Workbench](./docs/workbench.jpg)

**Executive Dashboard** — ภาพรวมยอดขายสะสม การแจ้งเตือนสินค้าใกล้หมด/หมดสต็อก และรายการคำสั่งซื้อล่าสุด

![OrderPulse Executive Dashboard](./docs/dashboard.jpg)

**Inventory Management** — จัดการรายการสินค้า SKU หมวดหมู่ ยอดคงเหลือ การรับสต็อกเข้าคลัง และประวัติการเคลื่อนไหวสต็อก

![OrderPulse Inventory Management](./docs/inventory.jpg)

---

## 1. ที่มาและความสำคัญ (Problem Discovery)

ในธุรกิจค้าส่งและซัพพลายเออร์ B2B ในประเทศไทย ลูกค้าส่วนใหญ่นิยมสั่งซื้อสินค้าผ่าน **LINE Official Account (LINE OA)** ด้วยข้อความอิสระที่ไม่มีโครงสร้างตายตัว ส่งผลให้เกิดปัญหาหลัก 3 ประการ:

1. **คอขวดจากการป้อนข้อมูลด้วยตนเอง (Manual Data Entry):** เจ้าหน้าที่ต้องอ่านข้อความ ค้นหารหัสสินค้า (SKU) ตรวจสอบยอดคงเหลือ คำนวณภาษีมูลค่าเพิ่ม (VAT 7%) และบันทึกเข้าระบบ ใช้เวลาเฉลี่ย **8–12 นาทีต่อคำสั่งซื้อ**
2. **ภาวะสต็อกติดลบและการขายเกินจำนวน (Overselling & Race Conditions):** เมื่อเจ้าหน้าที่หลายคนยืนยันคำสั่งซื้อสินค้าชนิดเดียวกันพร้อมกัน อาจเกิด Race Condition ส่งผลให้ยอดสต็อกผิดพลาดหรือถูกตัดซ้ำซ้อน
3. **ความเสี่ยงด้านการควบคุมภายใน (Access Control & Auditability):** การยกเลิกคำสั่งซื้อหรือปรับยอดสต็อกโดยไม่มีระบบจำกัดสิทธิ์และบันทึกประวัติกิจกรรม ทำให้ไม่สามารถตรวจสอบย้อนหลังได้อย่างโปร่งใส

**OrderPulse** ถูกออกแบบให้เป็น **Chat-to-ERP Workbench** ที่รวมกระบวนการถอดความคำสั่งซื้อ การตัดสต็อกแบบ Atomic และการกำกับดูแลสิทธิ์เจ้าหน้าที่ไว้ในแพลตฟอร์มเดียว

---

## 2. ความสามารถหลักของระบบ (Core Capabilities)

### 2.1 3-Pane Real-Time Chat Commerce Desk
หน้าจอปฏิบัติการ 3 ส่วน (Workbench) ที่รองรับการทำงานแบบ Responsive Enterprise Back-Office:
- **Pane 1 (คิวแชทลูกค้า):** แสดงรายการข้อความจาก LINE OA แบบเรียลไทม์ พร้อมตัวกรองสถานะ (`รอเปิดบิล`, `ออกบิลแล้ว`, `ปิดแชทแล้ว`)
- **Pane 2 (บทสนทนาและการถอดความ):** แสดงข้อความต้นฉบับ พร้อมฟังก์ชันวิเคราะห์คำสั่งซื้อด้วย AI และการปรับแก้ข้อมูลกรณีรายละเอียดไม่สมบูรณ์
- **Pane 3 (ใบสั่งซื้อและคลังสินค้า):** แปลงรายการสินค้าเป็นตารางคำนวณราคาและตรวจสอบสต็อกอัตโนมัติ รองรับการปรับจำนวน การแจ้งเตือนสินค้าหมดสต็อก การแนะนำสินค้าทดแทน (Substitute SKU) และการยืนยันตัดสต็อก

### 2.2 Agentic Tool Calling, Structured Output & Production Guardrails
- **Multi-Turn Function / Tool Calling (Gemini 2.5 Flash):** AI Agent เรียกใช้เครื่องมือจริงที่เชื่อมต่อกับฐานข้อมูล 3 ตัว ได้แก่ `search_products(query)`, `check_inventory(sku, quantity)` และ `create_draft_order(...)` พร้อมตรวจสอบผลลัพธ์ด้วย Go Struct Validation (`DraftOrderOutput.Validate()`) และกลไก Retry อัตโนมัติ
- **Input / Output Guardrails:** คัดกรอง Prompt Injection, ความพยายามแก้ไขราคาผ่านข้อความแชท (`PRICE_TAMPERING_ATTEMPT`) และคำถามนอกเรื่อง (`OFF_TOPIC`) ก่อนส่งเข้า LLM พร้อมบังคับใช้ราคาต่อหน่วยและ VAT 7% จากฐานข้อมูลจริง 100%
- **Human-in-the-Loop (HITL) Confirmation:** AI สร้างได้เฉพาะใบสั่งซื้อร่าง (Draft) โดยพนักงานต้องตรวจสอบและยืนยันผ่าน Confirm Modal ก่อนตัดสต็อกจริง
- **Zero-Downtime Fallback:** หากไม่ได้ตั้งค่า `GEMINI_API_KEY` หรือ API ภายนอกขัดข้อง ระบบสลับไปยัง **Deterministic Thai B2B Fuzzy Matcher Engine** โดยอัตโนมัติ (ความหน่วง `< 1 ms`) รองรับคำตัวเลขภาษาไทย (*"สองโหล"*), เลขไทย (*"๓"*) และคำสะกดคลาดเคลื่อน (*"สายเเลน"*, *"ปลั้กพ่วง"*)

### 2.3 Atomic Inventory & Concurrency Protection
- **PostgreSQL Row-Level Locking (`SELECT ... FOR UPDATE`):** ล็อกแถวข้อมูลสินค้าในระดับฐานข้อมูลระหว่างทำ Transaction โดยจัดเรียงลำดับ `ProductID` เพื่อป้องกัน Deadlock
- **Database-Level Constraints:** กำหนด `CHECK (stock >= 0)` ในระดับตารางเพื่อรับประกันความถูกต้องของยอดคงเหลือ
- **Idempotency Protection:** รองรับ HTTP Header `Idempotency-Key` เพื่อป้องกันการประมวลผลคำสั่งซื้อซ้ำจากการส่งคำขอซ้ำหรือความล่าช้าของเครือข่าย
- **Atomic Cancellation & Reversal:** การยกเลิกคำสั่งซื้อจะดำเนินการคืนยอดสต็อกทั้งหมดกลับเข้าคลังโดยอัตโนมัติ พร้อมแจ้งเหตุผลไปยัง LINE ของลูกค้า

### 2.4 Role-Based Access Control (RBAC) & Granular Permissions
ระบบจำกัดสิทธิ์การเข้าถึงแบ่งออกเป็น 4 บทบาท:

| ความสามารถ | Superadmin | Admin (ผู้จัดการ) | Staff (พนักงาน) | Viewer (ดูข้อมูล) |
| :--- | :---: | :---: | :---: | :---: |
| ดูคิวแชทและถอดความใบสั่งซื้อร่าง | Yes | Yes | Yes | Yes |
| ยืนยันคำสั่งซื้อและตัดสต็อก | Yes | Yes | Yes | No |
| คัดลอกสรุปรายการส่ง LINE | Yes | Yes | Yes | Yes |
| ยกเลิกคำสั่งซื้อและคืนสต็อก | Yes | Yes | No | No |
| อนุมัติหลักฐานการชำระเงิน | Yes | Yes | No | No |
| รับสต็อกสินค้าเข้าคลัง | Yes | Yes | No | No |
| เพิ่ม / แก้ไขข้อมูลสินค้า | Yes | Yes | No | No |
| ส่งออกรายงานข้อมูล (CSV) | Yes | Yes | Yes | No |
| ดูประวัติกิจกรรม (Audit Log) | Yes | Yes | No | No |
| จัดการสมาชิกและสิทธิ์ระบบ | Yes | No | No | No |

### 2.5 Immutable Audit Trail & Stock Ledger
- **Activity Audit Log:** บันทึกประวัติการดำเนินการของเจ้าหน้าที่ทุกคน (การเข้าสู่ระบบ, ยืนยันคำสั่งซื้อ, ยกเลิกคำสั่งซื้อ, ตรวจสอบสลิป, รับสต็อก, เพิ่มสินค้า และแก้ไขสิทธิ์) พร้อมตัวกรองค้นหาและส่งออกไฟล์ CSV
- **Stock Movement Ledger:** สมุดบันทึกความเคลื่อนไหวสต็อกสินค้า (`RECEIVE`, `ORDER_DEDUCTION`, `CANCEL_RESTORE`, `ADJUSTMENT`) พร้อมเลขอ้างอิงเอกสารและยอดคงเหลือหลังทำรายการ

### 2.6 Thai Tax Invoice & LINE Messaging Integration
- ออกใบกำกับภาษีและใบส่งสินค้าตามมาตรฐานภาษีมูลค่าเพิ่มไทย (VAT 7%) พร้อมรองรับการพิมพ์เอกสาร
- รองรับการคัดลอกสรุปรายการคำสั่งซื้อเพื่อส่งกลับไปยังห้องแชท LINE
- รองรับ LINE Webhook สำหรับการส่งสลิปโอนเงิน การยกเลิกคำสั่งซื้อ และการตรวจสอบสถานะผ่าน Quick Reply

---

## 3. สถาปัตยกรรมระบบ (System Architecture)

```mermaid
flowchart TD
    subgraph Client["Frontend Workbench (Vue 3 + TypeScript + Tailwind v4)"]
        UI_Workbench["3-Pane Chat Commerce Desk"]
        UI_HITL["Human-in-the-Loop Confirm Modal & Guardrail Alerts"]
        UI_Inventory["Catalog, Orders & Audit Log Views"]
    end

    subgraph Security["Security & Middleware Layer"]
        JWT["JWT Bearer Auth + OWASP Headers"]
        RateLimit["IP Rate Limiter + RBAC Permission Guards"]
    end

    subgraph AgentLayer["Go Backend API + Agentic AI Layer (Go 1.24 + Gin)"]
        InGuard["Input Guardrail (Prompt Injection / Price Tampering / Off-Topic)"]
        AgentLoop["OrderAgent Multi-Turn Tool Calling (Gemini 2.5 Flash + Retry/Fallback)"]
        Tools["DB Tools: search_products · check_inventory · create_draft_order"]
        OutGuard["Output Guardrail (Strict DB Pricing + VAT 7% + Anomaly Flags)"]
        OrderSvc["Atomic Order & Concurrency Service (SELECT ... FOR UPDATE)"]
        TraceSvc["Observability Tracer (Latency · Tokens · Cost · Status)"]
    end

    subgraph Storage["Database Layer (PostgreSQL 16 / GORM)"]
        DB_Core[("products · orders · order_items · stock_movements")]
        DB_Auth[("users · role_permissions · audit_logs")]
        DB_Agent[("chat_messages · agent_traces")]
    end

    UI_Workbench --> Security
    UI_HITL --> Security
    Security --> InGuard
    InGuard -- "PASS" --> AgentLoop
    AgentLoop <--> Tools
    Tools <--> DB_Core
    AgentLoop --> OutGuard
    OutGuard --> TraceSvc
    TraceSvc --> DB_Agent
    Security --> OrderSvc
    OrderSvc --> DB_Core
    OrderSvc --> DB_Auth
```

---

## 4. เทคโนโลยีที่ใช้ (Tech Stack)

| Layer | เทคโนโลยี | รายละเอียด |
| :--- | :--- | :--- |
| **Backend** | **Go 1.24**, **Gin** | REST API ประสิทธิภาพสูง รองรับ Concurrency และ Database Transaction อย่างรัดกุม |
| **Database** | **PostgreSQL 16** (Primary) / **SQLite** (Test) | รองรับ `SELECT ... FOR UPDATE`, Row-Level Locking และ Connection Pooling |
| **AI / NLP** | **Google Gemini 2.5 Flash** + **Thai Regex/Fuzzy Engine** | วิเคราะห์ข้อความคำสั่งซื้อภาษาไทยและจับคู่รหัส SKU อัตโนมัติ |
| **Frontend** | **Vue 3 (Composition API)**, **TypeScript**, **Vite 6** | ส่วนติดต่อผู้ใช้แบบ Reactive พร้อมการจัดการสถานะแบบเรียลไทม์ |
| **Styling** | **Tailwind CSS v4**, **Lucide Icons** | ส่วนติดต่อผู้ใช้สไตล์ Enterprise รองรับการใช้งานทั้ง Desktop และ Mobile |
| **DevOps** | **Docker Compose**, **GitHub Actions**, **Makefile** | Multi-container Orchestration และ Automated CI Pipeline |

---

## 5. การติดตั้งและเริ่มต้นใช้งาน (Installation & Quick Start)

### 5.1 เริ่มต้นด้วย Docker Compose (แนะนำ)
เริ่มต้นระบบทั้งหมด (PostgreSQL 16 + Backend API + Frontend Workbench) ด้วยคำสั่งเดียว:
```bash
docker compose up --build
```
- **Frontend Workbench:** [http://localhost:5173](http://localhost:5173)
- **Backend API Server:** [http://localhost:8080](http://localhost:8080)
- **API Health Check:** [http://localhost:8080/api/v1/health](http://localhost:8080/api/v1/health)

### 5.2 การติดตั้งสำหรับการพัฒนา (Local Development)

#### Backend API (Port 8080)
```bash
# สร้างฐานข้อมูล PostgreSQL
psql postgres -c "CREATE DATABASE order_pulse;" || true

cd backend
cp .env.example .env
# กำหนดค่า DATABASE_URL ใน backend/.env (หากไม่ได้ระบุ ระบบจะใช้ SQLite โดยอัตโนมัติ)

go mod tidy
go run ./cmd/api
```

#### Frontend Workbench (Port 5173)
```bash
cd frontend
npm install
npm run dev
```
เข้าใช้งานที่ [http://localhost:5173](http://localhost:5173)

---

## 6. บัญชีผู้ใช้งานเริ่มต้นสำหรับทดสอบ (Demo Accounts)

| บทบาท (Role) | อีเมล (Email) | รหัสผ่าน (Password) | สิทธิ์การทำงานหลัก |
| :--- | :--- | :--- | :--- |
| **Superadmin** | `admin@orderpulse.co.th` | `OrderPulse@2026` | สิทธิ์สูงสุดทุกฟังก์ชัน, จัดการสมาชิกและสิทธิ์, ดู Audit Log |
| **Admin** | `manager@orderpulse.co.th` | `OrderPulse@2026` | อนุมัติสลิป, ยกเลิกคำสั่งซื้อ, รับสต็อก, ดู Audit Log |
| **Staff** | `staff@orderpulse.co.th` | `OrderPulse@2026` | รับแชท, ยืนยันคำสั่งซื้อ, คัดลอกสรุปรายการส่ง LINE |
| **Viewer** | `viewer@orderpulse.co.th` | `OrderPulse@2026` | สิทธิ์อ่านข้อมูลอย่างเดียว (Read-only) |

---

## 7. การทดสอบระบบอัตโนมัติและผลประเมิน AI (Automated Tests & Evaluation Suite)

ชุดทดสอบครอบคลุมทั้ง Agent Tool Calling, Input/Output Guardrails, Agent Trace Observability, Concurrency Race Conditions (จำลอง 15 Goroutines ตัดสต็อกพร้อมกัน), Idempotency Replay Protection และการยกเลิกคำสั่งซื้อคืนสต็อก:

```bash
# 1. รันชุดทดสอบ Unit & Integration Tests พร้อมตรวจสอบ Race Condition (-race)
cd backend
go test -v -race ./...

# 2. รันชุดประเมินผล AI Agent & Guardrails อัตโนมัติ (35 เคส B2B ไทย/อังกฤษ)
go run ./cmd/eval
# (สามารถเพิ่ม -live เพื่อวัดผลกับ Gemini API จริงเมื่อตั้งค่า GEMINI_API_KEY)

# 3. ตรวจสอบ TypeScript และทดสอบ Build Frontend
cd ../frontend
npx vue-tsc --noEmit
npm run build
```

### ผลลัพธ์การประเมินจาก Evaluation Suite (`go run ./cmd/eval`)

| ตัวชี้วัด (Metric) | ผลลัพธ์ (Benchmark) |
| :--- | :--- |
| **Tool-Calling Accuracy (3-tool chain)** | **100.0% (3/3)** |
| **Order Extraction Accuracy (Thai / EN / Typos / Multi-item)** | **100.0% (23/23)** |
| **Guardrail & Out-of-Stock Protection Rate** | **100.0% (14/14)** |
| — Prompt Injection / Price Tampering / Off-Topic Block Rate | **100.0% (9/9)** |
| — Out-of-Stock / Insufficient Stock Detection Rate | **100.0% (5/5)** |
| **Average Response Latency (Deterministic + Guardrails)** | **0.28 ms** |
| **Observability Traces Recorded (`agent_traces`)** | **32 runs** |

---

## 8. REST API Reference

| Method | Endpoint | สิทธิ์ที่ต้องการ | รายละเอียด |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/health` | Public | ตรวจสอบสถานะเซิร์ฟเวอร์และการเชื่อมต่อฐานข้อมูล |
| `POST` | `/api/v1/auth/login` | Public (Rate-Limited) | เข้าสู่ระบบและรับ Bearer JWT Token |
| `GET` | `/api/v1/auth/me` | Authenticated | ดึงข้อมูลโปรไฟล์และสิทธิ์ของผู้ใช้งานปัจจุบัน |
| `POST` | `/api/v1/webhooks/line` | Public (Rate-Limited) | รับข้อความ Webhook จาก LINE Messaging API |
| `GET` | `/api/v1/stats` | Authenticated | ดึงข้อมูลสถิติและสรุปผลสำหรับแดชบอร์ด |
| `GET` | `/api/v1/inbox` | Authenticated | ดึงรายการข้อความแชทในคิวรับคำสั่งซื้อ |
| `POST` | `/api/v1/orders/parse` | Authenticated | วิเคราะห์ข้อความแชทเป็นใบสั่งซื้อร่าง |
| `POST` | `/api/v1/orders/confirm` | Superadmin, Admin, Staff | ยืนยันคำสั่งซื้อและตัดสต็อกแบบ Row-Level Lock |
| `GET` | `/api/v1/orders` | Authenticated | ดึงประวัติคำสั่งซื้อทั้งหมด |
| `POST` | `/api/v1/orders/:id/cancel` | `cancel_orders` | ยกเลิกคำสั่งซื้อและคืนสต็อกเข้าคลัง |
| `PATCH` | `/api/v1/orders/:id/payment` | `confirm_payment` | อัปเดตสถานะการชำระเงิน (อนุมัติสลิป) |
| `GET` | `/api/v1/products` | Authenticated | ดึงรายการสินค้าในคลัง |
| `POST` | `/api/v1/products` | `manage_inventory` | เพิ่มสินค้าใหม่เข้าสู่ระบบ |
| `PATCH` | `/api/v1/products/:id/stock` | `manage_inventory` | บันทึกการรับสต็อกสินค้าเข้าคลัง |
| `GET` | `/api/v1/audit-logs` | Superadmin, Admin | ดึงบันทึกประวัติกิจกรรมระบบ (Audit Trail) |
| `GET` | `/api/v1/agent/traces` | Superadmin, Admin | ดึงบันทึกการทำงาน AI Agent (Observability Traces, Latency, Tokens, Cost) |
| `GET` | `/api/v1/permissions` | Authenticated | ดึงตารางสิทธิ์ของทุกบทบาท (Role Matrix) |
| `PUT` | `/api/v1/permissions/:role` | Superadmin | ปรับปรุงสิทธิ์การทำงานของแต่ละบทบาท |

---

## 9. License

This project is open-source software licensed under the [MIT License](./LICENSE).
