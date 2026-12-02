# All-The-Go

Gin API สำหรับ Hello World พร้อม PostgreSQL connection pool ผ่าน pgx v5

## รัน API

ใช้ Go ตาม [go.mod](go.mod) และ PostgreSQL ที่สร้าง database ไว้แล้ว ตั้งค่าจาก [.env.example](.env.example):

```sh
cp .env.example .env
# แก้ DATABASE_URL ใน .env ให้ตรงกับ PostgreSQL ของคุณก่อนรัน
set -a
source .env
set +a
go run ./cmd/app
```

เปลี่ยน address หรือเปิด release mode:

```sh
GIN_MODE=release go run ./cmd/app -addr 127.0.0.1:8081
```

ใช้ VS Code task **All-The-Go: API** ได้เช่นกัน

แอปอ่าน environment variables โดยตรง ไม่ได้โหลด `.env` อัตโนมัติ หากรันผ่าน VS Code task ให้ตั้ง environment ของ task ด้วย

## รันด้วย Docker

ตั้ง `DATABASE_URL` ใน shell เหมือนตอนรัน API ข้างต้น โดยใช้ hostname ที่ container เข้าถึงได้ เช่น `host.docker.internal` สำหรับ PostgreSQL บนเครื่อง host เมื่อใช้ Docker Desktop บน macOS ถ้า PostgreSQL อยู่ใน container ให้ใช้ชื่อ service ใน URL และเพิ่ม `--network` ให้แอปเข้า network เดียวกัน

```sh
docker build -t all-the-go .
docker run --rm -p 127.0.0.1:8080:8080 -e DATABASE_URL -e DB_STARTUP_TIMEOUT all-the-go
```

ส่งค่าฐานข้อมูลตอน `docker run` โดยไม่รวม `.env` ใน image

## PostgreSQL config

| ตัวแปร | หน้าที่ |
| --- | --- |
| `DATABASE_URL` | จำเป็นต้องระบุ connection string พร้อม credentials, database และ SSL/pool options |
| `DB_STARTUP_TIMEOUT` | เวลาสูงสุดในการตรวจ connection ตอนเริ่มโปรแกรม ค่าเริ่มต้น `5s` |

ตัวอย่างกำหนด pool สูงสุด 10 connections, ขั้นต่ำ 0, lifetime `1h`, idle time `30m` และ connect timeout 5 วินาทีไว้ใน connection string แล้ว ดู options เพิ่มเติมใน [pgxpool documentation](https://pkg.go.dev/github.com/jackc/pgx/v5/pgxpool#ParseConfig)

Server จะสร้าง pool หนึ่งชุดและ `Ping` PostgreSQL ก่อนเปิด HTTP listener หาก config หรือ connection ไม่สำเร็จ โปรแกรมจะคืน error และไม่เริ่ม HTTP server เมื่อ shutdown จะปิด pool หลัง HTTP server หยุดทำงาน Endpoint Hello World ยังตอบ JSON แบบเดิม

`sslmode=disable` ในตัวอย่างใช้สำหรับ local development หากเชื่อมต่อฐานระยะไกลให้ตั้ง SSL ตามผู้ให้บริการ เช่น `sslmode=verify-full` พร้อม CA ที่เหมาะสม ไม่ต้องใช้ CGo หรือ PostgreSQL C client library

## Endpoint

```sh
curl http://127.0.0.1:8080/
```

`GET /` ตอบ HTTP 200 พร้อม JSON:

```json
{"message":"Hello World"}
```

## โครงสร้าง

- [cmd/app](cmd/app): entry point และ address flag
- [internal/config](internal/config): อ่านและตรวจ environment config
- [internal/database](internal/database): สร้าง pgxpool และตรวจ PostgreSQL connection
- [internal/handler](internal/handler): Hello World handler
- [internal/router](internal/router): ลงทะเบียน route และ middleware พร้อม HTTP contract test
- [internal/middleware](internal/middleware): JSON panic recovery
- [internal/server](internal/server): HTTP timeouts และ graceful shutdown

## Git hooks

รัน `sh scripts/install-hooks.sh` ครั้งเดียวหลัง clone เพื่อตั้ง hooks สำหรับ repository นี้

- [pre-commit](.githooks/pre-commit) จัดรูปแบบไฟล์ Go ที่ stage ด้วย `gofmt` และรัน `go vet ./...` ถ้าไฟล์ที่ต้องจัดรูปแบบมีการแก้ไขนอก stage จะหยุดโดยไม่เขียนทับ
- [pre-push](.githooks/pre-push) รัน `go test ./...`, `go vet ./...` และ `go build ./...` กับ commit ที่จะ push ถ้าขั้นตอนไหนไม่ผ่าน Git จะหยุด push

## ตรวจสอบ

```sh
go test -race ./...
go vet ./...
go build ./...
```

เทสต์ config และ connection cancellation ไม่ต้องเปิด PostgreSQL สำหรับ integration test กับฐานจริง ให้กำหนด `TEST_DATABASE_URL` (ใช้ฐานทดสอบที่เข้าถึงได้):

```sh
TEST_DATABASE_URL="$DATABASE_URL" go test -v ./internal/database
```

เทสต์นี้ตรวจ `Ping` และ `SELECT 1` ไม่แก้ไขข้อมูลหรือ schema
