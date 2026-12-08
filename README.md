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
MUSIC_DIR=/volume1/music docker compose up -d
```

默认端口 `4533`。第一次打开网页会要求创建管理员账号，账号密码只存在本地数据库，与部署时的环境变量无关。之后在「设置 → 账号 → 用户管理」里添加其他成员。

也可以用 `docker run`：

```bash
docker run -d --name lyra \
  -p 4533:4533 \
  -v /volume1/music:/music:ro \
  -v ./data:/data \
  ghcr.io/apadn/lyra:latest
```

## 使用

打开 `http://<NAS-IP>:4533`，第一次进入时创建管理员账号，之后用同一套账号登录。

导航（桌面为左侧栏，移动端为底部标签栏）：首页、最近添加、收藏、歌曲、专辑、艺术家、流派、歌单、设置。

- 播放：点歌曲行开始播放；播放栏切歌、拖进度、调音量、看队列，点封面进入全屏播放页
- 歌词：全屏播放页点歌词按钮切换，同步歌词逐行高亮并居中滚动
- 收藏：歌曲行右侧菜单里收藏，收藏后进入「收藏」页
- 歌单：歌单页新建，歌曲菜单里加入歌单，歌单内可移除
- 搜索：顶栏搜索框，歌名、专辑、艺术家一起搜
- 设置：音质（原始直通 / 320 / 192 / 128 kbps）、主题（跟随系统 / 浅色 / 深色）、立即扫描、修改密码
- 多用户：管理员在「设置 → 用户管理 → 新增用户」建账号，可重设密码或删除；普通用户看不到该入口
- 手机：浏览器菜单「添加到主屏幕」，以 PWA 全屏运行

## 配置

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `LYRA_PORT` | `4533` | 容器内监听端口 |
| `LYRA_MUSIC_DIR` | `/music` | 音乐目录 |
| `LYRA_DATA_DIR` | `/data` | 数据库、封面、密钥 |
| `LYRA_SCAN_ON_START` | `true` | 启动时扫描 |
| `LYRA_SCAN_INTERVAL` | `0` | 定时扫描间隔（分钟），0 为关闭 |
| `LYRA_FFMPEG` / `LYRA_FFPROBE` | `ffmpeg` / `ffprobe` | 可执行文件路径 |
| `LYRA_TRUST_PROXY` | `false` | 在反向代理后读取 `X-Forwarded-For` |

宿主机端口由 compose 的 `LYRA_PORT` 控制，例如 `LYRA_PORT=8080 docker compose up -d`。

## 歌词

按以下顺序取用：

1. 音频内嵌歌词标签（ID3 `USLT`、Vorbis `LYRICS` / `UNSYNCEDLYRICS`、MP4 `©lyr`）
2. 音频同目录、同名 `.lrc` 或 `.txt`

`.lrc` 支持 `[mm:ss.xx]` 时间戳与一行多时间戳，带时间戳时逐行高亮滚动；纯文本则整段显示。新增或修改 `.lrc` 后重新扫描即可生效。

## 客户端与协议

对外只有一套接口：Subsonic API 1.16.1，并声明 OpenSubsonic 扩展。网页端自己也调用它，所以第三方客户端与网页看到的数据、权限完全一致。

| 项 | 填什么 |
| --- | --- |
| 服务器类型 | `Subsonic` |
| 地址 | `http://<NAS-IP>:4533`，不要加 `/rest` 或 `.view` |
| 用户名 / 密码 | 与网页端相同 |
| HTTPS | 没有反向代理就关掉 |

音流、Symfonium、Feishin、Sonixd、play:Sub、Amperfy、DSub 均可接入。

### 鉴权

客户端提交 `t=md5(密码 + salt)` 与 `s=salt`，服务端用同一算法复算比摘要，因此数据库里的密码是 AES-GCM 加密存储而非哈希。同时兼容 `p=明文`、`p=enc:<hex>` 与 HTTP Basic。响应格式由 `f=json` / `f=xml` 决定。

```
/rest/ping.view?u=apadn&t=6a1f...&s=x8k2&v=1.16.1&c=Symfonium&f=json
```

### 接口范围

- 浏览：`getArtists` `getIndexes` `getArtist` `getAlbum` `getAlbumList2` `getAllSongs` `getGenres` `getSongsByGenre` `getRandomSongs`
- 搜索：`search3` `search2`
- 收藏与统计：`star` `unstar` `getStarred2` `scrobble`
- 歌单：`getPlaylists` `getPlaylist` `createPlaylist` `updatePlaylist` `deletePlaylist`
- 媒体：`stream` `download` `getCoverArt`
- 歌词：`getLyricsBySongId`（OpenSubsonic，带 `start` 毫秒）`getLyrics`
- 管理：`getScanStatus` `startScan` `getUsers` `createUser` `updateUser` `deleteUser` `changePassword`
- 其它：`ping` `getLicense` `getMusicFolders` `getOpenSubsonicExtensions`

### 播放通道

`stream` 带 `format=raw` 时原文件直通，支持 `Range`，可拖动进度；否则按 `format=mp3|aac|opus|flac` 与 `maxBitRate` 用 ffmpeg 实时转码。客户端里的「流质量 / 最大码率」对应的就是这两个参数。`download` 始终返回原文件。

不支持 DLNA/UPnP、AirPlay、DAAP 与 Jellyfin/Emby 接口，Apple Music、网易云这类客户端无法直接接入。

反向代理后启用 HTTPS 时设 `LYRA_TRUST_PROXY=true`，否则日志与播放统计里记录的客户端 IP 是代理地址。

## 本地构建

```bash
docker build --build-arg VERSION=1.0.2 -t ghcr.io/apadn/lyra:1.0.2 .
```

前端资源通过 `go:embed` 编译进二进制，仓库内无需 Node 构建步骤。

## 开源协议

MIT，见 [LICENSE](LICENSE)。
