# ⚡ OrderPulse — Enterprise B2B Chat-to-Order & Atomic Inventory Engine

[![Go 1.24](https://img.shields.io/badge/Backend-Go_1.24_+_Gin-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![PostgreSQL](https://img.shields.io/badge/Database-PostgreSQL_16_+_GORM-336791?logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![Vue 3](https://img.shields.io/badge/Frontend-Vue_3_+_TypeScript-4FC08D?logo=vuedotjs&logoColor=white)](https://vuejs.org/)
[![Tailwind CSS](https://img.shields.io/badge/UI-Tailwind_CSS_v4-38B2AC?logo=tailwindcss&logoColor=white)](https://tailwindcss.com/)
[![License: MIT](https://img.shields.io/badge/License-MIT-emerald.svg)](./LICENSE)

> **ระบบจัดการคำสั่งซื้อและคลังสินค้า B2B อัจฉริยะ — เปลี่ยนข้อความสั่งซื้อจาก LINE OA เป็นใบสั่งซื้อพร้อมตัดสต็อกระดับ Row-Level Locking (`SELECT ... FOR UPDATE`), ป้องกันปัญหาสต็อกติดลบและการกดยืนยันซ้ำ, บันทึกประวัติกิจกรรม (Audit Trail), พร้อมระบบจัดการสิทธิ์เจ้าหน้าที่ (RBAC) เต็มรูปแบบ**

---

## 🎯 1. ที่มาและความสำคัญ (Problem Discovery)

ในธุรกิจค้าส่งและซัพพลายเออร์ B2B ลูกค้ากว่า 85% นิยมสั่งสินค้าผ่าน **LINE Official Account (LINE OA)** ด้วยภาษาพูดหรือคำย่อที่ไม่มีรูปแบบตายตัว (เช่น *"ขอสั่งสายแลน cat6 10 เมตร 5 เส้น ปลั๊กพ่วงกันไฟกระชาก 3 อัน ใบเสร็จ 80mm 4 แพ็ค สลิปส่งในนี้"*):
1. **คอขวดการป้อนข้อมูล (Manual Data Entry):** เจ้าหน้าที่ต้องอ่านข้อความ ค้นหารหัสสินค้า (SKU) ตรวจสอบสต็อก คำนวณภาษีมูลค่าเพิ่ม (VAT 7%) และคีย์เข้าระบบ ใช้เวลาเฉลี่ย **8–12 นาทีต่อออเดอร์**
2. **ปัญหาสต็อกติดลบและการขายเกิน (Overselling & Race Conditions):** เมื่อมีพนักงานหลายคนรับคำสั่งซื้อพร้อมกัน มักเกิดการยืนยันออเดอร์ชนกันจนสต็อกติดลบ หรือตัดยอดซ้ำซ้อน
3. **การทุจริตและการยกเลิกบิลโดยไม่ได้รับอนุญาต:** พนักงานสามารถยกเลิกบิลเพื่อรับเงินสดเองได้โดยไม่มีระบบควบคุมสิทธิ์และบันทึกประวัติกิจกรรม

**OrderPulse** ถูกสร้างขึ้นเพื่อเป็น **Chat-to-ERP Workbench** สำหรับธุรกิจค้าส่งและ B2B ในประเทศไทย โดยรวมระบบแปลงแชท, การตัดสต็อกแบบ Atomic Transaction, และการควบคุมสิทธิ์อย่างปลอดภัยไว้ในที่เดียว

---

## 💡 2. คุณสมบัติเด่นของระบบ (Core Capabilities)

### 📩 1. 3-Pane Real-Time Chat Commerce Desk
หน้าจอปฏิบัติการ 3 ส่วน (Workbench) ออกแบบตามหลัก Responsive Enterprise Back-Office:
- **Pane 1 (คิวแชทลูกค้า):** แสดงรายการข้อความที่ส่งเข้ามาจาก LINE OA แบบเรียลไทม์ พร้อมตัวกรองสถานะ (`รอเปิดบิล`, `ออกบิลแล้ว`, `ปิดแชทแล้ว`)
- **Pane 2 (บทสนทนา & ถอดความ):** กล่องแชทข้อความจริง พร้อมปุ่มวิเคราะห์ถอดความด้วย AI และฟังก์ชันแก้ไขข้อความในกรณีที่ข้อมูลไม่สมบูรณ์
- **Pane 3 (ใบสั่งซื้อ & สต็อก):** แปลงรายการสินค้าเป็นตารางคำนวณราคาและสต็อกอัตโนมัติ, ระบบสเต็ปเปอร์ปรับจำนวน, แจ้งเตือนสินค้าหมดสต็อก, แนะนำสินค้าทดแทน (Substitute SKU), ปุ่มสลับจับคู่คำสั่งซื้อเดิม และปุ่มยืนยันตัดสต็อก

### 🧠 2. Hybrid AI Chat-to-Order Extraction
- รองรับการเชื่อมต่อ **Google Gemini 2.5 Flash API** สำหรับข้อความแชทภาษาไทยที่มีความซับซ้อนสูง
- มี **Deterministic Thai B2B Lexicon & Fuzzy Matcher Engine** ในตัว ทำงานได้ทันทีแบบ Zero-Config ด้วยความเร็วระดับไมโครวินาที (`< 2 ms`) แม้ไม่มีการเชื่อมต่อภายนอก
- รองรับตัวเลขภาษาไทย (เช่น *"สองโหล"*, *"สี่สิบห้าชิ้น"*), เลขไทย (*"๓"*), และคำสะกดคลาดเคลื่อน (*"สายเเลน"*, *"ปลั้กพ่วง"*)

### 🔒 3. Atomic Inventory & Concurrency Protection
- **PostgreSQL Row-Level Locking (`SELECT ... FOR UPDATE`):** ล็อกแถวสินค้าในฐานข้อมูลระหว่างทำธุรกรรม (Transaction) พร้อมเรียงลำดับ `ProductID` เสมอ เพื่อป้องกัน Deadlock
- **Constraint ระดับ Database:** กำหนด `CHECK (stock >= 0)` ในระดับตาราง เพื่อการันตี 100% ว่าสต็อกไม่มีทางติดลบ
- **Idempotency Protection:** รองรับ Header `Idempotency-Key` ป้องกันการส่งคำขอยืนยันบิลซ้ำจากการกดเบิ้ลหรือเน็ตเวิร์กหน่วง
- **Atomic Cancellation & Reversal:** การยกเลิกบิลจะคืนสต็อกสินค้าทั้งหมดกลับเข้าคลังอัตโนมัติ พร้อมส่งข้อความแจ้งเตือนพร้อมเหตุผลไปยัง LINE ของลูกค้า

### 🛡️ 4. Role-Based Access Control (RBAC) & Granular Permissions
ระบบรักษาความปลอดภัยและจำกัดสิทธิ์เจ้าหน้าที่ แบ่งเป็น 4 บทบาท:

| ความสามารถ | Superadmin | Admin (ผู้จัดการ) | Staff (พนักงาน) | Viewer (ดูข้อมูล) |
| :--- | :---: | :---: | :---: | :---: |
| ดูคิวแชท & ถอดความบิลร่าง | ✅ | ✅ | ✅ | ✅ |
| ยืนยันคำสั่งซื้อ & ตัดสต็อก | ✅ | ✅ | ✅ | ❌ |
| คัดลอกสรุปรายการส่ง LINE | ✅ | ✅ | ✅ | ✅ |
| ยกเลิกคำสั่งซื้อ & คืนสต็อก | ✅ | ✅ | ❌ | ❌ |
| อนุมัติสลิปชำระเงิน (ตรวจสลิป) | ✅ | ✅ | ❌ | ❌ |
| รับสต็อกสินค้าเข้าคลัง | ✅ | ✅ | ❌ | ❌ |
| เพิ่ม / แก้ไขข้อมูลสินค้า | ✅ | ✅ | ❌ | ❌ |
| ส่งออกรายงานข้อมูล (CSV) | ✅ | ✅ | ✅ | ❌ |
| ดูประวัติกิจกรรม (Audit Log) | ✅ | ✅ | ❌ | ❌ |
| จัดการสมาชิก & สิทธิ์ระบบ | ✅ | ❌ | ❌ | ❌ |

### 📋 5. Immutable Audit Trail & Stock Ledger
- **Forensic Activity Log:** บันทึกประวัติการกระทำของเจ้าหน้าที่ทุกคนในระบบ (เข้าสู่ระบบ, ยืนยันบิล, ยกเลิกบิล, ตรวจสลิป, รับสต็อก, เพิ่มสินค้า, แก้ไขสิทธิ์) พร้อมตัวกรองค้นหาและดาวน์โหลด CSV
- **Stock Movement Ledger:** สมุดบันทึกการเคลื่อนไหวสต็อกสินค้า (RECEIVE, ORDER_DEDUCTION, CANCEL_RESTORE, ADJUSTMENT) พร้อมเลขอ้างอิงเอกสารและยอดคงเหลือหลังทำรายการ

### 🧾 6. Thai Tax Invoice & LINE Billing
- สร้างใบกำกับภาษี/ใบส่งสินค้าแบบเต็มรูปแบบ ถูกต้องตามมาตรฐานภาษีมูลค่าเพิ่มไทย (VAT 7%) พร้อมสั่งพิมพ์ได้ทันที
- ปุ่มคัดลอกข้อความสรุปบิลสั่งซื้อส่งเข้าห้องแชท LINE ในคลิกเดียว
- ระบบ Webhook รองรับการแนบสลิปโอนเงิน การยกเลิกออเดอร์ และการเช็คสถานะผ่านปุ่ม Quick Reply บน LINE

---

## 🏗️ 3. สถาปัตยกรรมระบบ (System Architecture)

```mermaid
flowchart TD
    subgraph Client["Frontend Workbench (Vue 3 + Vite 6 + Tailwind v4)"]
        UI_Workbench["3-Pane Chat Commerce Desk"]
        UI_Inventory["Catalog & Stock Ledger"]
        UI_Orders["Orders & Tax Invoice Modal"]
        UI_Audit["Security & Audit Log Modal"]
    end

    subgraph Security["Security & Middleware Layer"]
        JWT["JWT Bearer Authentication"]
        SecHeaders["OWASP Security Headers"]
        RateLimit["IP Rate Limiter"]
        RBAC["RequireRole & RequirePermission Guards"]
    end

    subgraph Core["Backend API (Go 1.24 + Gin)"]
        Router["REST API Router (/api/v1/*)"]
        AI_Extractor["Hybrid AI Engine (Gemini / Thai NLP)"]
        Order_Service["Order & Concurrency Service"]
        Audit_Service["Immutable Audit Trail Logger"]
    end

    subgraph Storage["Database Layer (PostgreSQL 16 / GORM)"]
        DB_Users[("users & role_permissions")]
        DB_Catalog[("products & stock_movements")]
        DB_Orders[("orders & order_items")]
        DB_Inbox[("chat_messages & audit_logs")]
    end

    Client --> Security
    Security --> Core
    Core --> Storage
```

---

## 🛠️ 4. Tech Stack

| Layer | เทคโนโลยี | รายละเอียด |
| :--- | :--- | :--- |
| **Backend** | **Go (Golang) 1.24**, **Gin** | REST API ประสิทธิภาพสูง, Concurrency ปลอดภัย, และจัดการ Database Transaction เข้มงวด |
| **Database** | **PostgreSQL 16** (Primary) / **SQLite** (Test) | รองรับ `SELECT ... FOR UPDATE`, Row-Level Locking, และ Connection Pooling |
| **AI / NLP** | **Google Gemini 2.5 Flash** + **Thai Regex/Fuzzy Engine** | ถอดความข้อความแชทภาษาไทยและจับคู่รหัส SKU อัตโนมัติ |
| **Frontend** | **Vue 3 (Composition API)**, **TypeScript**, **Vite 6** | ส่วนติดต่อผู้ใช้แบบ Reactive, จัดการสถานะแบบ Real-time |
| **Styling** | **Tailwind CSS v4**, **Lucide Icons** | ออกแบบธีม Enterprise สีคลีน ปราศจาก Emoji รกตา รองรับ Mobile & Desktop |
| **DevOps** | **Docker Compose**, **GitHub Actions**, **Makefile** | Multi-container orchestration และ Automated CI Pipeline |

---

## 🚀 5. วิธีการติดตั้งและรันระบบ (Quick Start)

### วิธีที่ 1: รันด้วย Docker Compose (แนะนำ สะดวกที่สุด)

รันคำสั่งเดียวเพื่อเริ่มต้นทั้งระบบ (PostgreSQL 16 + Backend API + Frontend Workbench):
```bash
docker compose up --build
```
- **Frontend Workbench:** [http://localhost:5173](http://localhost:5173)
- **Backend API Server:** [http://localhost:8080](http://localhost:8080)
- **API Health Check:** [http://localhost:8080/api/v1/health](http://localhost:8080/api/v1/health)

---

### วิธีที่ 2: รันแบบ Local Development

#### 1. เตรียมฐานข้อมูลและรัน Backend API (พอร์ต 8080)
```bash
# 1. สร้างฐานข้อมูล order_pulse (PostgreSQL)
psql postgres -c "CREATE DATABASE order_pulse;" || true

# 2. เข้าโฟลเดอร์ backend และคัดลอกไฟล์คอนฟิก
cd backend
cp .env.example .env

# แก้ไขไฟล์ .env เช่น DATABASE_URL=postgres://postgres:postgres@localhost:5432/order_pulse?sslmode=disable
# หากไม่มี PostgreSQL ระบบจะสลับไปใช้ SQLite ให้อัตโนมัติ

# 3. ติดตั้ง Dependencies และรันเซิร์ฟเวอร์
go mod tidy
go run ./cmd/api
```

#### 2. รัน Frontend Workbench (พอร์ต 5173)
เปิดเทอร์มินัลอีกหน้าต่าง:
```bash
cd frontend
npm install
npm run dev
```
เปิดเบราว์เซอร์ที่ [http://localhost:5173](http://localhost:5173)

---

## 🔑 6. ข้อมูลผู้ใช้งานเริ่มต้นสำหรับทดสอบ (Demo Accounts)

ระบบมีบัญชีผู้ใช้งานเริ่มต้นพร้อมให้ทดสอบครบทุกบทบาท:

| บทบาท (Role) | อีเมล (Email) | รหัสผ่าน (Password) | สิทธิ์การทำงานหลัก |
| :--- | :--- | :--- | :--- |
| **Superadmin** | `admin@orderpulse.co.th` | `OrderPulse@2026` | สิทธิ์สูงสุดทุกฟังก์ชัน, จัดการทีมและสิทธิ์, ดู Audit Log |
| **Admin** | `manager@orderpulse.co.th` | `OrderPulse@2026` | ผู้จัดการ, อนุมัติสลิป, ยกเลิกบิล, รับสต็อก, ดู Audit Log |
| **Staff** | `staff@orderpulse.co.th` | `OrderPulse@2026` | พนักงานขาย, รับแชท, ยืนยันบิล, คัดลอกส่ง LINE |
| **Viewer** | `viewer@orderpulse.co.th` | `OrderPulse@2026` | อ่านข้อมูลอย่างเดียว (Read-only) ทุกฟังก์ชัน |

---

## 🧪 7. การทดสอบระบบ (Automated Tests)

ชุดทดสอบครอบคลุมทั้ง Concurrency Race Conditions (15 Goroutines แย่งตัดสต็อกพร้อมกัน), Idempotency Replay Protection, การยกเลิกบิลคืนสต็อก, และ Integration Tests:

```bash
# รันชุดทดสอบ Backend ทั้งหมด พร้อมตรวจสอบ Race Condition (-race)
cd backend
go test -v -race ./...

# รัน Typecheck และทดสอบ Build Frontend
cd ../frontend
npx vue-tsc --noEmit
npm run build
```

---

## 📡 8. รายการ REST API Endpoints หลัก

| Method | Endpoint | สิทธิ์ที่ต้องการ | รายละเอียด |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/health` | Public | ตรวจสอบสถานะเซิร์ฟเวอร์และการเชื่อมต่อฐานข้อมูล |
| `POST` | `/api/v1/auth/login` | Public (Rate-Limited) | เข้าสู่ระบบและรับ Bearer JWT Token |
| `GET` | `/api/v1/auth/me` | Authenticated | ตรวจสอบข้อมูลโปรไฟล์และสิทธิ์ของผู้ใช้งานปัจจุบัน |
| `POST` | `/api/v1/webhooks/line` | Public (Rate-Limited) | รับข้อความ Webhook จาก LINE Messaging API |
| `GET` | `/api/v1/stats` | Authenticated | ข้อมูลสถิติและสรุปผลบนแดชบอร์ด |
| `GET` | `/api/v1/inbox` | Authenticated | รายการข้อความแชทในคิวรับออเดอร์ |
| `POST` | `/api/v1/orders/parse` | Authenticated | วิเคราะห์ข้อความแชทเป็นใบสั่งซื้อร่าง |
| `POST` | `/api/v1/orders/confirm` | Superadmin, Admin, Staff | ยืนยันคำสั่งซื้อและตัดสต็อกแบบ Row-Level Lock |
| `GET` | `/api/v1/orders` | Authenticated | ประวัติคำสั่งซื้อทั้งหมด |
| `POST` | `/api/v1/orders/:id/cancel` | `cancel_orders` | ยกเลิกคำสั่งซื้อและคืนสต็อกเข้าคลัง |
| `PATCH` | `/api/v1/orders/:id/payment` | `confirm_payment` | อัปเดตสถานะการชำระเงิน (อนุมัติสลิป) |
| `GET` | `/api/v1/products` | Authenticated | แคตตาล็อกสินค้าในคลัง |
| `POST` | `/api/v1/products` | `manage_inventory` | เพิ่มสินค้าใหม่เข้าระบบ |
| `PATCH` | `/api/v1/products/:id/stock`| `manage_inventory` | รับสต็อกสินค้าเข้าคลัง |
| `GET` | `/api/v1/audit-logs` | Superadmin, Admin | บันทึกประวัติกิจกรรมระบบ (Audit Trail) |
| `GET` | `/api/v1/permissions` | Authenticated | ตารางสิทธิ์ของทุกตำแหน่ง (Role Matrix) |
| `PUT` | `/api/v1/permissions/:role` | Superadmin | แก้ไขสิทธิ์การทำงานของแต่ละตำแหน่ง |

---

## 📄 ใบอนุญาตการใช้งาน (License)

โปรเจกต์นี้เผยแพร่ภายใต้สัญญาอนุญาต **MIT License** — ดูรายละเอียดเพิ่มเติมได้ที่ไฟล์ [`LICENSE`](./LICENSE)
