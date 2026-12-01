package cursorcloud

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"WWorkbench/internal/errno"
	"WWorkbench/internal/model"

	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
)

const (
	DefaultStream = "wwb:cursor:jobs"
	DefaultGroup  = "wwb-workers"
	jobKeyPrefix  = "wwb:cursor:job:"
	indexKey      = "wwb:cursor:index"
)

// Config Redis 出队配置。
type Config struct {
	RedisURL string // redis://[:password@]host:port[/db]
	Stream   string
	Group    string
	Consumer string
}

// RedisStore 云真源：Hash/JSON 存任务，ZSET 索引，Streams 唤醒。
type RedisStore struct {
	rdb    *goredis.Client
	stream string
	group  string
}

// OpenRedis 解析 URL 并 Ping；创建消费组（已存在忽略）。
func OpenRedis(ctx context.Context, cfg Config) (*RedisStore, error) {
	url := strings.TrimSpace(cfg.RedisURL)
	if url == "" {
		return nil, errno.New(errno.CodeInvalidArg, "Redis URL 不能为空", "")
	}
	opts, err := goredis.ParseURL(url)
	if err != nil {
		return nil, errno.Wrap(errno.CodeInvalidArg, "Redis URL 无效", err)
	}
	rdb := goredis.NewClient(opts)
	pingCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	if err := rdb.Ping(pingCtx).Err(); err != nil {
		_ = rdb.Close()
		return nil, errno.Wrap(errno.CodeConnFailed, "连接 Redis 失败", err)
	}
	stream := strings.TrimSpace(cfg.Stream)
	if stream == "" {
		stream = DefaultStream
	}
	group := strings.TrimSpace(cfg.Group)
	if group == "" {
		group = DefaultGroup
	}
	// 从 0 建组：新消息用 '>'；启动时另扫 pending 补漏。
	if err := rdb.XGroupCreateMkStream(ctx, stream, group, "0").Err(); err != nil {
		if !strings.Contains(err.Error(), "BUSYGROUP") {
			_ = rdb.Close()
			return nil, errno.Wrap(errno.CodeConnFailed, "创建 Streams 消费组失败", err)
		}
	}
	return &RedisStore{rdb: rdb, stream: stream, group: group}, nil
}

func (s *RedisStore) Close() error {
	if s == nil || s.rdb == nil {
		return nil
	}
	return s.rdb.Close()
}

func (s *RedisStore) Client() *goredis.Client { return s.rdb }
func (s *RedisStore) Stream() string          { return s.stream }
func (s *RedisStore) Group() string           { return s.group }

func jobKey(id string) string { return jobKeyPrefix + id }

func (s *RedisStore) Enqueue(j model.CursorJobDO) (model.CursorJobDO, error) {
	if s == nil || s.rdb == nil {
		return j, errno.New(errno.CodeStoreFailed, "Redis 未就绪", "")
	}
	text := strings.TrimSpace(j.Text)
	if text == "" {
		return j, errno.New(errno.CodeInvalidArg, "text 不能为空", "")
	}
	if j.ID == "" {
		j.ID = uuid.NewString()
	}
	now := time.Now().Unix()
	if j.CreatedAt == 0 {
		j.CreatedAt = now
	}
	j.UpdatedAt = now
	j.Text = text
	if strings.TrimSpace(j.Status) == "" {
		j.Status = model.CursorJobPending
	}
	if strings.TrimSpace(j.Source) == "" {
		j.Source = "cloud"
	}
	raw, err := json.Marshal(j)
	if err != nil {
		return j, errno.Wrap(errno.CodeStoreFailed, "序列化出队任务失败", err)
	}
	ctx := context.Background()
	pipe := s.rdb.TxPipeline()
	pipe.Set(ctx, jobKey(j.ID), raw, 0)
	pipe.ZAdd(ctx, indexKey, goredis.Z{Score: float64(j.CreatedAt), Member: j.ID})
	pipe.XAdd(ctx, &goredis.XAddArgs{
		Stream: s.stream,
		Values: map[string]interface{}{"id": j.ID},
	})
	if _, err := pipe.Exec(ctx); err != nil {
		return j, errno.Wrap(errno.CodeStoreFailed, "写入 Redis 出队失败", err)
	}
	return j, nil
}

func (s *RedisStore) Get(id string) (model.CursorJobDO, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return model.CursorJobDO{}, errno.New(errno.CodeInvalidArg, "请提供 id", "")
	}
	raw, err := s.rdb.Get(context.Background(), jobKey(id)).Bytes()
	if err == goredis.Nil {
		return model.CursorJobDO{}, errno.New(errno.CodeNotFound, "Cursor 出队任务不存在", id)
	}
	if err != nil {
		return model.CursorJobDO{}, errno.Wrap(errno.CodeStoreFailed, "读取 Redis 出队失败", err)
	}
	var j model.CursorJobDO
	if err := json.Unmarshal(raw, &j); err != nil {
		return model.CursorJobDO{}, errno.Wrap(errno.CodeStoreFailed, "解析出队任务失败", err)
	}
	return j, nil
}

