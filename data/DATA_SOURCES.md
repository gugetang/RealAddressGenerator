# 数据来源说明（RealAddressGenerator）

生成日期：2026-12-16。所有地址数据均来自公开数据源加工，**没有复制** addrgen.vip /
zhenshidizhi.com / dizhi.alicloud.ru 的数据文件或接口返回的地址记录。
真实数据共 20 国、**11,475 条**记录；`data/` 总计 **2,232,859 字节（2.13 MB）**，
其中 `addresses/` 2,057,465 字节、`templates/` 53,289 字节、`countries.json` 21,577 字节、
`names.json` 34,745 字节、`i18n.json` 38,576 字节、`postal.json` 15,854 字节。

国家元数据（`countries.json`）的州/省列表与电话区号/格式主要参考
`https://www.zhenshidizhi.com/api/countries/public` 公开接口（仅取国家元数据，
不取地址记录）；CN、MX、SA、ZA 四国不在该接口中，州/省与电话格式按公开常识补齐。
RU 州列表在该接口基础上补了实际采样覆盖的两个联邦主体；
JP 的 `宫崎県` 一字按正确日文写作 `宮崎県`（该接口原文为简体 `宫`）。

## 真实数据国家（20 国，`data/addresses/<CC>.json`）

记录格式：`{"street","number","city","state","stateName","zip","lat","lng"}`。
`state`：美国为州代码（如 `NV`，`stateName` 为全名）；其他国家 `state` 与
`stateName` 相同，为 `countries.json` 中 `states` 列表里的全名。

