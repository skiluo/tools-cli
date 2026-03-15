# tools-cli

CLI 工具集合。

## 当前重点

本仓库当前主要维护 `export-browser-cookies`，用于在 macOS 上从 Chromium 系浏览器导出 cookies，并可选导入到本地自动化工具。

## export-browser-cookies

### 功能说明

- 读取浏览器 Profile 中未过期的 cookies
- 通过 macOS Keychain 解密 cookie 值
- 支持按精确域名（`host_key`）过滤
- 将 cookies 以 JSON 输出到 stdout
- 可选导入到 `agent-browser` 或 `pinchtab`

### 支持的浏览器

- Comet（别名：`comet`、`perplexity`）
- Chrome（别名：`chrome`、`google-chrome`）
- Arc（别名：`arc`）
- Brave（别名：`brave`）
- Edge（别名：`edge`）

### 运行前提

- macOS
- Go 1.19+
- 可访问 macOS Keychain

### 构建

```bash
cd export-browser-cookies/scripts
go build -o export-cookies .
```

### 命令格式

```bash
./export-cookies [--browser <name>] [--domain <domain1,domain2,...>] [--profile <profile>] [--import-by <target>] [--help]
```

### 参数说明

- `--browser`：浏览器名称或别名，默认 `chrome`
- `--domain`：逗号分隔域名列表，按 cookie `host_key` 精确匹配
- `--profile`：浏览器 profile 目录，默认 `Default`
- `--import-by`：导入目标，支持 `agent-browser` 和 `pinchtab`
- `--help` / `-h`：显示帮助信息

### 使用示例

导出 Chrome 中所有未过期 cookies：

```bash
cd export-browser-cookies/scripts
./export-cookies --browser chrome
```

仅导出 `.github.com`：

```bash
./export-cookies --browser chrome --domain .github.com
```

使用非默认 Profile 导出：

```bash
./export-cookies --browser edge --profile "Profile 1" --domain .github.com
```

导出并导入到 agent-browser：

```bash
./export-cookies --browser chrome --domain .github.com,github.com --import-by agent-browser
```

导出并导入到 pinchtab：

```bash
./export-cookies --browser chrome --domain .github.com --import-by pinchtab
```

### 输出行为

- 不传 `--import-by`：将 cookie JSON 数组输出到 stdout
- 传入 `--import-by`：执行导入并在 stderr 输出按域名汇总

### 说明

- 某个浏览器首次运行时，macOS 可能弹出 Keychain 授权窗口
- 若需要文件产物，可手动重定向输出（例如 `> cookie.json`）
- 域名匹配为精确匹配，通常需包含 `.`，如 `.github.com,github.com`
