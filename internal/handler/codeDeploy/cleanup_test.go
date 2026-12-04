package codeDeploy

import (
	"testing"
	"time"
)

// TestParseRangeStart_UsesLocalTime 只给到天的日期必须按本地时区解析
//
// 这条是"精准清理"的前提:列表筛选和清除都用它,
// 一旦有一边按 UTC 解析,两边范围就会差 8 小时(页面看得见的没删、看不见的删了)。
func TestParseRangeStart_UsesLocalTime(t *testing.T) {
	got, ok := parseRangeStart("2026-11-01")
	if !ok {
		t.Fatalf("expected parse ok")
	}
	want := time.Date(2026, 11, 1, 0, 0, 0, 0, time.Local)
	if !got.Equal(want) {
		t.Fatalf("start=%s want=%s (按 UTC 解析会差一个时区)", got, want)
	}
	if got.Hour() != 0 || got.Minute() != 0 || got.Second() != 0 {
		t.Fatalf("expected 当天 0 点, got %s", got)
	}
}

// TestParseRangeEnd_IncludesEndDay 结束日期补到次日 0 点,含当天
func TestParseRangeEnd_IncludesEndDay(t *testing.T) {
	got, ok := parseRangeEnd("2026-11-24")
	if !ok {
		t.Fatalf("expected parse ok")
	}
	want := time.Date(2026, 11, 25, 0, 0, 0, 0, time.Local)
	if !got.Equal(want) {
		t.Fatalf("end=%s want=%s", got, want)
	}
}

// TestParseRangeEnd_RFC3339NoAddDay 给到时刻的结束时间不补天
func TestParseRangeEnd_RFC3339NoAddDay(t *testing.T) {
	got, ok := parseRangeEnd("2026-11-24T12:00:00+08:00")
	if !ok {
		t.Fatalf("expected parse ok")
	}
	want := time.Date(2026, 11, 24, 12, 0, 0, 0, time.FixedZone("CST", 8*3600))
	if !got.Equal(want) {
		t.Fatalf("end=%s want=%s", got, want)
	}
}

// TestParseCleanupRange_DayFormat 清除区间与列表筛选口径一致
func TestParseCleanupRange_DayFormat(t *testing.T) {
	start, end, err := parseCleanupRange("2026-11-01", "2026-11-24")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	listStart, ok := parseRangeStart("2026-11-01")
	if !ok || !start.Equal(listStart) {
		t.Fatalf("清除起点 %s 与列表筛选起点 %s 不一致", start, listStart)
	}
	listEnd, ok := parseRangeEnd("2026-11-24")
	if !ok || !end.Equal(listEnd) {
		t.Fatalf("清除终点 %s 与列表筛选终点 %s 不一致", end, listEnd)
	}
	if end.Sub(start) != 24*24*time.Hour {
		t.Fatalf("expected 24 天区间, got %s", end.Sub(start))
	}
}

// TestParseCleanupRange_SameDay 同一天起止合法(清当天)
func TestParseCleanupRange_SameDay(t *testing.T) {
	start, end, err := parseCleanupRange("2026-11-24", "2026-11-24")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if end.Sub(start) != 24*time.Hour {
		t.Fatalf("expected 1 天区间, got %s", end.Sub(start))
	}
}

// TestParseCleanupRange_Invalid 非法参数要报错
func TestParseCleanupRange_Invalid(t *testing.T) {
	cases := []struct {
		name  string
		start string
		end   string
	}{
		{"空开始", "", "2026-11-24"},
		{"空结束", "2026-11-01", ""},
		{"开始晚于结束", "2026-11-24", "2026-11-01"},
		{"同一天同刻(RFC3339 相同)", "2026-11-01T10:00:00+08:00", "2026-11-01T10:00:00+08:00"},
		{"开始格式错", "2026/11/01", "2026-11-24"},
		{"结束格式错", "2026-11-01", "2026/11/24"},
	}
	for _, c := range cases {
		if _, _, err := parseCleanupRange(c.start, c.end); err == nil {
			t.Fatalf("%s: expected error", c.name)
		}
	}
}
