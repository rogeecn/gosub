package subscriber

import (
	"net/url"
	"strings"

	"github.com/pkg/errors"
)

type Node interface {
	FromURL(string) error
	URL() (string, error)
	GetName() string
	SetName(string)
}

type Schema string

const (
	SchemaVmess       Schema = "vmess"
	SchemaVless       Schema = "vless"
	SchemaTrojan      Schema = "trojan"
	SchemaShadowsocks Schema = "ss"
)

var schemaNodeMaps = map[Schema]func() Node{
	SchemaVmess:       func() Node { return &nodeVmess{} },
	SchemaTrojan:      func() Node { return &nodeTrojan{} },
	SchemaShadowsocks: func() Node { return &nodeShadowsocks{} },
}

func ParseNodeFromURL(input string) (Node, error) {
	input = strings.TrimSpace(input)
	input = strings.ReplaceAll(input, " ", "")

	u, err := url.Parse(input)
	if err != nil {
		return nil, errors.Wrapf(err, "parse failed %s", input)
	}
	// log.Infof(
	// 	"Schema: %s, UserInfo: %s, Host: %s, Path: %s, Query: %s, Fragment: %s",
	// 	u.Scheme, u.User, u.Host, u.Path, u.RawQuery, u.Fragment,
	// )

	f, ok := schemaNodeMaps[Schema(u.Scheme)]
	if !ok {
		return nil, errors.New("unknown scheme " + u.Scheme)
	}
	node := f()
	err = node.FromURL(input)
	if err != nil {
		return nil, errors.Wrapf(err, "parse node failed: %s", input)
	}
	return node, nil
}
