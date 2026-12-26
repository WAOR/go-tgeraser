# go-tgeraser

[TgEraser](https://github.com/en9inerd/tgeraser) 的 Go 语言实现（同步自上游 [en9inerd/go-tgeraser](https://github.com/en9inerd/go-tgeraser) 并提供中文汉化）——一款无需管理员权限即可删除自己在 Telegram 群组、频道或私聊中所有消息的命令行工具。

## 安装方式

### Homebrew（macOS / Linux）

```bash
brew install WAOR/tap/tgeraser
```

### 一键安装脚本（Linux / macOS）

```bash
curl -fsSL https://raw.githubusercontent.com/WAOR/go-tgeraser/master/scripts/install.sh | sh
```

脚本会自动检测操作系统与 CPU 架构，校验 SHA256，并安装至 `/usr/local/bin`。可通过环境变量覆盖默认行为：

```bash
curl -fsSL https://raw.githubusercontent.com/WAOR/go-tgeraser/master/scripts/install.sh | VERSION=1.2.3 INSTALL_DIR=$HOME/.local/bin sh
```

### 预编译二进制文件

可前往 [Releases](https://github.com/WAOR/go-tgeraser/releases) 页面下载对应平台的预编译文件。

### 从源码安装

```bash
go install github.com/WAOR/go-tgeraser/cmd/tgeraser@latest
```

## 配置说明

使用前需要准备 Telegram 的 `api_id` 和 `api_hash`，可在 [my.telegram.org](https://my.telegram.org/auth?to=apps) 申请获取。

提供 API 凭据的方式有以下三种（按优先级顺序）：
1. **环境变量**：设置 `TG_API_ID` 和 `TG_API_HASH`（可选设置 `TG_SESSION_DIR`）
2. **凭据文件**：`~/.tgeraser/credentials.json`
3. **交互式输入**：首次运行时工具会提示输入，并可选择自动保存到本地凭据文件

凭据文件格式示例：

```json
{
    "api_id": 111111,
    "api_hash": "abcdef1234567890abcdef1234567890"
}
```

## 使用说明

```text
用法: tgeraser [参数]

参数:
  -d, --directory PATH            会话文件存储目录（默认 "~/.tgeraser/"）
      --session NAME              会话名称
      --entity-type TYPE          实体类型：any、chat、channel、user（默认 "chat"）
  -p, --peers PEERS               以逗号分隔的会话 ID 或用户名
  -l, --limit NUM                 显示最近聊天的数量上限
  -w, --wipe-everything           删除指定类型的所有实体中的消息
  -o, --older-than DURATION       删除早于指定时间的消息（例如 "3*days"、"5*hours"）
  -m, --media-type TYPES          以逗号分隔的媒体类型：photo、video、audio、voice、video_note、gif、document、media
      --delete-conversation       删除双方完整对话（仅适用于私聊用户，不可与 --media-type 同时使用，可配合 --older-than 使用）
      --proxy HOST:PORT:SECRET    MTProto 代理地址（格式：HOST:PORT:SECRET）
  -v, --verbose                   启用详细日志输出
      --version                   显示版本信息
  -h, --help                      显示此帮助信息
```

如果不指定 `--peers` 或 `--wipe-everything`，工具将列出您的对话列表供交互式选择。

`--older-than` 支持的时间单位：`seconds`、`minutes`、`hours`、`days`、`weeks`（最大不超过 20 年）。

### 使用示例

按用户名删除指定群组中自己发送的所有消息：

```bash
tgeraser --session myaccount -p @chatname
```

删除所有群组中 7 天前的消息：

```bash
tgeraser --session myaccount -w -o "7*days"
```

仅删除指定会话中的图片和视频：

```bash
tgeraser --session myaccount -p @chatname -m "photo,video"
```

删除与某位用户的双方完整对话：

```bash
tgeraser --session myaccount -p @username --entity-type user --delete-conversation
```

删除与某位用户 30 天前的对话记录：

```bash
tgeraser --session myaccount -p @username --entity-type user --delete-conversation -o "30*days"
```

通过 MTProto 代理连接：

```bash
tgeraser --session myaccount --proxy 1.2.3.4:443:ee367f1d2b4c7e9a0f5d8b3c6a2e1f4d
```

## 贡献指南

如有问题或建议，欢迎提交 Issue 或 Pull Request。

## 开源协议

MIT
