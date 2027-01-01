# 模笺 Modfolio · Windows 私人测试版 0.1.1

一个非官方的 Nexus Mods 中文工作台。粘贴模组链接，先看作者说了什么，再决定是否安装。应用不会替你输入官网密码，不抓取网页，也不模拟付费账户。

## Windows 快速开始

1. 解压便携包，双击 **Modfolio.exe**（Windows 10/11 x64）。单个 EXE 不需安装服务或管理员权限；未做 Authenticode 签名。只从本人交付渠道取包并核对 SHA-256，不建议关闭系统安全设置。
2. 界面优先使用本机 Microsoft Edge 的独立应用窗口，缺少 Edge 则打开系统浏览器。EXE 只在随机的 127.0.0.1 端口服务，IPv4 回环连接，不接受局域网访问。首次看到的「月叶温室」是原创演示数据。
3. **连接设置 → 获取测试密钥**。在官方 [Nexus 登录页](https://users.nexusmods.com/auth/sign_in)输入邮箱/用户名、密码，按账户配置完成双重验证。在 [API Access](https://www.nexusmods.com/users/myaccount?tab=api) 获取个人测试 Key，回本应用输入并验证。密码、验证码、密钥和 nxm 票据不要发到聊天。测试阶段非注册应用 SSO。
4. **发现模组 → 输入模组名 → 搜索**。支持已连接账户发起的全站官方关键词搜索、按收藏游戏分区筛选、每页 12 条；收藏可添加、更名或移除，并在重启后保留。未登录只搜索明确标注的本地样例。点搜索结果进入详情；也可直接粘贴官网模组 URL。若接口提供，详情显示官方主图和「上传者主页」（上传者不一定等于署名作者）。显示真实作者、版本、简介、官方可取得的总下载次数和认可数；取不到就明确显示「未提供」，不补零。实际可见内容受账户权限限制。每一次真实 API 查询均由你的操作触发。
5. **作者手册**列出识别到的依赖、备份、注意事项和安装步骤。先按作者原有顺序提取至多八条，再对可靠句式做中文本地化。未覆盖的句子保留原文，所有描述可展开核对。不是通用机翻，不会执行原文命令；未识别到说明时去官网核对 Requirements、Files 及置顶帖。
6. **模组详情 → 下载文件**会先弹出安装提醒，再转到官方 Files 页。登录、广告、普通账户等待、会员权限和下载节点由官网处理。评论按钮直达当前模组 Posts 页（系统浏览器），首版不抓取、不缓存评论正文，也不伪造评论数。
7. **安装工坊 → 选择 ZIP**。可选「自主安装」，由你逐项照作者说明操作。首版一键安装仅支持 **Stardew Valley / SMAPI 的 Content Patcher 纯数据 ZIP**（不代表所有游戏和所有星露谷包）。结构预检仅证明这个 ZIP 符合受支持配方，不证明它与当前页面模组同源。请先对照作者、文件名和版本。预览成功后，选择**含 Stardew Valley.exe、StardewModdingAPI.exe、Mods 文件夹**的游戏根目录。确认目标和文件清单后，一次写入新的独立 Mods 子目录。SMAPI 和 Content Patcher 须按各自说明预装；本工具不安装依赖，也不检查它们的精确版本。
8. **传输测速**为可选操作。载入真实模组，自己从其官方 Files 页取得允许的 nxm 链接，粘贴并开始。普通用户票据须包含有效的 key 和 expires，应用不会逆向生成；Premium 仍须提供匹配模组/文件编号的 nxm。链接失效时回官网重新获取。只测一次、最多 8,000,000 B、不保存文件、无并发加速；测速本身也可能计入官方文件下载记录。结果为实际读取字节/本次墙钟时间，含 CDN 建连和首字节、不含生成授权链接的耗时。若系统未提供复制 nxm 入口，请使用官网正常下载，不必改协议注册或抓包。
9. 退出时点左下角 **退出**，或主动断开账户。密钥仅驻留本应用内存，不写磁盘、不经过第三方代理；关闭窗口后无心跳约 5–6 分钟亦退出。请勿分享带 # 会话片段的本机启动链接。

## v0.1.1 改动
- 六页减去装饰英文、重复卡片及重复动作；安装与登录风险说明按需展示。
- 30 个原创双色线性 SVG 功能图形：各图形仅动画自己的局部构件；点击/键盘触发，动画结束无状态残留；尊重系统减少动画。
- 侧栏 GitHub / 反馈问题：打开本人仓库及预填的空白 Issue 草稿；不会替你提交，不附 Key、票据或本机路径。
- 顶部「更新」：只对官方 GitHub 本仓库 Releases 发起手动 GET，比较最近 20 项中的语义稳定版本，不下载、不安装。私仓匿名 404 表示不能核实，不代表已是最新版；请在已登录的 GitHub 浏览器中查看发布记录。测试仓继续保持私有；无公开 Release。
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

Windows PowerShell 可直接使用 go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o Modfolio.exe . 。Linux 下开发可 go run . --preview，复制输出的私有本机链接（请勿分享）。原生目录选择器仅 Windows 启用。

实验室测试：MODFOLIO_BENCH=1 MODFOLIO_BENCH_OUT=docs/benchmark.json go test -count=1 -run TestTransferLab -v。GUI 验收：安装 Python Pillow、Playwright，提供可用的本机 Chromium 和 CJK 字体，再运行 GO=/path/to/go MF_CHROME=/path/to/chrome MF_FONT=/path/to/font python tools/capture.py /path/to/new-output/ 。该脚本启动同一工程入口的测试夹具，只有 Nexus 接口使用合成响应，输出实渲截图和 GIF，不使用真实账户。

## 资料

- [验证记录和测速](docs/TESTING.md) · [交互设计与资料](docs/DESIGN.md)
- [Nexus API 文档](https://api-docs.nexusmods.com/) · [官方 GraphQL 字段](https://graphql.nexusmods.com/) · [官方客户端契约](https://github.com/Nexus-Mods/node-nexus-api) · [API 使用政策](https://help.nexusmods.com/article/114-api-acceptable-use-policy) · [服务条款 §11](https://help.nexusmods.com/article/18-terms-of-service)
- 只用于个人/选定测试者。面向公众分发必须先向 Nexus 注册应用、获准后改为其注册应用凭据/SSO；本项目没有代发注册申请。项目不关联或代表 Nexus Mods，不附任何第三方模组、账户或凭据。
