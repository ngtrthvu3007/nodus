# go-nodus

Backend của Nodus: HTTP API (Gin + GORM + Postgres) và MCP server. Migration dùng [Atlas](https://atlasgo.io), chạy trong Docker.

Cần: Go, Docker, `make`.

## Structure

```text
go-nodus/
├── cmd/
│   ├── api/               # main.go, app.go (mở DB, router, graceful shutdown), modules.go (wiring)
│   └── mcp/               # MCP server (stdio), gọi HTTP API
├── internal/
│   ├── httpx/             # HTTP dùng chung: NewRouter, Module, CORS, response, lỗi, middleware
│   ├── modules/           # module nghiệp vụ, mỗi module một package (handler, service, types)
│   │   ├── tree/          # cây workspace + quy tắc dùng chung (rules)
│   │   ├── folder/
│   │   ├── doc/
│   │   └── link/          # wiki-link, backlink, autocomplete
│   ├── apidocs/           # Swagger sinh bởi `make swagger` (không sửa tay)
│   ├── config/config.go   # env
│   └── db/models.go       # GORM models — nguồn schema
├── migrations/            # SQL do Atlas sinh + atlas.sum
├── atlas.hcl
├── Dockerfile             # image của API (docker compose --profile app)
└── docker-compose.yml
```

Routes: [docs/backend-map.md](../docs/backend-map.md) · Rules: [docs/frd/](../docs/frd/) · Decisions: [ADR-001](../docs/adr/ADR-001-tech-stack.md)

## Architecture

- `cmd/api` wiring mọi dependency bằng constructor (không DI framework): `modules.go` ghép service vào handler.
- Mỗi domain là một package: `Handler` (implement `httpx.Module`) → `Service` → GORM. Chỉ `tree` có `Repository`; các module khác gọi GORM trong service.
- Handler: bind → gọi service → response. Service: check rules → GORM; ghi nhiều bước dùng `db.Transaction`.
- Response: `{ "success": true, "data": … }` / `{ "success": false, "error": { "code", "message" } }`.

## Getting started

```bash
# Windows: dùng WSL2 mới chạy được make
cp .env.example .env
docker compose up -d     # Postgres :5432
make migrate-up
make dev                 # http://localhost:8080
curl localhost:8080/health
```

### Chạy API bằng Docker (không cần cài Go)

Dành cho người chỉ làm frontend, hoặc muốn chạy cả hệ thống bằng Docker:

```bash
docker compose up -d                     # Postgres
make migrate-up                          # tạo schema (một lần)
docker compose --profile app up -d --build   # build image và chạy API: http://localhost:8080
```

- `docker compose up -d` thường vẫn chỉ bật Postgres; API nằm trong profile `app`.
- API trong container nối `postgres:5432` (compose tự dựng `DATABASE_URL`), không dùng `DATABASE_URL` trong `.env`. Cổng host lấy từ `PORT` (mặc định 8080), nên tắt `make dev` trước khi chạy.
- Sửa code Go thì build lại: `docker compose --profile app up -d --build api`. Muốn hot reload khi sửa backend thì dùng `make dev`.
- Xem log: `docker compose logs -f api`. Dừng: `docker compose --profile app stop api`.

## API docs (Swagger)

Bật cùng API: chạy `make dev` rồi mở **http://localhost:8080/swagger/index.html** (cổng theo `PORT`; URL cũng được log khi API khởi động). Bấm **Try it out** để gọi thử từng route. Đăng ký một tài khoản, workspace Personal được tạo sẵn; lấy id từ `GET /me`.

- **Session (cookie):** gọi `POST /auth/register` hoặc `POST /auth/login` ngay trên trang Swagger, trình duyệt tự gửi cookie `nodus_session` cho các route sau. Swagger 2.0 không khai báo được cookie nên không có nút Authorize cho session.
- **PAT (Bearer):** tạo token bằng `POST /tokens`, bấm **Authorize** và nhập `Bearer nod_…`. Chỉ các route có biểu tượng ổ khóa (API docs và `GET /workspaces`) nhận PAT; route khác trả `403`.
- **Safari và `http://localhost`:** cookie `nodus_session` có cờ `Secure`. Chrome và Firefox chấp nhận cookie `Secure` trên `http://localhost`, Safari thì không, nên trên Safari đăng nhập xong vẫn bị `401`. Khi dev, dùng Chrome hoặc Firefox (hoặc chạy API qua HTTPS).

Sau khi sửa route, request hoặc response type, sinh lại docs rồi commit `internal/apidocs/` (file sinh ra, không sửa tay):

```bash
make swagger
```

Mỗi handler cần annotation `@Summary`, `@Tags`, `@Param`, `@Success`, `@Failure`, `@Router` (xem `internal/modules/folder/handler.go`).

## Env

| Biến | Ghi chú |
| --- | --- |
| `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` | Container Postgres |
| `POSTGRES_PORT` | Cổng host của container, mặc định `5432`. Đổi khi máy đã có Postgres chiếm 5432 (nhớ đổi cổng trong `DATABASE_URL`) |
| `DATABASE_URL` | API kết nối DB |
| `PORT` | Mặc định `8080` |
| `ALLOWED_ORIGIN` | Frontend gọi API (`http://localhost:4000`) |
| `TRUSTED_PROXIES` | Không bắt buộc. Danh sách IP hoặc CIDR của reverse proxy, cách nhau bởi dấu phẩy, mà API tin header `X-Forwarded-For`. Để trống (mặc định): không tin proxy nào, IP client là IP của kết nối. Chạy sau proxy mà không khai báo thì mọi client chung một IP, và giới hạn đăng nhập theo IP áp cho tất cả |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM` | Gửi link xác minh email và đặt lại mật khẩu. STARTTLS bắt buộc (server không có STARTTLS bị từ chối, trừ `localhost`, vd. Mailpit), `SMTP_PORT` mặc định `587` (không hỗ trợ cổng 465). Có `SMTP_HOST` thì bắt buộc `SMTP_FROM` (vd. `Nodus <no-reply@example.com>`). Để trống `SMTP_HOST` (dev): email, kể cả link, chỉ ghi ra log của API |
| `API_URL`, `GITHUB_CLIENT_ID`, `GITHUB_CLIENT_SECRET`, `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `GITLAB_CLIENT_ID`, `GITLAB_CLIENT_SECRET` | Đăng nhập OAuth. Provider không có client ID thì tắt; có thì bắt buộc secret và `API_URL` (URL công khai của API). Callback đăng ký ở provider: `<API_URL>/auth/<github\|google\|gitlab>/callback` |
| `GIN_MODE=release` | Production |

## Schema changes

```bash
# 1. Sửa internal/db/models.go

# 2. Sinh migration
make migrate-diff NAME=add_note_position

# 3. Review SQL, nếu sửa tay thì chạy:
make migrate-hash

# 4. Apply
make migrate-up

# Rollback (đã push): revert model rồi sinh migration mới
make migrate-diff NAME=revert_note_position

# Rollback (chỉ local): xem SQL trước rồi mới chạy
make migrate-down-plan N=1
make migrate-down N=1
```

## MCP server

```bash
# 1. Build (build lại khi sửa cmd/mcp hoặc models)
go build -o bin/nodus-mcp ./cmd/mcp

# 2. Thêm vào Claude Code (API phải đang chạy)
claude mcp add nodus -e NODUS_API_BASE=http://localhost:8080 -- "$(pwd)/bin/nodus-mcp"
```

## Commands

| Lệnh | Việc |
| --- | --- |
| `make dev` | API + hot reload (Air) |
| `make migrate-diff NAME=<name>` | Sinh migration từ models |
| `make migrate-up` | Apply migration |
| `make migrate-status` | Trạng thái migration |
| `make migrate-hash` | Cập nhật `atlas.sum` sau khi sửa tay |
| `make migrate-down-plan N=1` | Xem SQL rollback |
| `make migrate-down N=1` | Rollback (chỉ local) |
| `make migrate-clean` | Xóa container Atlas bị sót |
| `go vet ./...` | Static check |
