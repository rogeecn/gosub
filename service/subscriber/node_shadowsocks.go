package subscriber

import (
	"net/url"
	"strings"

	"github.com/pkg/errors"
	"github.com/rogeecn/gosub/service/utils"
)

type nodeShadowsocks struct {
	UUID    string
	Encoder string
	Name    string
	Host    string
}

func (n *nodeShadowsocks) GetName() string {
	return n.Name
}

func (n *nodeShadowsocks) SetName(name string) {
	n.Name = name
}

func (n *nodeShadowsocks) FromURL(input string) error {
	u, err := url.Parse(input)
	if err != nil {
		return errors.Wrapf(err, "parse failed %s", input)
	}

	n.Host = u.Host
	n.Name = u.Fragment

	info := u.User.Username()
	b64, err := utils.Base64Decode(info)
	if err != nil {
		return err
	}

	infos := strings.Split(string(b64), ":")

	if len(infos) < 2 {
		return errors.New("invalid base64 info")
	}

	n.Encoder = infos[0]
	n.UUID = infos[1]

	return nil
}

// URL
func (n *nodeShadowsocks) URL() (string, error) {
	u := url.URL{
		Scheme:   "ss",
		Host:     n.Host,
		User:     url.User(utils.Base64Encode([]byte(n.Encoder + ":" + n.UUID))),
		Fragment: n.Name,
	}

	return u.String(), nil
}
