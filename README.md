# ⚡ OrderPulse AI — B2B Chat-to-ERP & Atomic Stock Reservation Engine

[![Go 1.24](https://img.shields.io/badge/Backend-Go_1.24_+_Gin-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![PostgreSQL](https://img.shields.io/badge/Database-PostgreSQL_16_+_GORM-336791?logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![Vue 3](https://img.shields.io/badge/Frontend-Vue_3_+_TypeScript-4FC08D?logo=vuedotjs&logoColor=white)](https://vuejs.org/)
[![Tailwind CSS](https://img.shields.io/badge/UI-Tailwind_CSS_v4-38B2AC?logo=tailwindcss&logoColor=white)](https://tailwindcss.com/)
[![License: MIT](https://img.shields.io/badge/License-MIT-emerald.svg)](./LICENSE)

> **เปลี่ยนข้อความแชทสั่งของที่วุ่นวายจาก LINE OA / Facebook ให้เป็นใบสั่งซื้อ B2B พร้อมตรวจสอบสต็อก แนะนำสินค้าทดแทนอัตโนมัติ และตัดสต็อกระดับ PostgreSQL Row-Level Locking (`SELECT ... FOR UPDATE`) ในคลิกเดียว**

---

## 🎯 1. Problem Discovery (ที่มาของปัญหาในธุรกิจจริง)

จากการสำรวจกระบวนการทำงานของ **ธุรกิจค้าส่งและซัพพลายเออร์ B2B ในไทย** (เช่น ซัพพลายเออร์อุปกรณ์สำนักงาน, อุปกรณ์ IT & POS, และวัสดุสิ้นเปลืองสำหรับองค์กร) พบคอขวดสำคัญในขั้นตอน **Order Intake (การรับออเดอร์)**:

1. **Unstructured Chat Chaos**: ลูกค้ากว่า 85% ไม่ได้สั่งของผ่านเว็บ E-commerce แต่พิมพ์สั่งเป็นข้อความยาวๆ ใน **LINE Official Account (LINE OA)** หรือ **Facebook Messenger** โดยใช้คำเรียกสินค้าแบบภาษาพูดหรือคำย่อ (เช่น *"สั่งสายแลน cat6 10 เมตร 5 เส้น ปลั๊กพ่วงกันไฟกระชาก 3 อัน สลิปใบเสร็จ 80mm 4 แพ็ค"*)
2. **Manual ERP Entry Bottleneck**: แอดมินต้องอ่านแชททีละบรรทัด เปิดตารางเช็ครหัส SKU เช็คสต็อกคงเหลือ คำนวณ VAT 7% และคีย์ใบกำกับภาษีลงระบบ ใช้เวลาเฉลี่ย **8–12 นาทีต่อออเดอร์**
3. **Overselling & Race Conditions**: เมื่อแอดมินหลายคนรับออเดอร์พร้อมกัน มักเกิดปัญหา **"รับออเดอร์เกินสต็อกที่มีจริง" (Overselling)** หรือกดยืนยันซ้ำจนตัดสต็อกเบิ้ล (Duplicate Stock Deduction)

---

## 💡 2. Why OrderPulse AI Works (โซลูชันและจุดเด่นเชิงวิศวกรรม)

**OrderPulse AI** ถูกออกแบบมาเพื่อเป็น **Intelligent Middleware ระหว่างระบบแชทและคลังสินค้า (Chat-to-ERP Workbench)**:

- 📩 **LINE Messaging API Webhook & Incoming Inbox Queue (`POST /api/v1/webhooks/line`)**:
  - รับข้อความสั่งซื้อจากลูกค้าผ่าน Webhook ของ LINE OA เข้าสู่คิวรอตรวจสอบ (`PENDING`) โดยยังไม่ตัดสต็อกทันที (Human-in-the-Loop) พร้อมปุ่มจำลองส่งข้อความเข้า Webhook บนหน้าเว็บ
- 🧠 **Hybrid AI Chat-to-Order Extraction (`Gemini 2.5 Flash` + Deterministic Thai NLP Engine)**:
  - สกัดชื่อผู้ติดต่อ ชื่อร้าน/บริษัท เบอร์โทร ที่อยู่จัดส่ง เลขผู้เสียภาษี 13 หลัก และรายการสินค้าพร้อมจำนวนจากข้อความแชทภาษาไทย
  - รองรับทั้งโหมดเชื่อมต่อ **Google Gemini 2.5 Flash API** และโหมด **Deterministic Thai B2B Lexicon & Fuzzy Token Matcher** ที่ทำงานได้ทันทีแบบ Zero-Config (ความเร็วเฉลี่ย `< 5 ms`)
- 🔄 **Smart Stock Check & Substitute Recommendation**:
  - เทียบรายการที่ลูกค้าสั่งกับสต็อกคงเหลือแบบเรียลไทม์ พร้อมแสดงคะแนนความมั่นใจ (`AI Match Confidence`)
  - หากสินค้าใดสต็อกไม่พอ ระบบจะ **ค้นหาและแนะนำสินค้าทดแทนในหมวดเดียวกันที่มีสต็อกพร้อมส่ง (Smart Substitute)** ให้แอดมินกดสลับได้ในคลิกเดียว
- 🔒 **PostgreSQL Row-Level Locking (`SELECT ... FOR UPDATE`) & Deadlock Prevention**:
  - ใช้ Database Transaction ร่วมกับ **`clause.Locking{Strength: "UPDATE"}`** ล็อกแถวสินค้าก่อนตัดยอด พร้อมเรียงลำดับ `ProductID` จากน้อยไปมากเสมอ (**Deterministic Lock Ordering**) เพื่อป้องกัน Deadlock และมี Constraint `CHECK (stock >= 0)` ในระดับตาราง
  - ป้องกันการกดยืนยันซ้ำด้วย `Idempotency-Key` และรองรับ **การยกเลิกบิลพร้อมคืนสต็อกอัตโนมัติ (Atomic Order Cancellation & Stock Reversal)**
- 🧾 **Instant Thai Tax Invoice, LINE Bill Copy & CSV Export**:
  - สร้างใบกำกับภาษี/ใบส่งของสำหรับสั่งพิมพ์, ปุ่มคัดลอกข้อความสรุปบิลส่งกลับเข้าแชท LINE, และปุ่มดาวน์โหลดข้อมูลสต็อก/ออเดอร์เป็นไฟล์ `.csv` (UTF-8 BOM รองรับภาษาไทยใน Excel)

---

## 🏗️ 3. System Architecture (สถาปัตยกรรมระบบ)

```mermaid
flowchart LR
    subgraph Client["Frontend Workbench (Vue 3 + TypeScript + Tailwind v4)"]
        UI_Chat["1. Raw Chat Input\n(LINE OA / FB Presets)"]
        UI_Draft["2. Draft Order Workbench\n(Swap Substitute / Copy LINE Bill)"]
        UI_Sim["3. Concurrency & Idempotency\nStress-Test Simulator"]
        UI_Invoice["4. Printable Tax Invoice\n& Atomic Cancel/Reverse"]
    end

    subgraph API["Backend API Server (Go 1.24 + Gin)"]
        Router["REST API & CORS\n(/api/v1/*)"]
        AI_Engine["Hybrid AI Extractor\n(Gemini 2.5 Flash / Thai NLP)"]
        SKU_Matcher["Semantic SKU & Alias\nMatcher + Substitute Finder"]
        Order_Tx["Order Service\n(SELECT ... FOR UPDATE + Idempotency)"]
    end

    subgraph Storage["Persistence Layer (PostgreSQL 16 / GORM)"]
        DB[("PostgreSQL (order_pulse)\nProducts, Orders, OrderItems,\nStockMovements, ChatMessages")]
    end

    UI_Chat -->|"POST /orders/parse"| Router
    Router --> AI_Engine
    AI_Engine --> SKU_Matcher
    SKU_Matcher -->|"Read Catalog & Stock"| DB
    SKU_Matcher -->|"Structured Draft + Confidence"| UI_Draft
    UI_Draft -->|"POST /orders/confirm\n(Idempotency-Key)"| Router
    UI_Sim -->|"Concurrent Stress Requests"| Router
    Router --> Order_Tx
    Order_Tx -->|"Row-Level Lock & Audit Ledger"| DB
    Order_Tx -->|"Confirmed / Reversed Order"| UI_Invoice
```

---

## 🛠️ 4. Tech Stack

| Layer | Technology | Purpose |
| :--- | :--- | :--- |
| **Backend** | **Go (Golang) 1.24**, **Gin Web Framework** | High-concurrency REST API, low-latency NLP parsing, and strict transactional integrity |
| **Database** | **PostgreSQL 15/16** (Primary) + **SQLite** (CI/Test Fallback) | ACID transactions, `SELECT ... FOR UPDATE` row-level locking, connection pooling (`MaxOpenConns: 25`) |
| **AI / NLP Engine** | **Google Gemini 2.5 Flash API** + **Thai B2B Fuzzy Matcher** | Hybrid unstructured Thai chat extraction & semantic alias matching |
| **Frontend** | **Vue 3 (Composition API)**, **TypeScript**, **Vite 6** | Reactive operator workbench, live concurrency simulator, LINE summary generator, CSV exporter |
| **Styling & Icons** | **Tailwind CSS v4**, **Lucide Icons** | Modern dark-mode operational dashboard & print-ready tax invoice modal |
| **DevOps & CI** | **Docker Compose**, **GitHub Actions CI**, **Makefile** | Automated unit/race/HTTP testing and multi-container orchestration |

---

## 🚀 5. Quick Start (วิธีรันโปรเจกต์)

### วิธีที่ 1: รันแบบ Local Development กับ PostgreSQL

#### 1. เตรียมฐานข้อมูล PostgreSQL และรัน Backend API (พอร์ต `8080`)
```bash
# สร้างฐานข้อมูล order_pulse บน PostgreSQL (หากยังไม่มี)
psql postgres -c "CREATE DATABASE order_pulse;" || true

cd backend
cp .env.example .env
# แก้ไข DATABASE_URL ใน backend/.env ให้ตรงกับ user เครื่องของคุณ เช่น:
# DATABASE_URL=postgres://localhost:5432/order_pulse?sslmode=disable

go mod tidy
go run ./cmd/api
```

#### 2. รัน Frontend Workbench (พอร์ต `5173`)
เปิดเทอร์มินัลอีกหน้าต่าง:
```bash
cd frontend
npm install
npm run dev
```
เปิดเบราว์เซอร์ไปที่ **http://localhost:5173**

---

### วิธีที่ 2: รันทั้งระบบ (PostgreSQL 16 + Backend + Frontend) ด้วย Docker Compose
```bash
docker compose up --build
```
- **Frontend UI**: http://localhost:5173
- **Backend Healthcheck**: http://localhost:8080/health (`{"database":"connected","db_driver":"postgres"}`)

---

## 🧪 6. Running Automated Tests (การรันชุดทดสอบ)

ชุดทดสอบครอบคลุมทั้ง **Service Unit Tests**, **Concurrency Race Condition Tests (15 Goroutines)**, **Idempotency Replay Protection**, **Order Cancellation Stock Reversal**, และ **HTTP Router Integration Tests**:

```bash
cd backend
go test -v -race ./...
```

---

## 📡 7. Core REST API Endpoints

ดูตัวอย่างการยิง Request ทั้งหมดได้ที่ไฟล์ [`docs/api-requests.http`](./docs/api-requests.http) และสคริปต์การนำเสนอ 3 นาทีที่ [`docs/DEMO_SCRIPT.md`](./docs/DEMO_SCRIPT.md)

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/health` | ตรวจสอบสถานะเซิร์ฟเวอร์ การเชื่อมต่อฐานข้อมูล (`Ping`) และชนิดของ DB Driver (`postgres` / `sqlite`) |
| `GET` | `/api/v1/stats` | ดึงข้อมูล KPI แดชบอร์ด (ยอดขายรวม, สินค้าใกล้หมด, เวลาที่ประหยัดได้, Stock Ledger ล่าสุด) |
| `GET` | `/api/v1/products` | ดึงรายการสินค้าทั้งหมด (รองรับ `?search=` และ `?category=`) |
| `PATCH` | `/api/v1/products/:id/stock` | เติมสต็อกสินค้าพร้อมบันทึก Audit Log (`StockMovement`) |
| `POST` | `/api/v1/products/reset-demo` | รีเซ็ตข้อมูลสต็อกและออเดอร์กลับเป็นค่าเริ่มต้นสำหรับ Demo |
| `GET` | `/api/v1/inbox` | ดึงรายการข้อความแชทที่เข้ามาในคิว Webhook Inbox (`PENDING` / `PROCESSED`) |
| `POST` | `/api/v1/webhooks/line` | รับข้อความแชทจาก LINE Messaging API Webhook (หรือจำลองส่งแชทเข้า Inbox) |
| `POST` | `/api/v1/orders/parse` | สกัดข้อความแชทเป็นโครงสร้างใบสั่งซื้อร่าง พร้อมเช็คสต็อกและแนะนำสินค้าทดแทน |
| `POST` | `/api/v1/orders/confirm` | ยืนยันใบสั่งซื้อและตัดสต็อกด้วย `SELECT ... FOR UPDATE` (รองรับ Header `Idempotency-Key`) |
| `POST` | `/api/v1/orders/:id/cancel` | ยกเลิกใบสั่งซื้อและคืนสต็อกสินค้ากลับเข้าคลังแบบ Atomic Transaction |
| `GET` | `/api/v1/orders` | ดึงประวัติใบสั่งซื้อและใบกำกับภาษีทั้งหมด |

---

## 📄 License

Distributed under the **MIT License**. See [`LICENSE`](./LICENSE) for more information.
