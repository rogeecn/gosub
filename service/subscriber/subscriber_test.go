package subscriber

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func Test_Download(t *testing.T) {
	Convey("download", t, func() {
		sub := &Subscriber{
			Name:      "Test",
			URL:       "https://r64mx8i.waimaody.cc/sub/7dd9519e6e3fbea2/links",
			UserAgent: "v2ray",
		}

		err := sub.Fetch()
		So(err, ShouldBeNil)

		err = sub.Parse()
		So(err, ShouldBeNil)

		t.Logf("node count: %d", len(sub.Nodes()))
	})
}