| 国家 | 记录数 | 覆盖 | 来源与加工 |
|---|---|---|---|
| US 美国 | 5087 | 50 州 + DC，各约 100 条（MA 95、VT 94、NJ 98） | OpenAddresses（`results.openaddresses.io/state.txt`，2026-12-16 拉取）。每州取 1–3 个县/市源，保留门牌号+街道+城市+5 位邮编+经纬度齐全的记录；10 个州的首选源缺邮编，改用该州最大源（含 statewide）重试；NH 全州源均无邮编，改用 GeoNames US 邮编最近点补齐；13 条门牌号为 `0` 的记录已剔除。 |
| AU 澳大利亚 | 480 | NSW/VIC/QLD/TAS/ACT 各 80 条 | OpenAddresses 直取（city+postcode 齐全）；NSW/VIC/ACT 三源无邮编，改用 GeoNames AU 邮编最近点补齐。SA/WA/NT 在 OpenAddresses 中无数据源，未覆盖。 |
| BR 巴西 | 300 | RS/PE/SP/RJ/MG 共 6 源 | OpenAddresses 街道+门牌号+经纬度；城市与邮编取自 GeoNames BR 邮编最近点（≤5km），邮编为 8 位（去横线）。Canoas 等城市取到的是城市通用邮编（如 92000000）。 |
| AR 阿根廷 | 300 | CABA 150、Mendoza 150 | OpenAddresses 街道+门牌号+经纬度；GeoNames AR 邮编点在布宜诺斯艾利斯/门多萨城区过于稀疏（最近点 3–4km 外、地名与邮编均错），改用 Nominatim 反向地理编码（OSM 数据，1.2 秒/请求）取城市+州+邮编。CABA 邮编为 CPA 全码（如 C1417CUN），其余为 4 位。 |
| MX 墨西哥 | 480 | 8 个州各 60 条 | OpenAddresses statewide 源直取（city+postcode 齐全），门牌号为 0 的记录剔除。 |
| FR 法国 | 500 | 10 个省各 50 条 | 法国国家地址库 BAN（Base Adresse Nationale，`adresse.data.gouv.fr/data/ban/adresses/latest/csv/adresses-<省代码>.csv.gz`）：巴黎 75、马赛 13、里昂 69、波尔多 33、里尔 59、图卢兹 31、尼斯 06、南特 44、蒙彼利埃 34、斯特拉斯堡 67。门牌号+街道+市镇+5 位邮编+经纬度齐全。 |
| DE 德国 | 300 | Berlin/Hamburg/NRW/Hessen 共 6 源 | OpenAddresses 直取邮编；CITY 为空的源用源名定城市（Berlin/Hamburg/Köln/Frankfurt am Main/Wuppertal/Wesel）；Hamburg、Wuppertal 两源无邮编，改用 GeoNames DE 邮编最近点补齐。 |
| IT 意大利 | 300 | Piemonte/Emilia-Romagna/Friuli-Venezia Giulia | OpenAddresses 街道+门牌号+经纬度；CITY 为空或邮编缺失的源用 GeoNames IT 邮编最近点补齐城市与 5 位邮编。 |
| ES 西班牙 | 300 | Navarra 150、Canarias 150 | OpenAddresses Navarra statewide 直取；`es/32628` 为 Las Palmas（邮编 35xxx，CITY/REGION 为空），城市取 GeoNames ES 最近点，邮编取记录本身，州定为 Canarias。 |
| RU 俄罗斯 | 300 | Москва/Санкт-Петербург/Волгоградская/Ханты-Мансийский/Чечня | OpenAddresses 直取；Moscow、St Petersburg、Khanty-Mansi 三源无邮编，改用 GeoNames RU 邮编最近点补齐；Grozny 源 CITY 为空，城市定为 Грозный。俄式门牌如 `дом 23, строение 2` 已归一为 `23, строение 2`，街道含 `дом` 的记录保留原街道。 |
| NL 荷兰 | 480 | 12 省各 40 条 | OpenAddresses `nl/countrywide`（9,146,553 条）流式全量扫描，按 REGION（省）分桶抽样。邮编为荷兰格式 `1011AB`。 |
| SE 瑞典 | 400 | 6 个省共 8 市 | OpenAddresses 市镇源直取；Göteborg/Kalmar/Västerås 三源无邮编，改用 GeoNames SE 邮编最近点补齐。邮编去空格为 5 位。源数据有双重 UTF-8 编码乱码（如 `StÃ¶...`），已修复。 |
| JP 日本 | 400 | 8 个县各 50 条 | OpenAddresses 街道（町丁）+番地+经纬度；城市与 7 位邮编取自 GeoNames JP 邮编最近点（≤5km），城市名为罗马字（如 Fukui）。 |
| KR 韩国 | 300 | 서울/부산/강원/제주 | OpenAddresses 道路名+建筑号+经纬度；城市（洞/面）与 5 位邮编取自 GeoNames KR 邮编最近点（≤5km）。 |
| SG 新加坡 | 300 | 全国 | OpenAddresses 街道+门牌号+经纬度；6 位邮编取自 GeoNames SG 邮编最近点（≤5km），城市固定为 Singapore。 |
| TW 台湾 | 114 | 臺北 30、高雄 30、花蓮 30、宜蘭 9、桃園 6、嘉義 6、臺南 3 | OpenAddresses 街道+號+经纬度；Nominatim 反向地理编码（OSM 数据）取區/鄉鎮級城市与 3 位邮编。原计划约 270 条（9 源×30），但重跑时 Nominatim 限流（请求超时、重试后仍失败）无法完成，最终采用首轮已成功富化的 114 条；新北、苗栗两源首轮富化为 0，臺中数据源在 OpenAddresses 索引中缺失，均未覆盖。全角数字门牌已归一为半角。 |
| KZ 哈萨克斯坦 | 234 | 14 个州/直辖市（Karaganda、Jambyl、Nur-Sultan、Aktobe、East Kazakhstan、West Kazakhstan、Zhetysu、Atyrau、Abai、Mangystau、Almaty、Kyzylorda、Ulytau、Pavlodar、Kostanay） | OpenAddresses countrywide 前 40 万条有效记录中取 400 候选；GeoNames 无 KZ 邮编文件，改用 Nominatim 反向地理编码（accept-language=ru）取城市+州+6 位邮编，234/400 成功富化。城市名已去掉 `қаласының әкімшілігі` / `городская администрация` 等行政后缀，州名映射为 countries.json 中的英文名。覆盖为 countrywide 文件前段记录，非严格全国均匀取样。 |
| SA 沙特阿拉伯 | 300 | Yanbu（延布）一城 | OpenAddresses Yanbu 英文源直取街道+门牌号+经纬度；GeoNames 无 SA 邮编文件，改用 Nominatim 反向地理编码（accept-language=en）取城市+州+5 位邮编。覆盖仅限延布：OA 的 SA countrywide（7,598,349 条）过大未处理，其余城市暂无公开源。 |
| ZA 南非 | 300 | Western Cape/Gauteng/Eastern Cape 各 100 条 | OpenAddresses 街道+门牌号+经纬度；城市取源名（Cape Town/Gqeberha）或 DISTRICT，4 位邮编取自 GeoNames ZA 邮编最近点（≤5km）。 |
| CN 中国 | 300 | 仅武汉市（湖北省） | OpenAddresses 仅有武汉一源（`cn/42/wuhan`，3,428 条），街道+门牌号+经纬度为真；城市固定武汉市，6 位邮编取自 GeoNames CN 邮编最近点（武汉通用邮编 430000，精度到市一级）。其余城市暂无公开源。 |

