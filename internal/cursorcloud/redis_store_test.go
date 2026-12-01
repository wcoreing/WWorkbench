package cursorcloud

import (
	"context"
	"testing"
	"time"

	"WWorkbench/internal/model"

	"github.com/alicebob/miniredis/v2"
	goredis "github.com/redis/go-redis/v9"
)

func TestRedisStoreEnqueueClaimFinish(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	defer mr.Close()

	ctx := context.Background()
	rdb := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	defer rdb.Close()
	stream := DefaultStream
	group := DefaultGroup
	if err := rdb.XGroupCreateMkStream(ctx, stream, group, "0").Err(); err != nil {
		t.Fatal(err)
	}
	s := &RedisStore{rdb: rdb, stream: stream, group: group}

	j, err := s.Enqueue(model.CursorJobDO{
		Text: "hello", ProjectID: "p1", LocalPath: "/tmp/p", Source: "web",
	})
	if err != nil {
		t.Fatal(err)
	}
	if j.ID == "" || j.Status != model.CursorJobPending {
		t.Fatalf("enqueue: %+v", j)
	}
	// stream 有消息
	n, err := rdb.XLen(ctx, stream).Result()
	if err != nil || n < 1 {
		t.Fatalf("stream len=%d err=%v", n, err)
	}

	claimed, err := s.Claim(j.ID)
	if err != nil {
		t.Fatal(err)
	}
	if claimed.Status != model.CursorJobRunning {
		t.Fatalf("claim status=%s", claimed.Status)
	}
	x, y := 10.0, 20.0
	if err := s.UpdateTarget(j.ID, "w1", &x, &y); err != nil {
		t.Fatal(err)
	}
	done, err := s.Finish(j.ID, model.CursorJobDone, "pong", "")
	if err != nil {
		t.Fatal(err)
	}
	if done.Status != model.CursorJobDone || done.Reply != "pong" || done.FinishedAt == 0 {
		t.Fatalf("finish: %+v", done)
	}
	list, err := s.List(model.CursorJobDone, 10)
	if err != nil || len(list) != 1 {
		t.Fatalf("list: n=%d err=%v", len(list), err)
	}
}

func TestWorkerReadsStream(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	defer mr.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	s, err := OpenRedis(ctx, Config{RedisURL: "redis://" + mr.Addr(), Consumer: "t1"})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	got := make(chan string, 1)
	w := NewWorker(s, "t1", func(_ context.Context, job model.CursorJobDO) {
		got <- job.Text
	})
	w.Start(ctx)
	defer w.Stop()

	if _, err := s.Enqueue(model.CursorJobDO{Text: "ping-cloud"}); err != nil {
		t.Fatal(err)
	}
	select {
	case text := <-got:
		if text != "ping-cloud" {
			t.Fatalf("got %q", text)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timeout waiting worker")
	}
}
