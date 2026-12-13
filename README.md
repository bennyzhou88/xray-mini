# xray-mini

给 OpenWrt + [Passwall](https://github.com/Openwrt-Passwall/openwrt-passwall) 用的精简版 Xray：远程协议只留 **VLESS + REALITY**。分两个版本，按节点的传输方式选：**RAW 版**（TCP，含 XTLS Vision）和 **XHTTP 版**。

> **本仓库是公开的**，任何人都可以查看、下载、修改和分享，遵守 [MPL-2.0](LICENSE) 许可证即可。
>
> 这是非官方的精简版，与 Project X 没有关系。代码来自官方 [XTLS/Xray-core](https://github.com/XTLS/Xray-core)，自动跟进官方新版，用起来有问题请在本仓库反馈，不要去打扰官方。思路来自 [wangz-code/xray-core-min](https://github.com/wangz-code/xray-core-min)。

*An unofficial, public, trimmed build of Xray-core for OpenWrt/Passwall, following upstream releases automatically. VLESS + REALITY/TLS only, in two builds: raw TCP, or XHTTP. MPL-2.0.*

## 下载哪个

在 [Releases](https://github.com/bennyzhou88/xray-mini/releases) 下载。**先看节点的传输方式**，再看路由器：

| 节点传输 | 64 位 ARM 路由器 | MT7621 等，如小米 4A 千兆版 |
| --- | --- | --- |
| RAW（TCP） | `xray-linux-arm64` | `xray-linux-mipsle-softfloat` |
| XHTTP | `xray-xhttp-linux-arm64` | `xray-xhttp-linux-mipsle-softfloat` |

文件名带 `-upx` 的是压缩版：省闪存，但运行时多占内存、启动慢一些。闪存放得下就用普通版。

一个版本只认一种传输，选错了 Passwall 会启动不了，日志里写着 `transport "xhttp" is not included in this minimal build`（或 `"raw"`），换成另一个版本即可。

## 体积

以 v26.11.9 为例：

| 平台 | 官方全功能 | RAW 版 | RAW 版 + UPX | XHTTP 版 | XHTTP 版 + UPX |
| --- | --- | --- | --- | --- | --- |
| linux/arm64 | 28.7 MB | 15.9 MB | 4.0 MB | 18.6 MB | 4.6 MB |
| linux/mipsle（softfloat） | 33.1 MB | 18.6 MB | 4.0 MB | 21.6 MB | 4.6 MB |
## 留了什么，删了什么

Passwall 会往配置里写 DNS、路由、透明代理入口等内容，缺了 Xray 就启动不了，所以这些保留。

| | 保留 | 删除 |
| --- | --- | --- |
| 远程协议 | VLESS | VMess、Trojan、Shadowsocks、WireGuard、Hysteria、MASQUE |
| 传输 | RAW 版只有 raw（tcp）；XHTTP 版只有 XHTTP | gRPC、WebSocket、HTTPUpgrade、mKCP、XDRIVE、http 伪装头 |
| 加密 | REALITY、TLS、Vision、VLESS Encryption | – |
| 本地 | tunnel（dokodemo-door，透明代理）、SOCKS、HTTP、freedom、blackhole、loopback、dns | TUN |
| 功能 | 路由分流、geosite / geoip、DNS（UDP / TCP / DoH）、FakeDNS、负载均衡和测速、TLS 分片、noise | API、统计、metrics、Lua 脚本、DNS over QUIC、geo 文件自动更新 |
| 配置格式 | JSON | YAML、TOML |
| 命令 | run、version、uuid、x25519、vlessenc、mlkem768、mldsa65 | api、convert、tls、wg |

配置里用到已删的协议或传输时，Xray 会报错并拒绝启动，例如 `... is not included in this minimal build` 或 `unknown config id`。

XHTTP 版里 VLESS 不能用 raw，但本地的 SOCKS、HTTP、透明代理入口和直连仍然走普通 TCP，不受影响。XHTTP 的「浏览器拨号」也去掉了。

## 编译

需要 [Go](https://go.dev/dl/) 1.27 或更新。

Windows（PowerShell）：

```powershell
powershell -ExecutionPolicy Bypass -File .\build.ps1
```

Linux / macOS：

```bash
sh build.sh
```

编好的文件在 `dist` 文件夹：

| 文件 | 用在哪 |
| --- | --- |
| `xray-linux-arm64`、`xray-xhttp-linux-arm64` | 64 位 ARM 路由器（`uname -m` 显示 `aarch64`） |
| `xray-linux-mipsle-softfloat`、`xray-xhttp-linux-mipsle-softfloat` | MT7621 等路由器，如小米 4A 千兆版（`uname -m` 显示 `mips`，OpenWrt 架构 `mipsel_24kc`） |

只想编其中一个：`go build -tags xhttp ./main` 是 XHTTP 版，不加 `-tags` 是 RAW 版。
国内下载依赖慢，可以先设置镜像：`go env -w GOPROXY=https://goproxy.cn,direct`

## 装进 Passwall

适用于支持 Xray 26.9.9 或更新的 Passwall。下面假设路由器地址是 `192.168.1.1`，以 ARM64 的 RAW 版为例，其他的换成[上面表格](#下载哪个)里对应的文件名。

1. 登录路由器，确认架构和剩余空间（看 `/overlay` 那行的 Available）：

   ```sh
   uname -m; df -h
   ```

2. 在电脑上把文件传到路由器的内存盘：

   ```sh
   scp -O xray-linux-arm64 root@192.168.1.1:/tmp/xray-mini
   ```

3. 在路由器上先试运行，看得到版本号再继续：

   ```sh
   chmod +x /tmp/xray-mini
   /tmp/xray-mini version
   ```

   报 `Illegal instruction`、`not found` 或 `syntax error`，多半是架构选错了。

4. 停掉 Passwall，备份原来的程序再替换：

   ```sh
   /etc/init.d/passwall stop
   cp /usr/bin/xray /tmp/xray-backup
   cp /tmp/xray-mini /usr/bin/xray && chmod 755 /usr/bin/xray
   /usr/bin/xray version
   /etc/init.d/passwall start
   ```

   `/tmp` 重启就清空，备份最好再拷一份到电脑上。

5. 在 Passwall 里确认节点：类型 **Xray**，协议 **VLESS**，传输和你装的版本一致（**RAW (TCP)** 或 **XHTTP**），开启 **TLS** 和 **REALITY**，其余按服务器填。RAW 节点的 flow 一般是 **xtls-rprx-vision**，XHTTP 节点一般留空。

注意：

- **不要在 Passwall 的「组件更新」里更新 Xray**，那会下载官方全功能版，把这个覆盖掉。
- 订阅里的 VMess、Trojan、Hysteria 等节点，以及 VLESS + WS / gRPC 节点都用不了。RAW 和 XHTTP 节点也不能混在一起用（比如放进同一个负载均衡）。
- 换回原版：把备份拷回 `/usr/bin/xray`，再重启 Passwall。

### 闪存很小的路由器

小米 4A 千兆版只有 16 MB 闪存，替换前一定先看剩余空间。放不下时有两种办法：

- 用 [Releases](https://github.com/bennyzhou88/xray-mini/releases) 里带 `-upx` 的压缩版，4～5 MB，安装步骤相同，换个文件名即可。自己编译的可以用 [UPX](https://upx.github.io/) 压：`upx --best --lzma dist/xray-linux-mipsle-softfloat`。
- 把程序放进 `/tmp`（内存），在 Passwall 的「组件更新」页把 Xray 的程序路径改成 `/tmp/xray`，再写一个开机脚本从 U 盘或局域网取文件。每次重启都要重新取。

## 自动跟进官方新版

[GitHub Actions](.github/workflows/sync.yml) 每天北京时间凌晨 3 点多检查一次官方有没有新版。有的话自动合并源码、去掉不要的部分、测试、编译，全部通过才发布到 [Releases](https://github.com/bennyzhou88/xray-mini/releases)。版本号是「官方版本-mini.序号」，例如 `v26.11.9-mini.1`；官方标为预发布的，这里也标为预发布。

有一步不通过就不发布，并自动开一个 Issue 写明原因，已发布的版本不受影响。最常见的原因是官方改到了我们也改过的文件，需要人工合并。

想手动运行：**Actions → 同步官方新版 → Run workflow**。勾上「只试跑」就不会提交和发布。

复制（Fork）这个仓库的话，要先在自己仓库的 Actions 页点一下启用。另外，仓库连续 60 天没有动静时，GitHub 会停掉定时任务，到 Actions 页重新启用即可。

| 文件 | 作用 |
| --- | --- |
| `UPSTREAM_VERSION` | 现在对应的官方版本 |
| `scripts/removed.txt` | 要从官方源码里去掉的文件清单 |
| `scripts/sync.py` | 合并、精简、生成发布说明 |
| `scripts/e2e.py` | 联网测试 |

## 测试情况

每次发布前，两个版本都自动做这些检查：

- 官方自带的相关测试，包括 VLESS + REALITY 端到端测试。
- 用编好的程序同时当服务器和客户端，真的上网走一遍：REALITY（RAW 版带 Vision）、SOCKS / HTTP 入口、DNS、DoH、FakeDNS、负载均衡、分流规则、TLS 分片。客户端配置按 Passwall 的写法编写。
- 在 Linux 上用 iptables 测透明代理（TCP，REDIRECT 方式）。
- 用模拟器按 ARM64 和 MIPS 24Kc（小米 4A 千兆版这类 CPU）运行要发布的文件：普通版把上面的联网测试再走一遍，UPX 版确认能启动，并且解压后与普通版完全一致。

**真实路由器上的测试还很少**：只确认过 RAW 版能在一台 mipsle 路由器上启动并读取 Passwall 的配置，还没有完整上网的记录。UDP 的透明代理（TPROXY）也没有实测。

`go test ./...` 里有几项需要 `resources/geosite.dat`、`resources/geoip.dat` 或访问外网，没有这些条件时会失败，官方原版也一样。

## 想看改了什么

`upstream` 分支是官方源码（只去掉了官方自己的自动化配置），`main` 是精简后的，[两个分支对比](https://github.com/bennyzhou88/xray-mini/compare/upstream...main)就是全部改动。
## 许可证

[Mozilla Public License 2.0](LICENSE)，与官方相同。
