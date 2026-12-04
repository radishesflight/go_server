// Package codeDeploy time_range.go - 操作日志列表筛选与一键清除共用的时间区间解析
//
// 为什么单独抽一份:
// 日志列表的日期筛选和"一键清除部署数据"的时间范围必须是同一口径 ——
// 用户在页面上按日期筛出来的那批数据,清除时删掉的必须是同一批。
// 两处各写一份解析代码,一旦一边按 UTC、一边按本地时区,
// 就会出现"页面看得见、清除没删掉"或"页面看不见、清除删掉了"的错位。
//
// 口径:
//   - 只给到天(yyyy-MM-dd):按本地时区解析(容器 TZ=Asia/Shanghai),
//     结束日期补到次日 0 点,含当天
//   - 给到时刻(RFC3339):按绝对时刻解析,不做补天
package codeDeploy

import (
	"strings"
	"time"
)

// parseRangeStart 解析区间起点
// ok=false 表示这个端不参与筛选(空串或格式不对)
func parseRangeStart(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, true
	}
	t, err := time.ParseInLocation("2006-01-02", s, time.Local)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

// parseRangeEnd 解析区间终点(开区间上界)
// 只给到天时补到次日 0 点,含当天;给到时刻则按原时刻
func parseRangeEnd(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, true
	}
	t, err := time.ParseInLocation("2006-01-02", s, time.Local)
	if err != nil {
		return time.Time{}, false
	}
	return t.AddDate(0, 0, 1), true
}
