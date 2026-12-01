package cursorcloud

import (
	"context"
	"log"
	"strings"
	"sync"
	"time"

	"WWorkbench/internal/model"

	goredis "github.com/redis/go-redis/v9"
)

// JobHandler 本机拿到云端任务后的处理（舞台确认 / 发信）。返回后 Worker 会 XACK。
type JobHandler func(ctx context.Context, job model.CursorJobDO)

// Worker 订阅 Redis Streams，自动 Claim 并回调。
type Worker struct {
	store    *RedisStore
	consumer string
	handler  JobHandler

	mu     sync.Mutex
	cancel context.CancelFunc
	wg     sync.WaitGroup
	err    string
}

// NewWorker consumer 建议用稳定设备 id。
func NewWorker(store *RedisStore, consumer string, handler JobHandler) *Worker {
	consumer = strings.TrimSpace(consumer)
	if consumer == "" {
		consumer = "mac"
	}
	return &Worker{store: store, consumer: consumer, handler: handler}
}

// Start 后台循环；重复 Start 先 Stop。
func (w *Worker) Start(parent context.Context) {
	if w == nil || w.store == nil || w.handler == nil {
		return
	}
	w.Stop()
	ctx, cancel := context.WithCancel(parent)
	w.mu.Lock()
	w.cancel = cancel
	w.err = ""
	w.mu.Unlock()
	w.wg.Add(1)
	go func() {
		defer w.wg.Done()
		w.loop(ctx)
	}()
}

// Stop 停止并等待退出。
func (w *Worker) Stop() {
	w.mu.Lock()
	cancel := w.cancel
	w.cancel = nil
	w.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	w.wg.Wait()
}

// Err 最近一次循环错误（给人看）。
func (w *Worker) Err() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.err
}

// Running 是否在跑。
func (w *Worker) Running() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.cancel != nil
}

func (w *Worker) setErr(msg string) {
	w.mu.Lock()
	w.err = msg
	w.mu.Unlock()
}

func (w *Worker) loop(ctx context.Context) {
	rdb := w.store.Client()
	stream := w.store.Stream()
	group := w.store.Group()
	// 先消化本 consumer 的 PEL，再听新消息
	w.readGroup(ctx, rdb, stream, group, "0", 0)
	for {
		if ctx.Err() != nil {
			return
		}
		w.readGroup(ctx, rdb, stream, group, ">", 5*time.Second)
	}
}

func (w *Worker) readGroup(ctx context.Context, rdb *goredis.Client, stream, group, id string, block time.Duration) {
	res, err := rdb.XReadGroup(ctx, &goredis.XReadGroupArgs{
		Group:    group,
		Consumer: w.consumer,
		Streams:  []string{stream, id},
		Count:    4,
		Block:    block,
	}).Result()
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		if err == goredis.Nil {
			return
		}
		w.setErr(err.Error())
		log.Printf("cursorcloud worker: XReadGroup: %v", err)
		if block > 0 {
			select {
			case <-ctx.Done():
			case <-time.After(2 * time.Second):
			}
		}
		return
	}
	w.setErr("")
	for _, st := range res {
		for _, msg := range st.Messages {
			jobID, _ := msg.Values["id"].(string)
			jobID = strings.TrimSpace(jobID)
			if jobID == "" {
				_ = rdb.XAck(ctx, stream, group, msg.ID)
				continue
			}
			job, err := w.store.ClaimPendingOnly(jobID)
			if err != nil {
				// 已消费或非 pending：ACK 掉，避免卡 PEL
				log.Printf("cursorcloud worker: skip %s: %v", jobID, err)
				_ = rdb.XAck(ctx, stream, group, msg.ID)
				continue
			}
			func() {
				defer func() {
					if r := recover(); r != nil {
						log.Printf("cursorcloud worker: handler panic: %v", r)
					}
				}()
				w.handler(ctx, job)
			}()
			if err := rdb.XAck(ctx, stream, group, msg.ID).Err(); err != nil {
				log.Printf("cursorcloud worker: XAck %s: %v", msg.ID, err)
			}
		}
	}
}
