package model

// ConnectionDO 数据库连接配置。
type ConnectionDO struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Group       string `json:"group"`
	DbType      string `json:"dbType"`
	Host        string `json:"host"`
	Port        int    `json:"port"`
	User        string `json:"user"`
	Password    string `json:"password"`
	Database    string `json:"database"`
	Charset     string `json:"charset"`
	SSHEnabled  bool   `json:"sshEnabled"`
	SSHHostID   string `json:"sshHostId"`
	SSHHost     string `json:"sshHost"`
	SSHPort     int    `json:"sshPort"`
	SSHUser     string `json:"sshUser"`
	SSHKeyPath  string `json:"sshKeyPath"`
	SSHPassword string `json:"sshPassword"`
	CreatedAt   int64  `json:"createdAt"`
	UpdatedAt   int64  `json:"updatedAt"`
}

// TunnelSpecDO SSH 隧道规格。
type TunnelSpecDO struct {
	Enabled    bool   `json:"enabled"`
	Host       string `json:"host"`
	Port       int    `json:"port"`
	User       string `json:"user"`
	KeyPath    string `json:"keyPath"`
	Password   string `json:"password"`
	TargetHost string `json:"targetHost"`
	TargetPort int    `json:"targetPort"`
}

// ConnectionConfigDO 运行时连接配置（含明文密码，仅内存使用）。
type ConnectionConfigDO struct {
	DbType   string       `json:"dbType"`
	Host     string       `json:"host"`
	Port     int          `json:"port"`
	User     string       `json:"user"`
	Password string       `json:"password"`
	Database string       `json:"database"`
	Charset  string       `json:"charset"`
	Tunnel   TunnelSpecDO `json:"tunnel"`
}

// TableMetaDO 表元数据。
type TableMetaDO struct {
	Name    string `json:"name"`
	Comment string `json:"comment"`
	Engine  string `json:"engine"`
	Rows    int64  `json:"rows"`
}

// ColumnMetaDO 列元数据。
type ColumnMetaDO struct {
	Name         string  `json:"name"`
	DataType     string  `json:"dataType"`
	ColumnType   string  `json:"columnType"`
	Nullable     bool    `json:"nullable"`
	IsPrimaryKey bool    `json:"isPrimaryKey"`
	Extra        string  `json:"extra"`
	DefaultValue *string `json:"defaultValue,omitempty"`
	Comment      string  `json:"comment"`
	Editable     bool    `json:"editable"`
}

// ExecuteResultDO SQL 执行结果（非查询）。
type ExecuteResultDO struct {
	RowsAffected int64  `json:"rowsAffected"`
	LastInsertID int64  `json:"lastInsertId"`
	Message      string `json:"message"`
	ElapsedMs    int64  `json:"elapsedMs"`
}

// QueryRowDO 查询结果行。
type QueryRowDO struct {
	Cells []CellValueDO `json:"cells"`
}

// SQLBatchItemDO 批量 SQL 单条执行结果。
type SQLBatchItemDO struct {
	SQL     string           `json:"sql"`
	Query   *QueryPageDO     `json:"query,omitempty"`
	Execute *ExecuteResultDO `json:"execute,omitempty"`
	Error   string           `json:"error,omitempty"`
}

// SQLBatchResultDO 多语句 SQL 执行结果。
type SQLBatchResultDO struct {
	Items []SQLBatchItemDO `json:"items"`
}

// IndexMetaDO 索引元数据。
type IndexMetaDO struct {
	Name       string `json:"name"`
	Column     string `json:"column"`
	NonUnique  bool   `json:"nonUnique"`
	SeqInIndex int    `json:"seqInIndex"`
	IndexType  string `json:"indexType"`
}

// QueryPageDO 分页查询结果。
type QueryPageDO struct {
	Columns   []ColumnMetaDO `json:"columns"`
	Rows      []QueryRowDO   `json:"rows"`
	Page      int            `json:"page"`
	PageSize  int            `json:"pageSize"`
	Total     int64          `json:"total"`
	ElapsedMs int64          `json:"elapsedMs"`
}

// CellValueDO 单元格值。
type CellValueDO struct {
	Value   *string `json:"value"`
	IsNull  bool    `json:"isNull"`
	Display string  `json:"display"`
}

// TableFilterDO 表数据筛选条件。
type TableFilterDO struct {
	Enabled  bool   `json:"enabled"`
	Column   string `json:"column"`
	Operator string `json:"operator"`
	Value    string `json:"value"`
}

// TableSortDO 表数据排序条件。
type TableSortDO struct {
	Column    string `json:"column"`
	Ascending bool   `json:"ascending"`
}

// TableDataQueryDO 表数据查询参数。
type TableDataQueryDO struct {
	Page     int             `json:"page"`
	PageSize int             `json:"pageSize"`
	Filters  []TableFilterDO `json:"filters"`
	Sorts    []TableSortDO   `json:"sorts"`
}

// TableDataPageDO 表数据分页。
type TableDataPageDO struct {
	Columns       []ColumnMetaDO `json:"columns"`
	Rows          []TableRowDO   `json:"rows"`
	Page          int            `json:"page"`
	PageSize      int            `json:"pageSize"`
	Total         int64          `json:"total"`
	HasPrimaryKey bool           `json:"hasPrimaryKey"`
	ReadOnly      bool           `json:"readOnly"`
	ElapsedMs     int64          `json:"elapsedMs"`
}

// TableRowDO 表数据行。
type TableRowDO struct {
	RowID  string                 `json:"rowId"`
	Values map[string]CellValueDO `json:"values"`
}

// RowMutationBatchDO 行变更批次。
type RowMutationBatchDO struct {
	Inserts []RowMutationDO `json:"inserts"`
	Updates []RowMutationDO `json:"updates"`
	Deletes []RowMutationDO `json:"deletes"`
}

// FieldValueDO 字段值（可空）。
type FieldValueDO struct {
	Name   string  `json:"name"`
	Value  *string `json:"value"`
	IsNull bool    `json:"isNull"`
}

// RowMutationDO 单行变更。
type RowMutationDO struct {
	RowID  string         `json:"rowId"`
	Fields []FieldValueDO `json:"fields"`
	OldPK  []FieldValueDO `json:"oldPk,omitempty"`
}

// ObjectTreeNodeDO 对象树节点。
type ObjectTreeNodeDO struct {
	ID       string             `json:"id"`
	Label    string             `json:"label"`
	NodeType string             `json:"nodeType"`
	Database string             `json:"database,omitempty"`
	Table    string             `json:"table,omitempty"`
	Children []ObjectTreeNodeDO `json:"children,omitempty"`
	Lazy     bool               `json:"lazy"`
}

// QueryHistoryDO 查询历史。
type QueryHistoryDO struct {
	ID           string `json:"id"`
	ConnectionID string `json:"connectionId"`
	Database     string `json:"database"`
	SQL          string `json:"sql"`
	ExecutedAt   int64  `json:"executedAt"`
	ElapsedMs    int64  `json:"elapsedMs"`
	Success      bool   `json:"success"`
}

// VersionDO 版本信息。
type VersionDO struct {
	Version string `json:"version"`
}

// ConnectionsExportDO 连接配置导出包。
type ConnectionsExportDO struct {
	Version     string         `json:"version"`
	Connections []ConnectionDO `json:"connections"`
}

// ExportResultDO 导出结果。
type ExportResultDO struct {
	Path string `json:"path"`
}

// DDLResultDO DDL 文本。
type DDLResultDO struct {
	Content string `json:"content"`
}

// SessionInfoDO 会话信息。
type SessionInfoDO struct {
	SessionID    string `json:"sessionId"`
	ConnectionID string `json:"connectionId"`
	Database     string `json:"database"`
}