加工通用规则：记录原样取自同一真实地址（街道/城市/州/邮编/经纬度不跨记录拼凑）；
GeoNames / Nominatim 补齐时只补城市与邮编两项，且最近点距离超过约 5km 的记录丢弃；
去重（街道+城市+邮编）；街道/城市全大写时转标题格式，修复双重编码乱码；
门牌号为 `0` / `S/N` 的记录剔除。

## 模板国家（20 国，`data/templates/<CC>.json`）

明确标注 **template**：无可用的公开真实地址源（或仅有街道无邮编且无可靠补齐源），
先用模板生成。格式：`{"cities":[{"name","state","zip","streets":[...]}],"zipFormat":"..."}`，
每国 8–10 个城市，每城 6–8 条街道；街道为该城市真实存在的主要街道/大道名，
`zip` 为示例邮编（该市真实存在过的邮编），`zipFormat` 为邮编格式串（仅作最后一级兜底）。

## 模板国家邮编三级优先级（2026-12-16 起，不再按格式随机编）

生成时邮编按以下优先级取，规则写在 `main.go` 模板分支：

1. **GeoNames 该城市真实邮编**（`data/postal.json`，每市最多 20 个，随机取一个）；
2. **模板里该城市的示例邮编**（`zip` 字段，该市真实存在过的邮编）；
3. **按该国 `zipFormat` 随机生成**（`genZip`，最后兜底；现有数据里没有城市走到这一级）。

`postal.json` 来源：GeoNames 免费邮编库（`https://download.geonames.org/export/zip/`，
2026-12-16 下载）。13 个模板国家有文件；7 国（BT、EG、GH、KG、MM、NG、TJ）无文件，
直接走第 2 级。匹配方法：地名归一化（去重音、大小写、Đ/Ð→D、去空格标点）后按
地名/州/区三级匹配（`Manila CPO - Ermita` 这类去掉邮局后缀后匹配；`Malacca City`→`Melaka`、
`George Town`→`Pulau Pinang`、`Pattaya`→`Bang Lamung` 三个别名手工指定），
邮编须符合该国完整格式才收（加拿大 3 位 FSA 前缀、英国 outward 码因不完整全部作废）；
土耳其、泰国的 GeoNames 邮编取到省一级（省与市同名），其余取到市一级。

覆盖（193 个模板城市）：第 1 级 83 城（ID、IN、LK、MY、PH、TH、TR 各 10 城，
VN 9 城，MN 4 城）；第 2 级 110 城（含 CA、UK 各 10 城——GeoNames 文件无完整邮编，
及无文件的 7 国 65 城、MN 6 城、VN Quy Nhon 1 城）；第 3 级 0 城；香港、澳门
18 城邮编为空（两地无邮编制度，GeoNames 文件里的 999077/999078 是占位码，不用）。

`zipFormat` 修正（2026-12-16，配合第 3 级兜底能出格式正确的码）：CA 的
`A1A 1A1`（`1` 是字面量，`A` 会被随机化，格式串本身是错的）改为 `A#A #A#`；
GH 的 `GA-123-4567`（`A` 会被随机化）改为 `AA-###-####`；UK 的 `SW1A 1AA`
作格式串恰好能出格式正确的码，未动。

