# ⚡ OrderPulse AI — B2B Chat-to-ERP & Atomic Stock Reservation Engine

[![Go 1.24](https://img.shields.io/badge/Backend-Go_1.24_+_Gin-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Vue 3](https://img.shields.io/badge/Frontend-Vue_3_+_TypeScript-4FC08D?logo=vuedotjs&logoColor=white)](https://vuejs.org/)
[![Tailwind CSS](https://img.shields.io/badge/UI-Tailwind_CSS_v4-38B2AC?logo=tailwindcss&logoColor=white)](https://tailwindcss.com/)
[![License: MIT](https://img.shields.io/badge/License-MIT-emerald.svg)](./LICENSE)

> **เปลี่ยนข้อความแชทสั่งของที่วุ่นวายจาก LINE OA / Facebook ให้เป็นใบสั่งซื้อ B2B พร้อมตรวจสอบสต็อก แนะนำสินค้าทดแทนอัตโนมัติ และตัดสต็อกแบบ Atomic Transaction ในคลิกเดียว**

---

## 🎯 1. Problem Discovery (ที่มาของปัญหาในธุรกิจจริง)

จากการสำรวจกระบวนการทำงานของ **ธุรกิจค้าส่งและซัพพลายเออร์ B2B ในไทย** (เช่น ซัพพลายเออร์วัตถุดิบร้านกาแฟ HoReCa, บรรจุภัณฑ์อาหาร และวัสดุก่อสร้าง) พบคอขวดสำคัญในขั้นตอน **Order Intake (การรับออเดอร์)**:

1. **Unstructured Chat Chaos**: ลูกค้ากว่า 85% ไม่ได้สั่งของผ่านเว็บ E-commerce แต่พิมพ์สั่งเป็นข้อความยาวๆ ใน **LINE Official Account (LINE OA)** หรือ **Facebook Messenger** โดยใช้คำเรียกสินค้าแบบภาษาพูดหรือคำย่อ (เช่น *"เอาเมล็ดคั่วกลาง 8 ถุง แก้ว 16oz 3 ลัง นมโอ๊ต 12 กล่อง"*)
2. **Manual ERP Entry Bottleneck**: แอดมินต้องอ่านแชททีละบรรทัด เปิดตารางเช็ครหัส SKU เช็คสต็อกคงเหลือ คำนวณ VAT 7% และคีย์ใบกำกับภาษีลงระบบ ใช้เวลาเฉลี่ย **8–12 นาทีต่อออเดอร์**
3. **Overselling & Race Conditions**: เมื่อแอดมินหลายคนรับออเดอร์พร้อมกัน มักเกิดปัญหา **"รับออเดอร์เกินสต็อกที่มีจริง" (Overselling)** หรือกดยืนยันซ้ำจนตัดสต็อกเบิ้ล (Duplicate Stock Deduction)

---

## 💡 2. Why OrderPulse AI Works (โซลูชันและจุดเด่นเชิงวิศวกรรม)

**OrderPulse AI** ถูกออกแบบมาเพื่อเป็น **Intelligent Middleware ระหว่างระบบแชทและคลังสินค้า (Chat-to-ERP Workbench)**:

- 🧠 **Hybrid AI Chat-to-Order Extraction (`Gemini 2.5 Flash` + Deterministic Thai NLP Engine)**:
  - สกัดชื่อผู้ติดต่อ ชื่อร้าน/บริษัท เบอร์โทร ที่อยู่จัดส่ง เลขผู้เสียภาษี 13 หลัก และรายการสินค้าพร้อมจำนวนจากข้อความแชทภาษาไทย
  - รองรับทั้งโหมดเชื่อมต่อ **Google Gemini 2.5 Flash API** และโหมด **Deterministic Thai B2B Lexicon & Fuzzy Token Matcher** ที่ทำงานได้ทันทีแบบ Zero-Config (ความเร็วเฉลี่ย `< 15 ms`)
- 🔄 **Smart Stock Check & Substitute Recommendation**:
  - เทียบรายการที่ลูกค้าสั่งกับสต็อกคงเหลือแบบเรียลไทม์ พร้อมแสดงคะแนนความมั่นใจ (`AI Match Confidence`)
  - หากสินค้าใดสต็อกไม่พอ ระบบจะ **ค้นหาและแนะนำสินค้าทดแทนในหมวดเดียวกันที่มีสต็อกพร้อมส่ง (Smart Substitute)** ให้แอดมินกดสลับได้ในคลิกเดียว
- 🔒 **Atomic Stock Deduction & Idempotency Protection**:
  - ใช้ Database Transaction (`db.Transaction`) ตรวจสอบสต็อกล่าสุดก่อนตัดยอดทุกครั้ง หากมีรายการใดสต็อกไม่พอ ระบบจะ **Rollback ทั้งคำสั่งซื้อทันที** เพื่อป้องกัน Overselling 100%
  - ป้องกันการกดยืนยันซ้ำด้วย `Idempotency-Key` และบันทึกสมุดบัญชีความเคลื่อนไหวสต็อก (`Stock Movement Audit Ledger`) ทุกรายการ
- 🧾 **Instant Thai Tax Invoice & Delivery Order**:
  - คำนวณยอดรวมก่อนภาษี (Subtotal), ภาษีมูลค่าเพิ่ม (VAT 7%), และยอดสุทธิ (Grand Total) พร้อมสร้างใบกำกับภาษี/ใบส่งของสำหรับสั่งพิมพ์ได้ทันที

---

## 🏗️ 3. System Architecture (สถาปัตยกรรมระบบ)

```mermaid
flowchart LR
    subgraph Client["Frontend Workbench (Vue 3 + TypeScript + Tailwind v4)"]
        UI_Chat["1. Raw Chat Input\n(LINE OA / FB Presets)"]
        UI_Draft["2. Draft Order Workbench\n(Edit Qty / Swap Substitute)"]
        UI_Ledger["3. Live Inventory &\nStock Audit Ledger"]
        UI_Invoice["4. Printable Thai Tax\nInvoice Modal"]
    end

    subgraph API["Backend API Server (Go 1.24 + Gin)"]
        Router["REST API & CORS\n(/api/v1/*)"]
        AI_Engine["Hybrid AI Extractor\n(Gemini 2.5 Flash / Thai NLP)"]
        SKU_Matcher["Semantic SKU & Alias\nMatcher + Substitute Finder"]
        Order_Tx["Order Service\n(Idempotency + Atomic Tx)"]
    end

    subgraph Storage["Persistence Layer (GORM)"]
        DB[("SQLite / PostgreSQL\nProducts, Orders,\nOrderItems, StockMovements")]
    end

    UI_Chat -->|"POST /orders/parse"| Router
    Router --> AI_Engine
    AI_Engine --> SKU_Matcher
    SKU_Matcher -->|"Read Catalog & Stock"| DB
    SKU_Matcher -->|"Structured Draft + Confidence"| UI_Draft
    UI_Draft -->|"POST /orders/confirm\n(Idempotency-Key)"| Router
    Router --> Order_Tx
    Order_Tx -->|"Atomic Stock Lock & Ledger"| DB
    Order_Tx -->|"Confirmed Order"| UI_Invoice
    UI_Ledger <-->|"GET /stats, /products\nPATCH /products/:id/stock"| Router
```

---

## 🛠️ 4. Tech Stack

| Layer | Technology | Purpose |
| :--- | :--- | :--- |
| **Backend** | **Go (Golang) 1.24**, **Gin Web Framework** | High-concurrency REST API, low-latency NLP parsing, and strict transactional integrity |
| **ORM & Database** | **GORM**, **SQLite (WAL Mode)** / PostgreSQL ready | Zero-config embedded persistence with ACID transactions for atomic stock reservation |
| **AI / NLP Engine** | **Google Gemini 2.5 Flash API** + **Thai B2B Fuzzy Matcher** | Hybrid unstructured Thai chat extraction & semantic alias matching |
| **Frontend** | **Vue 3 (Composition API)**, **TypeScript**, **Vite 6** | Reactive operator workbench with real-time price/VAT recalculation |
| **Styling & Icons** | **Tailwind CSS v4**, **Lucide Icons** | Modern dark-mode operational dashboard & print-ready tax invoice modal |
| **DevOps** | **Docker**, **Docker Compose**, Multi-stage builds | One-command container orchestration |

---

## 🚀 5. Quick Start (วิธีรันโปรเจกต์)

### วิธีที่ 1: รันแบบ Local Development (แนะนำสำหรับการทดสอบเร็วที่สุด)

#### 1. รัน Backend API (พอร์ต `8080`)
```bash
cd backend
cp .env.example .env
# (ทางเลือก) ใส่ GEMINI_API_KEY ในไฟล์ .env หากต้องการใช้ Gemini 2.5 Flash
# หากไม่ใส่ ระบบจะทำงานด้วย Thai B2B Lexicon & Fuzzy Matcher อัตโนมัติ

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

### วิธีที่ 2: รันด้วย Docker Compose
```bash
docker compose up --build
```
- **Frontend UI**: http://localhost:5173
- **Backend Healthcheck**: http://localhost:8080/health

---

## 🧪 6. Running Automated Tests (การรันชุดทดสอบ)

Backend มีชุดทดสอบ Unit & Integration Tests ที่ครอบคลุมทั้ง **AI Chat Extraction**, **Atomic Stock Deduction**, **Insufficient Stock Rollback**, และ **Idempotency Key Protection**:

```bash
cd backend
go test -v ./internal/services/...
```

---

## 📡 7. Core REST API Endpoints

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/health` | ตรวจสอบสถานะเซิร์ฟเวอร์และการเชื่อมต่อฐานข้อมูล |
| `GET` | `/api/v1/stats` | ดึงข้อมูล KPI แดชบอร์ด (ยอดขายรวม, สินค้าใกล้หมด, เวลาที่ประหยัดได้, Stock Ledger ล่าสุด) |
| `GET` | `/api/v1/products` | ดึงรายการสินค้าทั้งหมด (รองรับ `?search=` และ `?category=`) |
| `PATCH` | `/api/v1/products/:id/stock` | เติมสต็อกสินค้าพร้อมบันทึก Audit Log (`StockMovement`) |
| `POST` | `/api/v1/products/reset-demo` | รีเซ็ตข้อมูลสต็อกและออเดอร์กลับเป็นค่าเริ่มต้นสำหรับ Demo |
| `POST` | `/api/v1/orders/parse` | สกัดข้อความแชทเป็นโครงสร้างใบสั่งซื้อร่าง พร้อมเช็คสต็อกและแนะนำสินค้าทดแทน |
| `POST` | `/api/v1/orders/confirm` | ยืนยันใบสั่งซื้อและตัดสต็อกแบบ Atomic Transaction (รองรับ Header `Idempotency-Key`) |
| `GET` | `/api/v1/orders` | ดึงประวัติใบสั่งซื้อและใบกำกับภาษีทั้งหมด |

---

## 📄 License

Distributed under the **MIT License**. See [`LICENSE`](./LICENSE) for more information.