// SSHHostDO SSH 终端主机配置。
type SSHHostDO struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Host          string `json:"host"`
	Port          int    `json:"port"`
	User          string `json:"user"`
	Password      string `json:"password"`
	KeyPath       string `json:"keyPath"`
	HasPassword   bool   `json:"hasPassword"`   // 仅展示：库中是否已存密码（不回传明文）
	ClearPassword bool   `json:"clearPassword"` // 保存时显式清空已存密码
	// 阿里云 ECS 云监控绑定。TouchCloud 为 true 时按下面三字段覆盖；否则保存 SSH 时保留原绑定。
	CloudAccountID  string `json:"cloudAccountId"`
	CloudRegion     string `json:"cloudRegion"`
	CloudInstanceID string `json:"cloudInstanceId"`
	TouchCloud      bool   `json:"touchCloud"`
	// 连接前把本机公网 IP 写入 ECS 安全组（规则 Description=wwb-dynamic-ip）。
	SgSync     bool   `json:"sgSync"`
	SgID       string `json:"sgId"` // 空则用实例第一个安全组
	SgLastCIDR string `json:"sgLastCidr"`
	SgSyncedAt int64  `json:"sgSyncedAt"`
	CreatedAt  int64  `json:"createdAt"`
	UpdatedAt  int64  `json:"updatedAt"`
}

// SecurityGroupSyncResultDO 本机 IP 同步到安全组的结果。
type SecurityGroupSyncResultDO struct {
	PublicIP       string `json:"publicIp"`
	CIDR           string `json:"cidr"`
	SecurityGroup  string `json:"securityGroupId"`
	Port           int    `json:"port"`
	Skipped        bool   `json:"skipped"`
	RevokedOldCIDR string `json:"revokedOldCidr,omitempty"`
	Message        string `json:"message"`
}

// CloudAccountDO 云账号。AccessKeySecret 只在写入时出现，读出时清空并用 HasSecret 表示已存。
type CloudAccountDO struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Provider        string `json:"provider"` // aliyun
	AccessKeyID     string `json:"accessKeyId"`
	AccessKeySecret string `json:"accessKeySecret"`
	HasSecret       bool   `json:"hasSecret"`
	CreatedAt       int64  `json:"createdAt"`
	UpdatedAt       int64  `json:"updatedAt"`
}

// ECSMetricPointDO 一个采样点。
type ECSMetricPointDO struct {
	Timestamp int64   `json:"timestamp"`
	Value     float64 `json:"value"`
}

// ECSMetricSeriesDO 一条 ECS 指标（最近一小时）。
type ECSMetricSeriesDO struct {
	Metric string             `json:"metric"`
	Unit   string             `json:"unit"`
	Latest float64            `json:"latest"`
	Points []ECSMetricPointDO `json:"points"`
	Error  string             `json:"error"`
}

