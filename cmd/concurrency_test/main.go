package main

import (
	"fmt"
	"os"

	"file-renamer/internal/model"
	"file-renamer/internal/store"
)

// 并发缺陷复现程序：直接调用 MemoryStore 的 AddLog（写，带锁）和 GetLog（读，缺陷：无锁），
// 通过大量 goroutine 并发触发 "concurrent map iteration and map write" panic。
func main() {
	memStore := store.NewMemoryStore(10000, 10000)

	// 预创建任务（ID 预先指定，避免走 generateID 的分支）
	task := &model.RenameTask{
		ID:        "test-task",
		SourceDir: "/tmp/test",
		Pattern:   "(.*)",
		Status:    model.StatusCompleted,
	}
	memStore.CreateTask(task)

	// 预置日志（ID 预先指定）
	for i := 0; i < 100; i++ {
		memStore.AddLog(&model.OperationLog{
			ID:        fmt.Sprintf("log-init-%d", i),
			TaskID:    task.ID,
			Operation: model.OpRename,
			FilePath:  fmt.Sprintf("/tmp/test/file%d.txt", i),
			OldName:   fmt.Sprintf("file%d.txt", i),
			NewName:   fmt.Sprintf("file%d_new.txt", i),
			Success:   true,
		})
	}

	logs, _ := memStore.ListLogs(model.LogQuery{Page: 1, PageSize: 100})
	if len(logs) == 0 {
		fmt.Println("ERROR: no logs")
		os.Exit(1)
	}
	logID := logs[0].ID

	done := make(chan bool, 200)

	// 100 个写 goroutine：AddLog（内部有锁）
	for g := 0; g < 100; g++ {
		go func(gid int) {
			for j := 0; j < 200; j++ {
				memStore.AddLog(&model.OperationLog{
					ID:        fmt.Sprintf("log-w-%d-%d", gid, j),
					TaskID:    task.ID,
					Operation: model.OpRename,
					FilePath:  fmt.Sprintf("/tmp/test/w_%d_%d.txt", gid, j),
					OldName:   "file.txt",
					NewName:   "file_new.txt",
					Success:   true,
				})
			}
			done <- true
		}(g)
	}

	// 100 个读 goroutine：GetLog（缺陷：未加读锁）
	for g := 0; g < 100; g++ {
		go func(gid int) {
			for j := 0; j < 200; j++ {
				memStore.GetLog(logID)
			}
			done <- true
		}(g)
	}

	// 等待所有 goroutine 结束（若触发 panic 则整个进程崩溃退出）
	for i := 0; i < 200; i++ {
		<-done
	}

	// 未崩溃则说明本轮未触发缺陷
	fmt.Println("COMPLETED: no crash detected")
}
