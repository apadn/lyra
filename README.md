# Lyra

轻量级自托管音乐服务器。扫描本地音乐库，在浏览器、macOS、iOS 以及任意 Subsonic 客户端里播放自己的收藏。

## 功能

- 音乐库自动扫描、增量更新，移除文件后自动清理记录
- 读取 ID3 / Vorbis / MP4 标签，提取内嵌封面与同目录封面
- 原始音质直通（FLAC / ALAC / WAV / MP3 / AAC / OGG），支持 HTTP Range 拖动
- ffmpeg 实时转码，按 `maxBitRate` 输出 MP3 / AAC / Opus
- 多用户与管理员角色、歌单、收藏、播放次数统计
- 歌词：读取内嵌标签，或同目录同名 `.lrc`，播放页逐行高亮并自动滚动
- Subsonic / OpenSubsonic 协议，音流、Symfonium、play:Sub、Feishin 等客户端直接接入
- Apple SwiftUI 风格界面：macOS 侧边栏 + iOS 标签栏 + 全屏播放器（唱盘旋转、封面呼吸、律动波形），浅色 / 深色 / 跟随系统
- PWA，可添加到手机主屏
- 单二进制 + SQLite，空载内存约 10 MB

## 部署

```bash
git clone <repo> lyra && cd lyra
# 编辑 docker-compose.yml，把 MUSIC_DIR 指向音乐目录
MUSIC_DIR=/volume1/music docker compose up -d
```

默认端口 `4533`，默认账号 `admin` / `lyra123`，首次登录后到「设置 → 账号」修改。

也可以用 `docker run`：

```bash
docker run -d --name lyra \
  -p 4533:4533 \
  -v /volume1/music:/music:ro \
  -v ./data:/data \
  -e LYRA_ADMIN_PASSWORD=lyra123 \
  ghcr.io/apadn/lyra:latest
```

## 配置

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `LYRA_PORT` | `4533` | 容器内监听端口 |
| `LYRA_MUSIC_DIR` | `/music` | 音乐目录 |
| `LYRA_DATA_DIR` | `/data` | 数据库、封面、密钥 |
| `LYRA_ADMIN_USER` | `admin` | 首次启动创建的管理员 |
| `LYRA_ADMIN_PASSWORD` | 随机 | 留空时随机生成，写入 `/data/initial-password.txt` |
| `LYRA_SCAN_ON_START` | `true` | 启动时扫描 |
| `LYRA_SCAN_INTERVAL` | `0` | 定时扫描间隔（分钟），0 为关闭 |
| `LYRA_FFMPEG` / `LYRA_FFPROBE` | `ffmpeg` / `ffprobe` | 可执行文件路径 |

宿主机端口由 compose 的 `LYRA_PORT` 控制，例如 `LYRA_PORT=8080 docker compose up -d`。

## 歌词

按以下顺序取用：

1. 音频内嵌歌词标签（ID3 `USLT`、Vorbis `LYRICS` / `UNSYNCEDLYRICS`、MP4 `©lyr`）
2. 音频同目录、同名 `.lrc` 或 `.txt`

`.lrc` 支持 `[mm:ss.xx]` 时间戳与一行多时间戳，带时间戳时逐行高亮滚动；纯文本则整段显示。新增或修改 `.lrc` 后重新扫描即可生效。

## 客户端接入

在客户端中填写：

```
服务器地址： http://<NAS-IP>:4533
用户名 / 密码： 与网页端相同
```

不需要填写路径后缀，协议根路径即 `/rest`。

## 本地构建

```bash
docker build --build-arg VERSION=1.0.0 -t ghcr.io/apadn/lyra:1.0.0 .
```

前端资源通过 `go:embed` 编译进二进制，仓库内无需 Node 构建步骤。
