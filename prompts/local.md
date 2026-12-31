# Prompt chạy trên máy (Copilot trong WSL): trọn trang Cung Đường

Bạn làm một mình trong repo này, chạy lệnh và sửa file trực tiếp. Claude sẽ review PR.

## Bước 0: vào đúng repo
Repo: `tamjnhhien/cung-duong`. Mọi thứ nằm trong `./project` (hoặc `./projects` nếu đã có) tính từ thư mục đang mở terminal.

1. `gh auth status --hostname github.com` phải là tài khoản `tamjnhhien`. Khác hoặc chưa đăng nhập thì DỪNG và báo tôi.
2. Chạy:
   ```bash
   export GH_PAGER=cat GIT_PAGER=cat PAGER=cat      # không thì gh và git mở trình xem và treo terminal
   [ -d web-ci ] || { d=project; [ -d projects ] && d=projects; mkdir -p "$d" && cd "$d"; }
   for r in web-ci web-template; do if [ -d $r ]; then git -C $r pull --ff-only; else git clone https://github.com/tamjnhhien/$r; fi; done
   bash web-ci/tools/new_repo.sh travel cung-duong
   cd cung-duong
   ```
   `new_repo.sh` tạo repo, đặt email ẩn danh, bật Pages và chờ CI lần đầu. Repo có sẵn trên GitHub thì nó chỉ clone về, có sẵn trên máy thì nó giữ nguyên.
3. Thư mục có thay đổi chưa commit mà không phải của bạn thì DỪNG và hỏi tôi.
4. Dùng `gh pr create` để mở PR. Chờ CI bằng `gh run watch <id> --exit-status`, lấy id từ `gh api "repos/tamjnhhien/cung-duong/actions/runs?branch=<nhánh>&per_page=1" --jq '.workflow_runs[0].id'`. Đọc lỗi bằng `gh run view <id> --log-failed`. Bản `gh` trên máy có thể cũ, cờ nào không có thì dùng `gh api`.

## Việc cần làm
Đọc `AGENTS.md`, `docs/brief.md`, `contract/`, `docs/design/`. Bạn lo trọn trang này: lõi trong `core/`, giao diện trong `web/`.

**Mục tiêu đợt này, không làm hơn:** Một cung Sài Gòn – Đà Lạt có sẵn: kéo giờ xuất phát và giờ nghỉ, giờ tới từng chặng, màu trời và lời kết luận đổi theo

**Mở trang ra là làm được ngay:** Kéo giờ xuất phát.
**Tính năng chữ ký:** Thanh mặt trời: kéo giờ xuất phát, đoạn đường nào chạy trong bóng tối sẽ đổi màu. Mẫu đã vẽ sẵn thì làm luôn; chưa có thì chừa chỗ.

### Lõi
- Ngôn ngữ: Go. Cách chạy: Go tính đường, biên dịch sang WASM; script Go khác cắt dữ liệu bản đồ trong CI.
- Kiến trúc: Đồ thị đường bộ tính sẵn khi build, trình duyệt chỉ tìm đường.
- Mô hình dữ liệu: Waypoint, RoadEdge, Leg, RestStop, Daylight. Database (PostGIS) chưa làm ở đợt này; giữ dữ liệu trong bộ nhớ.
- Có `contract/core.d.ts` thì làm đúng theo nó; thấy sai thì ghi vào PR, không tự sửa. Chưa có thì đề xuất bản ngắn nhất rồi DỪNG chờ tôi duyệt.

Luật nghiệp vụ, mỗi luật liên quan tới lát cắt này cần ít nhất một test đúng và một test cố tình vi phạm:
1. Tổng giờ lái một ngày không vượt mức người dùng chọn
2. Cứ một chặng dài phải chèn điểm nghỉ
3. Cảnh báo khi giờ tới dự kiến sau hoàng hôn

### Giao diện
- Có `docs/design/mau.html` thì đó là chuẩn: mở trong trình duyệt, bấm hết, đọc `docs/design/README.md`. Dựng lại bằng Svelte + SVG (thêm MapLibre khi cần phóng to), giữ mọi điều "Phải giữ", rồi làm tốt hơn ở phần "Được làm tốt hơn". Chưa có mẫu thì vẽ 2 phác thảo khác hẳn nhau, chụp ảnh, rồi DỪNG để tôi chọn.
- Ẩn dụ: Bản đồ địa hình nổi và bầu trời một ngày đi đường. Che hết chữ vẫn phải đoán ra.
- Bố cục: Bản đồ địa hình tràn màn hình, dưới là mặt cắt độ cao nằm trên nền trời đổi màu theo giờ.
- Điều hướng: Không có menu, chỉ có hai thanh kéo.
- Font: Barlow Condensed, nạp đủ bộ chữ tiếng Việt.
- Màu nền, chữ, chính, nhấn: #b7c795 · #22302b · #e4572e · #ffd23f. Chỉ thêm sắc độ của chúng và các màu đã có trong mẫu. Chữ thường đạt tương phản 4,5:1.
- Chuyển động: Màu trời và màu đường đổi ngay khi kéo giờ. Tắt khi máy bật giảm chuyển động.
- Tham khảo: Komoot (mặt cắt độ cao gắn với bản đồ); Rome2Rio (so các phương án di chuyển). Ghi vào `docs/ux-notes.md` hai điều học được và một điều họ làm dở. Không chép logo, ảnh, chữ hay bố cục nguyên mẫu.

**Cấm:** Không làm trang danh sách khách sạn dạng thẻ

### Thứ tự
Làm trên nhánh `lat-cat-1` tạo từ `main`. Nếu đã có nhánh hoặc PR `core/lat-cat-1` hay `lat-cat-1` thì đọc và làm tiếp từ đó, không viết lại phần đã xong. **Xong mỗi bước thì commit và push ngay**, để mất phiên cũng không mất việc.

1. **Thử đường ống:** một hàm nhỏ nhất đi hết Go → `dist/core.js` → gọi được trong trình duyệt. Không thông sau 3 cách thử thì DỪNG, báo vướng ở đâu. Không lặng lẽ đổi sang ngôn ngữ khác.
2. **Test trước:** viết test luật nghiệp vụ, chạy và thấy đỏ.
3. **Lõi:** viết cho test xanh. Lõi không gọi giao diện, mạng hay đồng hồ hệ thống.
4. **Giao diện:** dựng theo mẫu, gọi lõi qua đúng một file `web/src/core-client`.
5. **Nối thật:** không còn dữ liệu giả nào thay cho lõi. `make setup`, `make check`, `make build` chạy được từ máy sạch; phiên bản ngôn ngữ khai trong `mise.toml`.
6. **Tự kiểm:** mở bản `dist/` ở 360px và 1360px, bấm hết thao tác, dùng thử bằng bàn phím, so với ảnh trong `docs/design/`, sửa lỗi console. Lưu ảnh vào `docs/shots/`.
7. **Mở PR** vào `main`. Mô tả gồm: đã làm gì; kết quả test dán nguyên văn; ảnh hai kích thước; chỗ khác mẫu và vì sao; chỗ chưa chắc; mục "Đáng học" gồm 3 đặc điểm của Go bạn đã dùng, chỉ đúng file và dòng, và viết bằng JavaScript thì khác thế nào.
8. **Chờ CI.** Đỏ thì đọc log và sửa. Đỏ quá 3 lần thì dừng, tóm tắt cho tôi.

Không tự merge, không `push --force`, không đụng repo khác, không đổi cài đặt repo. Không nói test đã qua nếu chưa chạy.
