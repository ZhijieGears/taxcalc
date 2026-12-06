# taxcalc

- 契约：[`contract/openapi.yaml`](contract/openapi.yaml)；清单：[`gear.yaml`](gear.yaml)。
- 各语言的实现都要通过的用例：`tests/cases/<操作>.json`，一个操作一个文件（`operation`、`cases`）。每个用例是一批里的一项：`params` 是整批共用的参数，`gear_test.go` 的 `batch` 写明哪几个字段组成请求里的一项（`a_text:a` 把用例的 `a_text` 放进那一项的 `a`），其余字段是这一项的结果；`batch` 的字段为空时，用例的 `request` 是整个请求，其余字段是整个响应。`note` 是用例的说明，不参与比较。同一组 `params` 的用例合成一批发出，超过契约里那个字段的 `maxItems` 时分成几批。
- Go：`github.com/ZhijieGears/taxcalc`；`taxcalc.New(数据目录, 配置)` 实现生成的 `gen.Handler`，launchpad 在进程内直接调，远程调用用 `gen.Client`，签名相同。操作的错误响应引用契约里的 `#/components/responses/Problem`，`Gear.NewError` 用 `gearkit.ProblemFor` 填它。
- 单独运行：`gear-taxcalc serve --socket PATH` 或 `--port N`，有数据时加 `--data DIR`，有模型时加 `--models DIR`，配置用 `--config FILE`；`/healthz`、`/manifest` 与 `Gear-Timeout` 头来自 [gearkit](https://github.com/ZhijieGears/gearkit)。
- 加载单位（数据包、原始文件、模型与从代码或数据建出来的东西）在 `New` 里登记进 `gearkit.Units`，默认启动时加载，配置的 `lazy` 改成第一次用到时；测试在两种方式下各跑一遍。数据包与原始文件的构建程序在 `data/`：`go run ./data/build`（用法见 gearkit 的 README）。

## 操作

| 操作 | 做什么 | 国家 |
| --- | --- | --- |
| `withholdIncomeTax` | 支付给居民个人时预扣的个人所得税 | CN |
| `assessIncomeTax` | 居民个人一个纳税年度的个人所得税（年度汇算） | CN |
| `grossFromNet` | 由到手反算税前 | CN |
| `calculateLevies` | 按基数与法定税率算的税费（城市维护建设税、教育费附加、地方教育附加、印花税），带调用方声明的减免 | CN |
| `prepayCorporateTax` | 居民企业按期累计预缴的企业所得税 | CN |
| `calculateContributions` | 雇员一个月的社会保险缴费，雇主与雇员各自的部分 | ES |
| `calculateVat` | 一张单据的各行按类别在当天的税率算增值税，含税或不含税，整张单据或逐行舍入 | CN、ES |

- 每个操作收国家与一批项，按项返回结果；一项算不了是正常的结果（`valid: false` 与问题），不是错误。国家没有规则是 `gear.invalid_request`，规则的数据包没装是 `gear.data_missing`。
- 规则、税率、门槛与基数都在数据包 `taxrules-country-<CC>`（`data/taxrules.go` 与 `data/taxrules_<cc>.go` 转录，来源存档在 `data/taxrules/sources`）：每条规则带有效期，按项的日期取；结果列出用到的每条规则、它的有效期与出处，以及数据包的版本。构建时核对每份来源里有它的文号，规则里的每个数都出现在它引的来源里，税率表的速算扣除数与门槛、税率相符。
- 只有调用方知道的事实（申报了哪些扣除、是否适用某项优惠）是项的字段，不替调用方推定。
- 金额是十进制字符串（最多两位小数），不用浮点；中间结果精确保留，只在结果说明的那一步四舍五入到分；按行开票的税额在哪一步舍入由请求选（`calculateVat` 的 `rounding`），结果写明用了哪种。

功能目录分给这个 Gear 的功能：

- 个人所得税：按国家的代扣与年度计算；由税后反算税前
- 社会保险与住房公积金类缴费：按国家与地区的基数与比例
- 各种法定规费（按国家与地区）
- 增值税或销售税、印花税、企业所得税预缴（按国家与地区）

每个功能做到了哪一步、依据哪些标准与法规、五类候选找到了什么、比过哪些、选了哪个：[`candidates.yaml`](candidates.yaml)（写法见 devkit 的 README）。

## 候选与选择

每个部分都选自己写的实现：中国的个人所得税三部分（预扣预缴、年度汇算、由税后反算税前）找到的现成实现都只带当年一套规则、不注出处，多数没有许可证或停止维护，唯一较新的 npm 包 china-iit-engine 用浮点、按元舍入、全年一次性奖金用错了税率表、只有一年的规则，明显落后；增值税（中国、西班牙）找到的都只是税率数据，不计算，多数只有当前一套税率，带历史的 ibericode/vat-rates 缺西班牙 2012 年以前的税率；城市维护建设税与教育费附加、印花税、企业所得税预缴没有可调用的实现（只有电子税务局的申报）；西班牙的社会保险缴费只有一个生成报表的脚本与一个没有许可证的项目。没有能当参照的实现，用例的期望值由独立的 Decimal 实现与官方例题核对。每项约 1–2 µs（由税后反算税前约 31 µs，要逐档求解），读数与理由见 `candidates.yaml`。

用 devkit 的 `gearbench` 量（用法与 `bench/` 的约定见 devkit 的 README），原始输出在 `bench/results/`；报“可以测了”之前跑 `gearbench -check <部分名>…`。`bench/` 的分工：

- `bench/cases`：每个部分的用例，`Sources[<部分名>] = cases.Source{…}`：`File` 是 `tests/cases/` 下的文件，`Select` 从中挑；要靠程序生成的（太大不便提交，或由参数造出来）写 `Generate`，接在选出的之后，只用生成的时不写 `File`。
- `bench/adapt/<候选>`：每个候选怎样调，`Prepare(用例) 输入` 与 `Run(输入) 结果`。把用例变成候选要的输入（编码、组请求、建对象）都放在 `Prepare` 里：每个用例只做一次、在计时之外，计时的只有 `Run`；不要在 `Run` 里再按用例内容找缓存。
- `bench/compare/parts.go`：每个部分的 `Part`，列出候选（`Name`、`Footprint`、它的 `Prepare` 与 `Run`；还在竞争、有的用例不过的写 `Same: true`）；结果不能按 JSON 原样比的（像素、有损编码）写 `Check`，代替原样比较。
- `bench/footprint/<程序>/main.go`：只有一行 `measure.Run(<部分名>, <候选>.Prepare, <候选>.Run)`，`baseline` 是 `measure.Run("", nil, nil)`。`measure` 带着每个程序共有的部分（Gear 的 `gen`、读用例），所以 `baseline` 不会比候选重；测试守着每个程序都从 `measure` 起。
- 别的语言按原生方式量的候选列在 `bench/native.yaml`。

## 版本

Go 1.27.4。

## 许可证

Apache-2.0。
