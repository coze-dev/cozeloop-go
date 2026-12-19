// Copyright (c) 2025 Bytedance Ltd. and/or its affiliates
// SPDX-License-Identifier: MIT

package util

import (
	"testing"
	"unicode/utf8"
)

func TestTruncateStringByByteKeepsValidUTF8(t *testing.T) {
	cases := []struct {
		input     string
		limit     int
		want      string
		truncated bool
	}{
		{"hello world", 5, "hello", true},
		{"你好世界", 7, "你好", true},
		{"你好世界", 6, "你好", true},
		{"你好", 6, "你好", false},
		{"你好", 2, "", true},
		{"hello", 0, "", true},
	}
	for _, c := range cases {
		got, truncated := TruncateStringByByte(c.input, c.limit)
		if got != c.want || truncated != c.truncated {
			t.Errorf("TruncateStringByByte(%q, %d) = (%q, %v), want (%q, %v)",
				c.input, c.limit, got, truncated, c.want, c.truncated)
		}
		if !utf8.ValidString(got) {
			t.Errorf("TruncateStringByByte(%q, %d) returned invalid UTF-8 %q", c.input, c.limit, got)
		}
	}
}