// ECSInstanceDO 一台可绑定的 ECS。
type ECSInstanceDO struct {
	InstanceID string `json:"instanceId"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	PublicIP   string `json:"publicIp"`
	PrivateIP  string `json:"privateIp"`
}

// ECSMonitorDO 一台 ECS 的云监控快照。
type ECSMonitorDO struct {
	InstanceID  string              `json:"instanceId"`
	Region      string              `json:"region"`
	FetchedAt   int64               `json:"fetchedAt"`
	WindowHours int                 `json:"windowHours"`
	Series      []ECSMetricSeriesDO `json:"series"`
	Hint        string              `json:"hint"`
}

// OSSMonitorDO 某地域 OSS 公网流量云监控（按 Bucket 汇总）。
type OSSMonitorDO struct {
	Region      string              `json:"region"`
	Buckets     []string            `json:"buckets"`
	FetchedAt   int64               `json:"fetchedAt"`
	WindowHours int                 `json:"windowHours"`
	Series      []ECSMetricSeriesDO `json:"series"`
	Hint        string              `json:"hint"`
}

const (
	ShellHostKindSSH    = "ssh"
	ShellHostKindDocker = "docker"
)

// ShellHostDO 统一 Shell 主机（SSH 或 Docker 容器）。
type ShellHostDO struct {
	ID              string `json:"id"`
	Kind            string `json:"kind"` // ssh | docker
	Name            string `json:"name"`
	Host            string `json:"host"`
	Port            int    `json:"port"`
	User            string `json:"user"`
	Password        string `json:"password"`
	KeyPath         string `json:"keyPath"`
	ContextID       string `json:"contextId"`
	ContainerID     string `json:"containerId"`
	ContainerName   string `json:"containerName"`
	Image           string `json:"image"`
	Running         bool   `json:"running"` // Docker：容器是否在运行；SSH 恒为 true
	CloudAccountID  string `json:"cloudAccountId"`
	CloudRegion     string `json:"cloudRegion"`
	CloudInstanceID string `json:"cloudInstanceId"`
	SgSync          bool   `json:"sgSync"`
	SgID            string `json:"sgId"`
	SgLastCIDR      string `json:"sgLastCidr"`
	SgSyncedAt      int64  `json:"sgSyncedAt"`
	CreatedAt       int64  `json:"createdAt"`
	UpdatedAt       int64  `json:"updatedAt"`
}

// DockerShellHostDO 已注册的 Docker 容器 Shell 主机。
type DockerShellHostDO struct {
	ID          string `json:"id"`
	ContextID   string `json:"contextId"`
	ContainerID string `json:"containerId"`
	Name        string `json:"name"`
	Image       string `json:"image"`
	CreatedAt   int64  `json:"createdAt"`
	UpdatedAt   int64  `json:"updatedAt"`
}

// TerminalSessionInfoDO 终端会话信息。
type TerminalSessionInfoDO struct {
	SessionID string `json:"sessionId"`
	HostID    string `json:"hostId"`
	Title     string `json:"title"`
	Kind      string `json:"kind"`             // local | ssh | docker
	Reused    bool   `json:"reused,omitempty"` // 命中主机级 SSH 热连接
	DialMs    int64  `json:"dialMs,omitempty"` // 取得连接耗时（毫秒）
}

// TerminalCwdDO 可见终端当前工作目录探测结果。
type TerminalCwdDO struct {
	SessionID string `json:"sessionId"`
	HostKey   string `json:"hostKey"`
	Kind      string `json:"kind"`
	Path      string `json:"path"`
}

// MCPWriteAllowDO MCP 在指定主机目录下软文件写免确认授权。
type MCPWriteAllowDO struct {
	HostKey string `json:"hostKey"`
	Path    string `json:"path"`
	At      int64  `json:"at"`
	Kind    string `json:"kind,omitempty"`
}

// MCPTrustOpDO MCP 信任操作账本条目（非硬风险可免确认）。
type MCPTrustOpDO struct {
	Tool        string `json:"tool"`
	HostKey     string `json:"hostKey"`
	Fingerprint string `json:"fingerprint"`
	Intent      string `json:"intent,omitempty"`
	Command     string `json:"command,omitempty"`
	Risk        string `json:"risk,omitempty"`
	ProjectID   string `json:"projectId,omitempty"`
	SkillPath   string `json:"skillPath,omitempty"`
	Summary     string `json:"summary,omitempty"`
	At          int64  `json:"at"`
}

// DesktopAppGrantDO 允许 AI 读取 / 操作的桌面应用。
type DesktopAppGrantDO struct {
	Key   string `json:"key"`   // bundle id（缺失时为应用名）
	Name  string `json:"name"`  // 显示名
	Level string `json:"level"` // read | act（act 含 read）
	At    int64  `json:"at"`
}

// SFTPSessionInfoDO SFTP 会话信息。
type SFTPSessionInfoDO struct {
	SessionID string `json:"sessionId"`
	HostID    string `json:"hostId"`
	Title     string `json:"title"`
	Reused    bool   `json:"reused,omitempty"`
	DialMs    int64  `json:"dialMs,omitempty"`
}

// BrowserExtPathDO 浏览器扩展释放目录（供加载已解压扩展）。
type BrowserExtPathDO struct {
	Path string `json:"path"`
}

// FileEntryDO 文件项（本地/远程通用）。
type FileEntryDO struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	IsDir   bool   `json:"isDir"`
	Size    int64  `json:"size"`
	ModTime int64  `json:"modTime"`
}

// TransferResultDO 文件传输结果。
type TransferResultDO struct {
	Path string `json:"path"`
}

// SFTPTextFileDO 远程文本文件（在线编辑）。
type SFTPTextFileDO struct {
	Path     string `json:"path"`
	Name     string `json:"name"`
	Content  string `json:"content"`
	Size     int64  `json:"size"`
	Encoding string `json:"encoding"`
}

// SFTPBinaryFileDO 远程二进制文件（预览用，Content 为 raw base64）。
type SFTPBinaryFileDO struct {
	Path    string `json:"path"`
	Name    string `json:"name"`
	Mime    string `json:"mime"`
	Content string `json:"content"`
	Size    int64  `json:"size"`
}

// LocalDirResultDO 本地目录列表结果。
type LocalDirResultDO struct {
	Path    string        `json:"path"`
	Entries []FileEntryDO `json:"entries"`
}

// SftpProgressDO SFTP 传输进度。
type SftpProgressDO struct {
	TaskID    string `json:"taskId"`
	SessionID string `json:"sessionId"`
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Done      int64  `json:"done"`
	Total     int64  `json:"total"`
	State     string `json:"state"`
}

// SQLExportProgressDO 数据库 SQL 导出进度。
type SQLExportProgressDO struct {
	TaskID   string `json:"taskId"`
	Database string `json:"database"`
	Table    string `json:"table"`
	Done     int    `json:"done"`
	Total    int    `json:"total"`
	State    string `json:"state"` // running | done | error | cancelled
	Message  string `json:"message"`
}

// SftpBookmarkDO SFTP 路径书签。
type SftpBookmarkDO struct {
	ID        string `json:"id"`
	Side      string `json:"side"`   // local | remote
	HostID    string `json:"hostId"` // 远程书签关联 SSH 主机，本地为空
	Name      string `json:"name"`
	Path      string `json:"path"`
	CreatedAt int64  `json:"createdAt"`
}

// TransferConflictDO 传输目标冲突信息。
type TransferConflictDO struct {
	HasConflict   bool   `json:"hasConflict"`
	Name          string `json:"name"`
	SourcePath    string `json:"sourcePath"`
	SourceSize    int64  `json:"sourceSize"`
	SourceModTime int64  `json:"sourceModTime"`
	SourceIsDir   bool   `json:"sourceIsDir"`
	TargetPath    string `json:"targetPath"`
	TargetSize    int64  `json:"targetSize"`
	TargetModTime int64  `json:"targetModTime"`
	TargetIsDir   bool   `json:"targetIsDir"`
}

// DockerContextDO Docker 引擎上下文。
type DockerContextDO struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Endpoint  string `json:"endpoint"`
	SSHHostID string `json:"sshHostId"`
	Connected bool   `json:"connected"`
}

// DockerImageDO 镜像摘要。
type DockerImageDO struct {
	ID        string `json:"id"`
	ShortID   string `json:"shortId"`
	Tags      string `json:"tags"`
	Size      int64  `json:"size"`
	CreatedAt int64  `json:"createdAt"`
}

// ContainerShellDO 容器 Shell 启动信息。
type ContainerShellDO struct {
	Mode        string `json:"mode"` // docker
	HostID      string `json:"hostId"`
	ContextID   string `json:"contextId"`
	ContainerID string `json:"containerId"`
	Command     string `json:"command"` // 已废弃，保留字段兼容
}

// ContainerDatabaseLinkDO 容器数据库连接建议。
type ContainerDatabaseLinkDO struct {
	DbType     string `json:"dbType"`
	Name       string `json:"name"`
	Host       string `json:"host"`
	Port       int    `json:"port"`
	User       string `json:"user"`
	Password   string `json:"password"`
	Database   string `json:"database"`
	SSHEnabled bool   `json:"sshEnabled"`
	SSHHostID  string `json:"sshHostId"`
}

// ContainerEnvVarDO 容器环境变量。
type ContainerEnvVarDO struct {
	Key       string `json:"key"`
	Value     string `json:"value"`
	Highlight bool   `json:"highlight"`
}

// ContainerEnvDO 容器启动环境变量。
type ContainerEnvDO struct {
	Vars []ContainerEnvVarDO `json:"vars"`
}

// ContainerMountDO 容器挂载点。
type ContainerMountDO struct {
	Type        string `json:"type"`
	Name        string `json:"name"`
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Mode        string `json:"mode"`
	RW          bool   `json:"rw"`
}

// ContainerDO 容器摘要。
type ContainerDO struct {
	ID        string                   `json:"id"`
	ShortID   string                   `json:"shortId"`
	Name      string                   `json:"name"`
	Image     string                   `json:"image"`
	State     string                   `json:"state"`
	Status    string                   `json:"status"`
	Ports     string                   `json:"ports"`
	PortMaps  []ContainerPortMappingDO `json:"portMappings"`
	Mounts    []ContainerMountDO       `json:"mounts"`
	CreatedAt int64                    `json:"createdAt"`
}

// ContainerUpdateDO 更新容器端口/挂载（通过重建生效）。
type ContainerUpdateDO struct {
	Ports  []ContainerPortMappingDO `json:"ports"`
	Mounts []ContainerMountDO       `json:"mounts"`
}

// SSHForwardPresetDO SSH 端口转发预设（本地 → 远端）。
type SSHForwardPresetDO struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	SSHHostID  string `json:"sshHostId"`
	LocalPort  int    `json:"localPort"`
	RemoteHost string `json:"remoteHost"`
	RemotePort int    `json:"remotePort"`
	CreatedAt  int64  `json:"createdAt"`
	UpdatedAt  int64  `json:"updatedAt"`
}

// SSHForwardStartDO 启动端口转发请求。
type SSHForwardStartDO struct {
	PresetID   string `json:"presetId"`
	Name       string `json:"name"`
	SSHHostID  string `json:"sshHostId"`
	LocalPort  int    `json:"localPort"`
	RemoteHost string `json:"remoteHost"`
	RemotePort int    `json:"remotePort"`
}

// SSHForwardActiveDO 运行中的端口转发。
type SSHForwardActiveDO struct {
	ID          string `json:"id"`
	PresetID    string `json:"presetId"`
	Name        string `json:"name"`
	SSHHostID   string `json:"sshHostId"`
	SSHHostName string `json:"sshHostName"`
	LocalHost   string `json:"localHost"`
	LocalPort   int    `json:"localPort"`
	LocalAddr   string `json:"localAddr"`
	RemoteHost  string `json:"remoteHost"`
	RemotePort  int    `json:"remotePort"`
	StartedAt   int64  `json:"startedAt"`
}

// LocalPortProcessDO 本机占用端口的进程。
type LocalPortProcessDO struct {
	PID     int    `json:"pid"`
	Port    int    `json:"port"`
	Name    string `json:"name"`
	Command string `json:"command"`
	User    string `json:"user"`
	Address string `json:"address"`
}

// LocalPortKillResultDO 按端口结束进程的结果。
type LocalPortKillResultDO struct {
	Port   int                  `json:"port"`
	Force  bool                 `json:"force"`
	Killed []LocalPortProcessDO `json:"killed"`
}

// HTTPHeaderKVDO HTTP 请求头键值。
type HTTPHeaderKVDO struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// HTTPExecuteRequestDO 执行 HTTP 请求参数。
type HTTPExecuteRequestDO struct {
	Method    string           `json:"method"`
	URL       string           `json:"url"`
	Headers   []HTTPHeaderKVDO `json:"headers"`
	Body      string           `json:"body"`
	TimeoutMs int              `json:"timeoutMs"`
	EnvID     string           `json:"envId"`
}

// HTTPEnvironmentDO HTTP 环境变量预设。
type HTTPEnvironmentDO struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	VarsJSON  string `json:"varsJson"`
	CreatedAt int64  `json:"createdAt"`
	UpdatedAt int64  `json:"updatedAt"`
}

// HTTPResponseDO HTTP 响应结果。
type HTTPResponseDO struct {
	StatusCode int              `json:"statusCode"`
	Status     string           `json:"status"`
	Headers    []HTTPHeaderKVDO `json:"headers"`
	Body       string           `json:"body"`
	ElapsedMs  int64            `json:"elapsedMs"`
	Truncated  bool             `json:"truncated"`
	Error      string           `json:"error"`
}

// 日志源类型。
const (
	LogSourceLocalFile = "local_file"
	LogSourceSSHFile   = "ssh_file"
	LogSourceDocker    = "docker"
	LogSourceCompose   = "compose"
)

// LogSourceDO 已保存的日志源。
type LogSourceDO struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	SourceType      string `json:"sourceType"`
	Path            string `json:"path"`
	SSHHostID       string `json:"sshHostId"`
	DockerContextID string `json:"dockerContextId"`
	ContainerID     string `json:"containerId"`
	ComposeDir      string `json:"composeDir"`
	ComposeService  string `json:"composeService"`
	TailLines       int    `json:"tailLines"`
	SortOrder       int    `json:"sortOrder"`
	CreatedAt       int64  `json:"createdAt"`
	UpdatedAt       int64  `json:"updatedAt"`
}

// 备份策略类型。
const (
	BackupKindFiles  = "files"  // 文件/目录（含 sqlite *.db）
	BackupKindSQLite = "sqlite" // 单库文件（同 files 执行器）
	BackupKindDB     = "db"     // 连接级 mysqldump/pg_dump
)

// BackupPolicyDO 统一备份策略资产（文件 / SQLite / 库 dump）。
type BackupPolicyDO struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Kind         string `json:"kind"` // files | sqlite | db
	SSHHostID    string `json:"sshHostId"`
	ConnectionID string `json:"connectionId"`
	Path         string `json:"path"`     // files/sqlite：源路径
	DestRoot     string `json:"destRoot"` // 备份根目录
	BeforeWrite  bool   `json:"beforeWrite"`
	RetainDays   int    `json:"retainDays"`  // >0：按天保留（优先）；对齐云盘快照「自定义时长」
	RetainCount  int    `json:"retainCount"` // RetainDays=0 且 >0：按份数配额；两者皆 0=不清理
	CronExpr     string `json:"cronExpr"`    // 空=不定时；非空则装到 SSH 主机 crontab
	Enabled      bool   `json:"enabled"`
	CreatedAt    int64  `json:"createdAt"`
	UpdatedAt    int64  `json:"updatedAt"`
}

// BackupRunDO 一次备份执行记录（舞台回放 / 写前校验）。
type BackupRunDO struct {
	ID        string `json:"id"`
	PolicyID  string `json:"policyId"`
	Trigger   string `json:"trigger"` // manual | cron | mcp_confirm | pre_write | data_guard
	Status    string `json:"status"`  // ok | fail | injected
	DestPath  string `json:"destPath"`
	Detail    string `json:"detail"`
	Intent    string `json:"intent"`
	CreatedAt int64  `json:"createdAt"`
}

// TaskRunDO 一次浏览器/舞台任务运行（任务日志；可蒸馏为剧本）。
type TaskRunDO struct {
	ID        string `json:"id"`
	Session   string `json:"session"`
	Title     string `json:"title"`
	Intent    string `json:"intent"`
	Status    string `json:"status"` // running | done | failed | cancelled
	Source    string `json:"source"` // browser | mcp | ui
	StepCount int    `json:"stepCount,omitempty"`
	StartedAt int64  `json:"startedAt"`
	EndedAt   int64  `json:"endedAt,omitempty"`
}

// 任务步骤 kind / provider（账本 SSOT；与浏览器插件解耦）。
const (
	TaskStepKindOp      = "op"
	TaskStepKindThought = "thought"

	TaskProviderWWB          = "wwb"
	TaskProviderKimi         = "kimi"
	TaskProviderAgentBrowser = "agent-browser" // 值同 browser.ExecutorNameAgentBrowser
	TaskProviderAgentDesktop = "agent-desktop" // 值同 desktop.ProviderName
	TaskProviderAgent        = "agent"
	TaskProviderUI           = "ui"
	TaskProviderRecord       = "record"
	TaskProviderMCP          = "mcp"
)

// TaskStepDO 任务中的一步（存定位策略摘要，少依赖脆弱 @eN）。
type TaskStepDO struct {
	ID        string `json:"id"`
	RunID     string `json:"runId"`
	Seq       int    `json:"seq"`
	Kind      string `json:"kind,omitempty"`     // thought | op（默认 op）
	Provider  string `json:"provider,omitempty"` // wwb | kimi | agent-browser | agent | ui | record | mcp
	Tool      string `json:"tool"`
	Action    string `json:"action"`
	Intent    string `json:"intent"`
	Summary   string `json:"summary"`
	ArgsJSON  string `json:"argsJson,omitempty"`
	Locator   string `json:"locator,omitempty"` // JSON：ref/selector/name/frame/url
	Result    string `json:"result,omitempty"`  // JSON 摘要
	OK        bool   `json:"ok"`
	Error     string `json:"error,omitempty"`
	Approved  bool   `json:"approved"`
	CreatedAt int64  `json:"createdAt"`
}

// TaskRunDetailDO 任务详情（含步骤，供 get_task_run / 舞台时间线）。
type TaskRunDetailDO struct {
	Run   TaskRunDO    `json:"run"`
	Steps []TaskStepDO `json:"steps"`
}

// MCP 审计资源 kind（与 AgentMentionKind 对齐，并扩展 backup/skill/browser）。
const (
	MCPAssetSSH      = "ssh"
	MCPAssetDatabase = "database"
	MCPAssetDocker   = "docker"
	MCPAssetLog      = "log"
	MCPAssetHTTP     = "http"
	MCPAssetNote     = "note"
	MCPAssetBackup   = "backup"
	MCPAssetSkill    = "skill"
	MCPAssetBrowser  = "browser"
	MCPAssetDesktop  = "desktop" // 桌面应用，id 为 bundle id / 应用名
)

// MCPAssetRef 一次 MCP/工具调用触及的产品资源（kind:id）。
type MCPAssetRef struct {
	Kind  string `json:"kind"` // ssh|database|docker|log|http|note|backup|skill|browser
	ID    string `json:"id"`
	Label string `json:"label,omitempty"`
}

// MCPCallLogDO 全产品资源维度的 MCP/工具调用流水（意图 + 资源 + 工具）。
type MCPCallLogDO struct {
	ID            string        `json:"id"`
	At            int64         `json:"at"`
	Caller        string        `json:"caller"`
	Tool          string        `json:"tool"`
	Intent        string        `json:"intent"`
	OK            bool          `json:"ok"`
	Error         string        `json:"error,omitempty"`
	DurationMs    int64         `json:"durationMs"`
	Resources     []MCPAssetRef `json:"resources,omitempty"`
	ResourcesJSON string        `json:"-"` // 落库用
	ArgsSummary   string        `json:"argsSummary,omitempty"`
	TaskSession   string        `json:"taskSession,omitempty"`
}

// MCPCallLogFilter 查询过滤。
type MCPCallLogFilter struct {
	Limit          int    `json:"limit"`
	IntentContains string `json:"intentContains"`
	Tool           string `json:"tool"`
	ResourceKind   string `json:"resourceKind"`
	ResourceID     string `json:"resourceId"`
	Caller         string `json:"caller"`
	Since          int64  `json:"since"`
}

// WorkflowStepDO 工作流中的一步（稳定定位，少用 @eN）。
type WorkflowStepDO struct {
	Action  string                 `json:"action"`
	Summary string                 `json:"summary,omitempty"`
	Intent  string                 `json:"intent,omitempty"`
	Locator map[string]interface{} `json:"locator,omitempty"`
	Args    map[string]interface{} `json:"args,omitempty"`
}

// WorkflowDO 从日志蒸馏的可复用工作流（SSOT=role=skill 笔记）。
type WorkflowDO struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"` // 稳定短名，如 xhs-draft
	Title       string           `json:"title"`
	Description string           `json:"description,omitempty"`
	Intent      string           `json:"intent,omitempty"`
	Steps       []WorkflowStepDO `json:"steps"`
	SourceRunID string           `json:"sourceRunId,omitempty"`
	NoteID      string           `json:"noteId,omitempty"`
	Source      string           `json:"source,omitempty"` // note | builtin
	CreatedAt   int64            `json:"createdAt"`
	UpdatedAt   int64            `json:"updatedAt"`
}

