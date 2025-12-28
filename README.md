# 📧 017-go-api-send-email  
Go API – ส่งอีเมลด้วย SMTP (Gmail) และ Mailgun

โปรเจกต์นี้เป็นส่วนหนึ่งของคอร์ส Go API Backend  
รองรับการส่งอีเมลผ่าน SMTP และ Mailgun แบบใช้งานจริง

---

## คุณสมบัติ
- SMTP (Gmail / Office365)
- Mailgun (Production-ready)
- Text / HTML Email
- แนบไฟล์ (Attachment)
- ส่งแบบ Sync และ Async (Queue)
- โครงสร้างโปรเจกต์ระดับ Production

---

## โครงสร้างโปรเจกต์

```
017-go-api-send-email
├─ go.mod
├─ .env.example
├─ cmd/api/main.go
├─ internal
│  ├─ config
│  ├─ httpserver
│  ├─ mail
│  └─ queue
└─ templates
```

---

## การใช้งานอย่างย่อ

### 1. ตั้งค่า env
คัดลอกไฟล์
```
.env.example -> .env
```

ตัวอย่าง Gmail SMTP
```
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=your_email@gmail.com
SMTP_PASS=your_app_password
SMTP_FROM_NAME=Go API Course
SMTP_FROM_EMAIL=your_email@gmail.com
```

> ต้องใช้ Gmail App Password เท่านั้น

---

### 2. รันโปรเจกต์

```
go mod tidy
go run cmd/api/main.go
```

---

## API ตัวอย่าง

### ส่งอีเมล
POST /api/email/send

```
{
  "to": ["test@gmail.com"],
  "subject": "Test Email",
  "text": "Hello from Go API"
}
```

---

## เหมาะสำหรับ
- การเรียน Go Backend
- Integration กับ SMTP / External Service
- ระบบ Notification / Email Service

---

Author  
Chinawat Daochai  
Go API Course Series
