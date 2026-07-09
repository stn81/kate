package config

import "testing"

// CLI 模板的配置段全部属于可选组件（mysql / redis），任一被裁剪后本测试仍成立：
// 故只断言 Load 能解析模板自带的 dev.ini，不断言任何具体段。
func TestLoadDevIni(t *testing.T) {
	if err := Load("../scripts/conf/dev.ini"); err != nil {
		t.Fatalf("load dev.ini: %v", err)
	}
}
