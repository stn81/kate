package datetime

import (
	"encoding/json"
	"testing"
)

// TestUnmarshalBind_TimezoneAlignedWithNew 验证 UnmarshalBind 与 New 时区基准一致。
//
// 这是历史 bug 的回归测试：date.Date 在早期版本修掉了「time.Parse 默认 UTC、
// New 用 time.Local」的错位，DateTime 当时被漏掉 —— 非 UTC 环境（如
// Asia/Shanghai = +0800）下 "2026-07-02 15:04:05" 解析出来与
// New(2026,7,2,15,4,5) 相差 8 小时，After/Before/Equal/Sub 全部错位。
func TestUnmarshalBind_TimezoneAlignedWithNew(t *testing.T) {
	var fromBind DateTime
	if err := fromBind.UnmarshalBind("2026-07-02 15:04:05"); err != nil {
		t.Fatalf("UnmarshalBind: %v", err)
	}
	fromNew := New(2026, 7, 2, 15, 4, 5)
	if !fromBind.Time.Equal(fromNew.Time) {
		t.Errorf("Time.Equal mismatch: from Bind = %v, from New = %v", fromBind.Time, fromNew.Time)
	}
	if fromBind.Time.Location().String() != fromNew.Time.Location().String() {
		t.Errorf("Location mismatch: from Bind = %v, from New = %v",
			fromBind.Time.Location(), fromNew.Time.Location())
	}
}

// TestUnmarshalJSON_TimezoneAlignedWithNew 验证 UnmarshalJSON 与 New 时区基准一致
// （与 UnmarshalBind 同一处历史错位）。
func TestUnmarshalJSON_TimezoneAlignedWithNew(t *testing.T) {
	var fromJSON DateTime
	if err := fromJSON.UnmarshalJSON([]byte(`"2026-07-02 15:04:05"`)); err != nil {
		t.Fatalf("UnmarshalJSON: %v", err)
	}
	fromNew := New(2026, 7, 2, 15, 4, 5)
	if !fromJSON.Equal(fromNew) {
		t.Errorf("Equal mismatch: from JSON = %v, from New = %v", fromJSON.Time, fromNew.Time)
	}
}

// TestTextMarshalerShadowsEmbedded 钉住显式 MarshalText/UnmarshalText 遮蔽内嵌
// time.Time 提升版的行为（理由与回归背景同 date.Date 的同名测试）。
func TestTextMarshalerShadowsEmbedded(t *testing.T) {
	var dt DateTime
	if err := dt.UnmarshalText([]byte("2026-07-02 15:04:05")); err != nil {
		t.Fatalf(`UnmarshalText("2026-07-02 15:04:05"): %v — 落到了 time.Time 提升版？`, err)
	}
	if want := New(2026, 7, 2, 15, 4, 5); !dt.Equal(want) {
		t.Fatalf("UnmarshalText = %v, want %v", dt, want)
	}

	out, err := dt.MarshalText()
	if err != nil {
		t.Fatalf("MarshalText: %v", err)
	}
	if string(out) != "2026-07-02 15:04:05" {
		t.Fatalf(`MarshalText = %q, want "2026-07-02 15:04:05"（RFC 3339 说明落到了提升版）`, out)
	}

	var back DateTime
	if err := back.UnmarshalText(out); err != nil {
		t.Fatalf("round-trip UnmarshalText: %v", err)
	}
	if !back.Equal(dt) {
		t.Fatalf("text round trip not equal: %v vs %v", back, dt)
	}

	// JSON 行为不受 MarshalText 影响（自有 MarshalJSON 优先）
	raw, err := json.Marshal(dt)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	if string(raw) != `"2026-07-02 15:04:05"` {
		t.Fatalf("json.Marshal = %s, want quoted DateTime string", raw)
	}
}

// TestRoundTrip 测试 MarshalJSON → UnmarshalJSON 应得到同一 DateTime。
func TestRoundTrip(t *testing.T) {
	orig := New(2026, 7, 2, 15, 4, 5)
	raw, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	var back DateTime
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if !orig.Equal(back) {
		t.Errorf("round trip not equal: orig=%v back=%v", orig.Time, back.Time)
	}
}
