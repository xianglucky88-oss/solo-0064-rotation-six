package workbench

// Go 1.19 兼容垫片：Go 1.21 起 min/max 为内建函数，旧工具链下在此定义。
// 工具链升级到 1.21+ 后删除本文件即可。
type ordered interface {
	~int | ~int64 | ~float64
}

func min[T ordered](a, b T) T {
	if a < b {
		return a
	}
	return b
}

func max[T ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}
