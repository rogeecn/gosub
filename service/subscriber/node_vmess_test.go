package subscriber

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func Test_nodeVmess(t *testing.T) {
	Convey("test vmess", t, func() {
		input := "vmess://eyJ2IjoiMiIsInBzIjoiQzAyIHwgXHU3ZjhlXHU1NmZkIHwgMTAwME1cdTVlMjZcdTViYmQgfCBDTjIgR0lBIFx1NGUwOVx1N2Y1MVx1NzZmNFx1OGZkZVx1N2ViZlx1OGRlZiIsImFkZCI6ImNnMWMwMi53YWltYW9nb2dvZ28uY2MiLCJwb3J0IjoiNDQzIiwiaWQiOiJiNDRmYzJkYi0wYTJiLTQ3ODgtYjJjMS1iZDE4ZjdlYzhjNjgiLCJhaWQiOiIwIiwibmV0Ijoid3MiLCJ0eXBlIjoibm9uZSIsImhvc3QiOiJjZzFjMDIud2FpbWFvZ29nb2dvLmNjIiwicGF0aCI6IlwvYXBpXC92MVwvZ3JhcGhxbCIsInNuaSI6ImNnMWMwMi53YWltYW9nb2dvZ28uY2MiLCJ0bHMiOiJ0bHMiLCJmcCI6ImNocm9tZSJ9"

		n := &nodeVmess{}
		err := n.FromURL(input)
		So(err, ShouldBeNil)

		url, err := n.URL()
		So(err, ShouldBeNil)
		So(url, ShouldEqual, input)
	})
}
