"""Start a REALITY server and a Passwall-style client, both with the given binary, and push real traffic through.

  e2e.py [--xhttp] [--redirect] XRAY [ARGS...]

XRAY may be an emulator followed by the binary. --xhttp: test the XHTTP build instead of the raw one.
--redirect also tests transparent proxying with iptables (root).
"""
import json
import os
import re
import socket
import struct
import subprocess
import sys
import tempfile
import time
import uuid

args = sys.argv[1:]
REDIRECT = '--redirect' in args
XHTTP = '--xhttp' in args
X = [a for a in args if a not in ('--redirect', '--xhttp')]
METHOD, OTHER = ('xhttp', 'raw') if XHTTP else ('raw', 'xhttp')
FLOW = {} if XHTTP else {'flow': 'xtls-rprx-vision'}
TRANSPORT = {'method': METHOD, **({'xhttpSettings': {'path': '/e2e', 'mode': 'auto'}} if XHTTP else {})}
W = tempfile.mkdtemp(prefix='xray-e2e-')
DNS = os.environ.get('E2E_DNS', '223.5.5.5')  # must answer on TCP 53 and at https://<ip>/dns-query
SITE, SITE2, SNI = 'www.bing.com', 'www.cloudflare.com', 'www.apple.com'


def run(*a):
    r = subprocess.run([*X, *a], stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, encoding='utf-8',
                       errors='replace', timeout=120)
    return r.returncode, r.stdout


code, out = run('version')
print(out.strip())
if code:
    sys.exit('the binary does not run')
keys = run('x25519')[1]
priv = re.search(r'PrivateKey:\s*(\S+)', keys).group(1)
pub = re.search(r'(?:Password|PublicKey)[^:]*:\s*(\S+)', keys).group(1)
uid, sid = str(uuid.uuid4()), '0123abcd'

server = {
    'log': {'loglevel': 'info'},
    'inbounds': [{
        'listen': '127.0.0.1', 'port': 24443, 'protocol': 'vless',
        'settings': {'clients': [{'id': uid, **FLOW}], 'decryption': 'none'},
        'streamSettings': {**TRANSPORT, 'security': 'reality', 'realitySettings': {
            'target': SNI + ':443', 'serverNames': [SNI], 'privateKey': priv, 'shortIds': [sid]}}}],
    # the mark keeps --redirect from catching the server's own connections
    'outbounds': [{'protocol': 'freedom', 'streamSettings': {'sockopt': {'mark': 255}}}]}


def node(tag, fragment=False):
    stream = {
        'sockopt': {'mark': 255, 'domainStrategy': 'UseIP'}, **TRANSPORT, 'security': 'reality',
        'realitySettings': {'serverName': SNI, 'publicKey': pub, 'shortId': sid, 'spiderX': '/',
                            'fingerprint': 'chrome'}}
    if fragment:
        stream['finalmask'] = {'tcp': [{'type': 'fragment', 'settings': {
            'packets': 'tlshello', 'lengths': ['100-200'], 'delays': ['10-20'], 'maxSplit': '3-6'}}]}
    return {'tag': tag, 'protocol': 'vless', 'mux': {'enabled': False}, 'streamSettings': stream,
            'settings': {'address': '127.0.0.1', 'port': 24443, 'id': uid, 'encryption': 'none',
                         **FLOW, 'level': 0}}


def redir(tag, port, net, way):
    return {'tag': tag, 'port': port, 'protocol': 'tunnel',
            'settings': {'allowedNetwork': net, 'followRedirect': True},
            'streamSettings': {'sockopt': {'tproxy': way}},
            'sniffing': {'enabled': True, 'destOverride': ['http', 'tls', 'quic', 'fakedns'],
                         'metadataOnly': False, 'routeOnly': True}}


