# RealAddressGenerator

多国版真实地址生成器：40 国，选国家 → 州/省 → 城市，一次生成 1–5 条地址。
真实国家从文件里的真实地址记录随机抽取（街道/城市/州/邮编/经纬度原样取自记录）；
暂无真实数据的国家按模板生成（城市/街道/邮编格式 + 姓名/电话按国家模板），结果卡片上明确标注来源。

## 部署方式

服务是 Go 单二进制 + 内嵌前端，默认端口 6700（环境变量 `PORT` 可改），数据文件编译时内嵌，
运行时不需要额外文件。下面五种方式任选其一。

### 方法一：Docker Compose（推荐）

新建 `docker-compose.yml`：

```yaml
services:
  realaddressgenerator:
    image: ghcr.io/gugetang/realaddressgenerator:latest
    container_name: realaddressgenerator
    restart: unless-stopped
    ports:
      - "6700:6700"
    environment:
      - PORT=6700
```

```bash
docker compose up -d
curl http://127.0.0.1:6700/api/health   # {"ok":true}
```

更新：`docker compose pull && docker compose up -d`。

### 方法二：Docker run

```bash
docker run -d --name realaddressgenerator --restart unless-stopped \
  -p 6700:6700 -e PORT=6700 \
  ghcr.io/gugetang/realaddressgenerator:latest
```

镜像由 `.github/workflows/docker.yml` 自动构建并推送到 GHCR（多架构 linux/amd64, linux/arm64）：
每次 push 到 main 推 SHA tag 和 latest；`v*` tag 额外推版本号 tag。

### 方法三：源码编译运行

```bash
git clone https://github.com/gugetang/RealAddressGenerator.git
cd RealAddressGenerator
go build -o realaddressgenerator .
PORT=6700 ./realaddressgenerator
```

开发调试直接 `go run .` 即可。需要 Go 1.23+。

### 方法四：systemd 服务

把方法三编译出的二进制放到 `/opt/realaddressgenerator/realaddressgenerator`，
新建 `/etc/systemd/system/realaddressgenerator.service`：

```ini
[Unit]
Description=Real Address Generator
After=network.target

[Service]
ExecStart=/opt/realaddressgenerator/realaddressgenerator
Environment=PORT=6700
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

```bash
systemctl daemon-reload
systemctl enable --now realaddressgenerator
systemctl status realaddressgenerator
```

### 方法五：1Panel

1Panel → 容器 → 编排 → 创建编排项目，粘贴方法一的 `docker-compose.yml` 内容，
创建后启动即可；日志、重启、更新都在 1Panel 里操作。

### 反向代理（可选，配域名时用）

服务本身只监听本地端口，对外用反代，例如 OpenResty / Nginx：

```nginx
server {
    listen 443 ssl;
    server_name dz.alicloud.ru;
    # ssl_certificate / ssl_certificate_key 略（用已有通配符证书 *.alicloud.ru）
    location / {
        proxy_pass http://127.0.0.1:6700;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

## 接口

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/` | 前端页面（no-store） |
| GET | `/api/countries` | 40 国列表（供下拉）：每国含 `regionEn`（洲英文名）、`states` 为 `{name, nameCn}` 数组（`nameCn` 为空表示无通用中文名） |
| GET | `/api/cities?country=XX&state=YY` | 该州/省城市列表（state 为空返回全部）：每城含 `name`、`nameCn`、`state`、`stateCn`、`zip` |
| GET | `/api/generate?country=XX&state=&city=&count=1..5&requireNumber=0\|1&gender=any\|male\|female&ageMin=18&ageMax=65` | 生成地址：每条结果除姓名、性别、电话、地址外，还带 `age`、`dob`，以及城市/州的中文名 `cityCn`、`stateCn`（无通用中文名时为空） |
| GET | `/api/health` | `{"ok":true}` |

`count` 限 1–5，非法参数返回 400；某国数据文件缺失时返回 503 并写明缺失文件。
`gender` 默认 `any`（随机男女），`male` 只生成男性名字、`female` 只生成女性名字。
`ageMin`/`ageMax` 默认 18/65，范围 0–120，`ageMin` 大于 `ageMax` 时返回 400。
每条返回结果除姓名、性别、电话、地址外，还带 `age`（整数，区间内均匀随机）和 `dob`（出生日期，`YYYY-MM-DD`，与 `age` 一致）。
中英双语显示：国家、洲、州/省、城市在前端都显示“中文 · 原文”（无通用中文名时只显示原文；中文本就是中文的只显示一次）。
完整地址（`fullAddress`）保持英文原样。翻译数据在 `data/i18n.json`（洲 5 个、州 676 个、城市 476 个；只收有把握的标准译名，拿不准的一律留英文）。

## 数据

- `data/countries.json`：40 国（code、中文名、英文名、地区、电话区号、电话分组、州列表、来源 real/template、姓名分组）
- `data/i18n.json`：中英译名（洲英文名、州/城市中文名，按国家区分；只收有把握的标准译名）
- `data/addresses/<CC>.json`：真实国家地址记录（street、number、city、state、stateName、zip、lat、lng）
- `data/templates/<CC>.json`：模板国家（城市、所属州/省、邮编示例、街道列表、邮编格式）
- `data/postal.json`：模板国家各城市的 GeoNames 真实邮编（每市最多 20 个），供生成时优先取用
- `data/names.json`：按语言分组的姓名池（男名/女名/姓氏）

数据文件编译时由 `go:embed` 内嵌进二进制；启动时读进内存。替换数据后重新构建即可。

模板国家邮编三级优先级（不再按格式随机编，只有最后一级才用格式生成）：
1. GeoNames 该城市真实邮编（`data/postal.json`，83 个城市有）；
2. 模板里该城市的示例邮编（该市真实存在过的邮编，110 个城市用这一级）；
3. 按该国 `zipFormat` 随机生成（最后兜底；现有数据里没有城市走到这一级）。
香港、澳门无邮编制度，邮编为空。GeoNames 有邮编文件的模板国家 13 个（加拿大、英国、香港、印度尼西亚、印度、斯里兰卡、蒙古、澳门、马来西亚、菲律宾、泰国、土耳其、越南），其中加拿大只有 3 位 FSA 前缀、英国只有 outward 码（都不是完整邮编，作废，退回示例邮编）；无文件的 7 国（不丹、埃及、加纳、吉尔吉斯斯坦、缅甸、尼日利亚、塔吉克斯坦）直接用示例邮编。土耳其、泰国的 GeoNames 邮编取到省一级（省与市同名），其余取到市一级。详见 `data/DATA_SOURCES.md`。

当前数据状态：20 国真实数据（共 11,475 条记录：美国、法国、澳大利亚、墨西哥、荷兰、瑞典、日本、阿根廷、巴西、德国、意大利、西班牙、俄罗斯、韩国、新加坡、沙特、南非、中国、哈萨克斯坦、台湾），20 国模板数据（193 个城市：加拿大、英国、土耳其、印度、印度尼西亚、泰国、越南、马来西亚、菲律宾、缅甸、蒙古国、吉尔吉斯斯坦、塔吉克斯坦、斯里兰卡、不丹、埃及、尼日利亚、加纳、香港、澳门）。真实数据到位后直接替换 `data/` 下对应文件即可，无需改代码。数据来源与加工方式见 `data/DATA_SOURCES.md`。

## 合规

生成的地址仅用于测试、演示，不得用于欺诈、冒充等非法用途。
