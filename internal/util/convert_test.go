// Copyright (c) 2025 Bytedance Ltd. and/or its affiliates
// SPDX-License-Identifier: MIT

package util

import "testing"

func TestTruncateStringByCharCountsRunes(t *testing.T) {
	cases := []struct {
		input string
		n     int
		want  string
	}{
		{"hello world", 5, "hello"},
		{"你好世界啊", 3, "你好世"},
		{"a你b好c", 4, "a你b好"},
		{"你好", 5, "你好"},
		{"你好", 0, ""},
	}
	for _, c := range cases {
		if got := TruncateStringByChar(c.input, c.n); got != c.want {
			t.Errorf("TruncateStringByChar(%q, %d) = %q, want %q", c.input, c.n, got, c.want)
		}
	}
}
