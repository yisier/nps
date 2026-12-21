<template>
  <div class="page-container">
    <Card class="gap-0 py-0">
      <CardContent class="flex flex-wrap items-center gap-3 p-4 sm:p-5">
        <iframe
          src="https://ghbtns.com/github-btn.html?user=cnlh&repo=nps&type=star&count=true&size=large"
          frameborder="0"
          scrolling="0"
          width="160px"
          height="30px"
          class="rounded-md"
        />
        <iframe
          src="https://ghbtns.com/github-btn.html?user=cnlh&repo=nps&type=watch&count=true&size=large&v=2"
          frameborder="0"
          scrolling="0"
          width="160px"
          height="30px"
          class="rounded-md"
        />
        <iframe
          src="https://ghbtns.com/github-btn.html?user=cnlh&repo=nps&type=fork&count=true&size=large"
          frameborder="0"
          scrolling="0"
          width="158px"
          height="30px"
          class="rounded-md"
        />
      </CardContent>
    </Card>

    <Card class="gap-0 py-0">
      <CardHeader class="border-b px-5 py-4">
        <CardTitle>域名代理模式</CardTitle>
      </CardHeader>
      <CardContent class="space-y-3 p-5 text-sm leading-relaxed text-muted-foreground">
        <p><b class="text-foreground">适用范围：</b> 小程序开发、微信公众号开发、产品演示</p>
        <div>
          <p class="font-medium text-foreground">假设场景：</p>
          <ul class="mt-1 list-disc space-y-1 pl-5">
            <li>有一个域名 proxy.com，有一台公网机器 ip 为 {{ boot.ip }}</li>
            <li>两个内网开发站点 127.0.0.1:81，127.0.0.1:82</li>
            <li>想通过 a.proxy.com 访问 127.0.0.1:81，通过 b.proxy.com 访问 127.0.0.1:82</li>
          </ul>
        </div>
        <p class="font-medium text-foreground">使用步骤：</p>
        <ol class="list-decimal space-y-1.5 pl-5">
          <li>将 *.proxy.com 解析到公网服务器 {{ boot.ip }}</li>
          <li>在客户端管理中创建一个客户端，记录下验证密钥</li>
          <li>点击该客户端的域名管理，添加两条规则：1、域名：a.proxy.com，内网目标：127.0.0.1:81；2、域名：b.proxy.com，内网目标：127.0.0.1:82</li>
          <li>
            内网客户端运行
            <pre class="mt-1.5"><code>./npc -server={{ boot.ip }}:{{ boot.tunnelPort }} -vkey=客户端的密钥</code></pre>
          </li>
          <li>现在访问 a.proxy.com，b.proxy.com 即可成功</li>
        </ol>
        <p>
          注：上文中提到公网 ip（{{ boot.ip }}）为系统自动识别，如果是在测试环境中请自行对应，
          <b class="text-foreground">如需使用 https 请在配置文件中将 https 端口设置为 443，并将对应的证书文件路径添加到配置文件中</b>
        </p>
      </CardContent>
    </Card>

    <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
      <Card class="gap-0 py-0">
        <CardHeader class="border-b px-5 py-4">
          <CardTitle>TCP 隧道模式</CardTitle>
        </CardHeader>
        <CardContent class="space-y-3 p-5 text-sm leading-relaxed text-muted-foreground">
          <p><b class="text-foreground">适用范围：</b> ssh、远程桌面等 TCP 连接场景</p>
          <p><b class="text-foreground">假设场景：</b> 想通过访问公网服务器 {{ boot.ip }} 的 8001 端口，连接内网机器 10.1.50.101 的 22 端口，实现 ssh 连接</p>
          <p class="font-medium text-foreground">使用步骤：</p>
          <ol class="list-decimal space-y-1.5 pl-5">
            <li>在客户端管理中创建一个客户端，记录下验证密钥</li>
            <li>
              内网客户端运行
              <pre class="mt-1.5"><code>./npc -server={{ boot.ip }}:{{ boot.tunnelPort }} -vkey=客户端的密钥</code></pre>
            </li>
            <li>在该客户端隧道管理中添加一条 TCP 隧道，填写监听的端口（8001）、内网目标 IP 和目标端口（10.1.50.101:22），选择压缩方式，保存。</li>
            <li>访问公网服务器 IP（{{ boot.ip }}），填写的监听端口（8001），相当于访问内网 IP（10.1.50.101）目标端口（22），例如：ssh -p 8001 root@{{ boot.ip }}</li>
          </ol>
          <p>注：上文中提到公网 ip（{{ boot.ip }}）为系统自动识别，如果是在测试环境中请自行对应，默认内网客户端已经启动</p>
        </CardContent>
      </Card>

      <Card class="gap-0 py-0">
        <CardHeader class="border-b px-5 py-4">
          <CardTitle>UDP 隧道模式</CardTitle>
        </CardHeader>
        <CardContent class="space-y-3 p-5 text-sm leading-relaxed text-muted-foreground">
          <p><b class="text-foreground">适用范围：</b> 内网 DNS 解析等 UDP 连接场景</p>
          <p><b class="text-foreground">假设场景：</b> 内网有一台 DNS（10.1.50.102:53），在非内网环境下想使用该 DNS，公网服务器为 {{ boot.ip }}</p>
          <p class="font-medium text-foreground">使用步骤：</p>
          <ol class="list-decimal space-y-1.5 pl-5">
            <li>在客户端管理中创建一个客户端，记录下验证密钥</li>
            <li>
              内网客户端运行
              <pre class="mt-1.5"><code>./npc -server={{ boot.ip }}:{{ boot.tunnelPort }} -vkey=客户端的密钥</code></pre>
            </li>
            <li>在该客户端的隧道管理中添加一条 UDP 隧道，填写监听的端口（53）、内网目标 IP 和目标端口（10.1.50.102:53），选择压缩方式，保存。</li>
            <li>修改本机 DNS 为 {{ boot.ip }}，则相当于使用 10.1.50.202 作为 DNS 服务器</li>
          </ol>
          <p>注：上文中提到公网 ip（{{ boot.ip }}）为系统自动识别，如果是在测试环境中请自行对应，默认内网客户端已经启动</p>
        </CardContent>
      </Card>

      <Card class="gap-0 py-0">
        <CardHeader class="border-b px-5 py-4">
          <CardTitle>SOCKS5 代理模式</CardTitle>
        </CardHeader>
        <CardContent class="space-y-3 p-5 text-sm leading-relaxed text-muted-foreground">
          <p><b class="text-foreground">适用范围：</b> 在外网环境下如同使用 VPN 一样访问内网设备或者资源</p>
          <p><b class="text-foreground">假设场景：</b> 想将公网服务器 {{ boot.ip }} 的 8003 端口作为 SOCKS5 代理，达到访问内网任意设备或者资源的效果</p>
          <p class="font-medium text-foreground">使用步骤：</p>
          <ol class="list-decimal space-y-1.5 pl-5">
            <li>在客户端管理中创建一个客户端，记录下验证密钥</li>
            <li>
              内网客户端运行
              <pre class="mt-1.5"><code>./npc -server={{ boot.ip }}:{{ boot.tunnelPort }} -vkey=客户端的密钥</code></pre>
            </li>
            <li>在该客户端隧道管理中添加一条 SOCKS5 代理，填写监听的端口（8003），验证用户名和密码自行选择（建议先不填，部分客户端不支持，proxifier 支持），选择压缩方式，保存。</li>
            <li>在外网环境的本机配置 SOCKS5 代理，IP 为公网服务器 IP（{{ boot.ip }}），端口为填写的监听端口（8003），即可畅享内网了</li>
          </ol>
          <p>注：上文中提到公网 ip（{{ boot.ip }}）为系统自动识别，如果是在测试环境中请自行对应，默认内网客户端已经启动</p>
        </CardContent>
      </Card>

      <Card class="gap-0 py-0">
        <CardHeader class="border-b px-5 py-4">
          <CardTitle>HTTP 代理模式</CardTitle>
        </CardHeader>
        <CardContent class="space-y-3 p-5 text-sm leading-relaxed text-muted-foreground">
          <p><b class="text-foreground">适用范围：</b> 在外网环境下访问内网站点</p>
          <p><b class="text-foreground">假设场景：</b> 想将公网服务器 {{ boot.ip }} 的 8004 端口作为 HTTP 代理，访问内网网站</p>
          <p class="font-medium text-foreground">使用步骤：</p>
          <ol class="list-decimal space-y-1.5 pl-5">
            <li>在客户端管理中创建一个客户端，记录下验证密钥</li>
            <li>
              内网客户端运行
              <pre class="mt-1.5"><code>./npc -server={{ boot.ip }}:{{ boot.tunnelPort }} -vkey=客户端的密钥</code></pre>
            </li>
            <li>在该客户端隧道管理中添加一条 HTTP 代理，填写监听的端口（8004），选择压缩方式，保存。</li>
            <li>在外网环境的本机配置 HTTP 代理，IP 为公网服务器 IP（{{ boot.ip }}），端口为填写的监听端口（8004），即可访问了</li>
          </ol>
          <p>注：上文中提到公网 ip（{{ boot.ip }}）为系统自动识别，如果是在测试环境中请自行对应，默认内网客户端已经启动</p>
        </CardContent>
      </Card>
    </div>

    <Card class="gap-0 py-0">
      <CardContent class="p-5 text-sm text-muted-foreground">
        <b class="text-foreground">单个客户端可以添加多条隧道或者域名解析</b>
      </CardContent>
    </Card>
  </div>
</template>

<script setup>
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { boot } from '@/lib/bootstrap'
</script>
