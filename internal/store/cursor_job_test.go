package store

import (
	"testing"

	"WWorkbench/internal/model"
)

func TestCursorJobEnqueueClaimFinish(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	j, err := s.EnqueueCursorJob(model.CursorJobDO{
		LocalPath: "/tmp/proj", Text: "你好", Source: "local",
	})
	if err != nil {
		t.Fatal(err)
	}
	if j.Status != model.CursorJobPending || j.ID == "" {
		t.Fatalf("%+v", j)
	}
	claimed, err := s.ClaimNextCursorJob("")
	if err != nil {
		t.Fatal(err)
	}
	if claimed.ID != j.ID || claimed.Status != model.CursorJobRunning {
		t.Fatalf("%+v", claimed)
	}
	x, y := 10.0, 20.0
	if err := s.UpdateCursorJobTarget(j.ID, "win1", &x, &y); err != nil {
		t.Fatal(err)
	}
	done, err := s.FinishCursorJob(j.ID, model.CursorJobDone, "pong", "")
	if err != nil {
		t.Fatal(err)
	}
	if done.Status != model.CursorJobDone || done.Reply != "pong" || done.FinishedAt == 0 {
		t.Fatalf("%+v", done)
	}
	list, err := s.ListCursorJobs(model.CursorJobDone, 10)
	if err != nil || len(list) != 1 {
		t.Fatalf("list=%v err=%v", list, err)
	}
}
