package app

import "runtime/debug"

// TuneRuntime 约束 Go 堆的峰值，避免 WASM 标签库瞬时线性内存撑高进程 RSS。
// 每个文件读取都会新建 WASM 实例并扩张线性内存，默认 GC 节奏会把这些可回收的
// 临时内存留在驻留集里；收紧 GC 目标并设软上限让回收更及时。
func TuneRuntime() {
	debug.SetMemoryLimit(48 << 20)
	debug.SetGCPercent(50)
}
