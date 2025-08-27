package subscriber

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func Test_shadowsocks(t *testing.T) {
	Convey("test shadowsocks", t, func() {
		input := "ss://YWVzLTEyOC1nY206OWYyYmVjMzMtNjYzYy00NjU5LTk0ZWItYTE3ZjIwZTQ5OWZj@hhy0709.vo0.site:19889#%F0%9F%87%BC%F0%9F%87%B8%20%E3%80%90S%E3%80%91%E5%8F%B0%E6%B9%BE03"
		n := &nodeShadowsocks{}

		err := n.FromURL(input)
		So(err, ShouldBeNil)

		url, err := n.URL()
		So(err, ShouldBeNil)
		So(url, ShouldEqual, input)
	})
}
