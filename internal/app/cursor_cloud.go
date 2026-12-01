package app

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"WWorkbench/internal/cursorcloud"
	"WWorkbench/internal/errno"
	"WWorkbench/internal/homeclient"
	"WWorkbench/internal/model"
	"WWorkbench/internal/store"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const cursorDispatchSkillID = "运维/Cursor 代发"

// cursorCloudRuntime 云 Redis + 本机 Drain（Agent+Skill 无侧栏 UI 消费）。
type cursorCloudRuntime struct {
	hub    *cursorcloud.RedisStore
	worker *cursorcloud.Worker
	lastErr string

	localCancel context.CancelFunc
	localWG     sync.WaitGroup
	wake        chan struct{}
}

func (s *Service) cursorJobsAPI() *cursorJobAPIBridge {
	return &cursorJobAPIBridge{svc: s}
}

type cursorJobAPIBridge struct{ svc *Service }

func (b *cursorJobAPIBridge) jobs() cursorcloud.JobStore {
	if b.svc.toolsRegistry != nil {
		d := b.svc.toolsRegistry.Deps()
		if d != nil && d.CursorJobs != nil {
			return d.CursorJobs
		}
	}
	return cursorcloud.Local(b.svc.store)
}

func (b *cursorJobAPIBridge) EnqueueCursorJob(j model.CursorJobDO) (model.CursorJobDO, error) {
	out, err := b.jobs().Enqueue(j)
	if err == nil {
		b.svc.wakeCursorDrain()
	}
	return out, err
}
func (b *cursorJobAPIBridge) ListCursorJobs(status string, limit int) ([]model.CursorJobDO, error) {
	return b.jobs().List(status, limit)
}
func (b *cursorJobAPIBridge) GetCursorJob(id string) (model.CursorJobDO, error) {
	return b.jobs().Get(id)
}
func (b *cursorJobAPIBridge) ListWorkbenchProjects() ([]model.WorkbenchProjectDO, error) {
	return b.svc.store.ListWorkbenchProjects()
}

func (s *Service) wakeCursorDrain() {
	s.muCursorCloud.Lock()
	defer s.muCursorCloud.Unlock()
	if s.cursorCloud == nil || s.cursorCloud.wake == nil {
		return
	}
	select {
	case s.cursorCloud.wake <- struct{}{}:
	default:
	}
}

// applyCursorCloudFromSettings 按设置启停 Redis Hub + Worker / 本机 Drain。
func (s *Service) applyCursorCloudFromSettings() {
	cfg := s.store.GetCursorCloudConfig()
	s.muCursorCloud.Lock()
	defer s.muCursorCloud.Unlock()

	if s.cursorCloud == nil {
		s.cursorCloud = &cursorCloudRuntime{wake: make(chan struct{}, 1)}
	}
	rt := s.cursorCloud
	if rt.wake == nil {
		rt.wake = make(chan struct{}, 1)
	}

	s.stopCursorWorkersLocked()

	if s.toolsRegistry != nil && s.toolsRegistry.Deps() != nil {
		s.toolsRegistry.Deps().CursorJobs = nil
	}

	ctx := s.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	url := strings.TrimSpace(cfg.RedisURL)
	if url != "" {
		hub, err := cursorcloud.OpenRedis(ctx, cursorcloud.Config{
			RedisURL: url,
			Stream:   cfg.Stream,
			Group:    cfg.Group,
			Consumer: cfg.DeviceID,
		})
		if err != nil {
			rt.lastErr = err.Error()
			log.Printf("cursorcloud: open redis: %v", err)
		} else {
			rt.hub = hub
			rt.lastErr = ""
			if s.toolsRegistry != nil && s.toolsRegistry.Deps() != nil {
				s.toolsRegistry.Deps().CursorJobs = hub
			}
			log.Printf("cursorcloud: Redis 真源 stream=%s group=%s", hub.Stream(), hub.Group())
			if cfg.WorkerEnabled {
				w := cursorcloud.NewWorker(hub, cfg.DeviceID, s.dispatchCursorJob)
				rt.worker = w
				w.Start(ctx)
				log.Printf("cursorcloud: Redis Worker → Agent+Skill（不弹侧栏）")
			}
		}
	} else {
		rt.lastErr = ""
		log.Printf("cursorcloud: 无 Redis，本机 SQLite 出队")
	}

	// 本机 Drain：无 Redis Worker 时轮询 SQLite；有 Redis 时也可扫本地残留
	if cfg.WorkerEnabled {
		s.startLocalCursorDrainLocked(ctx)
	}
}