// HostHealthFindingDO 工作目录扫描出的可备份项。
type HostHealthFindingDO struct {
	ID           string `json:"id"`
	Severity     string `json:"severity"` // ok | warn | critical
	Kind         string `json:"kind"`     // asset_uncovered | asset_covered | info
	Title        string `json:"title"`
	Detail       string `json:"detail"`
	SuggestKind  string `json:"suggestKind"` // files | sqlite
	Path         string `json:"path"`
	ConnectionID string `json:"connectionId"`
	Fixable      bool   `json:"fixable"` // true=可选创建策略
}

// HostHealthReportDO 指定工作目录的备份资产扫描报告。
type HostHealthReportDO struct {
	SSHHostID    string                `json:"sshHostId"`
	WorkDir      string                `json:"workDir"`
	HostLabel    string                `json:"hostLabel"`
	ScannedAt    int64                 `json:"scannedAt"`
	Score        int                   `json:"score"` // 0-100 覆盖率
	Summary      string                `json:"summary"`
	DiskBrief    string                `json:"diskBrief"`
	Findings     []HostHealthFindingDO `json:"findings"`
	PolicyCount  int                   `json:"policyCount"`
	CoveredCount int                   `json:"coveredCount"`
	FixableCount int                   `json:"fixableCount"`
}