| 国家 | 原因（拿不到真实数据） | GeoNames 邮编 |
|---|---|---|
| CA 加拿大 | OpenAddresses 加拿大源（抽查 Banff、Toronto、Montreal、Ottawa、Edmonton、BC 省源）均无 POSTCODE 字段。 | 有文件，仅 3 位 FSA 前缀（如 T0A），无完整 6 位邮编 → 10 城全退回示例邮编。 |
| UK 英国 | OpenAddresses 无英国源；英国无免费公开的街道级地址库（Ordnance Survey 地址数据不开放）。 | 有文件，仅 outward 码（如 EC1A、M9），无完整邮编 → 10 城全退回示例邮编。 |
| TR 土耳其 | OpenAddresses 无土耳其源。 | 有文件，省一级（省与市同名），10 城全取到。 |
| IN 印度 | OpenAddresses 无印度源。 | 有文件，区/县一级，10 城全取到。 |
| ID 印度尼西亚 | OpenAddresses 无印度尼西亚源。 | 有文件，市一级，10 城全取到。 |
| TH 泰国 | OpenAddresses 无泰国源。 | 有文件，省一级为主 + 市一级，10 城全取到（Pattaya 取 Bang Lamung 区码 20150）。 |
| VN 越南 | OpenAddresses 无越南源。 | 有文件，仅 14 行，9 城取到，Quy Nhon 退回示例邮编。 |
| MY 马来西亚 | OpenAddresses 无马来西亚源。 | 有文件，市一级，10 城全取到（George Town 取槟城岛码，Malacca 取 Melaka）。 |
| PH 菲律宾 | OpenAddresses 无菲律宾源。 | 有文件，市一级，10 城全取到。 |
| MM 缅甸 | OpenAddresses 无缅甸源。 | 无文件 → 10 城全用示例邮编。 |
| MN 蒙古国 | OpenAddresses 无蒙古国源。 | 有文件，仅 354 行，4 城取到（Erdenet、Khovd、Ulaangom、Tsetserleg），6 城退回示例邮编。 |
| KG 吉尔吉斯斯坦 | OpenAddresses 无吉尔吉斯斯坦源。 | 无文件 → 8 城全用示例邮编。 |
| TJ 塔吉克斯坦 | OpenAddresses 无塔吉克斯坦源。 | 无文件 → 9 城全用示例邮编。 |
| LK 斯里兰卡 | OpenAddresses 无斯里兰卡源。 | 有文件，市/区一级，10 城全取到。 |
| BT 不丹 | OpenAddresses 无不丹源。 | 无文件 → 8 城全用示例邮编。 |
| EG 埃及 | OpenAddresses 无埃及源。 | 无文件 → 10 城全用示例邮编。 |
| NG 尼日利亚 | OpenAddresses 无尼日利亚源。 | 无文件 → 10 城全用示例邮编。 |
| GH 加纳 | OpenAddresses 无加纳源；加纳使用 GhanaPost GPS 数字地址（`GA-123-4567` 式），模板按此格式给示例码。 | 无文件 → 10 城全用示例邮编。 |
| HK 香港 | OpenAddresses 无香港源；香港无邮编制度，模板 `zip` 为空。 | 有文件，仅 1 行占位码 999077，不用；邮编为空。 |
| MO 澳门 | OpenAddresses 无澳门源；澳门无邮编制度，模板 `zip` 为空。 | 有文件，仅 1 行占位码 999078，不用；邮编为空。 |

## 姓名池（`data/names.json`）

按语言分组的常见人名/姓氏（男名 ≥30、女名 ≥30、姓氏 ≥40）。分组：
`en` 英文、`zh` 中文、`ja` 日文、`ko` 韩文、`ru` 俄文、`ar` 阿拉伯文、`es` 西班牙文、
`fr` 法文、`de` 德文、`pt` 葡萄牙文（巴西）、`th` 泰文、`vi` 越南文、`id` 印尼文、
`hi` 印地文（印度）、`tr` 土耳其文、`nl` 荷兰文、`sv` 瑞典文、`it` 意大利文、
`other` 备用池（菲律宾/缅甸/蒙古/斯里兰卡/不丹复用，见 `countries.json` 的 `names` 字段；
KZ/KG/TJ 复用 `ru`，MY 复用 `id`，SG 按任务要求用 `zh`）。

电话生成规则：按 `countries.json` 的 `phonePattern` 分组随机取数字，区号段随机，
不使用 555 等虚构号段做首段。

## 覆盖缺口（后续可补）

- AU：南澳/西澳/北领地在 OpenAddresses 中无源。
- CN：仅武汉；其余城市无公开源。
- SA：仅延布；countrywide 文件（7,598,349 条）未处理。
- TW：仅 114 条（Nominatim 限流，完整重跑未成功）；新北/苗栗 0 条，臺中数据源缺失。
- KZ：234 条，14 个州/直辖市；候选池取自 countrywide 文件前段记录。
- ES：仅 Navarra 与 Canarias 两个自治区。
- RU：仅 5 个联邦主体；IT：仅 3 个大区；ZA：仅 3 个省。
- BR/JP/KR 等 GeoNames 补齐的邮编在部分城市为城市通用码（如 Canoas 92000000、武汉 430000），精度到市一级。
