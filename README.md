# xray-mini

给 OpenWrt + [Passwall](https://github.com/Openwrt-Passwall/openwrt-passwall) 用的精简版 Xray：远程协议只留 **VLESS + REALITY（含 XTLS Vision）**。

> **本仓库是公开的**，任何人都可以查看、下载、修改和分享，遵守 [MPL-2.0](LICENSE) 许可证即可。
>
> 这是非官方的精简版，与 Project X 没有关系。代码来自官方 [XTLS/Xray-core](https://github.com/XTLS/Xray-core) **v26.11.9**，用起来有问题请在本仓库反馈，不要去打扰官方。思路来自 [wangz-code/xray-core-min](https://github.com/wangz-code/xray-core-min)。

*An unofficial, public, trimmed build of Xray-core v26.11.9 for OpenWrt/Passwall. VLESS + REALITY/TLS over raw TCP only. MPL-2.0.*

## 体积

| 平台 | 官方全功能 | 精简后 | 精简 + UPX |
| --- | --- | --- | --- |
| linux/arm64 | 28.7 MB | 15.9 MB | 4.0 MB |
| linux/mipsle（softfloat） | 33.1 MB | 18.6 MB | 4.0 MB |

编好的文件在 [Releases](https://github.com/bennyzhou88/xray-mini/releases) 下载。文件名带 `-upx` 的是压缩版：省闪存，但运行时多占内存、启动慢一些。闪存放得下就用普通版。

## 留了什么，删了什么

Passwall 会往配置里写 DNS、路由、透明代理入口等内容，缺了 Xray 就启动不了，所以这些保留。

| | 保留 | 删除 |
| --- | --- | --- |
| 远程协议 | VLESS | VMess、Trojan、Shadowsocks、WireGuard、Hysteria、MASQUE |
| 传输 | raw（tcp） | XHTTP、gRPC、WebSocket、HTTPUpgrade、mKCP、XDRIVE、http 伪装头 |
| 加密 | REALITY、TLS、Vision、VLESS Encryption | – |
| 本地 | tunnel（dokodemo-door，透明代理）、SOCKS、HTTP、freedom、blackhole、loopback、dns | TUN |
| 功能 | 路由分流、geosite / geoip、DNS（UDP / TCP / DoH）、FakeDNS、负载均衡和测速、TLS 分片、noise | API、统计、metrics、Lua 脚本、DNS over QUIC、geo 文件自动更新 |
| 配置格式 | JSON | YAML、TOML |
| 命令 | run、version、uuid、x25519、vlessenc、mlkem768、mldsa65 | api、convert、tls、wg |

配置里用到已删的协议或传输时，Xray 会报错并拒绝启动，例如 `... is not included in this minimal build` 或 `unknown config id`。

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
| `xray-linux-arm64` | 64 位 ARM 路由器（`uname -m` 显示 `aarch64`） |
| `xray-linux-mipsle-softfloat` | MT7621 等路由器，如小米 4A 千兆版（`uname -m` 显示 `mips`，OpenWrt 架构 `mipsel_24kc`） |

国内下载依赖慢，可以先设置镜像：`go env -w GOPROXY=https://goproxy.cn,direct`

## 装进 Passwall

适用于支持 Xray 26.9.9 或更新的 Passwall。下面假设路由器地址是 `192.168.1.1`，以 ARM64 为例；小米 4A 千兆版这类把文件名换成 `xray-linux-mipsle-softfloat`。

1. 登录路由器，确认架构和剩余空间（看 `/overlay` 那行的 Available）：

   ```sh
   uname -m; df -h
   ```

2. 在电脑上把文件传到路由器的内存盘：

   ```sh
   scp -O dist/xray-linux-arm64 root@192.168.1.1:/tmp/xray-mini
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

5. 在 Passwall 里确认节点：类型 **Xray**，协议 **VLESS**，传输 **RAW (TCP)**，开启 **TLS** 和 **REALITY**，flow 选 **xtls-rprx-vision**，其余按服务器填。

注意：

- **不要在 Passwall 的「组件更新」里更新 Xray**，那会下载官方全功能版，把这个覆盖掉。
- 订阅里的 VMess、Trojan、Hysteria 等节点，以及 VLESS + WS / gRPC / XHTTP 节点都用不了。
- 换回原版：把备份拷回 `/usr/bin/xray`，再重启 Passwall。

### 闪存很小的路由器

小米 4A 千兆版只有 16 MB 闪存，替换前一定先看剩余空间。放不下时有两种办法：

- 用 [Releases](https://github.com/bennyzhou88/xray-mini/releases) 里带 `-upx` 的压缩版，约 4 MB，安装步骤相同，换个文件名即可。自己编译的可以用 [UPX](https://upx.github.io/) 压：`upx --best --lzma dist/xray-linux-mipsle-softfloat`。
- 把程序放进 `/tmp`（内存），在 Passwall 的「组件更新」页把 Xray 的程序路径改成 `/tmp/xray`，再写一个开机脚本从 U 盘或局域网取文件。每次重启都要重新取。

## 测试情况

- 在 Windows 上用精简版同时当服务器和客户端，客户端配置按 Passwall 的写法编写：REALITY + Vision、SOCKS / HTTP 入口、DNS、FakeDNS、负载均衡、分流规则均通过。
- 官方自带的 VLESS / REALITY 端到端测试通过。
- **还没有在真实路由器上运行过**。Linux 的透明代理（REDIRECT / TPROXY）代码没有改动，但没有实测；UPX 压缩版只确认了解压后与普通版完全一致，同样没有在路由器上运行过。

`go test ./...` 里有几项需要 `resources/geosite.dat`、`resources/geoip.dat` 或访问外网，没有这些条件时会失败，官方原版也一样。

## 想看改了什么

第一个提交是未改动的官方 v26.11.9 源码，之后的提交才是精简，可以直接对比。

## 许可证

[Mozilla Public License 2.0](LICENSE)，与官方相同。
