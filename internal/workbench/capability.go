package workbench

// 工作台统一能力 ID（与前端 workbench/capabilities.ts、agentcap.Catalog、workbenchtools 注册名保持一致）。
// 名称须匹配 ^[a-zA-Z0-9_-]+$（OpenAI / DeepSeek function calling）。
//
// 约定：
//   - 本文件是「能力名」的唯一常量源；风险/开关在 agentcap，handler 在 workbenchtools。
//   - UICapabilities 列出的能力由前端 CommandBus 执行（可先切产品线再挂载 handler）。

const (
	CapGetAgentRules            = "get_agent_rules"
	CapGetWorkbenchContext      = "get_workbench_context"
	CapContextBill              = "context_bill"
	CapListBackupPolicies       = "list_backup_policies"
	CapSaveBackupPolicy         = "save_backup_policy"
	CapRunBackup                = "run_backup"
	CapListBackupRuns           = "list_backup_runs"
	CapHostHealthScan           = "host_health_scan"
	CapEnsureHostBackupPolicies = "ensure_host_backup_policies"
	CapListConnections          = "list_connections"
	CapListSSHHosts             = "list_ssh_hosts"
	CapGetECSMonitor            = "get_ecs_monitor"
	CapSyncSSHSecurityGroup     = "sync_ssh_security_group"
	CapConfigureSSHSGSync       = "configure_ssh_sg_sync"
	CapShellRun                 = "shell_run"
	CapShellProbe               = "shell_probe"
	CapGetShellOutput           = "get_shell_output"
	CapTerminalReconnect        = "terminal_reconnect"
	CapOpenDatabaseSession      = "open_database_session"
	CapCloseDatabaseSession     = "close_database_session"
	CapListTables               = "list_tables"
	CapDescribeTable            = "describe_table"
	CapExecuteSQL               = "execute_sql"
	CapDatabaseOpen             = "database_open"
	CapNotebookOpen             = "notebook_open"
	CapNotebookAppend           = "notebook_append_content"
	CapListNotes                = "list_notes"
	CapSearchNotes              = "search_notes"
	CapGetNote                  = "get_note"
	CapPackageNoteView          = "package_note_view"
	CapSFTPOpen                 = "sftp_open"
	CapDockerContextOpen        = "docker_context_open"
	CapLogsOpen                 = "logs_open"
	CapBackupOpen               = "backup_open"
	CapHTTPAPIOpen              = "httpapi_open"
	CapEnvironmentOpen          = "environment_open"
	CapSSHForwardOpen           = "ssh_forward_open"
	CapListPluginPacks          = "list_plugin_packs"
	CapGetPluginPack            = "get_plugin_pack"
	CapGetPluginProtocol        = "get_plugin_protocol"
	CapListPluginPackFiles      = "list_plugin_pack_files"
	CapReadPluginPackFile       = "read_plugin_pack_file"
	CapEditPluginPackFile       = "edit_plugin_pack_file"
	CapWritePluginPackFile      = "write_plugin_pack_file"
	CapBuildPluginPackUI        = "build_plugin_pack_ui"
	CapListPluginPackReleases   = "list_plugin_pack_releases"
	CapRollbackPluginPack       = "rollback_plugin_pack"
	CapPublishAgentSkill        = "publish_agent_skill"
	CapAgentChat                = "agent_chat"
	CapAgentConfirm             = "agent_confirm"
	CapAgentSetMode             = "agent_set_mode"
	CapOfferChoices             = "offer_choices"
	CapBrowserStatus            = "browser_status"
	CapBrowserListTabs          = "browser_list_tabs"
	CapBrowserAttach            = "browser_attach"
	CapBrowserFindTab           = "browser_find_tab"
	CapBrowserSnapshot          = "browser_snapshot"
	CapBrowserFind              = "browser_find"
	CapBrowserWait              = "browser_wait"
	CapBrowserRun               = "browser_run"
	CapBrowserEvaluate          = "browser_evaluate"
	CapBrowserReadPage          = "browser_read_page"
	CapBrowserUpload            = "browser_upload"
	CapBrowserNetwork           = "browser_network"
	CapBrowserSelectOption      = "browser_select_option"
	CapBrowserDrag              = "browser_drag"
	CapBrowserKeys              = "browser_keys"
	CapBrowserScreenshot        = "browser_screenshot"
	CapBrowserClick             = "browser_click"
	CapBrowserFill              = "browser_fill"
	CapBrowserNavigate          = "browser_navigate"
	CapBrowserOpenFrame         = "browser_open_frame"
	CapBrowserCloseSession      = "browser_close_session"
	CapBrowserGroupSession      = "browser_group_session"
	CapBrowserOpen              = "browser_open"
	// 桌面应用（agent-desktop）：按应用授权后才可读 / 操作，见 workbenchtools/desktop_grant.go。
	CapDesktopStatus                = "desktop_status"
	CapDesktopApps                  = "desktop_apps"
	CapDesktopSnapshot              = "desktop_snapshot"
	CapDesktopFind                  = "desktop_find"
	CapDesktopWait                  = "desktop_wait"
	CapDesktopScreenshot            = "desktop_screenshot"
	CapDesktopAct                   = "desktop_act"
	CapDesktopRun                   = "desktop_run"
	CapDesktopLaunch                = "desktop_launch"
	CapListTaskRuns                 = "list_task_runs"
	CapGetTaskRun                   = "get_task_run"
	CapListMCPLogs                  = "list_mcp_logs"
	CapGetMCPLog                    = "get_mcp_log"
	CapListProjects                 = "list_projects"
	CapGetProject                   = "get_project"
	CapSaveProject                  = "save_project"
	CapDeleteProject                = "delete_project"
	CapSuggestProjectResources      = "suggest_project_resources"
	CapConfigureProjectResources    = "configure_project_resources"
	CapDetectProjectGit             = "detect_project_git"
	CapSyncProjectCursorTranscripts = "sync_project_cursor_transcripts"
	CapListProjectCursorTranscripts = "list_project_cursor_transcripts"
	CapGetProjectCursorTranscript   = "get_project_cursor_transcript"
	CapWaitCursorReply              = "wait_cursor_reply"
	CapEnqueueCursorJob             = "enqueue_cursor_job"
	CapListCursorJobs               = "list_cursor_jobs"
	CapGetCursorJob                 = "get_cursor_job"
	CapProcessCursorJob             = "process_cursor_job"
	CapFinishCursorJob              = "finish_cursor_job"
	CapEnsureCursorStageRule        = "ensure_cursor_stage_rule"
	CapOpenProjectStage             = "open_project_stage"
	CapOfferEpisodeClose            = "offer_episode_close"
	CapCloseLearningEpisode         = "close_learning_episode"
	CapTaskRecord                   = "task_record"
	CapReplayTaskStep               = "replay_task_step"
	// Skill 对外语言（唯一）：list/get/update/run/distill_skill；旧 *workflow / update_agent_skill 仅别名。
	CapDistillSkill = "distill_skill"
	CapUpdateSkill  = "update_skill"
	CapRunSkill     = "run_skill"
	CapListSkills   = "list_skills"
	CapGetSkill     = "get_skill"

	// 已收敛别名（勿再注册为独立工具；Invoke 经 toolAliases 转发）。
	CapDistillWorkflow     = CapDistillSkill
	CapListWorkflows       = CapListSkills
	CapGetWorkflow         = CapGetSkill
	CapSaveWorkflow        = CapUpdateSkill
	CapUpdateAgentSkill    = CapUpdateSkill
	CapListDirVersions     = "list_dir_versions"
	CapEnableDirVersion    = "enable_dir_version"
	CapPinDirVersion       = "pin_dir_version"
	CapRestoreDirVersion   = "restore_dir_version"
	CapListSkillVersions   = "list_skill_versions"
	CapPinSkillVersion     = "pin_skill_version"
	CapRestoreSkillVersion = "restore_skill_version"

	// 技能市场（云商店 / 本机货架 / 上架）——服务端产品扩展先行。
	CapSkillMarketOpen    = "skillmarket_open"
	CapListSkillMarket    = "list_skill_market"
	CapListSkillShelf     = "list_skill_shelf"
	CapPublishSkillMarket = "publish_skill_market"
	CapInstallSkillMarket = "install_skill_market"
)

// UICapabilities 需前端执行的 UI 联动能力（切产品线 + CommandBus handler）。
func UICapabilities() []string {
	return []string{
		CapShellRun,
		CapTerminalReconnect,
		CapDatabaseOpen,
		CapNotebookOpen,
		CapSFTPOpen,
		CapDockerContextOpen,
		CapLogsOpen,
		CapBackupOpen,
		CapHTTPAPIOpen,
		CapEnvironmentOpen,
		CapSSHForwardOpen,
		CapBrowserOpen,
		CapSkillMarketOpen,
	}
}

// IsUICapability 是否为前端 UI 联动能力。
func IsUICapability(name string) bool {
	for _, c := range UICapabilities() {
		if c == name {
			return true
		}
	}
	return false
}