func (s *Service) stopCursorWorkersLocked() {
	rt := s.cursorCloud
	if rt == nil {
		return
	}
	if rt.localCancel != nil {
		rt.localCancel()
		rt.localCancel = nil
		rt.localWG.Wait()
	}
	if rt.worker != nil {
		rt.worker.Stop()
		rt.worker = nil
	}
	if rt.hub != nil {
		_ = rt.hub.Close()
		rt.hub = nil
	}
}

func (s *Service) startLocalCursorDrainLocked(parent context.Context) {
	rt := s.cursorCloud
	ctx, cancel := context.WithCancel(parent)
	rt.localCancel = cancel
	rt.localWG.Add(1)
	go func() {
		defer rt.localWG.Done()
		s.localCursorDrainLoop(ctx)
	}()
	log.Printf("cursorcloud: 本机 Drain 已启动（Agent+Skill，不弹侧栏）")
}

func (s *Service) localCursorDrainLoop(ctx context.Context) {
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	for {
		s.drainLocalPending(ctx)
		s.drainHomePending(ctx)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-s.cursorWakeCh():
		}
	}
}

// drainHomePending 从 wwb-home 认领公网入队（账号鉴权，同同步资料路径）。
func (s *Service) drainHomePending(ctx context.Context) {
	if ctx.Err() != nil || s.store == nil {
		return
	}
	token, _ := s.store.GetAppSetting(store.SettingHomeAccessToken)
	if strings.TrimSpace(token) == "" {
		return
	}
	c := homeclient.New(homeclient.ResolveBaseURL(), token)
	list, err := c.ListCursorJobs(model.CursorJobPending, 5)
	if err != nil || len(list) == 0 {
		return
	}
	device := strings.TrimSpace(s.store.GetCursorCloudConfig().DeviceID)
	if device == "" {
		device = "wwb-mac"
	}
	for _, j := range list {
		if ctx.Err() != nil {
			return
		}
		claimed, err := c.ClaimCursorJob(j.ID, device)
		if err != nil {
			continue
		}
		claimed.Source = "home"
		if _, err := s.store.GetCursorJob(claimed.ID); err != nil {
			if _, err := s.store.EnqueueCursorJob(claimed); err != nil {
				log.Printf("cursorcloud: mirror home job %s: %v", claimed.ID, err)
				_, _ = c.FinishCursorJob(claimed.ID, model.CursorJobFailed, "", "本机镜像失败: "+err.Error())
				continue
			}
		}
		s.dispatchCursorJob(ctx, claimed)
	}
}

// syncHomeCursorFinish 公网入队回写 wwb-home。
func (s *Service) syncHomeCursorFinish(job model.CursorJobDO) {
	if strings.TrimSpace(job.Source) != "home" || strings.TrimSpace(job.ID) == "" {
		return
	}
	token, _ := s.store.GetAppSetting(store.SettingHomeAccessToken)
	if strings.TrimSpace(token) == "" {
		return
	}
	c := homeclient.New(homeclient.ResolveBaseURL(), token)
	if _, err := c.FinishCursorJob(job.ID, job.Status, job.Reply, job.Error); err != nil {
		log.Printf("cursorcloud: home finish %s: %v", job.ID, err)
	}
}

func (s *Service) cursorWakeCh() <-chan struct{} {
	s.muCursorCloud.Lock()
	defer s.muCursorCloud.Unlock()
	if s.cursorCloud == nil || s.cursorCloud.wake == nil {
		ch := make(chan struct{})
		return ch
	}
	return s.cursorCloud.wake
}

func (s *Service) drainLocalPending(ctx context.Context) {
	if s.store == nil || ctx.Err() != nil {
		return
	}
	// Redis 真源开启时，本地 SQLite 不是主队列；仍扫本地残留以免旧 pending 饿死
	list, err := s.store.ListCursorJobs(model.CursorJobPending, 5)
	if err != nil || len(list) == 0 {
		return
	}
	for _, j := range list {
		if ctx.Err() != nil {
			return
		}
		claimed, err := s.store.ClaimNextCursorJob(j.ID)
		if err != nil {
			continue
		}
		s.dispatchCursorJob(ctx, claimed)
	}
}

