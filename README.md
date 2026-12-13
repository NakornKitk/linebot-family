# Weather Alert Bot

LINE Bot สำหรับตรวจสอบคุณภาพอากาศ (AQI) จาก **IQAir AirVisual API** วันละครั้ง และส่งรายงานภาษาไทยเข้ากลุ่ม LINE อัตโนมัติ

## โครงสร้างโปรเจกต์

```text
line-bot/
├── cmd/
│   └── main.go              # Entrypoint (HTTP Server + Scheduler / -run-once)
├── internal/
│   ├── config/
│   │   └── config.go        # โหลดค่า .env และ Environment Variables
│   ├── iqair/
│   │   └── client.go        # IQAir API Client และตัวจัดรูปแบบข้อความภาษาไทย
│   ├── line/
│   │   └── client.go        # LINE Messaging API Push Client
│   ├── scheduler/
│   │   └── scheduler.go     # ตัวตั้งเวลาส่งรายงานวันละครั้ง + ป้องกันส่งซ้ำ
│   └── webhook/
│       └── handler.go       # Gin Handler รับ LINE Webhook + ตรวจ Signature + อ่าน Group ID
├── .env.example
├── .gitignore
├── go.mod
└── README.md
```

## การตั้งค่าเริ่มต้น

1. คัดลอกไฟล์ `.env.example` เป็น `.env`:
   ```powershell
   Copy-Item .env.example .env
   ```
2. แก้ไขค่าใน `.env`:
   - `IQAIR_API_KEY`: API Key จาก [IQAir Dashboard](https://dashboard.iqair.com/)
   - `IQAIR_CITY`, `IQAIR_STATE`, `IQAIR_COUNTRY` *(ไม่บังคับ)*: ระบุเมืองเจาะจง เช่น `Bangkok`, `Bangkok`, `Thailand` (หากเว้นว่างจะใช้ `/v2/nearest_city`)
   - `LINE_CHANNEL_ACCESS_TOKEN` และ `LINE_CHANNEL_SECRET`: จาก [LINE Developers Console](https://developers.line.biz/console/)
   - `LINE_GROUP_ID`: เว้นว่างไว้ก่อนได้ในขั้นตอนรับ Webhook เพื่อดู Group ID จาก Log
   - `SCHEDULE_TIME`: เวลาส่งรายงานประจำวัน (ค่าเริ่มต้น `07:00` ตาม `TIMEZONE=Asia/Bangkok`)

## การรันและหา `LINE_GROUP_ID`

1. รันเซิร์ฟเวอร์:
   ```powershell
   go run ./cmd
   ```
2. เปิด Cloudflare Quick Tunnel ในอีกหน้าต่าง:
   ```powershell
   cloudflared tunnel --url http://localhost:8080
   ```
3. นำ URL ที่ได้เติม `/webhook` แล้วนำไปตั้งเป็น **Webhook URL** ใน LINE Developers Console (เช่น `https://example.trycloudflare.com/webhook`)
4. เชิญ Bot เข้ากลุ่ม LINE หรือส่งข้อความในกลุ่ม ระบบจะพิมพ์ Log ออกมาใน Console เช่น:
   ```text
   LINE event type=message source=group LINE_GROUP_ID=Cxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx userId=U...
   ```
5. นำค่า `LINE_GROUP_ID` ไปใส่ใน `.env` แล้วรีสตาร์ตโปรแกรม

## โหมดการทำงาน

- **รัน Server + ตัวตั้งเวลาในตัว (Default)**:
  ```powershell
  go run ./cmd
  ```
- **รันตรวจสอบและส่งทันที 1 ครั้ง** (เหมาะสำหรับทดสอบ หรือผูกกับ Windows Task Scheduler):
  ```powershell
  go run ./cmd -run-once
  ```
  *(เพิ่ม `-force` หากต้องการส่งซ้ำในวันเดียวกันเพื่อทดสอบ: `go run ./cmd -run-once -force`)*

## การรัน Unit Tests

```powershell
go test ./...
```
