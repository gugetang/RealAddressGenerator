# RealAddressGenerator

多国版真实地址生成器：40 国，选国家 → 州/省 → 城市，一次生成 1–5 条地址。
真实国家从文件里的真实地址记录随机抽取（街道/城市/州/邮编/经纬度原样取自记录）；
暂无真实数据的国家按模板生成（城市/街道/邮编格式 + 姓名/电话按国家模板），结果卡片上明确标注来源。

## 运行

```bash
go run .            # 默认端口 6700
PORT=6700 go run .
```

或编译后运行：

```bash
go build -o app .
PORT=6700 ./app
```

## 接口

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/` | 前端页面（no-store） |
| GET | `/api/countries` | 40 国列表（供下拉） |
| GET | `/api/cities?country=XX&state=YY` | 该州/省城市列表（state 为空返回全部） |
| GET | `/api/generate?country=XX&state=&city=&count=1..5&requireNumber=0\|1` | 生成地址 |
| GET | `/api/health` | `{"ok":true}` |

`count` 限 1–5，非法参数返回 400；某国数据文件缺失时返回 503 并写明缺失文件。

## 数据

- `data/countries.json`：40 国（code、中文名、英文名、地区、电话区号、电话分组、州列表、来源 real/template、姓名分组）
- `data/addresses/<CC>.json`：真实国家地址记录（street、number、city、state、stateName、zip、lat、lng）
- `data/templates/<CC>.json`：模板国家（城市、所属州/省、邮编示例、街道列表、邮编格式）
- `data/names.json`：按语言分组的姓名池（男名/女名/姓氏）

数据文件编译时由 `go:embed` 内嵌进二进制；启动时读进内存。替换数据后重新构建即可。

当前数据状态：仅美国（US）为真实数据（12 条样本记录），其余 39 国为模板样本数据，
真实数据到位后直接替换 `data/` 下对应文件即可，无需改代码。

## Docker

```bash
docker build -t ghcr.io/gugetang/realaddressgenerator:latest .
docker run -d --name realaddressgenerator -p 6700:6700 \
  -e PORT=6700 ghcr.io/gugetang/realaddressgenerator:latest
```

镜像由 `.github/workflows/docker.yml` 自动构建并推送到 GHCR（多架构 linux/amd64, linux/arm64）：
push 到 main 推 SHA tag；`v*` tag 推 latest + 版本号 tag。

## 部署（LosAngeles，端口 6700，域名 dz.alicloud.ru）

部署方式同 VPS-ValueCalculator：SSH pull loop 等新镜像（校验 Created 时间戳防中间镜像），
`docker compose up -d`，curl 验证。反代域名 dz.alicloud.ru 需确认反代位置后另行配置（不在本仓库内）。

## 合规

生成的地址仅用于测试、演示，不得用于欺诈、冒充等非法用途。