// EnsureHostBackupResultDO 按勾选创建备份策略的结果。
type EnsureHostBackupResultDO struct {
	Created []BackupPolicyDO   `json:"created"`
	Skipped int                `json:"skipped"`
	Report  HostHealthReportDO `json:"report"`
}

// HostMemoryBookDO 主机记忆册（记忆区/{主机名}/）。
type HostMemoryBookDO struct {
	SSHHostID string `json:"sshHostId"`
	DirRel    string `json:"dirRel"`
	NoteID    string `json:"noteId"`
	Created   bool   `json:"created"`
}

// HostProjectDO 主机记忆册下的项目绑定（记忆区/{主机}/项目/{名}/）。
type HostProjectDO struct {
	DirRel      string `json:"dirRel"`
	Name        string `json:"name"`
	SSHHostID   string `json:"sshHostId"`
	LocalPath   string `json:"localPath"`
	RemotePath  string `json:"remotePath"`
	NoteID      string `json:"noteId"`
	SkillNoteID string `json:"skillNoteId,omitempty"`
}

// WorkbenchProjectLinkDO 项目组合里钉住的产品资源引用（无密钥）。
type WorkbenchProjectLinkDO struct {
	Kind  string `json:"kind"` // ssh|database|docker|log|http|note|backup|skill
	ID    string `json:"id"`
	Label string `json:"label,omitempty"`
}

// WorkbenchProjectDO 项目产品：本机文件夹锚点 + 跨产品资源组合。
type WorkbenchProjectDO struct {
	ID        string                   `json:"id"`
	Name      string                   `json:"name"`
	LocalPath string                   `json:"localPath"`
	GitRemote string                   `json:"gitRemote,omitempty"`
	Links     []WorkbenchProjectLinkDO `json:"links"`
	LinksJSON string                   `json:"-"`
	CreatedAt int64                    `json:"createdAt"`
	UpdatedAt int64                    `json:"updatedAt"`
}

// Cursor 出队任务状态。
const (
	CursorJobPending = "pending"
	CursorJobRunning = "running"
	CursorJobDone    = "done"
	CursorJobFailed  = "failed"
)

// CursorJobDO 本机 Cursor 代发队列条目（Web/云端入队兼容形状）。
type CursorJobDO struct {
	ID           string   `json:"id"`
	ProjectID    string   `json:"projectId,omitempty"`
	LocalPath    string   `json:"localPath,omitempty"`
	TranscriptID string   `json:"transcriptId,omitempty"`
	Text         string   `json:"text"`
	Intent       string   `json:"intent,omitempty"`
	Status       string   `json:"status"`
	WindowID     string   `json:"windowId,omitempty"`
	ClickX       *float64 `json:"clickX,omitempty"`
	ClickY       *float64 `json:"clickY,omitempty"`
	Reply        string   `json:"reply,omitempty"`
	Error        string   `json:"error,omitempty"`
	Source       string   `json:"source,omitempty"` // local|web|cloud
	CreatedAt    int64    `json:"createdAt"`
	UpdatedAt    int64    `json:"updatedAt"`
	StartedAt    int64    `json:"startedAt,omitempty"`
	FinishedAt   int64    `json:"finishedAt,omitempty"`
}

// ProjectResourceSuggestionDO 智能配置给出的候选资源。
type ProjectResourceSuggestionDO struct {
	Kind          string `json:"kind"`
	ID            string `json:"id"`
	Label         string `json:"label"`
	Score         int    `json:"score"`
	Reason        string `json:"reason"`
	AlreadyLinked bool   `json:"alreadyLinked"`
}

// SuggestProjectResourcesResultDO 智能配置建议结果。
type SuggestProjectResourcesResultDO struct {
	Project     WorkbenchProjectDO            `json:"project"`
	Suggestions []ProjectResourceSuggestionDO `json:"suggestions"`
	Tokens      []string                      `json:"tokens,omitempty"`
}

// ConfigureProjectResourcesResultDO 智能配置应用结果。
type ConfigureProjectResourcesResultDO struct {
	Project         WorkbenchProjectDO            `json:"project"`
	Added           []ProjectResourceSuggestionDO `json:"added"`
	Skipped         []ProjectResourceSuggestionDO `json:"skipped,omitempty"`
	Suggested       []ProjectResourceSuggestionDO `json:"suggested,omitempty"`
	CursorStageRule *CursorStageRuleDO            `json:"cursorStageRule,omitempty"`
}

// CursorStageRuleDO 项目内 Cursor alwaysApply 舞台优先规则写入结果。
type CursorStageRuleDO struct {
	Path    string `json:"path,omitempty"`
	Written bool   `json:"written"`
	Skipped bool   `json:"skipped,omitempty"`
	Error   string `json:"error,omitempty"`
}

// EnsureCursorStageRulesResultDO 批量写入各项目舞台规则的结果。
type EnsureCursorStageRulesResultDO struct {
	Results []CursorStageRuleProjectDO `json:"results"`
	NOK     int                        `json:"nOk"`
	NSkip   int                        `json:"nSkip"`
	NErr    int                        `json:"nErr"`
}

// OpenWorkbenchProjectStageResultDO 打开项目可控舞台的编排结果。
type OpenWorkbenchProjectStageResultDO struct {
	Project           WorkbenchProjectDO          `json:"project"`
	Created           bool                        `json:"created"`
	Source            string                      `json:"source,omitempty"`
	SSHHostIDs        []string                    `json:"sshHostIds"`
	SSHHostIDsOmitted int                         `json:"sshHostIdsOmitted,omitempty"`
	CursorStageRule   *CursorStageRuleDO          `json:"cursorStageRule,omitempty"`
	CursorSync        *ProjectCursorSyncSummaryDO `json:"cursorSync,omitempty"`
	LearningDigest    *LearningDigestDO           `json:"learningDigest,omitempty"`
	Note              string                      `json:"note,omitempty"`
}

