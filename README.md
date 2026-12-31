# AISweep 1.0.1

**AISweep** giúp bạn xem dung lượng, tìm, sao lưu và dọn lịch sử hội thoại của các trợ lý lập trình AI trên Windows và Linux. Một tệp chạy duy nhất có cả giao diện web cục bộ và CLI. Dữ liệu được xử lý trên máy. Dùng tài khoản của bạn, không cần Administrator hay sudo.

## Mở giao diện web

| | Windows x64 | Linux x64 |
|---|---|---|
| Tải bản chạy trực tiếp | [aisweep.exe](./aisweep.exe) | [aisweep](./aisweep) |
| Mở giao diện | `.\aisweep.exe -web` | `chmod +x ./aisweep && ./aisweep -web` |
| Xem bằng terminal | `.\aisweep.exe` | `./aisweep` |

Giữ terminal mở trong khi dùng. Nếu trình duyệt không tự mở, sao chép URL đầy đủ từ terminal. Dùng `-web -no-open` để chỉ in URL. Mỗi lần chạy dùng một cổng ngẫu nhiên trên 127.0.0.1 và khóa riêng. Không chia sẻ đường dẫn. Đóng tab không dừng máy chủ, hãy nhấn **Ctrl+C** trong terminal.

1. Chọn công cụ hoặc tìm theo ID, tiêu đề có sẵn và đường dẫn. Lọc theo ngày, kích thước và thứ tự. Khi đổi bộ lọc, lựa chọn sẽ được đặt lại.
2. Bấm vào dòng để đọc tối đa 32 KiB đầu của bản ghi văn bản. Tệp Protobuf chỉ hiển thị đường dẫn.
3. Đánh dấu các tệp cần xử lý rồi chọn **Sao lưu**, **Sao lưu và xóa** hoặc **Xóa ngay**. Xóa ngay sẽ xóa vĩnh viễn sau khi xác nhận, không tạo ZIP và vẫn bảo vệ tệp vừa ghi trong 10 phút. Kiểm tra danh sách trước khi xác nhận.
4. Vào **Bản sao lưu** để khôi phục. Mở **Nguồn khác** để xem bản ghi bổ sung, cache và nhật ký.

Các phiên do OpenCode và Devin quản lý được tính riêng. Bấm vào từng dòng để xóa qua CLI gốc. Các phiên này không hỗ trợ ZIP. OpenCode xóa cả phiên con. Những CLI bên ngoài có thể có kết nối mạng và phạm vi theo thư mục làm việc riêng.

## Sao lưu và bảo vệ dữ liệu

Bản ZIP **không mã hóa**, có thể chứa mã nguồn và thông tin riêng tư. AISweep lưu vào `~/.aisweep/backups`, kiểm tra ZIP trước khi xóa, giữ nguyên bản sao lưu cho đến khi bạn tự xóa. ZIP vẫn chiếm dung lượng đĩa. Khôi phục dùng thư mục cấu hình hiện tại, tránh đổi biến môi trường giữa lúc sao lưu và khôi phục. Chỉ dùng ZIP do bạn tạo. Khi gặp tệp khác nội dung, quá trình dừng và không ghi đè tệp đó. Các tệp đã xử lý trước lỗi vẫn giữ trạng thái mới.

Đóng ứng dụng đang làm việc trước khi dọn. Quy trình sao lưu kèm xóa bảo vệ tệp vừa ghi trong 10 phút. Đây là bộ lọc theo thời gian, không thể xác định chắc chắn phiên đang hoạt động. Nếu thiếu quyền, kiểm tra chủ sở hữu tệp và ứng dụng đang giữ tệp.

> [!WARNING]
> CLI `aisweep -delete` không có bộ lọc sẽ xóa mọi phiên nhận diện được trong 11 nguồn mặc định, gồm phiên mới và lưu trữ, **không xác nhận, không sao lưu và không áp dụng giới hạn 10 phút**. Chạy xem trước bằng cùng bộ lọc trước khi xóa.

## CLI

Trên Windows PowerShell thay `./aisweep` bằng `.\aisweep.exe`.

```sh
./aisweep -h
./aisweep -json
./aisweep -tui
./aisweep -tool codex -days 30 -min-mib 5 -keep 10
./aisweep -tool claude -days 60 -backup
./aisweep -tool claude -days 60 -backup -delete
./aisweep -list-backups
./aisweep -restore aisweep-20261231T120000-123456.zip
./aisweep -tool devin
./aisweep -tool opencode
```

Thay tên ZIP bằng tên thực tế trong danh sách. `-tui` cho phép nhập số thứ tự, sau đó nhập BACKUP hoặc DELETE. `-json` xuất danh sách, không xuất nội dung hội thoại. `-keep N` giữ lại N tệp mới nhất mỗi công cụ sau khi lọc theo ngày và ID, rồi mới lọc dung lượng. Các bộ lọc tệp, sao lưu và chế độ tương tác bỏ qua hai CLI ngoài. Dùng `-tool files` cho 9 nguồn tệp mặc định. Dùng `-id` cùng `-tool` để tránh trùng ID.

## Nguồn bổ sung

Chỉ quét khi chọn **Nguồn khác** hoặc chỉ định riêng `-tool`. Các mẫu đường dẫn này đã kiểm thử bằng dữ liệu mô phỏng. Khả năng nhận diện phụ thuộc phiên bản và hồ sơ ứng dụng.

