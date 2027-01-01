# ADR-002 — Cơ chế xác thực

> Trạng thái: **Đã chốt** — 2026-11-07 (chuyển từ [[FRD-account]]; quyết định gốc ở [[ADR-001-tech-stack]]). Cập nhật 2026-11-21: kiểm tra `Origin` cả ở route public, kiểm tra scope của PAT trong `canAccess`, xóa workspace cascade. Cập nhật 2026-12-01 (hardening sau PR #20): PAT bị chặn mặc định, ngưỡng rate limit, trusted proxies, giới hạn argon2 chạy song song, job dọn session. Cập nhật 2026-12-03: workspace cá nhân không xóa được, không thêm member (NOD-90). Cập nhật 2026-12-15: xác minh email và đặt lại mật khẩu qua SMTP; chặn tài khoản chưa xác minh (cả session lẫn PAT), đặt lại mật khẩu thu hồi PAT. Cập nhật 2026-12-29 (NOD-93): xác thực lại bằng provider, đặt lại mật khẩu gỡ provider, lỗi callback chuyển về app. Yêu cầu người dùng thấy xem [[FRD-account]].

## Quyết định

**Session cho trình duyệt, PAT cho công cụ, JWT chỉ dùng nội bộ giữa service.**

| Client | Cách xác thực |
| --- | --- |
| Web | Session ID ngẫu nhiên trong cookie `nodus_session` (`httpOnly; Secure; SameSite=Lax`); bảng `sessions` lưu bản băm, thiết bị/IP, hết hạn sau 14 ngày không dùng (tính từ `last_used_at`) và tối đa 30 ngày (`expires_at`) |
| MCP local, remote MCP, CLI | Personal access token (PAT): `nod_` + 32 byte ngẫu nhiên base64url (prefix để công cụ quét secret nhận ra), lưu bản băm SHA-256, **một** phạm vi quyền (`docs:read` hoặc `docs:write`, `docs:write` gồm đọc; cột `scope text` kèm CHECK), thu hồi được, ghi lần dùng cuối. Remote MCP gửi PAT dạng bearer; OAuth 2.1 theo đặc tả MCP làm sau |
| Service nội bộ (khi tách) | JWT sống ngắn do API Go cấp, có `aud` theo service, ký bất đối xứng + JWKS |

## Quy tắc

- Auth middleware quy mọi loại thông tin xác thực về một `Principal` (`userId`, `scopes`, `authMethod`); handler chỉ làm việc với `Principal`.
- Token sinh từ nguồn ngẫu nhiên an toàn (≥ 32 byte), chỉ lưu bản băm SHA-256 (đã ngẫu nhiên nên không cần băm chậm; mỗi request đều phải tra token). `last_used_at` của session và PAT chỉ ghi khi lần ghi trước cách quá 1 phút; ghi lỗi thì log rồi bỏ qua, request vẫn thành công. Header `Authorization`: tên scheme `Bearer` không phân biệt hoa thường (RFC 7235).
- Mật khẩu băm bằng **argon2id** (khởi điểm `m=19MiB, t=2, p=1` theo OWASP), lưu dạng PHC string (`$argon2id$v=19$m=…,t=…,p=…$salt$hash`) để đổi tham số sau này không làm hỏng hash cũ. `users.password_hash` nullable cho tài khoản chỉ đăng nhập bằng OAuth. Mật khẩu 12–64 ký tự, không ép quy tắc thành phần, chặn danh sách mật khẩu phổ biến (list nhúng trong code); sai → `400 invalid_params`. Mật khẩu chuẩn hóa **NFC** trước khi kiểm tra và băm (đăng ký, đăng nhập, xác thực lại). Tối đa **4** lần argon2 chạy cùng lúc (mỗi lần 19 MiB); lần thứ 5 chờ slot trống hoặc bỏ cuộc theo context của request.
- Đăng nhập với email không tồn tại (hoặc tài khoản không có mật khẩu) vẫn chạy argon2 trên một hash giả, để thời gian phản hồi không cho biết email nào đã có tài khoản.
- Phân quyền theo `Principal`: **PAT bị chặn mặc định**. Chỉ các route trong danh sách `tokenRoutes` (module `auth`: API docs và `GET /workspaces`) nhận PAT; mọi route khác trả `403 forbidden` cho PAT, nên route mới quên khai báo thì đóng với PAT (fail closed). Thứ tự lỗi `401` → `404` → `403` xem [[FRD-account]]; vì thế scope của PAT không kiểm tra ở auth middleware mà trong `canAccess`, sau bước membership (xem dưới).
- Email chưa xác minh: `Principal` mang thêm `EmailVerified`, đọc cùng lúc tra session/PAT (JOIN `users`, không thêm query). Auth middleware trả `403 email_not_verified` cho **mọi loại xác thực**, session lẫn PAT, trừ `unverifiedRoutes` (`GET /me`, `/auth/logout`, `/auth/logout-all`, `/auth/verify-email/resend`); kiểm tra sau `401` và sau chặn PAT theo route, trước bước membership. Chặn cả PAT dù tài khoản chưa xác minh không tạo được PAT: một quy tắc duy nhất, và PAT tự bị chặn nếu sau này email đổi mà chưa xác minh lại.
- Link qua email (bảng `email_tokens`, `kind` = `verify` 24 giờ | `reset` 1 giờ): token như session (32 byte ngẫu nhiên, lưu SHA-256). Tạo link mới thì đánh dấu đã dùng các link còn mở cùng loại của user. Dùng link bằng **một câu UPDATE có điều kiện** (`used_at IS NULL AND expires_at > now`, kiểm tra `RowsAffected`), nên hai request cùng link chỉ một cái qua. Link sai, hết hạn, đã dùng đều trả `400 invalid_token`. Link trỏ tới trang FE (`ALLOWED_ORIGIN/verify-email?token=…`, `/reset-password?token=…`), FE gọi `POST`: không dùng link `GET` vì trình quét link trong email sẽ dùng mất token. Job mỗi giờ xóa link đã dùng hoặc hết hạn.
- Gửi email qua SMTP (`net/smtp`, STARTTLS cổng 587; không hỗ trợ TLS ngầm cổng 465). **STARTTLS bắt buộc**: server không có STARTTLS thì từ chối gửi (lỗi ghi log), trừ host loopback (`localhost`, `127.0.0.1`, `::1`, cho Mailpit khi dev), vì email chứa link dùng một lần không được đi qua mạng ở dạng plaintext (kể cả khi kẻ đứng giữa xóa `STARTTLS` khỏi trả lời của server). Cấu hình cấu hình `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM`; không đặt `SMTP_HOST` thì chỉ ghi email ra log (dev). Gửi **sau khi trả lời request**, timeout 15 giây; lỗi chỉ ghi log, người dùng gửi lại được. `POST /auth/password/forgot` trước khi trả `204` chỉ đếm rate limit; mọi việc phụ thuộc email có tài khoản hay không (tra user, tạo link, gửi) chạy trong goroutine sau khi trả lời, nên thời gian trả lời như nhau với mọi email.
- Rate limit lưu trong bộ nhớ (hiện chỉ chạy một instance; chuyển sang kho dùng chung khi chạy nhiều instance), **cửa sổ cố định** (fixed window). Mọi lần thử đều được đếm (đếm và kiểm tra trong một thao tác, request song song không vượt được ngưỡng); thành công thì reset bộ đếm của chính key đó (email, user). Theo IP thì không reset: đăng nhập thành công chỉ hoàn lại đúng lượt của nó, nên nhiều user sau cùng một NAT không bị chặn vì các lần đăng nhập đúng, còn các lần sai vẫn được giữ. Đăng nhập kiểm tra IP trước: IP đã bị chặn thì không đếm theo email.

  | Limiter | Ngưỡng |
  | --- | --- |
  | Đăng nhập theo email | 5 lần / 15 phút |
  | Đăng nhập theo IP | 20 lần / 15 phút |
  | Đăng ký theo IP | 10 lần / giờ |
  | Sai mật khẩu khi tạo PAT, theo user | 5 lần / 15 phút |
  | Thêm member, theo owner (chống dò email) | 20 lần / 15 phút |
  | Gửi lại link xác minh, theo user | 3 lần / giờ |
  | Quên mật khẩu, theo IP | 10 lần / giờ |
  | Quên mật khẩu, theo email | 3 lần / giờ |

  Quá ngưỡng → `429 rate_limited`.
- IP của client: API mặc định **không tin proxy nào** (bỏ qua `X-Forwarded-For`), nên client không tự đổi được IP để né limiter theo IP. Chạy sau reverse proxy thì khai báo địa chỉ proxy trong `TRUSTED_PROXIES`; nếu không, mọi client trông như cùng một IP.
- Đăng nhập xong luôn cấp session mới (chống session fixation), và xóa session cũ mà cookie của trình duyệt đang giữ. `sessions.user_agent` cắt còn 255 ký tự. Session hết hạn hoặc quá 14 ngày không dùng bị xóa khi user đăng nhập lại, và bởi job chạy mỗi giờ (index `sessions.expires_at`).
- CSRF: `SameSite=Lax` + kiểm tra `Origin` cho mọi request thay đổi dữ liệu, **kể cả route public** (`/auth/login`, `/auth/register`, chống login CSRF): chỉ nhận `ALLOWED_ORIGIN` hoặc chính host của API (Swagger UI); request không có `Origin` (curl, MCP, script) đi qua. Kiểm tra nằm trong auth middleware, không dựa vào lớp CORS; FE và BE cùng site (`app.` / `api.` cùng tên miền).
- Xác thực lại cho thao tác nhạy cảm: đổi mật khẩu, gắn/gỡ phương thức đăng nhập, xóa tài khoản, tạo PAT.
- Đặt lại mật khẩu (qua link email) trong **một transaction**: đổi hash, xóa mọi session, **thu hồi mọi PAT** (`revoked_at`), **gỡ mọi provider đã gắn** (kẻ biết mật khẩu gắn được provider của họ), đặt `email_verified_at` nếu chưa có (dùng được link nghĩa là sở hữu email); không tự đăng nhập. Đây là đường lấy lại tài khoản bị chiếm, mà kẻ biết mật khẩu tạo được PAT. Đổi mật khẩu khi đang đăng nhập (có xác thực lại) giữ PAT. `logout-all` không thu hồi PAT. Tài khoản không có mật khẩu (chỉ OAuth) không nhận link đặt lại: đặt lại sẽ thêm phương thức đăng nhập mà không xác thực lại.
- Nhật ký bảo mật: đăng nhập, đăng xuất, tạo/thu hồi PAT, đổi mật khẩu (chưa làm ở lõi tài khoản, làm sau).
- Secret lưu ở server (refresh token Google Drive; API key BYOK nếu [[FRD-ai-chat]] chọn lưu ở server) mã hóa khi lưu (envelope encryption, khóa chính ngoài DB).
- Chủ sở hữu dữ liệu là **workspace**: một user thuộc nhiều workspace, một workspace có nhiều user (bảng thành viên với role `owner`/`member`); mỗi tài khoản mới tự có một workspace cá nhân. Workspace cá nhân đánh dấu bằng cột `workspaces.personal_for_user_id` (FK tới `users`, unique, cascade): không xóa được, không thêm member (API trả `409 personal_workspace`, kiểm tra sau bước owner nên người ngoài vẫn nhận `404`), để tài khoản không bao giờ còn 0 workspace. Mọi bảng của người dùng mang `workspace_id` và lọc qua một scope chung ([[ADR-001-tech-stack]] mục 6).
- Quyền đọc/ghi tài liệu đi qua **một hàm kiểm tra duy nhất** `canAccess(principal, workspaceID, write)`: không phải member → `404 workspace_not_found`; `write` mà PAT chỉ có `docs:read` → `403 insufficient_scope`. Route có `:workspaceId` gọi hàm này qua middleware theo route; route theo id (`/docs/:id`, `/folders/:id`, `move`, `links`, `export`…) để service tra `workspace_id` từ dòng rồi gọi hàm này. Mọi route ghi tài liệu phải gọi với `write = true`, vì auth middleware không còn tự chặn `docs:read` ghi. Hiện hàm chỉ trả lời "là thành viên workspace"; [[FRD-share]] mở rộng sau mà không sửa từng truy vấn. Mọi transaction ghi cây khóa dòng `workspaces` để serial hóa ghi trong một workspace.
- Xóa workspace xóa luôn folder, doc, link bên trong: FK `workspace_id` của `folders` và `docs` là `ON DELETE CASCADE` (`doc_links` cascade theo `docs`), `workspace_members` cũng cascade. Chống xóa nhầm ở giao diện (gõ lại tên workspace), không chặn ở API, trừ workspace cá nhân.
- Cách API biết workspace: route cần workspace mà không có dòng nào để suy ra (`tree`, tạo doc/folder) đặt id trong path (`/workspaces/:workspaceId/…`); route theo id (`/docs/:id`, `/folders/:id`, `move`) suy workspace từ chính dòng đó rồi kiểm tra member. Không dùng header `X-Workspace-Id`: path mở rộng được khi workspace thêm tài nguyên.

## OAuth Google / GitHub / GitLab

- Luồng Authorization Code + PKCE, do Go xử lý: `GET /auth/:provider/start` → provider → `GET /auth/:provider/callback` → tạo session → redirect về app (chỉ tới domain trong danh sách cho phép).
- `state` + PKCE verifier lưu trong cookie tạm 10 phút; client secret chỉ ở Go.
- Google, GitLab: OIDC, xác minh ID token, khóa định danh `sub`. GitHub: `GET /user` + `GET /user/emails` (email chính, đã xác minh), khóa định danh `id` dạng số (không dùng username).
- ID token lấy thẳng từ token endpoint qua TLS nên kiểm tra claim (`iss`, `aud`, `exp`, `nonce`), không kiểm tra chữ ký (OpenID Connect Core 3.1.3.7).
- Cookie của luồng (`nodus_oauth`) có chữ ký HMAC, khóa sinh lúc khởi động và nằm trong bộ nhớ: khởi động lại chỉ làm hỏng luồng đang dở; chạy nhiều instance thì cần khóa chung.
- Tài khoản không có mật khẩu xác thực lại bằng provider đã gắn: callback cấp cookie có chữ ký `nodus_reauth`, 10 phút, gắn với user và session.
- Callback do trình duyệt mở nên lỗi chuyển về app kèm `?error=<code>`. Log request bỏ query string (có `code` và `state`).
- Scope đăng nhập không gồm Drive; "Kết nối Google Drive" xin `drive.file` riêng ([[FRD-storage]]).

## Dữ liệu cũ

Dữ liệu hiện có (chưa có chủ) chỉ là dữ liệu demo: migration thêm `workspace_id` **xóa dữ liệu cũ**, không gán cho tài khoản nào. Workspace seed `Default` (`00000000-0000-0000-0000-000000000001`, tạo ở migration `folder_doc_tree` khi chưa có tài khoản) cùng mọi folder/doc trong đó bị xóa ở migration bật kiểm tra quyền theo workspace (NOD-63).