// LearningDigestDO 项目自学习前馈摘要（开场必读）。
// Version 覆盖经验、信任、未收口回合与上下文账单里的钉约束。sinceVersion 命中时 Unchanged=true，不再展开正文。
type LearningDigestDO struct {
	ProjectID    string                   `json:"projectId"`
	ProjectName  string                   `json:"projectName,omitempty"`
	SkillPath    string                   `json:"skillPath,omitempty"`
	Version      string                   `json:"version,omitempty"`
	Unchanged    bool                     `json:"unchanged,omitempty"`
	Lessons      []string                 `json:"lessons"`
	TrustedOps   []string                 `json:"trustedOps"`
	OpenEpisodes []LearningEpisodeBriefDO `json:"openEpisodes"`
	Pins         []string                 `json:"pins,omitempty"`
	Focus        string                   `json:"focus,omitempty"`
	Note         string                   `json:"note,omitempty"`
}

// ContextBillItemDO 上下文账单一条：钉住的约束，或旁问（不进 digest）。
type ContextBillItemDO struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	At   int64  `json:"at"`
}

// ContextBillDO 项目上下文账单。Pins 进入 learningDigest；Asides 只给人看，不进模型前馈。
type ContextBillDO struct {
	ProjectID string              `json:"projectId"`
	Focus     string              `json:"focus,omitempty"`
	Pins      []ContextBillItemDO `json:"pins"`
	Asides    []ContextBillItemDO `json:"asides"`
}

// LearningEpisodeBriefDO 未收口回合短摘要。
type LearningEpisodeBriefDO struct {
	ID           string `json:"id"`
	Intent       string `json:"intent,omitempty"`
	Status       string `json:"status"`
	PendingCount int    `json:"pendingCount"`
	HumanSummary string `json:"humanSummary,omitempty"`
	Lane         string `json:"lane,omitempty"`
	LaneReason   string `json:"laneReason,omitempty"`
}

// TaskBoardItemDO 任务板一行。人在这里看等待回答、等待审查、受阻，并决定是否继续。
type TaskBoardItemDO struct {
	ID           string   `json:"id"`
	ProjectID    string   `json:"projectId,omitempty"`
	Intent       string   `json:"intent,omitempty"`
	Lane         string   `json:"lane"`
	LaneLabel    string   `json:"laneLabel"`
	Reason       string   `json:"reason,omitempty"`
	Watchdog     string   `json:"watchdog,omitempty"`
	SessionIDs   []string `json:"sessionIds,omitempty"`
	Mandate      string   `json:"mandate,omitempty"`
	PendingCount int      `json:"pendingCount"`
	OutputAt     int64    `json:"outputAt,omitempty"`
}

// ProjectCursorSyncSummaryDO 打开舞台时 Cursor 对话同步摘要（失败不阻断开舞台）。
type ProjectCursorSyncSummaryDO struct {
	OK      bool     `json:"ok"`
	NSynced int      `json:"nSynced"`
	NoteIDs []string `json:"noteIds,omitempty"`
	Error   string   `json:"error,omitempty"`
	Skipped []string `json:"skipped,omitempty"`
}

// CursorStageRuleProjectDO 单个项目的舞台规则结果。
type CursorStageRuleProjectDO struct {
	ProjectID   string `json:"projectId,omitempty"`
	ProjectName string `json:"projectName,omitempty"`
	LocalPath   string `json:"localPath,omitempty"`
	Path        string `json:"path,omitempty"`
	Written     bool   `json:"written"`
	Skipped     bool   `json:"skipped,omitempty"`
	Error       string `json:"error,omitempty"`
}

// HomeStatusDO 本机连接账号服务的状态。
type HomeStatusDO struct {
	URL       string `json:"url"`
	AccountID string `json:"accountId"`
	Username  string `json:"username"`
	LoggedIn  bool   `json:"loggedIn"`
	HasToken  bool   `json:"hasToken"`
	Reachable bool   `json:"reachable"`
	Error     string `json:"error,omitempty"`
}

// HomeAuthDO 注册/登录账号服务。
type HomeAuthDO struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Device   string `json:"device"`
}

// HomePushPullResultDO 推送/拉取结果。
type HomePushPullResultDO struct {
	Project    WorkbenchProjectDO `json:"project"`
	DocsPushed int                `json:"docsPushed,omitempty"`
	DocsPulled int                `json:"docsPulled,omitempty"`
	Note       string             `json:"note,omitempty"`
}

// HomeSyncResultDO 全量资源同步结果。
type HomeSyncResultDO struct {
	Projects    int    `json:"projects"`
	SSHHosts    int    `json:"sshHosts"`
	Connections int    `json:"connections"`
	LogSources  int    `json:"logSources"`
	Docs        int    `json:"docs"`
	Bytes       int64  `json:"bytes,omitempty"`     // JSON 原始体积
	BytesGzip   int64  `json:"bytesGzip,omitempty"` // 线上传输 gzip 体积
	DurationMs  int64  `json:"durationMs,omitempty"`
	Note        string `json:"note,omitempty"`
}

// LogFetchResultDO 拉取日志结果。
type LogFetchResultDO struct {
	Content string `json:"content"`
}

// HTTPFolderDO HTTP 接口目录（Apifox 式分组）。
type HTTPFolderDO struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	ParentID  string `json:"parentId"`
	SortOrder int    `json:"sortOrder"`
	CreatedAt int64  `json:"createdAt"`
	UpdatedAt int64  `json:"updatedAt"`
}

// HTTPSavedRequestDO 已保存的 HTTP 请求模板。
type HTTPSavedRequestDO struct {
	ID          string `json:"id"`
	FolderID    string `json:"folderId"`
	Name        string `json:"name"`
	Method      string `json:"method"`
	URL         string `json:"url"`
	ParamsJSON  string `json:"paramsJson"`
	HeadersJSON string `json:"headersJson"`
	CookiesJSON string `json:"cookiesJson"`
	Body        string `json:"body"`
	Notes       string `json:"notes"`
	SortOrder   int    `json:"sortOrder"`
	CreatedAt   int64  `json:"createdAt"`
	UpdatedAt   int64  `json:"updatedAt"`
}

// HTTPApiTreeLayoutDO HTTP 侧栏树布局（各父级下目录与接口的混排顺序）。
type HTTPApiTreeLayoutDO struct {
	ChildrenByParent map[string][]string `json:"childrenByParent"`
}

// ComposeServiceDO Compose 服务/容器状态。
type ComposeServiceDO struct {
	Name      string `json:"name"`
	Service   string `json:"service"`
	Image     string `json:"image"`
	State     string `json:"state"`
	Status    string `json:"status"`
	Ports     string `json:"ports"`
	Container string `json:"containerId"`
}

// ComposeLogsDO Compose 项目日志。
type ComposeLogsDO struct {
	Content string `json:"content"`
}

// ContainerLogsDO 容器日志。
type ContainerLogsDO struct {
	Content string `json:"content"`
}

// ContainerPortMappingDO 容器端口映射。
type ContainerPortMappingDO struct {
	HostPort      int    `json:"hostPort"`
	ContainerPort int    `json:"containerPort"`
	Protocol      string `json:"protocol"`
}

// ContainerRunEnvFieldDO 运行容器环境变量字段说明。
type ContainerRunEnvFieldDO struct {
	Key         string `json:"key"`
	Placeholder string `json:"placeholder"`
	Required    bool   `json:"required"`
	Secret      bool   `json:"secret"`
	Default     string `json:"default"`
}

// ContainerRunPresetDO 从镜像运行容器的预设参数。
type ContainerRunPresetDO struct {
	Image     string                   `json:"image"`
	Name      string                   `json:"name"`
	Ports     []ContainerPortMappingDO `json:"ports"`
	EnvFields []ContainerRunEnvFieldDO `json:"envFields"`
	Restart   string                   `json:"restart"`
}

// ContainerRunDO 从镜像创建容器请求。
type ContainerRunDO struct {
	Image     string                   `json:"image"`
	Name      string                   `json:"name"`
	Ports     []ContainerPortMappingDO `json:"ports"`
	Env       []ContainerEnvKVDO       `json:"env"`
	Restart   string                   `json:"restart"`
	AutoStart bool                     `json:"autoStart"`
}

