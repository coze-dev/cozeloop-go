// Copyright (c) 2025 Bytedance Ltd. and/or its affiliates
// SPDX-License-Identifier: MIT

package cozeloop

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestNewClient(t *testing.T) {
	Convey("new client repeatedly", t, func() {
		client1, err := NewClient(WithWorkspaceID("123"), WithAPIToken("token"))
		So(err, ShouldBeNil)
		client2, err := NewClient(WithWorkspaceID("123"), WithAPIToken("token"))
		So(err, ShouldBeNil)
		client3, err := NewClient(WithWorkspaceID("456"), WithAPIToken("token"))
		So(err, ShouldBeNil)

		So(client1, ShouldEqual, client2)
		So(client1, ShouldNotEqual, client3)
	})
}

func TestNewClientWithTraceMaxTagKvCountInOneSpan(t *testing.T) {
	Convey("new client with trace max tag kv count in one span", t, func() {
		client, err := NewClient(
			WithWorkspaceID("max-tag-kv-count"),
			WithAPIToken("token"),
			WithTraceMaxTagKvCountInOneSpan(200),
		)
		So(err, ShouldBeNil)
		loopCli, ok := client.(*loopClient)
		So(ok, ShouldBeTrue)
		So(loopCli.traceProvider.GetOpts().MaxTagKvCountInOneSpan, ShouldEqual, 200)
	})
}
