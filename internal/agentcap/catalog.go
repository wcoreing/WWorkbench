package agentcap

import "strings"

// Risk 工具风险级别。
type Risk string

const (
	RiskRead    Risk = "read"
	RiskSession Risk = "session"
	RiskWrite   Risk = "write"
)

// Item 工具能力目录项。
type Item struct {
	Name           string `json:"name"`
	Label          string `json:"label"`
	Risk           Risk   `json:"risk"`
	Description    string `json:"description"`
	DefaultEnabled bool   `json:"defaultEnabled"`
}

// Catalog 当前 Agent 可注册的全部能力。
func Catalog() []Item {
	return []Item{
		{
			Name: "get_workbench_context", Label: "读取工作台上下文", Risk: RiskRead,
			Description:    "产品线/连接/SSH、打开中的终端列表（不含正文）、memoryNotes（焦点绑定记忆）",
			DefaultEnabled: true,
		},
		{
			Name: "context_bill", Label: "上下文账单", Risk: RiskRead,
			Description:    "钉住约束、旁问不入账、换任务清焦点",
			DefaultEnabled: true,
		},
		{
			Name: "recall_resource", Label: "跨轮召回资源全文", Risk: RiskRead,
			Description:    "从 ningharness 外置资源表取回工具结果全文（本轮结果已在上下文，勿对本轮调用）",
			DefaultEnabled: true,
		},
		{
			Name: "search_session", Label: "检索历史对话", Risk: RiskRead,
			Description:    "按关键词搜历史会话；全文再用 recall_resource",
			DefaultEnabled: true,
		},
		{
			Name: "get_task_summary", Label: "任务台账摘要", Risk: RiskRead,
			Description:    "单轮执行短摘要（不含工具全文）",
			DefaultEnabled: true,
		},
		{
			Name: "list_skills", Label: "列出工作流", Risk: RiskRead,
			Description:    "列出笔记本工作流（~/.wworkbench/notebook/工作流/）",
			DefaultEnabled: true,
		},
		{
			Name: "get_skill", Label: "读取工作流", Risk: RiskRead,
			Description:    "读取工作流正文与 diskPath；/ 挂载后首轮须调用",
			DefaultEnabled: true,
		},
		{
			Name: "enable_dir_version", Label: "启用目录版本", Risk: RiskWrite,
			Description:    "文件服务绑定的 git：给相对目录建仓",
			DefaultEnabled: true,
		},
		{
			Name: "list_dir_versions", Label: "目录版本历史", Risk: RiskRead,
			Description:    "列出目录版本（工作流默认排除 log.md）",
			DefaultEnabled: true,
		},
		{
			Name: "pin_dir_version", Label: "创建目录版本", Risk: RiskWrite,
			Description:    "经文件服务的 git 创建目录版本",
			DefaultEnabled: true,
		},
		{
			Name: "restore_dir_version", Label: "回退目录版本", Risk: RiskWrite,
			Description:    "恢复目录到某 hash",
			DefaultEnabled: true,
		},
		{
			Name: "list_skill_versions", Label: "Skill 版本历史", Risk: RiskRead,
			Description:    "兼容：list_dir_versions(工作流/{skill})",
			DefaultEnabled: true,
		},
		{
			Name: "pin_skill_version", Label: "创建 Skill 版本", Risk: RiskWrite,
			Description:    "兼容：pin_dir_version(工作流/{skill})",
			DefaultEnabled: true,
		},
		{
			Name: "restore_skill_version", Label: "回退 Skill 版本", Risk: RiskWrite,
			Description:    "兼容：restore_dir_version(工作流/{skill})",
			DefaultEnabled: true,
		},
		{
			Name: "run_skill", Label: "运行工作流", Risk: RiskWrite,
			Description:    "可选：机械逐步跑工作流步骤；主路径 get_skill 后 Agent 自己干，再 update_skill 沉淀",
			DefaultEnabled: true,
		},
		{
			Name: "list_tree", Label: "列出文件树", Risk: RiskRead,
			Description:    "列出 project / notebook / harness 根下的文件树",
			DefaultEnabled: true,
		},
		{
			Name: "read_file", Label: "读取文件", Risk: RiskRead,
			Description:    "读取文本。root=project|notebook|harness，rel_path 相对该根。harness 只用于 system/skills",
			DefaultEnabled: true,
		},
		{
			Name: "grep", Label: "搜索文件内容", Risk: RiskRead,
			Description:    "在所选根内搜索文本",
			DefaultEnabled: true,
		},
		{
			Name: "write_file", Label: "写入文件", Risk: RiskWrite,
			Description:    "整文件写入相对路径。本机直接落盘；*.db / .env / data/ 需确认",
			DefaultEnabled: true,
		},
		{
			Name: "edit", Label: "局部修改文件", Risk: RiskWrite,
			Description:    "old_string 精确替换。小改用本工具，整文件用 write_file",
			DefaultEnabled: true,
		},
		{
			Name: "mkdir", Label: "创建目录", Risk: RiskWrite,
			Description:    "在所选根下创建目录；已存在报错",
			DefaultEnabled: true,
		},
		{
			Name: "create_file", Label: "创建空文件", Risk: RiskWrite,
			Description:    "创建空文件；父目录自动建；已存在报错",
			DefaultEnabled: true,
		},
		{
			Name: "rename_path", Label: "同级改名", Risk: RiskWrite,
			Description:    "同级改名。跨目录用 move_path",
			DefaultEnabled: true,
		},
		{
			Name: "move_path", Label: "移动路径", Risk: RiskWrite,
			Description:    "移动文件或目录；目标勿已存在",
			DefaultEnabled: true,
		},
		{
			Name: "copy_path", Label: "复制路径", Risk: RiskWrite,
			Description:    "复制文件或目录",
			DefaultEnabled: true,
		},
		{
			Name: "delete_path", Label: "删除路径", Risk: RiskWrite,
			Description:    "删除文件或目录。须确认",
			DefaultEnabled: true,
		},
		{
			Name: "batch_delete_paths", Label: "批量删除", Risk: RiskWrite,
			Description:    "批量删除。须确认",
			DefaultEnabled: true,
		},
		{
			Name: "batch_move_paths", Label: "批量移动", Risk: RiskWrite,
			Description:    "批量移入目标目录；重名自动避让",
			DefaultEnabled: true,
		},
		{
			Name: "list_ssh_hosts", Label: "列出 SSH 主机", Risk: RiskRead,
			Description:    "已保存的 SSH 主机配置（不含密码，用于终端/SFTP）",
			DefaultEnabled: true,
		},
		{
			Name: "save_ssh_host", Label: "保存 SSH 主机资产", Risk: RiskWrite,
			Description:    "写入 SSH 主机；host/port 以用户 ssh 命令为准，地址不同时新建勿复用旧 host",
			DefaultEnabled: true,
		},
		{
			Name: "get_ecs_monitor", Label: "读取 ECS 云监控", Risk: RiskRead,
			Description:    "SSH 主机已绑 ECS 时拉 CPU/内存/磁盘/带宽；返回 teach 引导解释",
			DefaultEnabled: true,
		},
		{
			Name: "sync_ssh_security_group", Label: "同步本机 IP 到安全组", Risk: RiskWrite,
			Description:    "探测家宽公网 IP 并写入 ECS 安全组 wwb-dynamic-ip；需确认；成功给 Skill 沉淀建议",
			DefaultEnabled: true,
		},
		{
			Name: "configure_ssh_sg_sync", Label: "开关连接前同步安全组", Risk: RiskWrite,
			Description:    "开启/关闭 SSH 主机 sgSync；需确认；引导人理解自动放行",
			DefaultEnabled: true,
		},
		{
			Name: "list_ssh_forward_presets", Label: "列出端口转发预设", Risk: RiskRead,
			Description:    "已保存的 SSH 本地端口转发",
			DefaultEnabled: true,
		},
		{
			Name: "save_ssh_forward", Label: "保存端口转发资产", Risk: RiskWrite,
			Description:    "写入可复现的端口转发预设并刷新终端侧栏",
			DefaultEnabled: true,
		},
		{
			Name: "list_connections", Label: "列出数据库连接", Risk: RiskRead,
			Description:    "已保存的 MySQL / PostgreSQL / Redis 连接（不含密码）",
			DefaultEnabled: true,
		},
		{
			Name: "save_connection", Label: "保存数据库连接资产", Risk: RiskWrite,
			Description:    "写入可复现的数据库连接并刷新界面；密码可空由用户补全",
			DefaultEnabled: true,
		},
		{
			Name: "shell_run", Label: "Shell 运行（可见）", Risk: RiskSession,
			Description:    "给人看的 Shell：注入 pip/下载/训练/脚本到可见 PTY；不返回 stdout，下一轮前馈才带新输出",
			DefaultEnabled: true,
		},
		{
			Name: "shell_probe", Label: "Shell 探针（只读）", Risk: RiskRead,
			Description:    "无头只读短探针（uptime/nvidia-smi/python -c print）；改机器必须 shell_run；看可见终端用 get_shell_output",
			DefaultEnabled: true,
		},
		{
			Name: "get_shell_output", Label: "读取终端输出", Risk: RiskRead,
			Description:    "分页读取可见 PTY scrollback；offsetFromEnd=0 最新，nextOffsetFromEnd 向历史翻页",
			DefaultEnabled: true,
		},
		{
			Name: "terminal_reconnect", Label: "终端重连", Risk: RiskSession,
			Description:    "重连已打开的本机/SSH/Docker 终端（保留面板历史）；可按 sessionId 或 hostId",
			DefaultEnabled: true,
		},
		{
			Name: "database_open", Label: "打开数据库工作台", Risk: RiskSession,
			Description:    "切换到数据库并连接，可选填入或执行 SQL",
			DefaultEnabled: true,
		},
		{
			Name: "open_database_session", Label: "打开数据库会话", Risk: RiskSession,
			Description:    "按 connectionId 建立连接并返回 sessionId",
			DefaultEnabled: true,
		},
		{
			Name: "close_database_session", Label: "关闭数据库会话", Risk: RiskSession,
			Description:    "释放指定 sessionId 的连接",
			DefaultEnabled: true,
		},
		{
			Name: "list_tables", Label: "列出表与视图", Risk: RiskRead,
			Description:    "指定库下的表、视图名称",
			DefaultEnabled: true,
		},
		{
			Name: "describe_table", Label: "查看表结构", Risk: RiskRead,
			Description:    "列名、类型、主键等元数据",
			DefaultEnabled: true,
		},
		{
			Name: "execute_sql", Label: "执行 SQL", Risk: RiskWrite,
			Description:    "readonly=true 时仅 SELECT/SHOW/EXPLAIN 等；写入类 SQL 需用户弹窗确认",
			DefaultEnabled: true,
		},
		{
			Name: "backup_open", Label: "打开备份工作台", Risk: RiskSession,
			Description:    "切换到备份产品线；可起草或聚焦策略",
			DefaultEnabled: true,
		},
		{
			Name: "list_backup_policies", Label: "列出备份策略", Risk: RiskRead,
			Description:    "files/sqlite/db 备份策略资产",
			DefaultEnabled: true,
		},
		{
			Name: "save_backup_policy", Label: "保存备份策略", Risk: RiskWrite,
			Description:    "统一备份策略（文件路径或数据库连接）；写前可强制",
			DefaultEnabled: true,
		},
		{
			Name: "run_backup", Label: "执行备份", Risk: RiskWrite,
			Description:    "按策略备份；需确认；写库前 beforeWrite 可自动触发",
			DefaultEnabled: true,
		},
		{
			Name: "list_backup_runs", Label: "列出备份记录", Risk: RiskRead,
			Description:    "备份执行历史（成功/失败/注入）",
			DefaultEnabled: true,
		},
		{
			Name: "host_health_scan", Label: "工作目录扫描", Risk: RiskRead,
			Description:    "在指定绝对目录扫描 *.db/.env/data；禁止全盘扫",
			DefaultEnabled: true,
		},
		{
			Name: "ensure_host_backup_policies", Label: "为所选创建备份", Risk: RiskWrite,
			Description:    "仅为用户勾选的 findingIds 创建策略；需确认；禁止默认全选",
			DefaultEnabled: true,
		},
		{
			Name: "notebook_append_content", Label: "写入笔记本", Risk: RiskWrite,
			Description:    "写入笔记本（按标题定位或新建，不要默认当前打开的草稿）",
			DefaultEnabled: true,
		},
		{
			Name: "list_notes", Label: "列出笔记", Risk: RiskRead,
			Description:    "笔记本标题、id、分组（无正文）。读某篇用 get_note(noteId)",
			DefaultEnabled: true,
		},
		{
			Name: "search_notes", Label: "搜索笔记", Risk: RiskRead,
			Description:    "按标题或正文关键词搜笔记摘要；再 get_note(noteId) 取全文。禁止用 recall_resource 当笔记",
			DefaultEnabled: true,
		},
		{
			Name: "get_note", Label: "读取笔记正文", Risk: RiskRead,
			Description:    "按 noteId 返回 Markdown 全文和 assets 清单（文本附件含正文，图片只给相对链接）。禁止 cat 文件",
			DefaultEnabled: true,
		},
		{
			Name: "package_note_view", Label: "打包笔记 Vue 视图", Risk: RiskWrite,
			Description:    "用共用 Vite 构建该笔记的 view 工程，写出 html 页面。没有 view 时先复制初始模板，已有文件不覆盖。view 内不安装依赖",
			DefaultEnabled: true,
		},
		{
			Name: "list_docker_contexts", Label: "列出 Docker 上下文", Risk: RiskRead,
			Description:    "本地与 SSH 远端 Docker 上下文",
			DefaultEnabled: true,
		},
		{
			Name: "save_docker_context", Label: "保存 Docker 上下文资产", Risk: RiskWrite,
			Description:    "将 SSH 主机登记为 Docker 上下文并刷新界面",
			DefaultEnabled: true,
		},
		{
			Name: "list_containers", Label: "列出容器", Risk: RiskRead,
			Description:    "指定上下文下的容器列表（状态、镜像、端口）",
			DefaultEnabled: true,
		},
		{
			Name: "get_container_logs", Label: "读取容器日志", Risk: RiskRead,
			Description:    "容器 stdout/stderr 尾部，用于排错",
			DefaultEnabled: true,
		},
		{
			Name: "start_container", Label: "启动容器", Risk: RiskWrite,
			Description:    "启动已存在容器；执行前需用户确认",
			DefaultEnabled: true,
		},
		{
			Name: "stop_container", Label: "停止容器", Risk: RiskWrite,
			Description:    "停止运行中容器；执行前需用户确认",
			DefaultEnabled: true,
		},
		{
			Name: "remove_container", Label: "删除容器", Risk: RiskWrite,
			Description:    "强制删除容器；执行前需用户确认（勿用 shell_probe docker rm）",
			DefaultEnabled: true,
		},
		{
			Name: "list_log_sources", Label: "列出日志源", Risk: RiskRead,
			Description:    "已保存的本机/SSH/Docker/Compose 日志源",
			DefaultEnabled: true,
		},
		{
			Name: "save_log_source", Label: "保存日志源资产", Risk: RiskWrite,
			Description:    "写入可复现的日志源并刷新界面；应先 save 再 fetch_logs",
			DefaultEnabled: true,
		},
		{
			Name: "fetch_logs", Label: "拉取日志", Risk: RiskRead,
			Description:    "按 logSourceId 读取日志尾部",
			DefaultEnabled: true,
		},
		{
			Name: "list_http_requests", Label: "列出 HTTP 请求", Risk: RiskRead,
			Description:    "已保存的 API 调试模板",
			DefaultEnabled: true,
		},
		{
			Name: "list_http_environments", Label: "列出 HTTP 环境", Risk: RiskRead,
			Description:    "环境变量预设（{{name}} 替换）",
			DefaultEnabled: true,
		},
		{
			Name: "save_http_environment", Label: "保存 HTTP 环境资产", Risk: RiskWrite,
			Description:    "写入环境变量预设；与 save_http_request / execute_http(envId) 配套",
			DefaultEnabled: true,
		},
		{
			Name: "save_http_request", Label: "保存 HTTP 请求资产", Risk: RiskWrite,
			Description:    "写入可复现的请求模板并刷新界面；调试应先 save 再 execute",
			DefaultEnabled: true,
		},
		{
			Name: "execute_http", Label: "执行 HTTP 请求", Risk: RiskWrite,
			Description:    "优先 requestId；GET/HEAD 直执；变更类方法需用户确认",
			DefaultEnabled: true,
		},
		{
			Name: "logs_open", Label: "打开日志中心", Risk: RiskSession,
			Description:    "切换到日志产品线；可按 logSourceId 或 Docker/SSH 外键起草并拉取",
			DefaultEnabled: true,
		},
		{
			Name: "httpapi_open", Label: "打开 API 工作台", Risk: RiskSession,
			Description:    "切换到 HTTP API 产品线，可选聚焦已保存请求",
			DefaultEnabled: true,
		},
		{
			Name: "environment_open", Label: "打开环境工作台", Risk: RiskSession,
			Description:    "切换到本机环境产品线；可选 lang 打开版本切换或预设",
			DefaultEnabled: true,
		},
		{
			Name: "ssh_forward_open", Label: "打开 SSH 隧道", Risk: RiskSession,
			Description:    "切换到终端侧栏隧道；可按 hostId 新建或 presetId 编辑",
			DefaultEnabled: true,
		},
		{
			Name: "browser_status", Label: "浏览器舞台状态", Risk: RiskRead,
			Description:    "执行器状态（wwb/kimi/agent-browser）、桥监听/扩展目录；动手前先查",
			DefaultEnabled: true,
		},
		{
			Name: "task_record", Label: "写入任务账本", Risk: RiskWrite,
			Description:    "记思考(thought)或操作(op)到 TaskRun/log.md；插件无关；关键决策须记 thought",
			DefaultEnabled: true,
		},
		{
			Name: "browser_list_tabs", Label: "列出浏览器标签", Risk: RiskRead,
			Description:    "Chromium 可操作标签（保留登录态）",
			DefaultEnabled: true,
		},
		{
			Name: "browser_attach", Label: "附着浏览器标签", Risk: RiskSession,
			Description:    "指定 tabId，后续快照/点击/填表作用于此页",
			DefaultEnabled: true,
		},
		{
			Name: "browser_find_tab", Label: "定位并附着标签", Risk: RiskSession,
			Description:    "按 url/host 或 active=true 附着；少一次 list→attach",
			DefaultEnabled: true,
		},
		{
			Name: "browser_snapshot", Label: "浏览器页面快照", Risk: RiskRead,
			Description:    "默认 aria 文本树；format=json 返回 nodes",
			DefaultEnabled: true,
		},
		{
			Name: "browser_find", Label: "浏览器查找节点", Risk: RiskRead,
			Description:    "按文案/角色子串查找 @e 节点",
			DefaultEnabled: true,
		},
		{
			Name: "browser_run", Label: "浏览器只读批跑", Risk: RiskRead,
			Description:    "steps 一次往返（snapshot/find/wait/evaluate…）",
			DefaultEnabled: true,
		},
		{
			Name: "browser_evaluate", Label: "页内执行 JS", Risk: RiskRead,
			Description:    "只读提取；建议 IIFE",
			DefaultEnabled: true,
		},
		{
			Name: "browser_read_page", Label: "读页面正文", Risk: RiskRead,
			Description:    "分页读 body 文本；complete/nextStart 续读",
			DefaultEnabled: true,
		},
		{
			Name: "browser_wait", Label: "浏览器等待", Risk: RiskRead,
			Description:    "等待文案/节点/readyState",
			DefaultEnabled: true,
		},
		{
			Name: "browser_upload", Label: "浏览器上传文件", Risk: RiskWrite,
			Description:    "CDP 设置 file input；须 intent；询问开时确认",
			DefaultEnabled: true,
		},
		{
			Name: "browser_network", Label: "浏览器网络捕获", Risk: RiskRead,
			Description:    "start/list/detail/stop；调试接口与登录失败",
			DefaultEnabled: true,
		},
		{
			Name: "browser_select_option", Label: "选择下拉项", Risk: RiskWrite,
			Description:    "原生/Ant/Element 下拉；询问开时确认",
			DefaultEnabled: true,
		},
		{
			Name: "browser_drag", Label: "浏览器拖拽", Risk: RiskWrite,
			Description:    "真指针拖放；询问开时确认",
			DefaultEnabled: true,
		},
		{
			Name: "browser_screenshot", Label: "浏览器截图", Risk: RiskRead,
			Description:    "截取附着标签可视区；侧栏自动附图进多模态，并返回本机 path",
			DefaultEnabled: true,
		},
		{
			Name: "browser_click", Label: "浏览器点击", Risk: RiskWrite,
			Description:    "点击 ref/selector（默认真指针）；须 intent；询问开时确认",
			DefaultEnabled: true,
		},
		{
			Name: "browser_keys", Label: "浏览器按键", Risk: RiskWrite,
			Description:    "发送 Enter/Escape/Mod+A 等；须 intent；询问开时确认",
			DefaultEnabled: true,
		},
		{
			Name: "browser_fill", Label: "浏览器填表", Risk: RiskWrite,
			Description:    "填写输入框；须 intent；询问开时确认",
			DefaultEnabled: true,
		},
		{
			Name: "browser_navigate", Label: "浏览器导航", Risk: RiskWrite,
			Description:    "打开 URL；须 intent；询问开时确认；优先附着已登录页",
			DefaultEnabled: true,
		},
		{
			Name: "browser_open_frame", Label: "打开跨域 iframe", Risk: RiskWrite,
			Description:    "将 #fN 以新标签打开并附着",
			DefaultEnabled: true,
		},
		{
			Name: "browser_close_session", Label: "关闭浏览器任务组", Risk: RiskSession,
			Description:    "关闭 session 标签组内 Agent 打开的页；借用标签保留",
			DefaultEnabled: true,
		},
		{
			Name: "browser_group_session", Label: "收纳到标签组", Risk: RiskSession,
			Description:    "按 url/tabIds 把已开标签收进彩色组（可见 group_title）",
			DefaultEnabled: true,
		},
		{
			Name: "browser_open", Label: "打开浏览器舞台", Risk: RiskSession,
			Description:    "切换到浏览器产品线",
			DefaultEnabled: true,
		},
		{
			Name: "desktop_status", Label: "桌面应用状态", Risk: RiskRead,
			Description:    "agent-desktop 是否就绪、系统权限、已授权应用；不读任何应用内容",
			DefaultEnabled: true,
		},
		{
			Name: "desktop_apps", Label: "列出桌面应用", Risk: RiskRead,
			Description:    "运行中的应用及其对 AI 的授权；带 app 时列窗口（需该应用的读取授权）",
			DefaultEnabled: true,
		},
		{
			Name: "desktop_snapshot", Label: "桌面应用界面快照", Risk: RiskRead,
			Description:    "读取应用界面的无障碍树；仅限已授权的应用，首次读取弹窗授权",
			DefaultEnabled: true,
		},
		{
			Name: "desktop_find", Label: "桌面应用查找元素", Risk: RiskRead,
			Description:    "按角色 / 名称 / 文本查找元素，或读取单个元素的完整文本与值",
			DefaultEnabled: true,
		},
		{
			Name: "desktop_wait", Label: "桌面应用等待", Risk: RiskRead,
			Description:    "等文本 / 元素 / 窗口出现，或纯延时",
			DefaultEnabled: true,
		},
		{
			Name: "desktop_screenshot", Label: "桌面应用截图", Risk: RiskRead,
			Description:    "截取已授权应用窗口；侧栏自动附图进多模态，path 落本机数据目录",
			DefaultEnabled: true,
		},
		{
			Name: "desktop_act", Label: "操作桌面应用", Risk: RiskWrite,
			Description:    "语义点击输入 + headed 鼠标坐标/抢焦点按键/拖拽/剪贴板；须「操作」授权，每步入账本",
			DefaultEnabled: true,
		},
		{
			Name: "desktop_run", Label: "桌面宏批跑", Risk: RiskWrite,
			Description:    "一次往返按序执行多步 desktop_act（粘贴+回车等）；对照 browser_run；须操作授权",
			DefaultEnabled: true,
		},
		{
			Name: "desktop_launch", Label: "启动桌面应用", Risk: RiskWrite,
			Description:    "启动应用并带到前台；需该应用的「操作」授权",
			DefaultEnabled: true,
		},
		{
			Name: "list_task_runs", Label: "列出日志", Risk: RiskRead,
			Description:    "任务账本列表（可按 session 过滤）；含思考+操作",
			DefaultEnabled: true,
		},
		{
			Name: "get_task_run", Label: "日志详情", Risk: RiskRead,
			Description:    "一条任务的步骤时间线（kind/provider/locator/intent）",
			DefaultEnabled: true,
		},
		{
			Name: "list_mcp_logs", Label: "MCP调用审计", Risk: RiskRead,
			Description:    "意图→产品资源(ssh/db/…)→工具；可按资源/意图过滤；默认 byIntent 聚合",
			DefaultEnabled: true,
		},
		{
			Name: "get_mcp_log", Label: "MCP调用详情", Risk: RiskRead,
			Description:    "一条调用的资源/意图/参数摘要/耗时",
			DefaultEnabled: true,
		},
		{
			Name: "list_projects", Label: "列出项目", Risk: RiskRead,
			Description:    "项目组合：本机文件夹 + 钉住的产品资源",
			DefaultEnabled: true,
		},
		{
			Name: "get_project", Label: "项目详情", Risk: RiskRead,
			Description:    "一个项目的 localPath / links",
			DefaultEnabled: true,
		},
		{
			Name: "save_project", Label: "保存项目", Risk: RiskWrite,
			Description:    "创建或更新项目组合（文件夹锚点 + 资源引用）",
			DefaultEnabled: true,
		},
		{
			Name: "delete_project", Label: "删除项目", Risk: RiskWrite,
			Description:    "删除项目组合记录（不删磁盘文件夹）",
			DefaultEnabled: true,
		},
		{
			Name: "detect_project_git", Label: "探测项目Git", Risk: RiskRead,
			Description:    "从本机目录探测 git origin，供项目 gitRemote 自动填写",
			DefaultEnabled: true,
		},
		{
			Name: "suggest_project_resources", Label: "智能配置建议", Risk: RiskRead,
			Description:    "按项目名/路径匹配 ssh/db/docker/log/http/note/skill/backup 候选（含自动 git）",
			DefaultEnabled: true,
		},
		{
			Name: "configure_project_resources", Label: "智能配置应用", Risk: RiskWrite,
			Description:    "Agent 专用：把建议候选钉进项目并保存；UI 不直连",
			DefaultEnabled: true,
		},
		{
			Name: "sync_project_cursor_transcripts", Label: "同步Cursor对话", Risk: RiskWrite,
			Description:    "把本机 Cursor transcripts 写入项目仓库并镜像笔记（跨机续上下文）",
			DefaultEnabled: true,
		},
		{
			Name: "list_project_cursor_transcripts", Label: "列出Cursor对话", Risk: RiskRead,
			Description:    "列出项目仓库内已同步的 Cursor transcripts",
			DefaultEnabled: true,
		},
		{
			Name: "get_project_cursor_transcript", Label: "读取Cursor对话", Risk: RiskRead,
			Description:    "读取一条已同步 transcript（默认 md 可读版）",
			DefaultEnabled: true,
		},
		{
			Name: "wait_cursor_reply", Label: "等待Cursor回复", Risk: RiskRead,
			Description:    "轮询本机 agent-transcripts，等 watermark 后助手正文/turn_ended；代发后收回复用",
			DefaultEnabled: true,
		},
		{
			Name: "enqueue_cursor_job", Label: "Cursor出队入队", Risk: RiskWrite,
			Description:    "本机队列入一条待发 Cursor 正文（兼容未来 Web/云端）",
			DefaultEnabled: true,
		},
		{
			Name: "list_cursor_jobs", Label: "列出Cursor出队", Risk: RiskRead,
			Description:    "列出本机 Cursor 出队任务",
			DefaultEnabled: true,
		},
		{
			Name: "get_cursor_job", Label: "读取Cursor出队", Risk: RiskRead,
			Description:    "读取一条出队任务（含 reply）",
			DefaultEnabled: true,
		},
		{
			Name: "process_cursor_job", Label: "消费Cursor出队", Risk: RiskWrite,
			Description:    "领取任务→desktop_run 发信→wait_cursor_reply→写回执；正文已在 Cursor 则跳过粘贴防自循环",
			DefaultEnabled: true,
		},
		{
			Name: "finish_cursor_job", Label: "结束Cursor出队", Risk: RiskWrite,
			Description:    "只写回执结束任务，不再 desktop 粘贴（防自循环/人工收口）",
			DefaultEnabled: true,
		},
		{
			Name: "ensure_cursor_stage_rule", Label: "写入Cursor舞台规则", Risk: RiskWrite,
			Description:    "向项目写入 alwaysApply 舞台优先规则，迫使 Agent 优先走 WWorkbench MCP",
			DefaultEnabled: true,
		},
		{
			Name: "open_project_stage", Label: "对齐当前项目", Risk: RiskWrite,
			Description:    "按 id/localPath 对齐当前项目（可自动建项）；写规则、同步对话、返回 SSH 与 learningDigest。不切换界面",
			DefaultEnabled: true,
		},
		{
			Name: "offer_episode_close", Label: "弹出回合成长卡", Risk: RiskWrite,
			Description:    "里程碑经验入队后，收口时弹一张成长卡供人勾选写入项目 Skill",
			DefaultEnabled: true,
		},
		{
			Name: "close_learning_episode", Label: "收口学习回合", Risk: RiskWrite,
			Description:    "人审确认后把勾选经验写入项目 Skill，并关闭 Episode",
			DefaultEnabled: true,
		},
		{
			Name: "replay_task_step", Label: "试跑日志一步", Risk: RiskWrite,
			Description:    "教练式：按 locator 重定位后执行/跳过一步，返回 nextSeq",
			DefaultEnabled: true,
		},
		{
			Name: "distill_skill", Label: "蒸馏 Skill 草稿", Risk: RiskWrite,
			Description:    "从任务账本蒸馏 SKILL.md 草稿（说明/步骤/脚本/资源；可 dropSeqs）",
			DefaultEnabled: true,
		},
		{
			Name: "update_skill", Label: "沉淀更新 Skill", Risk: RiskWrite,
			Description:    "无变更则跳过；有变更则写前打目录版本再落盘（免确认）。resolve 可删已解决的问题",
			DefaultEnabled: true,
		},
		{
			Name: "list_plugin_packs", Label: "列出插件包", Risk: RiskRead,
			Description:    "用户可写插件源码（~/.wworkbench/plugins），不是数据库连接",
			DefaultEnabled: true,
		},
		{
			Name: "get_plugin_pack", Label: "插件包详情", Risk: RiskRead,
			Description:    "源码/产物路径、ww-cap 兼容现状、是否已构建 UI",
			DefaultEnabled: true,
		},
		{
			Name: "get_plugin_protocol", Label: "读插件协议", Risk: RiskRead,
			Description:    "平台 Host↔Pack 协议 SSOT（PROTOCOL.md + ww-cap）；改任何 pack 前先读",
			DefaultEnabled: true,
		},
		{
			Name: "list_plugin_pack_files", Label: "列出插件源码文件", Risk: RiskRead,
			Description:    "相对 pack 根的文件列表",
			DefaultEnabled: true,
		},
		{
			Name: "read_plugin_pack_file", Label: "读插件源码", Risk: RiskRead,
			Description:    "按行分段读 plugins/<id> 文本；大文件用 startLine/maxLines 翻页；协议用 get_plugin_protocol",
			DefaultEnabled: true,
		},
		{
			Name: "edit_plugin_pack_file", Label: "局部编辑插件源码", Risk: RiskWrite,
			Description:    "oldString→newString 精确替换；大文件首选；需确认，之后再构建",
			DefaultEnabled: true,
		},
		{
			Name: "write_plugin_pack_file", Label: "整文件写插件源码", Risk: RiskWrite,
			Description:    "整文件覆盖；仅新建/大重写；局部改用 edit；需确认，之后再构建",
			DefaultEnabled: true,
		},
		{
			Name: "build_plugin_pack_ui", Label: "构建插件 UI", Risk: RiskWrite,
			Description:    "vite 构建到 run/<id>/ui，并自动打 release 快照；需确认",
			DefaultEnabled: true,
		},
		{
			Name: "list_plugin_pack_releases", Label: "列出插件版本", Risk: RiskRead,
			Description:    "查看 ~/.wworkbench/releases/<id> 历史快照，供回滚",
			DefaultEnabled: true,
		},
		{
			Name: "rollback_plugin_pack", Label: "回滚插件版本", Risk: RiskWrite,
			Description:    "恢复指定 release 的源码与 UI；需确认。回滚前会自动再打一版快照",
			DefaultEnabled: true,
		},
		{
			Name: "publish_agent_skill", Label: "标为 Skill", Risk: RiskWrite,
			Description:    "笔记标 role=skill；真源仅笔记本 SKILL.md 目录；优先传 noteId",
			DefaultEnabled: true,
		},
		{
			Name: "offer_choices", Label: "向用户提问选项", Risk: RiskRead,
			Description:    "展示可点选项并等待用户选择（拍板/选下一步）；调用后本轮暂停",
			DefaultEnabled: true,
		},
		{
			Name: "get_agent_rules", Label: "读取系统约束", Risk: RiskRead,
			Description:    "按 domain 复核系统约束分片；MCP 已注入摘要",
			DefaultEnabled: true,
		},
		{
			Name: "agent_chat", Label: "侧栏识图与作答", Risk: RiskSession,
			Description:    "把消息和本机图片交给侧栏 Agent；mode=ask 只作答",
			DefaultEnabled: true,
		},
		{
			Name: "agent_confirm", Label: "确认侧栏待办", Risk: RiskSession,
			Description:    "确认或拒绝 agent_chat 返回的 pendingId，并等待续跑结束",
			DefaultEnabled: true,
		},
		{
			Name: "agent_set_mode", Label: "切换侧栏模式", Risk: RiskSession,
			Description:    "把侧栏线程切到 ask、plan 或 agent，不发送消息",
			DefaultEnabled: true,
		},
	}
}

// DefaultPermissions 默认工具开关（按 RecommendedDefault 精简；目录 DefaultEnabled 仅作历史字段）。
func DefaultPermissions() map[string]bool {
	m := make(map[string]bool, len(Catalog()))
	for _, c := range Catalog() {
		m[c.Name] = RecommendedDefault(c.Name)
	}
	return m
}

// RiskOf 按工具名返回风险级别；未登记的记忆类工具视为只读。
func RiskOf(name string) Risk {
	name = strings.TrimSpace(name)
	for _, c := range Catalog() {
		if c.Name == name {
			return c.Risk
		}
	}
	return RiskRead
}

// UnavailableNote 尚未接入 Agent 的系统能力说明。
const UnavailableNote = "SFTP 文件操作尚未完全接入 AI；UI 打开类已齐：终端/库/笔记/SFTP/Docker/日志/API/环境；核心资产落盘：HTTP、SSH、库连接、日志源、Docker、环境预设；变更经 workbench-changed 雷达刷新界面。"