| Tham số | Phạm vi |
|---|---|
| `cline`, `roo`, `kilo` | api_conversation_history.json của tác vụ trong VS Code globalStorage |
| `vscode`, `vscode-insiders`, `vscodium`, `windsurf`, `trae` | Tệp UUID.json hoặc UUID.jsonl trong workspaceStorage/*/chatSessions của từng trình soạn thảo. Không bao gồm cơ sở dữ liệu trò chuyện riêng của nhà cung cấp |
| `openclaw`, `droid` | Tệp phiên UUID.jsonl trong thư mục agent hoặc project |
| `claude-debug`, `claude-cache`, `codex-log` | Nhật ký debug Claude, văn bản trong paste-cache hoặc codex-tui.log tại đường dẫn mặc định. Dọn paste-cache có thể làm mất nội dung được tham chiếu từ phiên khác |

## Cài đặt và tự động hóa tùy chọn

Có thể dùng trực tiếp binary. Để tạo lối tắt trong menu ứng dụng, đặt script cài đặt cùng thư mục binary rồi chạy `.\install.ps1` hoặc `sh install.sh`. Chạy lại với bản tải mới để cập nhật. Không tự tải bản cập nhật từ xa.

Chỉ nếu muốn dọn tự động, chạy `.\install.ps1 -Weekly` hoặc `sh install.sh --weekly`. Lịch chạy Chủ nhật lúc 10 giờ theo giờ máy, dùng Windows Task Scheduler hoặc systemd user. Quy tắc là `-tool files -days 90 -keep 10 -backup -delete`. Xem trước bằng cách bỏ hai cờ cuối. Kiểm tra dung lượng thư mục ZIP định kỳ. Tắt lịch bằng `Disable-ScheduledTask -TaskName 'AISweep weekly cleanup'` hoặc `systemctl --user disable --now aisweep.timer`.


## Phạm vi

~ là thư mục người dùng. Gemini dùng 8 ký tự ID trong tên tệp. Các nguồn tệp còn lại dùng UUID.

- [Devin CLI](https://docs.devin.ai/cli/reference/commands) cần devin trong PATH. Xem bằng `aisweep.exe -tool devin`. Dùng `-tool devin -id ID -delete` để xóa một phiên. Chương trình đọc `devin list --format json` theo thư mục hiện tại và gọi [devin rm ID --force](https://cognitionai.mintlify.app/cli/changelog/stable) cho mỗi ID. Không gọi Devin Cloud. Phiên đang mở có thể bị CLI từ chối xóa. Không hỗ trợ -days dương.
- [Gemini CLI](https://geminicli.com/docs/cli/session-management/) dùng `-tool gemini` cho ~/.gemini/tmp/*/chats/session-YYYY-MM-DDTHH-MM-xxxxxxxx.json hoặc .jsonl.
- [GitHub Copilot CLI](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-config-dir-reference) dùng `-tool copilot` cho ~/.copilot/session-state/UUID/events.jsonl. Hỗ trợ COPILOT_HOME. Giữ lại các tệp khác của phiên.
- [Cursor](https://github.com/OpenSessionLog/opensessionlog/issues/16) dùng `-tool cursor` cho ~/.cursor/projects/*/agent-transcripts/UUID/UUID.jsonl với hai UUID trùng nhau. Chỉ xóa bản ghi, không chỉnh SQLite.
- [Continue](https://github.com/continuedev/continue/blob/main/extensions/cli/src/session.ts) dùng `-tool continue` cho ~/.continue/sessions/UUID.json.
- [Pi](https://github.com/pi0/pi-mono/blob/main/packages/coding-agent/docs/session-format.md) dùng `-tool pi` cho ~/.pi/agent/sessions/*/timestamp_UUID.jsonl. Hỗ trợ PI_CODING_AGENT_DIR.
- [Qwen Code](https://github.com/QwenLM/qwen-code/discussions/10579) dùng `-tool qwen` cho ~/.qwen/projects/*/chats/UUID.jsonl và chats/archive/UUID.jsonl.
- [Claude Code](https://code.claude.com/docs/en/how-claude-code-works) dùng ~/.claude/projects/<project>/<UUID>.jsonl. Hỗ trợ CLAUDE_CONFIG_DIR. Giữ lại thư mục phụ, bộ nhớ và lịch sử chung.
- [Codex](https://github.com/openai/codex/issues/27207) dùng ~/.codex/sessions/YYYY/MM/DD/rollout-<timestamp>-<UUID>.jsonl và ~/.codex/archived_sessions/ với cùng tên tệp. Hỗ trợ CODEX_HOME.
- [Antigravity](https://vshulcz.github.io/deja-vu/guide/delete-antigravity-history.html) chỉ hỗ trợ ~/.gemini/antigravity/conversations/<UUID>.pb. Bỏ qua .db, brain và hồ sơ khác.
- [OpenCode](https://opencode.ai/docs/cli/commands) cần lệnh opencode trong PATH hỗ trợ session list --format json và session delete. Phạm vi theo CLI tại thư mục hiện hành. Nếu không có -id, chương trình xử lý mọi ID mà CLI liệt kê. Xóa bao gồm cả phiên con kể cả phiên mới. Không hỗ trợ -days. Danh sách xem trước không liệt kê riêng các phiên con sẽ bị xóa.

Xóa tệp hội thoại có thể khiến phiên không mở lại được dù tên vẫn hiện trong giao diện. Công cụ không sửa chỉ mục, không xóa dữ liệu đám mây hay bảo đảm xóa mọi dấu vết. Kết quả 0 cũng có thể do cấu trúc lưu trữ khác phiên bản.

## Biên dịch trên hệ điều hành đang dùng

Cần Go 1.25 trở lên. AISweep chỉ dùng thư viện chuẩn của Go.

```sh
go test ./...
go vet ./...
go build .
```
