# Cung Đường: Travel and Tourism

Lập cung phượt xe máy: đi đâu trước, nghỉ ở đâu, có kịp trước khi trời tối không.

> Sinh từ `web-ci/catalog`. Muốn đổi bản sắc thì sửa catalog rồi sinh lại, đừng sửa tay ở đây.

## Lát cắt đầu tiên (làm xong mới được mở rộng)
Một cung Sài Gòn – Đà Lạt có sẵn: kéo giờ xuất phát và giờ nghỉ, giờ tới từng chặng, màu trời và lời kết luận đổi theo

## Tính năng chữ ký
Thanh mặt trời: kéo giờ xuất phát, đoạn đường nào chạy trong bóng tối sẽ đổi màu

Hành động đầu tiên người dùng làm khi mở trang: **Kéo giờ xuất phát**.

## Business
Nền tảng du lịch ăn hoa hồng đặt chỗ. Giá trị thật nằm ở chỗ giúp người ta ra quyết định nhanh.

Luật nghiệp vụ, mỗi luật phải có ít nhất một test mang đúng tên luật:
1. Tổng giờ lái một ngày không vượt mức người dùng chọn
2. Cứ một chặng dài phải chèn điểm nghỉ
3. Cảnh báo khi giờ tới dự kiến sau hoàng hôn

Thuật ngữ cần học: TSP, Dijkstra và A*, Hoa hồng OTA, Mùa cao điểm

## Tính năng
- Kéo điểm dừng để đổi thứ tự
- Tự xếp thứ tự ngắn nhất
- Mặt cắt độ cao đèo
- Xuất GPX

## Kỹ thuật
| Phần | Chọn |
|---|---|
| Ngôn ngữ chính | Go |
| Frontend | Svelte + SVG (thêm MapLibre khi cần phóng to) |
| Backend | Go tính đường, biên dịch sang WASM; script Go khác cắt dữ liệu bản đồ trong CI |
| Nơi chạy | Trình duyệt, dữ liệu dựng sẵn trong Actions |
| Database | PostGIS |
| Mô hình dữ liệu | Waypoint, RoadEdge, Leg, RestStop, Daylight |
| Kiến trúc | Đồ thị đường bộ tính sẵn khi build, trình duyệt chỉ tìm đường |
| Dữ liệu | OpenStreetMap (ODbL), giờ mặt trời tự tính |

## Thiết kế
| Phần | Chọn |
|---|---|
| Ẩn dụ | Bản đồ địa hình nổi và bầu trời một ngày đi đường |
| Bố cục | Bản đồ địa hình tràn màn hình, dưới là mặt cắt độ cao nằm trên nền trời đổi màu theo giờ |
| Điều hướng | Không có menu, chỉ có hai thanh kéo |
| Font | Barlow Condensed |
| Màu nền, chữ, chính, nhấn | #b7c795 · #22302b · #e4572e · #ffd23f |
| Chuyển động | Màu trời và màu đường đổi ngay khi kéo giờ |

Học UX từ: Komoot (mặt cắt độ cao gắn với bản đồ); Rome2Rio (so các phương án di chuyển)

## Cấm ở trang này
Không làm trang danh sách khách sạn dạng thẻ

## Học được gì
Goroutine, heap, benchmark, build WASM với Go