# Same shape as what Passwall's util_xray.lua generates
client = {
    'env': {'XRAY_LOCATION_ASSET': W}, 'log': {'loglevel': 'info'},
    'dns': {
        'tag': 'dns-global', 'disableCache': False, 'disableFallback': True, 'disableFallbackIfMatch': True,
        'queryStrategy': 'UseIP', 'useSystemHosts': True, 'hosts': {'test.local.example': '9.9.9.9'},
        'servers': [
            {'address': f'tcp://{DNS}:53', 'port': 53, 'queryStrategy': 'UseIPv4'},
            {'address': f'https://{DNS}/dns-query', 'queryStrategy': 'UseIPv4', 'domains': ['full:' + SITE2],
             'tag': 'dns-in-doh'},
            {'address': 'fakedns', 'domains': ['full:fake.example.com']}]},
    'fakedns': [{'ipPool': '198.18.0.0/16', 'poolSize': 65535}],
    'inbounds': [
        {'tag': 'socks-in', 'listen': '127.0.0.1', 'port': 24070, 'protocol': 'socks',
         'settings': {'auth': 'noauth', 'udp': True},
         'sniffing': {'enabled': True, 'destOverride': ['http', 'tls', 'quic'], 'routeOnly': True}},
        {'listen': '127.0.0.1', 'port': 24071, 'protocol': 'http', 'settings': {'allowTransparent': False}},
        redir('tcp_redir', 24041, 'tcp', 'redirect'),
        redir('udp_redir', 24042, 'udp', 'tproxy'),
        {'listen': '127.0.0.1', 'port': 24053, 'protocol': 'tunnel', 'tag': 'dns-in',
         'settings': {'allowedNetwork': 'tcp,udp'}}],
    'outbounds': [
        {'protocol': 'loopback', 'tag': 'default', 'settings': {'inboundTag': 'lo-to-b1'}},
        node('blc-a'), node('blc-b', fragment=True),
        {'protocol': 'dns', 'tag': 'dns-out', 'streamSettings': {'sockopt': {'dialerProxy': 'default'}},
         'settings': {'rewriteAddress': '8.8.8.8', 'rewritePort': 53, 'rewriteNetwork': 'tcp',
                      'rules': [{'action': 'hijack', 'qType': '1,28'}, {'action': 'direct'}]}},
        {'protocol': 'freedom', 'tag': 'direct', 'settings': {'finalRules': [{'action': 'allow'}]},
         'streamSettings': {'sockopt': {'mark': 255, 'domainStrategy': 'UseIP'}}},
        {'protocol': 'blackhole', 'tag': 'blackhole'}],
    'observatory': {'subjectSelector': ['blc-'], 'probeUrl': f'https://{SNI}/', 'probeInterval': '5s',
                    'enableConcurrency': True},
    'routing': {
        'domainStrategy': 'IPOnDemand',
        # no working node -> blackhole, so a pass always means the traffic went through REALITY
        'balancers': [{'tag': 'balancer-b1', 'selector': ['blc-a', 'blc-b'], 'fallbackTag': 'blackhole',
                       'strategy': {'type': 'leastPing'}}],
        'rules': [
            {'inboundTag': ['dns-in'], 'outboundTag': 'dns-out'},
            {'inboundTag': ['dns-global', 'dns-in-doh'], 'outboundTag': 'default'},
            {'inboundTag': ['lo-to-b1'], 'balancerTag': 'balancer-b1'},
            {'domain': ['domain:blocked.example'], 'outboundTag': 'blackhole'},
            {'ruleTag': 'default', 'network': 'tcp,udp', 'outboundTag': 'default'}]},
    'policy': {'levels': {'0': {'statsUserUplink': False, 'statsUserDownlink': False}}},
    'version': {'min': '26.9.9'}}

bad = 0


def check(name, ok, info=''):
    global bad
    bad += not ok
    print('PASS' if ok else 'FAIL', name, info, flush=True)


def save(name, c):
    p = os.path.join(W, name)
    with open(p, 'w') as f:
        json.dump(c, f)
    return p


def retry(f, n=4):
    for i in range(n):
        ok, info = f()
        if ok:
            break
        time.sleep(3)
    return ok, info


def curl(*a):
    null = 'NUL' if os.name == 'nt' else '/dev/null'
    r = subprocess.run(['curl', '-s', '-o', null, '-w', '%{http_code} %{size_download}', '--noproxy', '',
                        '--max-time', '30', *a], stdout=subprocess.PIPE, text=True)
    return r.stdout[:1] in ('2', '3'), r.stdout


