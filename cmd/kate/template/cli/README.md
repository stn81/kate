# kateapp

kate CLI 原型（`kate new <module> -kind cli`）：一次性批处理 / 运维工具，跑完即退。
没有 httpsrv、grpcsrv、profiling、pid 文件与热升级——那些是常驻服务（`-kind service`）的关注点。

## 构建与运行

```bash
./scripts/build.sh dev        # 构建到 outputs/{bin,conf}
./outputs/bin/kateapp hello   # 示例子命令
./outputs/bin/kateapp version
```

## ⚠️ bin/ 这层目录不能省

`app.GetDefaultConfigFile()` 的解析规则是 `Dir(Dir(可执行文件))/conf/<app>.ini`，
即**以二进制的祖父目录为 home**。所以：

```
<home>/
├── bin/<app>          ← 二进制必须在 bin/ 下
└── conf/<app>.ini     ← 默认配置在这里被找到
```

把二进制平铺成 `<home>/<app>` 会让 home 解析成 `<home>` 的父目录，默认配置路径
静默指向别处（不报错，只是读不到你以为的那份）。部署时整体拷贝 `outputs/`，
或自行保持 `bin/` + `conf/` 结构；也可以显式 `--config <path>` 绕开默认解析。

## 写你自己的命令

`app/kateapp/cmd/cmd_hello.go` 是样板：**加载配置 → 初始化依赖 → 干活 → 退出**。
照着写一个 `cmd_<yourcmd>.go`，在 `app/kateapp/main.go` 里 `AddCommand` 注册，
然后删掉 `cmd_hello.go`。

约定：
- **stdout 只放数据产物**（CSV / JSON），便于管道与重定向；**日志一律走 stderr**。
- 子命令用 `RunE` 返回 error，`main` 会打印并以**非零码退出**，供调度器 / shell 判定。
- redis / mysql 的连接超时按秒配（见 `scripts/conf/*.ini` 的注释）：批处理会一次性
  拉大 key，常驻服务那套 20ms 会直接超时。
