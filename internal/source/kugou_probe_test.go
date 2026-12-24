package source

import "testing"

func TestKugouLive(t *testing.T) {
	if !live() {
		t.Skip("set MTAG_LIVE=1 for network tests")
	}
	if testing.Short() {
		t.Skip()
	}
	r, err := NewKugou().Search("晴天 周杰伦", 3)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	for _, s := range r {
		t.Logf("%+v", s)
	}
	if len(r) == 0 {
		t.Skip("酷狗返回空（可能被限流）")
	}
}