def dns(name):
    q = struct.pack('>6H', 7, 256, 1, 0, 0, 0) + b''.join(bytes([len(x)]) + x.encode() for x in name.split('.')) \
        + b'\0' + struct.pack('>2H', 1, 1)
    with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as s:
        s.settimeout(10)
        try:
            s.sendto(q, ('127.0.0.1', 24053))
            d = s.recv(4096)
        except OSError as e:
            return False, str(e)
    return struct.unpack('>H', d[6:8])[0] > 0, socket.inet_ntoa(d[-4:])


paths = {'server': save('server.json', server), 'client': save('client.json', client)}
for n, p in paths.items():
    code, out = run('run', '-test', '-c', p)
    check('config ' + n, code == 0, out[-600:] if code else '')
for what in ('grpc', OTHER):
    c = json.loads(json.dumps(client))
    c['outbounds'][1]['streamSettings']['method'] = what
    code, out = run('run', '-test', '-c', save('bad.json', c))
    check('rejects ' + what, code != 0 and 'not included in this minimal build' in out)
c = json.loads(json.dumps(client))
c['outbounds'][1]['protocol'] = 'vmess'
check('rejects vmess', run('run', '-test', '-c', save('bad.json', c))[0] != 0)

procs, logs = [], {}
rule = None
try:
    for n, p in paths.items():
        logs[n] = open(os.path.join(W, n + '.log'), 'w')
        procs.append(subprocess.Popen([*X, 'run', '-c', p], stdout=logs[n], stderr=subprocess.STDOUT))
        time.sleep(3)
    # A fresh REALITY server holds its first connections for about 5 s, so the first probe may fail.
    alive, end = set(), time.time() + 120
    while len(alive) < 2 and time.time() < end:
        time.sleep(1)
        with open(os.path.join(W, 'client.log'), encoding='utf-8', errors='replace') as f:
            alive = set(re.findall(r'the outbound (\S+) is alive', f.read()))
    check('both nodes are alive', len(alive) == 2, ' '.join(sorted(alive)))
    socks, http = ('-x', 'socks5h://127.0.0.1:24070'), ('-x', 'http://127.0.0.1:24071')
    check('socks, https', *retry(lambda: curl(*socks, f'https://{SITE}/')))
    check('http proxy, https', *retry(lambda: curl(*http, f'https://{SITE2}/')))
    check('socks, plain http', *retry(lambda: curl(*socks, f'http://{SITE}/')))
    ok, info = curl(*socks, 'http://blocked.example/')
    check('blackhole rule', not ok, info)
    check('dns over tcp', *retry(lambda: dns(SITE)))
    check('dns over https', *retry(lambda: dns(SITE2)))
    ok, ip = dns('fake.example.com')
    check('fakedns', ip.startswith('198.18.'), ip)
    if REDIRECT:
        ip = socket.getaddrinfo(SITE, 443, socket.AF_INET)[0][4][0]
        rule = ['OUTPUT', '-p', 'tcp', '-d', ip, '--dport', '443', '-m', 'mark', '!', '--mark', '255',
                '-j', 'REDIRECT', '--to-ports', '24041']
        subprocess.run(['iptables', '-t', 'nat', '-A', *rule], check=True)
        check('transparent proxy (REDIRECT)',
              *retry(lambda: curl('--resolve', f'{SITE}:443:{ip}', f'https://{SITE}/')))
finally:
    if rule:
        subprocess.run(['iptables', '-t', 'nat', '-D', *rule])
    for p in procs:
        check('still running', p.poll() is None)
        p.kill()
        p.wait()
    for f in logs.values():
        f.close()
text = {n: open(os.path.join(W, n + '.log'), encoding='utf-8', errors='replace').read() for n in logs}
check('server saw the requests', f'tcp:{SITE}:443' in text['server'])
if REDIRECT:
    check('redirect went through REALITY', f'tcp:{ip}:443' in text['server'], ip)
check('no panic', not any('panic' in t for t in text.values()))
if bad:
    for n, t in text.items():
        print(f'===== {n} log (end)\n{t[-5000:]}')
    sys.exit(f'{bad} check(s) failed')
print('ALL PASS')
