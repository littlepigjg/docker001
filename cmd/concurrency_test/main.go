// Package main - 并发缺陷复现测试
// 直接测试 MemoryStore 的并发安全性，不经过 HTTP 层
// 缺陷: UpdateTask 方法缺少 sync.Mutex 保护，导致并发 map 读写冲突
package main

import (
	"fmt"
	"os"
	"sync"
	"time"

	"file-renamer/internal/model"
	"file-renamer/internal/store"
)

func main() {
	round := "unknown"
	if len(os.Args) > 1 {
		round = os.Args[1]
	}

	fmt.Printf("=== Concurrency Test Round %s ===\n", round)
	fmt.Printf("Testing concurrent map access in UpdateTask (defect: missing mutex)\n\n")

	memStore := store.NewMemoryStore(200, 1000)

	for i := 0; i < 50; i++ {
		task := &model.RenameTask{
			ID:        fmt.Sprintf("task-%d", i),
			SourceDir: "/test",
			Pattern:   ".*",
			Replacement: "test-*",
			Status:    model.StatusPending,
		}
		memStore.CreateTask(task)
	}

	var wg sync.WaitGroup
	done := make(chan struct{})

	go func() {
		time.Sleep(5 * time.Second)
		close(done)
	}()

	// 80 UpdateTask goroutines - 直接触发缺陷
	for i := 0; i < 80; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			for {
				select {
				case <-done:
					return
				default:
					taskID := fmt.Sprintf("task-%d", idx%50)
					task := &model.RenameTask{
						ID:        taskID,
						SourceDir: "/test",
						Pattern:   ".*",
						Replacement: fmt.Sprintf("updated-%d", idx),
						Status:    model.StatusProcessing,
					}
					memStore.UpdateTask(task)
				}
			}
		}(i)
	}

	// 50 GetTask goroutines - 并发读
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			for {
				select {
				case <-done:
					return
				default:
					taskID := fmt.Sprintf("task-%d", idx%50)
					memStore.GetTask(taskID)
				}
			}
		}(i)
	}

	// 30 CreateTask/DeleteTask goroutines - 增删操作
	for i := 0; i < 30; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			for {
				select {
				case <-done:
					return
				default:
					if idx%2 == 0 {
						task := &model.RenameTask{
							ID:        fmt.Sprintf("new-task-%d-%d", idx, time.Now().UnixNano()),
							SourceDir: "/test",
							Pattern:   ".*",
							Replacement: "new-*",
							Status:    model.StatusPending,
						}
						memStore.CreateTask(task)
					} else {
						memStore.DeleteTask(fmt.Sprintf("task-%d", idx%50))
					}
				}
			}
		}(i)
	}

	wg.Wait()

	fmt.Printf("Round %s: GREEN (no panic, process survived)\n", round)
}