package source

import "os"

// live 表示要不要跑真实联网测试，默认跳过避免离线环境红。
func live() bool { return os.Getenv("MTAG_LIVE") == "1" }
