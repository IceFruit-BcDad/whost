# whost

Windows hosts 文件管理 CLI。读操作无需权限，写操作自动触发 UAC 提权，每次写入前自动生成带时间戳的备份。

## 特性

- **增删改查**：`list` / `add` / `rm` / `search` / `enable` / `disable`
- **nano 风格 TUI 编辑器**：`whost edit`，直接对 hosts 文件做全文编辑
- **自动 UAC 提权**：写命令检测到未提权时自动重启为管理员，结果回传到原终端
- **自动备份与轮转**：每次写入前快照到 `%ProgramData%\whost\backups`，默认保留 10 份
- **备份管理**：`backup list` / `backup restore` / `backup prune`
- **JSON 输出**：`--json` 适配脚本化使用
- **可指向任意文件**：通过 `--hosts` 或 `WHOST_HOSTS_PATH` 切换目标文件，便于测试与 dry-run（此时跳过提权）

## 安装

需要 Go 1.25+：

```sh
go build -o whost.exe
```

或直接使用仓库中已编译的 `whost.exe`。

## 快速上手

```sh
# 查看所有条目
whost list
whost list --filter example.com --enabled-only

# 搜索（支持正则）
whost search example.com
whost search "^10\." --regex

# 添加条目（触发 UAC）
whost add 127.0.0.1 api.local web.local -c "dev stack"
whost add 10.0.0.5 staging.local --force       # 自动禁用冲突的已有条目

# 启用 / 禁用
whost enable api.local
whost disable api.local

# 删除匹配条目
whost rm api.local web.local

# 打开 TUI 编辑器
whost edit
```

## 备份

```sh
whost backup list
whost backup restore --latest
whost backup restore hosts.20260421-120000.bak
whost backup prune --keep 20
```

每次 `restore` 会在覆盖前先快照当前 hosts，避免误操作丢失。

## 全局选项

| 选项 | 说明 |
| --- | --- |
| `--hosts <path>` | 指定 hosts 文件路径（覆盖 `WHOST_HOSTS_PATH` 与系统默认） |
| `--no-backup` | 跳过本次写入前的自动备份 |
| `-y, --yes` | 跳过确认提示 |
| `-q, --quiet` | 抑制非错误输出 |
| `--json` | 以 JSON 输出（`list` / `search` 支持） |

## 环境变量

| 变量 | 说明 |
| --- | --- |
| `WHOST_HOSTS_PATH` | 覆盖默认 hosts 路径；设置后写命令不再触发提权 |
| `WHOST_BACKUP_DIR` | 自定义备份目录 |

默认 hosts 路径：`%SystemRoot%\System32\drivers\etc\hosts`。

## 退出码

- `0`：成功
- `1`：错误或用户取消

## 目录结构

```
cmd/              cobra 子命令入口
internal/hosts/   hosts 文件解析、变更、写入
internal/backup/  备份快照、列表、恢复、轮转
internal/elevate/ Windows UAC 提权与结果回传
internal/tui/     bubbletea 编辑器
internal/ui/      表格 / JSON 输出
```

## 许可证

MIT — 详见 [LICENSE](LICENSE)。