// ContainerEnvKVDO 环境变量键值对。
type ContainerEnvKVDO struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// RuntimeDO 本机语言运行时状态。
type RuntimeDO struct {
	Lang              string `json:"lang"`
	Label             string `json:"label"`
	Version           string `json:"version"`
	Manager           string `json:"manager"`
	ManagerLabel      string `json:"managerLabel"`
	Binary            string `json:"binary"`
	Available         bool   `json:"available"`
	CanInstall        bool   `json:"canInstall"`
	NeedsManager      bool   `json:"needsManager"`
	CanInstallManager bool   `json:"canInstallManager"`
}

// RuntimeVersionDO 可切换的运行时版本。
type RuntimeVersionDO struct {
	Version   string `json:"version"`
	Label     string `json:"label"`
	Formula   string `json:"formula"`
	Installed bool   `json:"installed"`
	Active    bool   `json:"active"`
}

// EnvPresetDO 工具链版本预设。
type EnvPresetDO struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	Active   bool              `json:"active"`
	Runtimes map[string]string `json:"runtimes"`
}

// ProjectEnvHintDO 项目目录版本线索。
type ProjectEnvHintDO struct {
	Path      string            `json:"path"`
	Hints     []string          `json:"hints"`
	Suggested map[string]string `json:"suggested"`
}

// EnvApplyResultDO 应用预设结果。
type EnvApplyResultDO struct {
	Warnings []string `json:"warnings"`
}

// NotebookGroupDO 笔记本分组。
type NotebookGroupDO struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	ParentID  string `json:"parentId"`
	SortOrder int    `json:"sortOrder"`
	CreatedAt int64  `json:"createdAt"`
	UpdatedAt int64  `json:"updatedAt"`
}

// 笔记角色（frontmatter role / notes.role）。skill = 工作流。
const (
	NoteRoleNote   = "note"
	NoteRoleMemory = "memory"
	NoteRoleSkill  = "skill"
)

// NoteDO 笔记全文。
type NoteDO struct {
	ID           string `json:"id"`
	GroupID      string `json:"groupId"`
	Title        string `json:"title"`
	Content      string `json:"content"`
	Language     string `json:"language"`
	Role         string `json:"role"` // note|memory|skill
	SSHHostID    string `json:"sshHostId"`
	ConnectionID string `json:"connectionId"`
	SortOrder    int    `json:"sortOrder"`
	CreatedAt    int64  `json:"createdAt"`
	UpdatedAt    int64  `json:"updatedAt"`
}

// NoteSummaryDO 笔记列表摘要（不含正文）。
type NoteSummaryDO struct {
	ID           string `json:"id"`
	GroupID      string `json:"groupId"`
	Title        string `json:"title"`
	Language     string `json:"language"`
	Role         string `json:"role"`
	SSHHostID    string `json:"sshHostId"`
	ConnectionID string `json:"connectionId"`
	SortOrder    int    `json:"sortOrder"`
	UpdatedAt    int64  `json:"updatedAt"`
}

// HostNoteLinkDO 一台 SSH 主机挂上的文档。关联不改笔记自己的 sshHostId。
type HostNoteLinkDO struct {
	HostID    string `json:"hostId"`
	NoteID    string `json:"noteId"`
	Title     string `json:"title"`
	SortOrder int    `json:"sortOrder"`
}

// NotebookUIDO 笔记本 UI 状态（打开的标签页）。
type NotebookUIDO struct {
	OpenTabIDs  []string `json:"openTabIds"`
	ActiveTabID string   `json:"activeTabId"`
}

// NotebookLayoutDO 笔记本侧栏树形布局（分组顺序与各组内笔记顺序）。
type NotebookLayoutDO struct {
	GroupOrder   []string            `json:"groupOrder"`
	NotesByGroup map[string][]string `json:"notesByGroup"`
}

// NotebookAssetUploadDO 上传笔记附件（Data 为无前缀 base64 或 data URL）。
type NotebookAssetUploadDO struct {
	NoteID string `json:"noteId"`
	Name   string `json:"name"`
	MIME   string `json:"mime"`
	Data   string `json:"data"`
}

// NotebookAssetDO 已保存的笔记附件（Markdown 可直接插入）。
type NotebookAssetDO struct {
	ID       string `json:"id"`
	NoteID   string `json:"noteId"`
	Name     string `json:"name"`
	MIME     string `json:"mime"`
	URL      string `json:"url"`
	Markdown string `json:"markdown"`
	IsImage  bool   `json:"isImage"`
	Size     int64  `json:"size"`
}

