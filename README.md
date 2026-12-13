# xray-mini

给 OpenWrt + [Passwall](https://github.com/Openwrt-Passwall/openwrt-passwall) 用的精简版 Xray：远程协议只留 **VLESS + REALITY**，传输支持 **RAW（TCP，含 XTLS Vision）** 和 **XHTTP**，只当客户端用。压缩后约 3.5 MB。

> **本仓库是公开的**，任何人都可以查看、下载、修改和分享，遵守 [MPL-2.0](LICENSE) 许可证即可。
>
> 这是非官方的精简版，与 Project X 没有关系。代码来自官方 [XTLS/Xray-core](https://github.com/XTLS/Xray-core)，自动跟进官方新版，用起来有问题请在本仓库反馈，不要去打扰官方。思路来自 [wangz-code/xray-core-min](https://github.com/wangz-code/xray-core-min)。

*An unofficial, public, trimmed build of Xray-core for OpenWrt/Passwall, following upstream releases automatically. Client only: VLESS + REALITY/TLS over raw TCP or XHTTP, plus the local SOCKS/HTTP/transparent inbounds. MPL-2.0.*

## 下载

在 [Releases](https://github.com/bennyzhou88/xray-mini/releases) 下载，按路由器选一个：

| 文件 | 用在哪 |
| --- | --- |
| `xray-linux-arm64-upx` | 64 位 ARM 路由器（`uname -m` 显示 `aarch64`） |
| `xray-linux-mipsle-softfloat-upx` | MT7620、MT7621 等路由器，如大麦 DW22D、小米 4A 千兆版（`uname -m` 显示 `mips`，OpenWrt 架构 `mipsel_24kc`） |

文件用 [UPX](https://upx.github.io/) 压缩过：省闪存，但运行时多占内存、启动慢一些。闪存够用、想要没压缩的，在电脑上 `upx -d 文件名` 就能还原。

## 体积

以 v26.11.9 为例：

| 平台 | 官方全功能 | 精简后 | 精简 + UPX |
| --- | --- | --- | --- |
| linux/arm64 | 28.7 MB | 13.3 MB | 3.5 MB |
| linux/mipsle（softfloat） | 33.1 MB | 15.5 MB | 3.5 MB |

## 留了什么，删了什么

Passwall 会往配置里写 DNS、路由、透明代理入口等内容，缺了 Xray 就启动不了，所以这些保留。

| | 保留 | 删除 |
| --- | --- | --- |
| 远程协议 | VLESS 客户端 | VLESS 服务端、VMess、Trojan、Shadowsocks、WireGuard、Hysteria、MASQUE |
| 传输 | raw（tcp）、XHTTP（HTTP/1.1、HTTP/2） | XHTTP 的 HTTP/3（QUIC）和浏览器拨号、gRPC、WebSocket、HTTPUpgrade、mKCP、XDRIVE、http 伪装头 |
| 加密 | REALITY、TLS、Vision、VLESS Encryption 的客户端 | 它们的服务端 |
| 本地 | 入口：SOCKS、HTTP、tunnel（dokodemo-door，透明代理）；出口：SOCKS、HTTP、freedom、blackhole、loopback、dns | TUN |
| 功能 | 路由分流、geosite / geoip、DNS（UDP / TCP / DoH）、FakeDNS、负载均衡和测速、TLS 分片、noise | API、统计、metrics、Lua 脚本、DNS over QUIC、geo 文件自动更新 |
| 配置格式 | JSON | YAML、TOML |
| 命令 | run、version | uuid、x25519、vlessenc、mlkem768、mldsa65（生成密钥，服务端才用）、api、convert、tls、wg |

配置里用到已删的协议或传输时，Xray 会报错并拒绝启动，例如 `... is not included in this minimal build` 或 `unknown config id`。

Passwall「服务器端」页面里的 VLESS 服务因此用不了。本地的 SOCKS、HTTP、透明代理入口不受影响。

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

编好的文件在 `dist` 文件夹，没有压缩；要压缩就再运行 `upx --best --lzma dist/文件名`。

服务端代码还在源码里，编译时加 `-tags server` 才会带上，主要用来跑官方的测试。

国内下载依赖慢，可以先设置镜像：`go env -w GOPROXY=https://goproxy.cn,direct`

## 装进 Passwall

适用于支持 Xray 26.9.9 或更新的 Passwall。下面假设路由器地址是 `192.168.1.1`，以 ARM64 为例；小米 4A 千兆版这类把文件名换成 `xray-linux-mipsle-softfloat-upx`。

1. 登录路由器，确认架构和剩余空间（看 `/overlay` 那行的 Available）：

   ```sh
   uname -m; df -h
   ```

2. 在电脑上把文件传到路由器的内存盘：

   ```sh
   scp -O xray-linux-arm64-upx root@192.168.1.1:/tmp/xray-mini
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

5. 在 Passwall 里确认节点：类型 **Xray**，协议 **VLESS**，传输 **RAW (TCP)** 或 **XHTTP**，开启 **TLS** 和 **REALITY**，其余按服务器填。RAW 节点的 flow 一般是 **xtls-rprx-vision**，XHTTP 节点一般留空。

注意：

- **不要在 Passwall 的「组件更新」里更新 Xray**，那会下载官方全功能版，把这个覆盖掉。
- 订阅里的 VMess、Trojan、Hysteria 等节点，VLESS + WS / gRPC 节点，以及 XHTTP 里 alpn 只填了 `h3` 的节点都用不了。
- 换回原版：把备份拷回 `/usr/bin/xray`，再重启 Passwall。

### 闪存很小的路由器

小米 4A 千兆版只有 16 MB 闪存，替换前一定先看剩余空间。还是放不下的话，可以把程序放进 `/tmp`（内存），在 Passwall 的「组件更新」页把 Xray 的程序路径改成 `/tmp/xray`，再写一个开机脚本从 U 盘或局域网取文件。每次重启都要重新取。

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

每次发布前自动做这些检查：

- 官方自带的相关测试，包括 VLESS + REALITY 端到端测试。
- 用**官方原版 Xray 当服务器**、精简版当客户端，真的上网走一遍，RAW（带 Vision）和 XHTTP 各一遍。客户端配置按 Passwall 的写法编写，包括 SOCKS（TCP、UDP、带密码、再转一道 SOCKS）、HTTP 入口、DNS、DoH、FakeDNS、负载均衡、分流规则、TLS 分片。
- 在 Linux 上用 iptables 测透明代理（TCP，REDIRECT 方式）。
- 用模拟器按 ARM64 和 MIPS 24Kc（小米 4A 千兆版这类 CPU）运行：没压缩的文件把上面的联网测试再走一遍，发布的压缩文件确认能启动，并且解压后与没压缩的完全一致。

### 真实路由器实测

| 路由器 | 硬件 | 系统 | 节点 | 结果 |
| --- | --- | --- | --- | --- |
| 大麦 DW22D（DomyWifi DW22D） | MT7620A 单核 580MHz（mipsel_24kc），128MB 内存，16MB 闪存 | OpenWrt 25.12.6 官方版（ramips/mt7620） | v26.11.9，VLESS + XHTTP + REALITY | 正常使用 |

其他型号还没有实测记录，ARM64 也还没有。欢迎在 [Issues](https://github.com/bennyzhou88/xray-mini/issues) 里补充你的路由器型号和结果。自动测试没有覆盖 UDP 的透明代理（TPROXY）。

`go test ./...` 里有几项需要 `resources/geosite.dat`、`resources/geoip.dat` 或访问外网，没有这些条件时会失败，官方原版也一样。

## 想看改了什么

`upstream` 分支是官方源码（只去掉了官方自己的自动化配置），`main` 是精简后的，[两个分支对比](https://github.com/bennyzhou88/xray-mini/compare/upstream...main)就是全部改动。
## 许可证

[Mozilla Public License 2.0](LICENSE)，与官方相同。
