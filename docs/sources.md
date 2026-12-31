# Nguồn dữ liệu và giấy phép

- **Ảnh nền địa hình (`dia-hinh.jpg`) và dữ liệu độ cao (`route.json`):** Dựng từ **AWS Terrain Tiles** (Mapzen / Tilezen Terrain Tiles trên AWS Open Data).
  - Nguồn dữ liệu độ cao tổng hợp từ: ArcticDEM, ETOPO1, EU-DEM, GMTED, LINZ, NED, SRTM (public domain / CC0 / OGL / các nguồn mở theo ghi nhận của Mapzen Terrain Tiles: https://github.com/tilezen/joerd/blob/master/docs/attribution.md).
- **Tuyến đường tham chiếu (Quốc lộ 20 Sài Gòn – Đà Lạt):** Dữ liệu địa lý tham chiếu từ **OpenStreetMap** (`© OpenStreetMap contributors`, giấy phép **ODbL 1.0** — https://www.openstreetmap.org/copyright).
- **Giờ mặt trời mọc / lặn:** Tự tính toán trong lõi Go theo công thức thiên văn NOAA (không gọi API ngoài).
- **Phông chữ:** Barlow Condensed và Barlow (SIL Open Font License 1.1, nạp qua Google Fonts với đầy đủ bộ chữ tiếng Việt).
