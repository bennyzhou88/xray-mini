"""Follow XTLS/Xray-core releases. Used by .github/workflows/sync.yml.

  sync.py merge v1.2.3   import that upstream release into branch `upstream` and merge it (no commit)
  sync.py tidy           drop what the slim build doesn't have, then `go mod tidy` (needs Go)
  sync.py notes v1.2.3 v1.2.3-mini.1   print the release notes for the files in dist/
"""
import json
import os
import re
import subprocess
import sys
import tempfile

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
UPSTREAM = 'https://github.com/XTLS/Xray-core'
REPO = 'bennyzhou88/xray-mini'
MODULE = 'github.com/xtls/xray-core/'
# Always ours, whatever upstream does to them.
OURS = ['README.md', '.gitignore', 'main/distro/all/all.go', 'transport/internet/browser_dialer/dialer.go',
        'transport/internet/splithttp/browser_client.go']
# Always upstream's on conflict; `go mod tidy` trims them afterwards.
THEIRS = ['go.mod', 'go.sum']
# The only proxy packages this build may contain.
PROXIES = {'blackhole', 'dns', 'dokodemo', 'freedom', 'http', 'loopback', 'socks', 'vless'}


def git(*a, check=True, **kw):
    r = subprocess.run(['git', '-c', 'core.autocrlf=false', *a], cwd=ROOT, text=True, encoding='utf-8',
                       stdout=subprocess.PIPE, **kw)
    if check and r.returncode:
        sys.exit(f'git {" ".join(a[:3])} failed ({r.returncode})')
    return r.stdout.strip()


def removed():
    with open(os.path.join(ROOT, 'scripts', 'removed.txt'), encoding='utf-8') as f:
        return [x.strip() for x in f if x.strip() and not x.startswith('#')]


def unmerged():
    """path -> set of stages (1 base, 2 ours, 3 theirs)"""
    out = {}
    for line in git('ls-files', '-u', '-z').split('\0'):
        if line:
            meta, path = line.split('\t', 1)
            out.setdefault(path, set()).add(int(meta.split()[2]))
    return out


def merge(tag):
    if not re.fullmatch(r'v\d+(\.\d+)+', tag):
        sys.exit(f'unexpected tag {tag!r}')
    git('fetch', '--depth', '1', '--no-tags', UPSTREAM, f'refs/tags/{tag}')
    src = git('rev-parse', 'FETCH_HEAD^{commit}')

    # Upstream's own workflows must never run here, so .github is left out of the import.
    with tempfile.TemporaryDirectory() as d:
        env = dict(os.environ, GIT_INDEX_FILE=os.path.join(d, 'index'))
        git('read-tree', src, env=env)
        git('rm', '-r', '-q', '--cached', '--ignore-unmatch', '.github', env=env)
        tree = git('write-tree', env=env)
    new = git('commit-tree', tree, '-p', 'refs/heads/upstream', '-m',
              f'Import XTLS/Xray-core {tag}\n\nUnmodified upstream source without .github, from {src}')
    git('update-ref', 'refs/heads/upstream', new)

    git('merge', '--no-commit', '--no-ff', '-X', 'no-renames', 'refs/heads/upstream', check=False)
    if not os.path.exists(os.path.join(ROOT, git('rev-parse', '--git-path', 'MERGE_HEAD'))):
        sys.exit('git merge did not start')

    git('rm', '-r', '-f', '-q', '--ignore-unmatch', '--', *removed())
    for path in OURS:
        git('checkout', 'HEAD', '--', path)
    bad = []
    for path, stages in unmerged().items():
        if 2 not in stages:  # we deleted it
            git('rm', '-f', '-q', '--', path)
        elif path in THEIRS:
            git('checkout', '--theirs', '--', path)
            git('add', '--', path)
        elif path.endswith('_test.go') and 3 in stages:
            git('checkout', '--ours', '--', path)
            git('add', '--', path)
        else:
            bad.append(path)
    if bad:
        print('CONFLICTS')
        print('\n'.join(bad))
        sys.exit(3)
    with open(os.path.join(ROOT, 'UPSTREAM_VERSION'), 'w', encoding='utf-8', newline='\n') as f:
        f.write(tag + '\n')
    git('add', 'UPSTREAM_VERSION')
    print(f'merged {tag} ({src})')


def go(*a):
    r = subprocess.run(['go', *a], cwd=ROOT, text=True, encoding='utf-8', stdout=subprocess.PIPE)
    if r.returncode:
        sys.exit(f'go {" ".join(a)} failed')
    return r.stdout


def tidy():
    # Tests of features this build doesn't have
    for path in git('ls-files', '*_test.go').splitlines():
        full = os.path.join(ROOT, path)
        if not os.path.exists(full):
            continue
        with open(full, encoding='utf-8') as f:
            s = f.read()
        pkgs = re.findall(r'^\s*(?:[\w.]+\s+)?"' + re.escape(MODULE) + r'([^"]+)"\s*$', s, re.M)
        if 'yuin/gopher-lua"' in s or any(not os.path.isdir(os.path.join(ROOT, p)) for p in pkgs):
            print('dropping', path)
            git('rm', '-f', '-q', '--', path)
    for t in json.loads(go('mod', 'edit', '-json')).get('Tool') or []:
        go('mod', 'edit', '-droptool', t['Path'])
    go('mod', 'tidy')
    extra = set()
    for variant in ('raw', 'xhttp'):
        for p in go('list', '-deps', '-tags', variant, './main').split():
            if p.startswith(MODULE + 'proxy/'):
                extra.add(p[len(MODULE + 'proxy/'):].split('/')[0])
    if extra - PROXIES:
        sys.exit('new protocols slipped into the build: ' + ', '.join(sorted(extra - PROXIES)))
    git('add', '-A')


def notes(tag, release):
    def cell(n):
        return '[`%s`](https://github.com/%s/releases/download/%s/%s)，%.1f MB' % (
            n, REPO, release, n, os.path.getsize(os.path.join(ROOT, 'dist', n)) / 1048576)

    def table(prefix):
        a, m = prefix + '-linux-arm64', prefix + '-linux-mipsle-softfloat'
        return f"""| 路由器 | 普通版 | UPX 压缩版 |
| --- | --- | --- |
| 64 位 ARM（`uname -m` 显示 `aarch64`） | {cell(a)} | {cell(a + '-upx')} |
| MT7621 等，如小米 4A 千兆版（`mipsel_24kc`） | {cell(m)} | {cell(m + '-upx')} |"""

    print(f'''基于官方 [Xray-core {tag}]({UPSTREAM}/releases/tag/{tag}) 的非官方精简版，只留 VLESS + REALITY，以及 Passwall 需要的本地功能。由 GitHub Actions 自动测试、编译。

**先看节点的传输方式，再选文件。** 选错了 Passwall 会启动不了，日志里写着 `transport "..." is not included in this minimal build`。

### 节点传输是 RAW（TCP）

{table('xray')}

### 节点传输是 XHTTP

{table('xray-xhttp')}

压缩版省闪存，但运行时多占内存、启动慢一些。闪存放得下就用普通版。

安装步骤见 [README](https://github.com/{REPO}#装进-passwall)。`SHA256SUMS.txt` 可用来核对下载的文件是否完整。

自动测试在 GitHub 的 Linux 电脑和模拟器上进行，替换前请先备份原来的 `/usr/bin/xray`。''')

if __name__ == '__main__':
    sys.stdout.reconfigure(encoding='utf-8', newline='\n')
    cmd, args = sys.argv[1], sys.argv[2:]
    {'merge': merge, 'tidy': tidy, 'notes': notes}[cmd](*args)
