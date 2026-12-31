# AISweep

**AISweep (AI Session Sweeper)** là công cụ dòng lệnh giúp bạn tìm, xem và dọn lịch sử hội thoại của 11 trợ lý lập trình AI trên Windows và Linux. Bạn có thể xem các phiên đang chiếm bao nhiêu dung lượng trên máy rồi chọn xóa theo công cụ, ID phiên hoặc thời gian kể từ lần ghi tệp cuối cùng.

AISweep hỗ trợ Claude Code, Codex, Gemini CLI, GitHub Copilot CLI, Cursor, Continue, Pi, Qwen Code, Antigravity, Devin CLI và OpenCode.

## Bắt đầu nhanh

Tải [bản Windows x64](./aisweep.exe) hoặc [bản Linux x64](./aisweep). Bạn không cần cài Go khi dùng bản biên dịch sẵn.

| Mục đích | Windows PowerShell | Linux |
|---|---|---|
| Xem tất cả phiên tìm được | `.\aisweep.exe` | `./aisweep` |
| Xem các tệp hội thoại Codex cũ hơn 30 ngày | `.\aisweep.exe -tool codex -days 30` | `./aisweep -tool codex -days 30` |
| Xóa các tệp theo cùng bộ lọc | `.\aisweep.exe -tool codex -days 30 -delete` | `./aisweep -tool codex -days 30 -delete` |

Mặc định, AISweep chỉ hiển thị danh sách và tổng dung lượng tệp. Các phiên do Devin CLI và OpenCode liệt kê được đếm riêng. Với một số công cụ, AISweep chỉ xóa bản ghi hội thoại trên máy nên tên phiên vẫn có thể xuất hiện trong ứng dụng. Xem [phạm vi hỗ trợ](#phạm-vi) của từng công cụ.

> [!WARNING]
> Chạy `aisweep -delete` mà không kèm bộ lọc sẽ xóa vĩnh viễn tất cả phiên nhận diện được, kể cả phiên mới và phiên lưu trữ, **không hỏi xác nhận**. Hãy đóng ứng dụng, sao lưu dữ liệu cần giữ và chạy thử cùng bộ lọc trước khi thêm `-delete`. Nếu gặp lỗi giữa chừng, AISweep không thể khôi phục các tệp đã xóa.

## Ví dụ trên Windows PowerShell

```powershell
.\aisweep.exe
.\aisweep.exe -delete  # Xóa vĩnh viễn tất cả phiên nhận diện được, kể cả phiên mới và phiên lưu trữ
.\aisweep.exe -tool claude -days 60
.\aisweep.exe -tool claude -days 60 -delete
.\aisweep.exe -tool codex -days 30 -id UUID
.\aisweep.exe -tool antigravity -days 30
.\aisweep.exe -tool opencode
.\aisweep.exe -tool opencode -id ses_EXAMPLE -delete
```

Thay UUID hoặc ses_EXAMPLE bằng ID thật. Trên Linux x64 chạy chmod +x ./aisweep rồi thay tên chương trình bằng ./aisweep.

Mặc định xem toàn bộ phiên từ chín nguồn tệp, Devin CLI và OpenCode nếu có trong PATH. Dùng -tool files để chỉ xử lý tệp. Tuổi tính theo lần ghi cuối, mỗi ngày bằng 24 giờ. Dùng -days 0 để xem tất cả. Không truyền -days hoặc đặt bằng 0 sẽ bỏ giới hạn tuổi kể cả khi xóa. -days dương tự bỏ qua Devin và OpenCode khi quét chung. Mỗi lần chạy quét lại, nên danh sách có thể thay đổi. Chỉ dùng -delete khi đã kiểm tra bộ lọc. Đường dẫn và tiêu đề có thể chứa thông tin riêng tư.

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



