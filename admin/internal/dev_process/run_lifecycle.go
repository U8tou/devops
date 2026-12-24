package dev_process

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// runCancelMap：同一用户 + 流程 id 仅保留一次执行；新开流会先取消旧 run。
var runCancelMap sync.Map // key: runCancelKey -> context.CancelFunc

// pendingRunCancel：RunCancel 早于 run 注册到达时标记，beginRunExecution 会立即取消。
var pendingRunCancel sync.Map // key: runCancelKey -> struct{}

func runCancelKey(loginId int64, processID string) string {
	return fmt.Sprintf("%d:%s", loginId, processID)
}

func isRunCancelPending(key string) bool {
	_, ok := pendingRunCancel.Load(key)
	return ok
}

func clearRunCancelPending(key string) {
	pendingRunCancel.Delete(key)
}

// markRunCancelPending 标记「待取消」；若 run 尚未注册也能在开始后立刻终止。
func markRunCancelPending(loginId int64, processID string) {
	pendingRunCancel.Store(runCancelKey(loginId, processID), struct{}{})
}

// beginRunExecution 注册本次执行并取消同 key 的上一次执行。
// maxDuration <= 0 时仅继承 parent 的生命周期（用于路由 timeout 已覆盖的场景）。
func beginRunExecution(parent context.Context, loginId int64, processID string, maxDuration time.Duration) (runCtx context.Context, cancel context.CancelFunc, end func()) {
	if parent == nil {
		parent = context.Background()
	}
	key := runCancelKey(loginId, processID)

	var runCancel context.CancelFunc
	if maxDuration > 0 {
		runCtx, runCancel = context.WithTimeout(parent, maxDuration)
	} else {
		runCtx, runCancel = context.WithCancel(parent)
	}

	if old, ok := runCancelMap.LoadAndDelete(key); ok {
		if fn, ok := old.(context.CancelFunc); ok {
			fn()
		}
	}
	runCancelMap.Store(key, runCancel)

	if isRunCancelPending(key) {
		clearRunCancelPending(key)
		runCancel()
	}

	return runCtx, runCancel, func() {
		clearRunCancelPending(key)
		runCancelMap.Delete(key)
		runCancel()
	}
}

// cancelRunExecution 取消当前用户对该流程的执行（RunStream / Run 共用）。
func cancelRunExecution(loginId int64, processID string) {
	key := runCancelKey(loginId, processID)
	v, ok := runCancelMap.LoadAndDelete(key)
	if !ok {
		// 无进行中的执行：忽略迟到的 RunCancel，避免 pending 误伤下一次启动。
		return
	}
	markRunCancelPending(loginId, processID)
	if fn, ok := v.(context.CancelFunc); ok {
		fn()
	}
}