// AgentCapabilityDO 单项 AI 能力（含开关状态）。
type AgentCapabilityDO struct {
	Name        string `json:"name"`
	Label       string `json:"label"`
	Domain      string `json:"domain"`
	Risk        string `json:"risk"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
	// NeedsConfirm 已废弃（始终 false）；写风险看 Risk=="write"。保留字段以免旧前端崩。
	NeedsConfirm bool `json:"needsConfirm"`
}

// AgentSettingsDO Agent 配置（对外展示）。
type AgentSettingsDO struct {
	APIBase         string              `json:"apiBase"`
	APIKeyMask      string              `json:"apiKeyMask"`
	HasAPIKey       bool                `json:"hasApiKey"`
	Model           string              `json:"model"`
	Provider        string              `json:"provider"`
	AllowWrite      bool                `json:"allowWrite"`
	Capabilities    []AgentCapabilityDO `json:"capabilities"`
	UnavailableNote string              `json:"unavailableNote"`
}

// AgentAPIConfigSaveDO 保存 Agent API 连接配置。
type AgentAPIConfigSaveDO struct {
	APIBase  string `json:"apiBase"`
	APIKey   string `json:"apiKey"`
	Model    string `json:"model"`
	Provider string `json:"provider"`
}

// AgentPermissionsSaveDO 保存 Agent 能力权限。
type AgentPermissionsSaveDO struct {
	AllowWrite          bool   `json:"allowWrite"`
	ToolPermissionsJSON string `json:"toolPermissionsJson"`
}

// AgentSettingsSaveDO 保存 Agent 全部配置（兼容旧调用）。
type AgentSettingsSaveDO struct {
	APIBase             string `json:"apiBase"`
	APIKey              string `json:"apiKey"`
	Model               string `json:"model"`
	Provider            string `json:"provider"`
	AllowWrite          bool   `json:"allowWrite"`
	ToolPermissionsJSON string `json:"toolPermissionsJson"`
}

// MCPStatusDO MCP HTTP 运行时状态（给设置页展示）。
type MCPStatusDO struct {
	Enabled            bool   `json:"enabled"`
	Configured         bool   `json:"configured"` // 设置里是否开启
	Addr               string `json:"addr"`
	ListenAddr         string `json:"listenAddr"`
	MCPURL             string `json:"mcpUrl"`
	WorkbenchURL       string `json:"workbenchUrl"`
	HealthURL          string `json:"healthUrl"`
	CursorQueueURL     string `json:"cursorQueueUrl,omitempty"`     // 本机 Web 入队壳（?token=MCP）
	CursorQueueHomeURL string `json:"cursorQueueHomeUrl,omitempty"` // 公网入队（wwb-home，?token=账号）
	HomeAccessToken    string `json:"homeAccessToken,omitempty"`    // 账号令牌（拼公网入队链接）
	AuthToken          string `json:"authToken,omitempty"`          // Bearer token（本机设置页复制用）
	CursorSnippet      string `json:"cursorSnippet,omitempty"`      // 可直接粘贴的 mcp.json 片段
	Error              string `json:"error,omitempty"`
}

// CursorCloudStatusDO 云出队（Redis Streams）状态。
type CursorCloudStatusDO struct {
	Mode          string `json:"mode"` // local|redis
	RedisURL      string `json:"redisUrl,omitempty"`
	Connected     bool   `json:"connected"`
	WorkerEnabled bool   `json:"workerEnabled"`
	WorkerRunning bool   `json:"workerRunning"`
	Stream        string `json:"stream,omitempty"`
	Group         string `json:"group,omitempty"`
	DeviceID      string `json:"deviceId,omitempty"`
	Error         string `json:"error,omitempty"`
}

// CursorCloudConfigSaveDO 保存云出队配置。
type CursorCloudConfigSaveDO struct {
	RedisURL      string `json:"redisUrl"`
	WorkerEnabled bool   `json:"workerEnabled"`
	Stream        string `json:"stream"`
	Group         string `json:"group"`
	ClearRedis    bool   `json:"clearRedis,omitempty"`
}

// MCPConfigSaveDO 保存 MCP 开关与监听地址。
type MCPConfigSaveDO struct {
	Enabled bool   `json:"enabled"`
	Addr    string `json:"addr"`
}

// AgentMentionDO 用户通过 @ 选中的资源（SSH 主机或数据库连接）。
type AgentMentionDO struct {
	Kind  string `json:"kind"`
	ID    string `json:"id"`
	Label string `json:"label"`
}

// AgentContextDO 前端传入的工作台上下文（含界面快照，进 feedforward）。
type AgentContextDO struct {
	ActiveProduct     string           `json:"activeProduct"`
	SessionID         string           `json:"sessionId"`
	ConnectionID      string           `json:"connectionId"`
	Database          string           `json:"database"`
	Table             string           `json:"table,omitempty"`
	FocusKind         string           `json:"focusKind,omitempty"`  // table|design|sql|terminal.ssh|terminal.local|…
	FocusLabel        string           `json:"focusLabel,omitempty"` // 人话焦点，如 gbu_admissions.admin
	TabTitle          string           `json:"tabTitle,omitempty"`
	OpenTabsBrief     string           `json:"openTabsBrief,omitempty"` // 中栏打开标签摘要
	SelectionBrief    string           `json:"selectionBrief,omitempty"`
	ShellTail         string           `json:"shellTail,omitempty"` // 当前 Shell 最近约 100 行（与面板一致）
	TerminalSessionID string           `json:"terminalSessionId,omitempty"`
	HostID            string           `json:"hostId,omitempty"` // SSH/Docker shell 主机（记忆绑定）
	NoteID            string           `json:"noteId,omitempty"` // 当前打开的笔记
	Mentions          []AgentMentionDO `json:"mentions"`
	SkillIDs          []string         `json:"skillIds,omitempty"` // 本对话绑定的 / 技能
	// 插件包工作目录（产品线绑定的 pack；改 UI 走 pack 工具，勿 shell 翻 Host 仓库）
	PluginPackID     string `json:"pluginPackId,omitempty"`
	PluginSourcePath string `json:"pluginSourcePath,omitempty"`
	PluginRunPath    string `json:"pluginRunPath,omitempty"`
	PluginUIBuilt    bool   `json:"pluginUIBuilt,omitempty"`
}

// AgentChatImageDO 对话附件图片（data 为无前缀 base64，或 data URL）。
type AgentChatImageDO struct {
	MIME string `json:"mime"`
	Data string `json:"data"`
}

// AgentChatRequestDO 发起对话请求。
type AgentChatRequestDO struct {
	ThreadID string             `json:"threadId"`
	Message  string             `json:"message"`
	Images   []AgentChatImageDO `json:"images,omitempty"`
	Mode     string             `json:"mode,omitempty"` // ask | agent | plan
	SkillIDs []string           `json:"skillIds,omitempty"`
	Context  AgentContextDO     `json:"context"`
}

// AgentSkillDO Agent 技能（Skill）。
type AgentSkillDO struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Enabled     bool     `json:"enabled"`
	Globs       []string `json:"globs,omitempty"`
	Builtin     bool     `json:"builtin"`
	Content     string   `json:"content,omitempty"`
}

// AgentSkillFileSaveDO 保存技能目录下文件。
type AgentSkillFileSaveDO struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// AgentSkillCreateDO 新建 Skill。
type AgentSkillCreateDO struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Content     string `json:"content,omitempty"`
}

// AgentSkillSaveDO 保存 Skill（正文与可选元数据）。
type AgentSkillSaveDO struct {
	ID            string   `json:"id"`
	Content       string   `json:"content"`
	Name          string   `json:"name,omitempty"`
	Description   string   `json:"description,omitempty"`
	Globs         []string `json:"globs,omitempty"`
	UpdateContent bool     `json:"updateContent"`
	UpdateGlobs   bool     `json:"updateGlobs"`
}

// AgentSkillPublishDO 从笔记发布/更新 Skill。
type AgentSkillPublishDO struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Content     string   `json:"content"`
	Globs       []string `json:"globs,omitempty"`
	NoteID      string   `json:"noteId,omitempty"`
}

// AgentSkillEnabledDO 启用/禁用 Skill。
type AgentSkillEnabledDO struct {
	ID      string `json:"id"`
	Enabled bool   `json:"enabled"`
}

// AgentChatResultDO 对话提交结果。
type AgentChatResultDO struct {
	ThreadID string `json:"threadId"`
}

// AgentChatSyncResultDO MCP 同步对话结果。
type AgentChatSyncResultDO struct {
	ThreadID       string   `json:"threadId"`
	Reply          string   `json:"reply,omitempty"`
	SkillIDs       []string `json:"skillIds,omitempty"`
	WaitingConfirm bool     `json:"waitingConfirm,omitempty"`
	PendingID      string   `json:"pendingId,omitempty"`
}

// AgentPendingDO 待用户确认的工具调用。
type AgentPendingDO struct {
	ID        string `json:"id"`
	ThreadID  string `json:"threadId"`
	ToolName  string `json:"toolName"`
	ArgsJSON  string `json:"argsJson"`
	Summary   string `json:"summary"`
	CreatedAt int64  `json:"createdAt"`
}

// AgentChoiceAnswerDO 用户对 offer_choices 的作答。
type AgentChoiceAnswerDO struct {
	PendingID string   `json:"pendingId"`
	Keys      []string `json:"keys,omitempty"`
	Text      string   `json:"text,omitempty"`
}

// FileDiffLine 对话框里的一行对照。kind=eq|add|del|skip。
type FileDiffLine struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
}

// FileDiff 单文件变更，供对话框按行着色。
type FileDiff struct {
	Path  string         `json:"path"`
	Add   int            `json:"add"`
	Del   int            `json:"del"`
	Lines []FileDiffLine `json:"lines,omitempty"`
}

// AgentMessageToolDO 挂在 assistant 气泡下的可折叠工具调用。
type AgentMessageToolDO struct {
	ID       string             `json:"id,omitempty"`
	Name     string             `json:"name"`
	Args     string             `json:"args,omitempty"`
	Status   string             `json:"status,omitempty"` // ok|error|denied|need_confirm|running
	Summary  string             `json:"summary,omitempty"`
	Images   []AgentChatImageDO `json:"images,omitempty"` // 截图类工具自动附图预览
	FileDiff *FileDiff          `json:"fileDiff,omitempty"`
}

// AgentMessageDO 对话消息。
type AgentMessageDO struct {
	Role     string               `json:"role"`
	Content  string               `json:"content"`
	Images   []AgentChatImageDO   `json:"images,omitempty"`
	SkillIDs []string             `json:"skillIds,omitempty"`
	Seq      int                  `json:"seq,omitempty"`
	Tools    []AgentMessageToolDO `json:"tools,omitempty"`
}

// AgentThreadDO 对话线程摘要。
type AgentThreadDO struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	UpdatedAt int64  `json:"updatedAt"`
}

// AgentThreadDetailDO 对话线程详情（含上下文）。
type AgentThreadDetailDO struct {
	ID        string         `json:"id"`
	Title     string         `json:"title"`
	UpdatedAt int64          `json:"updatedAt"`
	Context   AgentContextDO `json:"context"`
}
