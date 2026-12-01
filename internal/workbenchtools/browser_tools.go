package workbenchtools

import (
	"WWorkbench/internal/workbench"
)

func registerBrowserTools(r *Registry) {
	r.add(ToolDef{
		Name:        workbench.CapBrowserStatus,
		Description: "浏览器/执行器状态：executors.wwb / executors.kimi / executors.agent-browser、扩展目录。动手前先调；任务操作走 browser_*，勿直连端口。",
		Parameters:  map[string]interface{}{"type": "object", "properties": map[string]interface{}{}},
		Handler:     toolBrowserStatus,
	})
	r.add(ToolDef{
		Name:        workbench.CapBrowserListTabs,
		Description: "列出 Chromium 中可操作的标签（排除 chrome://）。返回 tabId/url/title/active。",
		Parameters:  map[string]interface{}{"type": "object", "properties": map[string]interface{}{}},
		Handler:     toolBrowserListTabs,
	})
	r.add(ToolDef{
		Name:        workbench.CapBrowserAttach,
		Description: "附着指定 tabId，后续 snapshot/click/fill 作用于此标签（保留用户登录态）。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"tabId":  map[string]interface{}{"type": "integer", "description": "来自 browser_list_tabs"},
				"intent": intentProp(),
			},
			"required": []string{"tabId"},
		},
		Handler: toolBrowserAttach,
	})
	r.add(ToolDef{
		Name:        workbench.CapBrowserFindTab,
		Description: "按 url/host/标题定位并附着；active=true 附着当前标签。可带 session（借用记账，不关用户组）。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"url":     map[string]interface{}{"type": "string", "description": "URL/host 子串，如 xiaohongshu.com"},
				"query":   map[string]interface{}{"type": "string", "description": "同 url，标题也可匹配"},
				"active":  map[string]interface{}{"type": "boolean", "description": "附着用户正在看的标签"},
				"session": map[string]interface{}{"type": "string", "description": "任务名，借用标签记入会话但不关"},
			},
		},
		Handler: toolBrowserFindTab,
	})
	r.add(ToolDef{
		Name:        workbench.CapBrowserSnapshot,
		Description: "可交互元素树。默认 CDP Accessibility AX（对齐 Kimi）+ DOM 补充；format=aria 返回 tree_text。禁止编造 ref。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"format":   map[string]interface{}{"type": "string", "description": "aria|json，默认 aria"},
				"maxNodes": map[string]interface{}{"type": "integer", "description": "最多节点数，默认约 220"},
				"maxChars": map[string]interface{}{"type": "integer", "description": "aria 文本上限，默认 12000"},
				"frame":    map[string]interface{}{"type": "string", "description": "#f0 或 #f1…，默认主文档"},
				"source":   map[string]interface{}{"type": "string", "description": "ax（默认）|dom；frame 非主文档时自动 dom"},
			},
		},
		Handler: toolBrowserSnapshot,
	})
	r.add(ToolDef{
		Name: workbench.CapBrowserRun,
		Description: "一批步骤一次往返。默认只读（snapshot/find/wait/…）。" +
			"可写宏：allowWrite=true 或 mode=macro，须 intent；允许 fill/click/keys/navigate/select_option/network（失败即停；禁 upload/drag）。" +
			"收口后的稳定路径用宏；探索期多字段优先 browser_fill(fields)。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"steps": map[string]interface{}{
					"type":        "array",
					"description": "[{action,args}]；只读最多 12，可写宏最多 16",
				},
				"allowWrite": map[string]interface{}{
					"type":        "boolean",
					"description": "true=有界可写宏；也可用 mode=macro",
				},
				"mode":     map[string]interface{}{"type": "string", "description": "read|write|macro"},
				"session":  map[string]interface{}{"type": "string", "description": "任务名/标签组"},
				"executor": executorProp(),
				"intent":   intentProp(),
			},
			"required": []string{"steps"},
		},
		Handler: toolBrowserRun,
	})
	r.add(ToolDef{
		Name:        workbench.CapBrowserEvaluate,
		Description: "页内执行 JS（只读提取/属性）。code 建议 (()=>{...})()。勿用于登录绕过。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"code":  map[string]interface{}{"type": "string"},
				"frame": map[string]interface{}{"type": "string"},
			},
			"required": []string{"code"},
		},
		Handler: toolBrowserEvaluate,
	})
	r.add(ToolDef{
		Name:        workbench.CapBrowserReadPage,
		Description: "读取页面正文（分页）。返回 text/complete/nextStart；未读完用 start=nextStart 继续。可 frame。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"maxChars": map[string]interface{}{"type": "integer", "description": "本段最多字符，默认 8000，最大 60000"},
				"start":    map[string]interface{}{"type": "integer", "description": "起始偏移，续读时用上次 nextStart"},
				"frame":    map[string]interface{}{"type": "string"},
			},
		},
		Handler: toolBrowserReadPage,
	})
	r.add(ToolDef{
		Name:        workbench.CapBrowserUpload,
		Description: "向 input[type=file] 设置本机文件（CDP）。files 为绝对路径数组；可 ref/selector。须 intent；舞台「询问」开时才逐步确认。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"files":    map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}, "description": "本机绝对路径"},
				"ref":      map[string]interface{}{"type": "string"},
				"selector": map[string]interface{}{"type": "string"},
				"frame":    map[string]interface{}{"type": "string"},
				"intent":   intentProp(),
			},
			"required": []string{"files", "intent"},
		},
		Handler: toolBrowserUpload,
	})
	r.add(ToolDef{
		Name: workbench.CapBrowserNetwork,
		Description: "标签网络捕获/验提交。cmd=start|list|detail|verify|stop；list/verify 未 start 会自动开捕。" +
			"须带 session（与 navigate 同名，否则落 adhoc 无 tab）。验标注：verify + filter=annotations + method=POST + status=201。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"cmd":       map[string]interface{}{"type": "string", "description": "start|list|detail|verify|stop"},
				"session":   map[string]interface{}{"type": "string", "description": "任务名/标签组，与 navigate 一致"},
				"filter":    map[string]interface{}{"type": "string", "description": "URL 子串，如 annotations"},
				"method":    map[string]interface{}{"type": "string", "description": "GET|POST|…"},
				"status":    map[string]interface{}{"type": "integer", "description": "精确状态码，如 201"},
				"statusGte": map[string]interface{}{"type": "integer", "description": "状态码 ≥，如 200"},
				"statusLt":  map[string]interface{}{"type": "integer", "description": "状态码 <，如 300"},
				"requestId": map[string]interface{}{"type": "string", "description": "detail 用"},
				"limit":     map[string]interface{}{"type": "integer", "description": "list 条数，默认 80；verify 默认 10"},
			},
			"required": []string{"cmd"},
		},
		Handler: toolBrowserNetwork,
	})
	r.add(ToolDef{
		Name: workbench.CapBrowserSelectOption,
		Description: "选下拉项：原生 select 或 Ant/Element 自定义下拉。提供触发器 ref + value（选项文案）。" +
			"失败可 snapshot 后点 option。须 intent；「询问」开时确认。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"ref":      map[string]interface{}{"type": "string"},
				"selector": map[string]interface{}{"type": "string"},
				"value":    map[string]interface{}{"type": "string", "description": "选项文案或 value"},
				"option":   map[string]interface{}{"type": "string"},
				"frame":    map[string]interface{}{"type": "string"},
				"intent":   intentProp(),
			},
			"required": []string{"intent"},
		},
		Handler: toolBrowserSelectOption,
	})
	r.add(ToolDef{
		Name:        workbench.CapBrowserDrag,
		Description: "真指针拖拽：fromRef→toRef（或 selector/坐标）。看板排序、拖放上传等。须 intent；「询问」开时确认。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"fromRef":      map[string]interface{}{"type": "string"},
				"toRef":        map[string]interface{}{"type": "string"},
				"fromSelector": map[string]interface{}{"type": "string"},
				"toSelector":   map[string]interface{}{"type": "string"},
				"fromX":        map[string]interface{}{"type": "number"},
				"fromY":        map[string]interface{}{"type": "number"},
				"toX":          map[string]interface{}{"type": "number"},
				"toY":          map[string]interface{}{"type": "number"},
				"steps":        map[string]interface{}{"type": "integer"},
				"frame":        map[string]interface{}{"type": "string"},
				"intent":       intentProp(),
			},
			"required": []string{"intent"},
		},
		Handler: toolBrowserDrag,
	})
	r.add(ToolDef{
		Name:        workbench.CapBrowserFind,
		Description: "在指定 frame 快照中按文案/角色/ref 子串查找节点（返回 matches）。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"query":    map[string]interface{}{"type": "string", "description": "子串，如 新增方案 / 保存"},
				"maxNodes": map[string]interface{}{"type": "integer"},
				"frame":    map[string]interface{}{"type": "string"},
			},
			"required": []string{"query"},
		},
		Handler: toolBrowserFind,
	})
	r.add(ToolDef{
		Name:        workbench.CapBrowserWait,
		Description: "等待条件：text、textGone、nameIncludes、ref、selector、readyState。includeSnapshot=true 时附带 AX。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"text":            map[string]interface{}{"type": "string", "description": "正文包含该文案"},
				"textGone":        map[string]interface{}{"type": "string", "description": "正文不再包含"},
				"nameIncludes":    map[string]interface{}{"type": "string", "description": "可交互节点 name 子串"},
				"ref":             map[string]interface{}{"type": "string"},
				"selector":        map[string]interface{}{"type": "string"},
				"readyState":      map[string]interface{}{"type": "boolean", "description": "true=等待 document.readyState=complete"},
				"frame":           map[string]interface{}{"type": "string"},
				"timeoutMs":       map[string]interface{}{"type": "integer", "description": "默认 8000，最大 40000"},
				"includeSnapshot": map[string]interface{}{"type": "boolean", "description": "默认 false；命中后附带 AX observation"},
			},
		},
		Handler: toolBrowserWait,
	})
	r.add(ToolDef{
		Name: workbench.CapBrowserClick,
		Description: "点击。waitFor* 等 UI 壳（Submit/Update），勿等业务正文。" +
			"observation=ax|probe|false：无 waitFor 默认 ax；waitFor 命中默认 probe。须 intent。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"ref":                 map[string]interface{}{"type": "string", "description": "快照中的 @eN"},
				"selector":            map[string]interface{}{"type": "string", "description": "CSS；失败时 CDP performSearch 含 shadow"},
				"name":                map[string]interface{}{"type": "string", "description": "无障碍名称，CDP AX 兜底"},
				"mode":                map[string]interface{}{"type": "string", "description": "auto|pointer|dom，默认 auto"},
				"frame":               map[string]interface{}{"type": "string"},
				"observation":         map[string]interface{}{"type": "string", "description": "ax|probe|false；或用 includeSnapshot"},
				"includeSnapshot":     map[string]interface{}{"type": "string", "description": "true/ax|probe|false，同 observation"},
				"waitForText":         map[string]interface{}{"type": "string", "description": "点后短等 UI 壳文案（Submit/Update…）"},
				"waitFor":             map[string]interface{}{"type": "string", "description": "同 waitForText"},
				"waitForTextGone":     map[string]interface{}{"type": "string"},
				"waitForNameIncludes": map[string]interface{}{"type": "string", "description": "点后短等可交互 name 子串"},
				"waitForRef":          map[string]interface{}{"type": "string"},
				"waitForSelector":     map[string]interface{}{"type": "string"},
				"waitForTimeoutMs":    map[string]interface{}{"type": "integer", "description": "内联等待上限，默认 3000"},
				"executor":            executorProp(),
				"intent":              intentProp(),
			},
			"required": []string{"intent"},
		},
		Handler: toolBrowserClick,
	})
	r.add(ToolDef{
		Name:        workbench.CapBrowserKeys,
		Description: "发送按键到焦点或指定 ref（Enter/Escape/Tab/Mod+A 等）。可提交表单。须 intent；「询问」开时确认。长文本请用 browser_fill。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"keys":     map[string]interface{}{"type": "string", "description": "Enter | Escape | Tab | Mod+A | ArrowDown …"},
				"ref":      map[string]interface{}{"type": "string"},
				"selector": map[string]interface{}{"type": "string"},
				"frame":    map[string]interface{}{"type": "string"},
				"repeat":   map[string]interface{}{"type": "integer", "description": "重复次数，默认 1"},
				"intent":   intentProp(),
			},
			"required": []string{"keys", "intent"},
		},
		Handler: toolBrowserKeys,
	})
	r.add(ToolDef{
		Name:        workbench.CapBrowserScreenshot,
		Description: "截取当前附着标签可视区域，返回 path（jpeg 默认）；侧栏会自动附图进多模态。用于核对弹层/表单与视觉定位。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"format":  map[string]interface{}{"type": "string", "description": "jpeg|png，默认 jpeg"},
				"quality": map[string]interface{}{"type": "integer", "description": "jpeg 质量 40–100，默认 72"},
			},
		},
		Handler: toolBrowserScreenshot,
	})
	r.add(ToolDef{
		Name: workbench.CapBrowserFill,
		Description: "填值：单字段 ref+value，或 fields=[{ref,value,action?}] 一次往返批填（探索软写；最多 20；失败即停）。" +
			"action 默认 fill，可选 select_option。不含 Submit。日期/自定义下拉自动改道。" +
			"observation/includeSnapshot 批成功后可选带回。须 intent；「询问」开时确认。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"ref":      map[string]interface{}{"type": "string"},
				"selector": map[string]interface{}{"type": "string"},
				"value":    map[string]interface{}{"type": "string", "description": "单字段值；批填时用 fields"},
				"fields": map[string]interface{}{
					"type":        "array",
					"description": "[{ref|selector|name, value, action?:fill|select_option, frame?}]，最多 20",
				},
				"frame":           map[string]interface{}{"type": "string"},
				"observation":     map[string]interface{}{"type": "string", "description": "ax|probe|false；批填成功后可选"},
				"includeSnapshot": map[string]interface{}{"type": "boolean", "description": "默认 false"},
				"session":         map[string]interface{}{"type": "string", "description": "任务名/标签组"},
				"executor":        executorProp(),
				"intent":          intentProp(),
			},
			"required": []string{"intent"},
		},
		Handler: toolBrowserFill,
	})
	r.add(ToolDef{
		Name: workbench.CapBrowserNavigate,
		Description: "导航到 URL。可 waitForText 在 load 后短等关键文案（勿再无脑 browser_wait）。" +
			"session+group_title 归入标签组。须 intent。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"url":              map[string]interface{}{"type": "string"},
				"newTab":           map[string]interface{}{"type": "boolean"},
				"waitForText":      map[string]interface{}{"type": "string", "description": "load 后再短等 UI 壳（勿等业务句）"},
				"waitFor":          map[string]interface{}{"type": "string", "description": "同 waitForText"},
				"waitForTimeoutMs": map[string]interface{}{"type": "integer", "description": "默认 3000"},
				"observation":      map[string]interface{}{"type": "string", "description": "probe|ax|false；有 waitFor 时可 probe"},
				"includeSnapshot":  map[string]interface{}{"type": "string", "description": "true/ax|probe|false"},
				"session":          map[string]interface{}{"type": "string", "description": "任务名，全程固定，如 xhs-publish"},
				"group_title":      map[string]interface{}{"type": "string", "description": "标签组显示名（用户语言），建议首次 navigate 设置"},
				"executor":         executorProp(),
				"intent":           intentProp(),
			},
			"required": []string{"url", "intent"},
		},
		Handler: toolBrowserNavigate,
	})
	r.add(ToolDef{
		Name:        workbench.CapBrowserCloseSession,
		Description: "关闭某 session 标签组里 Agent 打开的标签；borrowed 用户标签保留。任务完成再调。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"session": map[string]interface{}{"type": "string", "description": "任务名"},
			},
			"required": []string{"session"},
		},
		Handler: toolBrowserCloseSession,
	})
	r.add(ToolDef{
		Name:        workbench.CapBrowserGroupSession,
		Description: "把已打开标签收进 Chrome 彩色标签组（补救未带 session 打开的页）。urlIncludes 或 tabIds。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"session":     map[string]interface{}{"type": "string", "description": "任务名，如 xhs-hot"},
				"group_title": map[string]interface{}{"type": "string", "description": "标签栏显示名，如 小红书爆款"},
				"urlIncludes": map[string]interface{}{"type": "string", "description": "URL 子串，如 xiaohongshu.com"},
				"tabIds":      map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "integer"}},
			},
		},
		Handler: toolBrowserGroupSession,
	})
	r.add(ToolDef{
		Name:        workbench.CapBrowserOpenFrame,
		Description: "跨域 iframe：按 frame=#fN 新开标签并附着；同域则提示直接用 frame 参数。须 intent；「询问」开时确认。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"frame":       map[string]interface{}{"type": "string", "description": "#f1 …"},
				"forceNewTab": map[string]interface{}{"type": "boolean", "description": "同域也强制新开"},
				"intent":      intentProp(),
			},
			"required": []string{"frame", "intent"},
		},
		Handler: toolBrowserOpenFrame,
	})
	r.add(ToolDef{
		Name:        workbench.CapBrowserOpen,
		Description: "切换到浏览器舞台产品线（人看得见连接状态与最近动作）。",
		Parameters:  map[string]interface{}{"type": "object", "properties": map[string]interface{}{}},
		Handler:     toolBrowserOpen,
	})
	r.add(ToolDef{
		Name:        workbench.CapListTaskRuns,
		Description: "列出近期任务账本（session）。可按 session 过滤。含思考+操作；复盘/更新技能用。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"session": map[string]interface{}{"type": "string", "description": "任务名，空=全部"},
				"limit":   map[string]interface{}{"type": "integer", "description": "默认 30"},
			},
		},
		Handler: toolListTaskRuns,
	})
	r.add(ToolDef{
		Name:        workbench.CapGetTaskRun,
		Description: "获取一次任务详情（含步骤时间线 kind/provider）。runId 来自 list_task_runs 或写操作返回的 taskRunId。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"runId": map[string]interface{}{"type": "string"},
			},
			"required": []string{"runId"},
		},
		Handler: toolGetTaskRun,
	})
	r.add(ToolDef{
		Name: workbench.CapTaskRecord,
		Description: "写入任务账本（与浏览器插件解耦）。kind=thought 记 Agent 思考/决策；kind=op 记操作。" +
			"关键换策略/收口前须记 thought。自动同步 log.md。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"session":  map[string]interface{}{"type": "string", "description": "任务 session；空=当前活跃"},
				"kind":     map[string]interface{}{"type": "string", "description": "thought|op，默认 thought"},
				"summary":  map[string]interface{}{"type": "string", "description": "人话摘要（必填其一）"},
				"intent":   map[string]interface{}{"type": "string"},
				"action":   map[string]interface{}{"type": "string"},
				"tool":     map[string]interface{}{"type": "string"},
				"provider": map[string]interface{}{"type": "string", "description": "agent|mcp|wwb|kimi|agent-browser|ui|record"},
				"title":    map[string]interface{}{"type": "string", "description": "开新 run 时标题"},
				"ok":       map[string]interface{}{"type": "boolean"},
				"error":    map[string]interface{}{"type": "string"},
			},
		},
		Handler: toolTaskRecord,
	})
	r.add(ToolDef{
		Name: workbench.CapReplayTaskStep,
		Description: "教练式重放任务一步：按 locator（selector→name→ref）重新定位后执行。" +
			"seq 省略则取第一个可重放写步；skip=true 跳过。须 intent；「询问」开时确认。返回 nextSeq。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"runId":  map[string]interface{}{"type": "string", "description": "源任务 id"},
				"seq":    map[string]interface{}{"type": "integer", "description": "步骤序号；0/省略=第一个可重放步"},
				"skip":   map[string]interface{}{"type": "boolean", "description": "跳过本步"},
				"intent": intentProp(),
			},
			"required": []string{"runId", "intent"},
		},
		Handler: toolReplayTaskStep,
	})
	r.add(ToolDef{
		Name: workbench.CapDistillSkill,
		Description: "从任务账本蒸馏 Skill 草稿（SKILL.md：说明/步骤/脚本/资源；含 wwb-skill-steps）。" +
			"日志只是参考：只保留成功写步，之后应编辑优化，不必忠实回放。" +
			"需确认+intent。之后 get_skill 让 Agent 执行；正式沉淀用 update_skill；run_skill 仅为可选捷径。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"runId":       map[string]interface{}{"type": "string"},
				"name":        map[string]interface{}{"type": "string", "description": "短名 a-z 开头，如 xhs-draft"},
				"title":       map[string]interface{}{"type": "string"},
				"description": map[string]interface{}{"type": "string"},
				"dropSeqs":    map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "integer"}},
				"intent":      intentProp(),
			},
			"required": []string{"runId", "intent"},
		},
		Handler: toolDistillSkill,
	})
	r.add(ToolDef{
		Name: workbench.CapUpdateSkill,
		Description: "自我更新 Skill：追加经验，或用 resolve 删掉已解决的问题；无实质变更则 skipped；有变更则写前 pin 目录版本再落盘，结果含相对写前检查点的 git diff（免确认，仍须 intent）。" +
			"稳定浏览器段收成一条 {action:browser_run,args:{allowWrite:true,steps:[…]}}。" +
			"name=归属目录完整路径（任务=工作流/{任务}；项目=项目/{名}；主机部署=记忆区/…/项目/…）。" +
			"禁止项目方法落到工作流/；禁止机械贴 log。短名新建默认任务区，项目/运维收口勿用短名。",
		Parameters: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"name": map[string]interface{}{
					"type":        "string",
					"description": "完整目录路径（推荐）：工作流/{任务} 或 项目/{名}；短名仅任务区兼容",
				},
				"lessons":       map[string]interface{}{"type": "string", "description": "追加到 ## 经验（人话：这次学到什么）"},
				"resolve":       map[string]interface{}{"type": "string", "description": "已解决的问题。从 ## 经验删掉匹配条目（整行或包含；过短不删）。可与 lessons 同用：先删旧坑再写稳定做法"},
				"trustedOp":     map[string]interface{}{"type": "string", "description": "追加到 ## 已信任操作"},
				"script":        map[string]interface{}{"type": "string", "description": "追加到 ## 脚本（可纯文本，自动包 fence）"},
				"scriptLang":    map[string]interface{}{"type": "string", "description": "脚本语言，默认 bash"},
				"resourcePaths": map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}, "description": "本机绝对路径，挂到笔记资源"},
				"steps": map[string]interface{}{
					"type":        "array",
					"description": "优化后的步骤；浏览器稳定段用 action=browser_run + args.steps 宏",
				},
				"replaceSteps": map[string]interface{}{"type": "boolean", "description": "是否覆盖步骤；默认有 steps 即覆盖"},
				"title":        map[string]interface{}{"type": "string"},
				"description":  map[string]interface{}{"type": "string", "description": "更新导语说明"},
				"sourceRunId":  map[string]interface{}{"type": "string"},
				"intent":       intentProp(),
			},
			"required": []string{"name", "intent"},
		},
		Handler: toolUpdateSkill,
	})
	runSkillParams := map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"name":    map[string]interface{}{"type": "string"},
			"session": map[string]interface{}{"type": "string", "description": "任务名/标签组，可选"},
			"title":   map[string]interface{}{"type": "string", "description": "仅 cms_new_article 填标题"},
			"frame":   map[string]interface{}{"type": "string"},
			"intent":  intentProp(),
		},
		"required": []string{"name", "intent"},
	}
	r.add(ToolDef{
		Name: workbench.CapRunSkill,
		Description: "可选：机械逐步跑工作流笔记里的浏览器步骤（失败即停）。主路径是 get_skill 后由 Agent 自己用工具完成。" +
			"name=cms_new_article 走内置。须 intent；「询问」开时确认。",
		Parameters: runSkillParams,
		Handler:    toolRunWorkflow,
	})
}
