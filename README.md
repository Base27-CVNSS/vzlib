# VZLIB – Công cụ thư viện sách tiếng Việt

<p align="center"><img src="docs/logo-light-theme.svg" alt="zlib" width="260"></p>

Tiếng Việt | [English](README.en.md) | [简体中文](README.zh.md)

VZLIB là bản Việt hóa của [heartleo/zlib](https://github.com/heartleo/zlib), ứng dụng Go cung cấp CLI và giao diện tương tác trong terminal để quản lý sách điện tử. Các phần giao diện chính dùng tiếng Việt **không dấu**, phù hợp với CMD trên Windows. Chỉ sử dụng tài liệu mà bạn có quyền truy cập, lưu trữ hoặc chia sẻ.

## Tính năng

- Tìm kiếm theo tựa sách, tác giả, ISBN; lọc năm, ngôn ngữ, định dạng.
- Duyệt sách đã lưu, đề xuất, sách phổ biến và lịch sử.
- Xem thông tin tài khoản, hạn mức và quản lý thư mục.
- Tra cứu, chỉnh sửa siêu dữ liệu và bìa sách; hỗ trợ Kindle, WeRead, OPDS.
- Giao diện tương tác TUI, chủ đề màu, cấu hình, MCP cho AI Agent.
- Giữ nguyên tên lệnh và tham số gốc cũng như cấu trúc JSON/MCP.

## Cài đặt bản Việt hóa từ mã nguồn

Cần Go đúng phiên bản ghi trong [go.mod](go.mod). Mở CMD tại thư mục mã nguồn.

```bat
go build -o zlib.exe ./cmd/zlib
zlib.exe --help
```

Đặt `VZLIB.cmd` cùng thư mục với `zlib.exe`. Bấm đúp vào `VZLIB.cmd` để mở CMD và chạy giao diện tương tác bằng tiếng Việt không dấu. Không cần chạy với quyền Administrator.

Nếu chưa có kho mã nguồn, tải ZIP từ [GitHub VZLIB](https://github.com/Base27-CVNSS/vzlib) hoặc dùng Git:

```bat
git clone https://github.com/Base27-CVNSS/vzlib.git
cd vzlib
go build -o zlib.exe ./cmd/zlib
VZLIB.cmd
```

Trên macOS / Linux, có thể biên dịch bằng `go build -o zlib ./cmd/zlib` và chạy `./zlib tui`.

## Sử dụng

Tên lệnh không thay đổi để chương trình cũ không bị lỗi. Chạy `zlib --help` để xem tùy chọn hoặc `zlib tui` để mở giao diện terminal. Đăng nhập bằng tài khoản hợp lệ của bạn khi ứng dụng yêu cầu.

| Nghiệp vụ | Lệnh |
| --- | --- |
| Trợ giúp | `zlib --help` |
| Phiên bản | `zlib version` |
| Giao diện tương tác | `zlib tui` |
| Đăng nhập / đăng xuất | `zlib login` / `zlib logout` |
| Tìm kiếm | `zlib search --help` |
| Sách đã lưu | `zlib favorites` |
| Gợi ý | `zlib recommended` |
| Sách phổ biến | `zlib most-popular` |
| Lịch sử | `zlib history` |
| Tài khoản | `zlib profile` |
| Thiết lập | `zlib config` |
| Siêu dữ liệu sách | `zlib meta --help` |
| Màu giao diện | `zlib theme` |
| Hỗ trợ Kindle | `zlib kindle --help` |
| Hỗ trợ WeRead | `zlib weread --help` |
| MCP | `zlib mcp --help` |
| OPDS | `zlib opds --help` |

### Phím tắt TUI

| Phím | Tác dụng |
| --- | --- |
| `/` | Mở danh sách lệnh |
| Mũi tên lên/xuống | Di chuyển lựa chọn |
| Mũi tên trái/phải | Chuyển trang |
| `Enter` | Xác nhận |
| `Ctrl+F` | Thay đổi tìm kiếm |
| `Esc` | Quay lại |
| `/quit` | Thoát |

### Chuyển về tiếng Anh

Trên CMD, chạy:

```bat
set VZLIB_LANG=en
zlib.exe tui
```

Dùng `set VZLIB_LANG=vi` để trở về tiếng Việt. Trình khởi chạy `VZLIB.cmd` luôn chọn tiếng Việt.

Lưu ý: tiêu đề sách, tên tác giả, tên tệp, dữ liệu JSON và thông báo gốc từ máy chủ được giữ nguyên. Một số màn hình nâng cao và thông báo của thư viện phụ thuộc vẫn dùng tiếng Anh trong đợt Việt hóa đầu tiên.

## Tài liệu kỹ thuật

| Hướng dẫn | Nội dung |
| --- | --- |
| [Cài đặt](docs/installation.md) | Biên dịch, nâng cấp |
| [CLI](docs/usage.md) | Tham số và cách sử dụng |
| [TUI](docs/tui.md) | Các màn hình và phím tắt |
| [Cấu hình](docs/configuration.md) | Thiết lập thư mục, mạng |
| [Metadata](docs/metadata.md) | Tra cứu và chỉnh sửa thông tin |
| [Bìa sách](docs/covers.md) | Hiển thị ảnh bìa |
| [Chủ đề](docs/themes.md) | Màu giao diện |
| [Kindle](docs/kindle.md) | Gửi tệp |
| [WeRead](docs/weread.md) | Nhập tệp |
| [MCP](docs/mcp.md) | Kết nối AI Agent |
| [OPDS](docs/opds.md) | Danh mục |
| [Xử lý lỗi](docs/troubleshooting.md) | Khắc phục sự cố |

Các tài liệu kỹ thuật chi tiết trong thư mục `docs/` giữ tiếng Anh theo quy định của dự án gốc.

## Bảo mật và giấy phép

Không chia sẻ mật khẩu, cookie, khóa API hoặc tệp phiên đăng nhập khi báo lỗi. Gửi lỗi tại [Issues](https://github.com/Base27-CVNSS/vzlib/issues). Xem [chính sách bảo mật](.github/SECURITY.md).

Mã nguồn gốc: [heartleo/zlib](https://github.com/heartleo/zlib). Giấy phép [MIT](LICENSE).

**Chú ý:** các kênh cập nhật gốc như winget, Homebrew và `zlib update` có thể cài phiên bản upstream tiếng Anh; để giữ bản Việt hóa, hãy biên dịch từ mã của kho này.