func (s *RedisStore) List(status string, limit int) ([]model.CursorJobDO, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	status = strings.TrimSpace(status)
	ids, err := s.rdb.ZRevRange(context.Background(), indexKey, 0, int64(limit*4-1)).Result()
	if err != nil {
		return nil, errno.Wrap(errno.CodeStoreFailed, "列出 Redis 出队索引失败", err)
	}
	out := make([]model.CursorJobDO, 0, limit)
	for _, id := range ids {
		j, err := s.Get(id)
		if err != nil {
			continue
		}
		if status != "" && j.Status != status {
			continue
		}
		out = append(out, j)
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

func (s *RedisStore) Claim(id string) (model.CursorJobDO, error) {
	ctx := context.Background()
	id = strings.TrimSpace(id)
	if id == "" {
		ids, err := s.rdb.ZRange(ctx, indexKey, 0, 200).Result()
		if err != nil {
			return model.CursorJobDO{}, errno.Wrap(errno.CodeStoreFailed, "扫描 pending 失败", err)
		}
		for _, cand := range ids {
			j, err := s.claimOne(ctx, cand)
			if err == nil {
				return j, nil
			}
		}
		return model.CursorJobDO{}, errno.New(errno.CodeNotFound, "没有待处理的 Cursor 出队任务", "")
	}
	return s.claimOne(ctx, id)
}

func (s *RedisStore) claimOne(ctx context.Context, id string) (model.CursorJobDO, error) {
	j, err := s.Get(id)
	if err != nil {
		return j, err
	}
	if j.Status == model.CursorJobDone || j.Status == model.CursorJobFailed {
		return j, errno.New(errno.CodeInvalidArg, "任务已结束（"+j.Status+"）", j.ID)
	}
	// 已 running：允许带 id 重入（补坐标）；列表扫领只认 pending
	now := time.Now().Unix()
	if j.StartedAt == 0 {
		j.StartedAt = now
	}
	j.Status = model.CursorJobRunning
	j.UpdatedAt = now
	if err := s.put(ctx, j); err != nil {
		return j, err
	}
	return j, nil
}

// ClaimPendingOnly 仅领取 pending（Worker 用，避免对已 running 重复发信）。
func (s *RedisStore) ClaimPendingOnly(id string) (model.CursorJobDO, error) {
	j, err := s.Get(id)
	if err != nil {
		return j, err
	}
	if j.Status != model.CursorJobPending {
		return j, errno.New(errno.CodeInvalidArg, "非 pending（"+j.Status+"）", j.ID)
	}
	return s.claimOne(context.Background(), id)
}

func (s *RedisStore) UpdateTarget(id, windowID string, x, y *float64) error {
	j, err := s.Get(id)
	if err != nil {
		return err
	}
	j.WindowID = strings.TrimSpace(windowID)
	j.ClickX = x
	j.ClickY = y
	j.UpdatedAt = time.Now().Unix()
	return s.put(context.Background(), j)
}

func (s *RedisStore) Finish(id, status, reply, errMsg string) (model.CursorJobDO, error) {
	status = strings.TrimSpace(status)
	if status != model.CursorJobDone && status != model.CursorJobFailed {
		return model.CursorJobDO{}, errno.New(errno.CodeInvalidArg, "status 须为 done|failed", "")
	}
	j, err := s.Get(id)
	if err != nil {
		return j, err
	}
	now := time.Now().Unix()
	j.Status = status
	j.Reply = reply
	j.Error = errMsg
	j.FinishedAt = now
	j.UpdatedAt = now
	if err := s.put(context.Background(), j); err != nil {
		return j, err
	}
	return j, nil
}

func (s *RedisStore) put(ctx context.Context, j model.CursorJobDO) error {
	raw, err := json.Marshal(j)
	if err != nil {
		return errno.Wrap(errno.CodeStoreFailed, "序列化出队任务失败", err)
	}
	if err := s.rdb.Set(ctx, jobKey(j.ID), raw, 0).Err(); err != nil {
		return errno.Wrap(errno.CodeStoreFailed, "写入 Redis 出队失败", err)
	}
	return nil
}

// Ping 健康检查。
func (s *RedisStore) Ping(ctx context.Context) error {
	if s == nil || s.rdb == nil {
		return fmt.Errorf("redis nil")
	}
	return s.rdb.Ping(ctx).Err()
}