// dispatchCursorJob WWB 消费出队：始终 Agent +「运维/Cursor 代发」Skill。
// 无头 = 不打开侧栏面板（openPanel=false）；对话在后台 Runner 执行，状态栏可见。
// 禁止要求用户在 Cursor 输入「处理出队」。
func (s *Service) dispatchCursorJob(_ context.Context, job model.CursorJobDO) {
	if s.ctx != nil {
		runtime.EventsEmit(s.ctx, "cursor-job:consume", map[string]interface{}{
			"jobId":     job.ID,
			"text":      job.Text,
			"skillIds":  []string{cursorDispatchSkillID},
			"openPanel": false, // 无头：不弹侧栏，仍跑 Agent+Skill
			"headless":  true,
		})
		runtime.EventsEmit(s.ctx, "cursor-job:claimed", job)
	}
	msg := buildCursorDispatchPrompt(job, s.cursorJobHintCoords(job))
	if s.agentRunner == nil {
		log.Printf("cursorcloud: agentRunner 未就绪 job=%s", job.ID)
		js := cursorcloud.Local(s.store)
		if s.toolsRegistry != nil && s.toolsRegistry.Deps() != nil && s.toolsRegistry.Deps().CursorJobs != nil {
			js = s.toolsRegistry.Deps().CursorJobs
		}
		finished, _ := js.Finish(job.ID, model.CursorJobFailed, "", "Agent 未就绪")
		finished.Source = job.Source
		s.syncHomeCursorFinish(finished)
		return
	}
	_, err := s.agentRunner.Chat(model.AgentChatRequestDO{
		Message:  msg,
		Mode:     "agent",
		SkillIDs: []string{cursorDispatchSkillID},
	})
	if err != nil {
		log.Printf("cursorcloud: Agent 启动失败 job=%s: %v", job.ID, err)
		js := cursorcloud.Local(s.store)
		if s.toolsRegistry != nil && s.toolsRegistry.Deps() != nil && s.toolsRegistry.Deps().CursorJobs != nil {
			js = s.toolsRegistry.Deps().CursorJobs
		}
		finished, _ := js.Finish(job.ID, model.CursorJobFailed, "", "Agent 启动失败: "+err.Error())
		finished.Source = job.Source
		s.syncHomeCursorFinish(finished)
		return
	}
	log.Printf("cursorcloud: 已派发 Agent+Skill（不弹侧栏）job=%s skill=%s", job.ID, cursorDispatchSkillID)
}

type cursorJobCoords struct {
	WindowID string
	X, Y     float64
	OK       bool
}

func (s *Service) cursorJobHintCoords(job model.CursorJobDO) cursorJobCoords {
	if w := strings.TrimSpace(job.WindowID); w != "" && job.ClickX != nil && job.ClickY != nil {
		return cursorJobCoords{WindowID: w, X: *job.ClickX, Y: *job.ClickY, OK: true}
	}
	// 坐标由 Agent 从 Skill「经验」自学习读取；此处只提示任务自带坐标
	return cursorJobCoords{}
}

