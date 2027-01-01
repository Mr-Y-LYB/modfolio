# Modfolio · Windows v0.1.3 开发预览

**仅供个人或受邀测试；不是面向普通用户的正式发行版。** 尚未获得 Nexus 注册应用/SSO 资格。公开源码仅便于协作审查，不代表正式运营、通用分发或 Nexus 官方客户端。

一个非官方的 Nexus Mods 中文工作台。粘贴模组链接，先看作者说了什么，再决定是否安装。应用不会替你输入官网密码，不抓取网页，也不模拟付费账户。

## Windows 快速开始

1. 解压便携包，双击 **Modfolio.exe**（目标 Windows 10/11 x64，实际 Windows 真机尚待验证）。单个 EXE 不需安装服务或管理员权限；未做 Authenticode 签名。只从项目 GitHub 开发预览或本人交付渠道取包并核对 SHA-256，不建议关闭系统安全设置。
2. 界面优先使用本机 Microsoft Edge 的独立应用窗口，缺少 Edge 则打开系统浏览器。EXE 只在随机的 127.0.0.1 端口服务，IPv4 回环连接，不接受局域网访问。首次看到的「月叶温室」是原创演示数据。
3. 首次进入自动显示 10 步使用导览。可跳过或在 **连接设置 → 重新导览** 随时查看。连接账户按同一页上标注的 **登录 Nexus Mods → 打开 API Access → 粘贴并验证** 三步操作。在官方 [Nexus 登录页](https://users.nexusmods.com/auth/sign_in)输入邮箱/用户名、密码，按账户配置完成双重验证。在 [API Access](https://www.nexusmods.com/users/myaccount?tab=api) 获取个人测试 Key，回本应用输入并验证。密码、验证码、密钥和 nxm 票据不要发到聊天。测试阶段非注册应用 SSO。
4. **发现模组 → 输入模组名 → 搜索**。支持已连接账户发起的全站官方关键词搜索、按收藏游戏分区筛选、每页 12 条；收藏可添加、更名或移除，并在重启后保留。未登录只搜索明确标注的本地样例。点搜索结果进入详情；也可直接粘贴官网模组 URL。若接口提供，详情显示官方主图和「上传者主页」（上传者不一定等于署名作者）。显示真实作者、版本、简介、官方可取得的总下载次数和认可数；取不到就明确显示「未提供」，不补零。实际可见内容受账户权限限制。每一次真实 API 查询均由你的操作触发。搜索加上官方 adultContent=false 筛选；详情及结果只有明确标记为非成人才显示，未知标记、成人或受限内容拒绝展示。请遵守 Nexus 的账户内容设置。
5. **作者手册**列出识别到的依赖、备份、注意事项和安装步骤。先按作者原有顺序提取至多八条，再对可靠句式做中文本地化。未覆盖的句子保留原文，所有描述可展开核对。不是通用机翻，不会执行原文命令；未识别到说明时去官网核对 Requirements、Files 及置顶帖。
6. **模组详情 → 下载文件**会先弹出安装提醒，再转到官方 Files 页。登录、广告、普通账户等待、会员权限和下载节点由官网处理。评论按钮直达当前模组 Posts 页（系统浏览器），首版不抓取、不缓存评论正文，也不伪造评论数。
7. **安装工坊 → 选择 ZIP**。可选「自主安装」，由你逐项照作者说明操作。首版一键安装仅支持 **Stardew Valley / SMAPI 的 Content Patcher 纯数据 ZIP**（不代表所有游戏和所有星露谷包）。结构预检仅证明这个 ZIP 符合受支持配方，不证明它与当前页面模组同源。请先对照作者、文件名和版本。预览成功后，选择**含 Stardew Valley.exe、StardewModdingAPI.exe、Mods 文件夹**的游戏根目录。确认目标和文件清单后，一次写入新的独立 Mods 子目录。SMAPI 和 Content Patcher 须按各自说明预装；本工具不安装依赖，也不检查它们的精确版本。
8. **传输测速**为可选操作。载入真实模组，自己从其官方 Files 页取得允许的 nxm 链接，粘贴并开始。普通用户票据须包含有效的 key 和 expires，应用不会逆向生成；Premium 仍须提供匹配模组/文件编号的 nxm。链接失效时回官网重新获取。只测一次、最多 8,000,000 B、不保存文件、无并发加速；测速本身也可能计入官方文件下载记录。结果为实际读取字节/本次墙钟时间，含 CDN 建连和首字节、不含生成授权链接的耗时。若系统未提供复制 nxm 入口，请使用官网正常下载，不必改协议注册或抓包。
9. 退出时点左下角 **退出**，或主动断开账户。密钥仅驻留本应用内存，不写磁盘，仅发往官方 API；应用不提供第三方转发，系统代理由你的网络设置决定；关闭窗口后无心跳约 5–6 分钟亦退出。请勿分享带 # 会话片段的本机启动链接。

## v0.1.3 改动
- 首次启动 10 步实际界面导览，真实锚点、遮罩亮框、柔和切换。随步骤切换页面，可跳过、前后切换、键盘操作与重新开启；只记本地导览完成标记，不保存 Key。小窗、深色与减少动画适配。
- 连接设置改成三步同屏说明：官方登录 → API Access → 粘贴 Personal API Key 并验证。明确区分账户密码与 API Key；验证失败显示具体可操作信息，成功显示昵称和会员状态。
- 测试版更新检查接受合法语义版本的开发预览与稳定版，排除草稿及非版本标签。不会自动安装；v0.1.2 或更旧只检查稳定版，首次升级请从本仓库 Releases 中选择 v0.1.3 开发预览，核对校验后覆盖启动。
- 默认隐藏成人和年龄标记未知内容，未改变 Nexus 自身访问权限、收费及下载限制。
- [验收与参考资料](docs/V013-REPORT.md)。

## v0.1.2 改动
- 应用统一英文名称 **Modfolio**（界面仍中文），配置目录和已存数据兼容。蓝白 Material 3 与 E 品牌标志，保持配置兼容。Windows 资源包括 16/24/32/40/48/64/128/256px 图标和产品名称/版本。
- 采用 Material Design 3 启发的明暗色彩角色、展开式导航栏与窄窗 rail；发现页改为内容网格、详情左右分栏，保留原有 30 项 SVG 图标交互动效。
- 加载器改为原创九瓣实心圆润轮廓，缓慢旋转并微幅呼吸，保持主题主色。搜索/详情居中等待；验证、预检等局部等待不挤动整页。140ms 内的快请求不闪加载；掉线/取消/切页/完成后立即清理等待。长任务超过五秒切换非确定线性指示；无真实百分比不伪造数值。减少动画模式保留静态状态提示。
- 适配 Windows 压缩小窗及全屏：短窗紧凑列表和窄导航、普通窗口三列、大屏四/五列，表单与详情限制阅读宽度，弹层在小窗可滚动。
- 既有安全安装、账户、下载票据、GitHub/反馈/更新规则保持。官方网页中的下载由浏览器完成，客户端不显示虚假的外部下载进度。
- [本轮测试记录与发布边界](docs/V012-REPORT.md)。历史测试候选；不是 Nexus 注册应用。

## v0.1.1 改动
- 六页减去装饰英文、重复卡片及重复动作；安装与登录风险说明按需展示。
- 30 个原创双色线性 SVG 功能图形：各图形仅动画自己的局部构件；点击/键盘触发，动画结束无状态残留；尊重系统减少动画。
- 侧栏 GitHub / 反馈问题：打开本人仓库及预填的空白 Issue 草稿；不会替你提交，不附 Key、票据或本机路径。
- 顶部「更新」：只对官方 GitHub 本仓库 Releases 发起手动 GET，比较最近 20 项中的语义稳定版本，不下载、不安装。HTTP 404 表示不能核实，不代表已经最新；可在 GitHub 浏览器中查发布记录。v0.1.3 已调整测试频道。
- 首页保留关键词搜索、游戏收藏、真实详情。首版的安装保护、票据与测速保持不变。

## 安装保护与撤回

- ZIP ≤32 MiB、解压总量 ≤64 MiB、单文件 ≤16 MiB、≤512 条目；仅有一个具有有效 UniqueID / ContentPackFor 的清单及有效 content.json；仅允许多个数据/说明后缀。不接收可执行代码、DLL、脚本、硬编码盘符、绝对/回退路径、保留设备名、重复名称或符号链接。保守首版仅支持 ASCII 路径；不支持的包走手动流程。
- 先在所选游戏根目录的 .modfolio 里暂存，完成后整体移动到 Mods/<UniqueID>。已有同名目录一律停止，不覆盖、不合并、不运行作者命令；写入运行时不需网络。
- 本次会话可「撤回本次安装」：检查收据中全部文件的 SHA-256。原封未动才整体移到 .modfolio/withdrawn/，不删除；有用户修改/新增/缺件就拒绝自动撤回。退出后收据在 .modfolio/receipts/，可自己核对后移动目录。首版不提供覆盖升级/跨启动自动撤回。
- 插件本身的可靠性和游戏层兼容性仍取决于作者。程序的结构检查不是内容安全背书。不要为通过预检而改动第三方包。

## 开发与复现

Go 1.26 或更新，无第三方 Go 依赖；前端原生 HTML/CSS/JS，同一套 UI 嵌入 EXE。本版在云端用 Go 1.27.5 构建。

    go test ./...
    go vet ./...
    GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o Modfolio.exe .

Windows 图标原始 SVG 见 web/brand.svg，派生的 PNG/ICO 与版本元数据见 assets/；源码携带 rsrc_windows_amd64.syso。本地需要改动图标或版本资源时，可使用固定版本的 github.com/josephspurrier/goversioninfo@v1.5.0，命令为 `goversioninfo -64 -icon assets/Modfolio.ico -o rsrc_windows_amd64.syso assets/versioninfo.json`（资源更新后重新构建）。

Windows PowerShell 可直接使用 go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o Modfolio.exe . 。Linux 下开发可 go run . --preview，复制输出的私有本机链接（请勿分享）。原生目录选择器仅 Windows 启用。

实验室测试：MODFOLIO_BENCH=1 MODFOLIO_BENCH_OUT=docs/benchmark.json go test -count=1 -run TestTransferLab -v。GUI 验收：安装 Python Pillow、Playwright，提供可用的本机 Chromium 和 CJK 字体，再运行 GO=/path/to/go MF_CHROME=/path/to/chrome MF_FONT=/path/to/font python tools/capture.py /path/to/new-output/ 。短窗/全屏/显示缩放回归可使用同样环境变量运行 tools/test_windows_sizes.py；首次导览、账户内联错误和跨进程状态测试运行 tools/test_onboarding.py；加载器录像运行 tools/capture_spinner.py。该脚本启动同一工程入口的测试夹具，Nexus、GitHub 更新等外部接口使用明确标识的合成响应，输出实渲截图和 GIF，不使用真实账户。

## 资料

- [验证记录和测速](docs/TESTING.md) · [交互设计与资料](docs/DESIGN.md) · [v0.1.2 验收](docs/V012-REPORT.md) · [v0.1.3 验收](docs/V013-REPORT.md)
- [Nexus API 文档](https://api-docs.nexusmods.com/) · [官方 GraphQL 字段](https://graphql.nexusmods.com/) · [官方客户端契约](https://github.com/Nexus-Mods/node-nexus-api) · [API 使用政策](https://help.nexusmods.com/article/114-api-acceptable-use-policy) · [服务条款 §11](https://help.nexusmods.com/article/18-terms-of-service)
- 只用于个人/选定测试者。面向公众分发必须先向 Nexus 注册应用、获准后改为其注册应用凭据/SSO；本项目没有代发注册申请。项目不关联或代表 Nexus Mods，不附任何第三方模组、账户或凭据。
