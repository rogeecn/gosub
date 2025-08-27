package subscriber

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func Test_nodeTrojan(t *testing.T) {
	Convey("test trojan", t, func() {
		input := "trojan://9f2bec33-663c-4659-94eb-a17f20e499fc@hhy0709.vo0.site:19885?allowInsecure=1&peer=mmbiz.qpic.cn&sni=mmbiz.qpic.cn&type=tcp#%F0%9F%87%BC%F0%9F%87%B8%20%E3%80%90S%E3%80%91%E5%8F%B0%E6%B9%BE02"
		n := &nodeTrojan{}

		err := n.FromURL(input)
		So(err, ShouldBeNil)

		url, err := n.URL()
		So(err, ShouldBeNil)
		So(url, ShouldEqual, input)
	})
}