func buildCursorDispatchPrompt(job model.CursorJobDO, coords cursorJobCoords) string {
	var b strings.Builder
	b.WriteString("你是 WWorkbench 后台 Agent（侧栏未打开），正在消费出队任务。禁止让用户在 Cursor 里输入「处理出队」或任何队列指令。\n\n")
	b.WriteString("【防自循环】只走 process_cursor_job 一次完成发信+回执；禁止先 desktop_run 粘贴再调 process（会二次粘贴）。")
	b.WriteString("若 Cursor 气泡已出现【正文】，禁止再粘贴，改用 finish_cursor_job(id, reply) 或 process（自动 skipSend）。\n")
	b.WriteString("接收该正文的 Cursor 对话禁止再调 process_cursor_job。\n\n")
	b.WriteString("请严格按技能「运维/Cursor 代发」：\n")
	fmt.Fprintf(&b, "1. get_skill(skill=%q)\n", cursorDispatchSkillID)
	fmt.Fprintf(&b, "2. 处理任务 id=%s", job.ID)
	if job.ProjectID != "" {
		fmt.Fprintf(&b, " projectId=%s", job.ProjectID)
	}
	if job.LocalPath != "" {
		fmt.Fprintf(&b, " localPath=%s", job.LocalPath)
	}
	b.WriteString("\n3. 从 Skill「经验」读上次输入框坐标；窗尺寸未变则复用，否则 desktop_screenshot 标右下角\n")
	b.WriteString("4. **仅一次** process_cursor_job(id, windowId, x, y)（缺坐标则 needCoords）\n")
	b.WriteString("5. process 发信前截图建比例。成功后 update_skill(lessons=输入框坐标 windowId/x/y/winW/winH) 自学习沉淀（免确认）。失败 finish_cursor_job，勿重贴\n")
	if coords.OK {
		fmt.Fprintf(&b, "（提示：任务自带坐标 windowId=%s x=%.0f y=%.0f；仍以 Skill 经验为准）\n",
			coords.WindowID, coords.X, coords.Y)
	}
	b.WriteByte('\n')
	b.WriteString("【正文】\n")
	b.WriteString(strings.TrimSpace(job.Text))
	b.WriteByte('\n')
	return b.String()
}

// GetCursorCloudStatus 云出队状态。
func (s *Service) GetCursorCloudStatus() ApiResult[model.CursorCloudStatusDO] {
	cfg := s.store.GetCursorCloudConfig()
	st := model.CursorCloudStatusDO{
		RedisURL:      cfg.RedisURL,
		WorkerEnabled: cfg.WorkerEnabled,
		Stream:        cfg.Stream,
		Group:         cfg.Group,
		DeviceID:      cfg.DeviceID,
		Mode:          "local",
	}
	if strings.TrimSpace(cfg.Stream) == "" {
		st.Stream = cursorcloud.DefaultStream
	}
	if strings.TrimSpace(cfg.Group) == "" {
		st.Group = cursorcloud.DefaultGroup
	}
	s.muCursorCloud.Lock()
	defer s.muCursorCloud.Unlock()
	if s.cursorCloud != nil {
		st.Error = s.cursorCloud.lastErr
		if s.cursorCloud.hub != nil {
			st.Mode = "redis"
			st.Connected = true
		}
		running := s.cursorCloud.localCancel != nil
		if s.cursorCloud.worker != nil && s.cursorCloud.worker.Running() {
			running = true
			if e := s.cursorCloud.worker.Err(); e != "" {
				st.Error = e
			}
		}
		st.WorkerRunning = running && cfg.WorkerEnabled
	}
	return OkResult(st)
}

// SaveCursorCloudConfig 保存并热启停云出队。
func (s *Service) SaveCursorCloudConfig(in model.CursorCloudConfigSaveDO) ApiResult[model.CursorCloudStatusDO] {
	cur := s.store.GetCursorCloudConfig()
	next := store.CursorCloudConfig{
		RedisURL:      strings.TrimSpace(in.RedisURL),
		WorkerEnabled: in.WorkerEnabled,
		Stream:        strings.TrimSpace(in.Stream),
		Group:         strings.TrimSpace(in.Group),
		DeviceID:      cur.DeviceID,
	}
	if next.RedisURL == "" && cur.RedisURL != "" && !in.ClearRedis {
		next.RedisURL = cur.RedisURL
	}
	if err := s.store.SaveCursorCloudConfig(next); err != nil {
		return ErrResult[model.CursorCloudStatusDO](err)
	}
	s.applyCursorCloudFromSettings()
	if err := s.applyMCPFromSettings(); err != nil {
		log.Printf("cursorcloud: refresh mcp: %v", err)
	}
	st := s.GetCursorCloudStatus().Data
	if st.Error != "" && next.RedisURL != "" && !st.Connected {
		return ErrResult[model.CursorCloudStatusDO](errno.New(errno.CodeConnFailed, st.Error, ""))
	}
	return OkResult(st)
}

// stopCursorCloud 退出时释放。
func (s *Service) stopCursorCloud() {
	s.muCursorCloud.Lock()
	defer s.muCursorCloud.Unlock()
	s.stopCursorWorkersLocked()
}
