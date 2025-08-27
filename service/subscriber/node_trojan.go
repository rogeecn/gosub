package subscriber

import (
	"net/url"

	"github.com/pkg/errors"
)

type nodeTrojan struct {
	UUID   string
	Name   string
	Host   string
	Params url.Values
}

func (n *nodeTrojan) SetName(name string) {
	n.Name = name
}

func (n *nodeTrojan) GetName() string {
	return n.Name
}

func (n *nodeTrojan) FromURL(input string) error {
	u, err := url.Parse(input)
	if err != nil {
		return errors.Wrapf(err, "parse failed %s", input)
	}

	n.Host = u.Host
	n.Name = u.Fragment
	n.UUID = u.User.Username()
	n.Params = u.Query()
	return nil
}

// URL
func (n *nodeTrojan) URL() (string, error) {
	u := url.URL{
		Scheme:   "trojan",
		Host:     n.Host,
		User:     url.User(n.UUID),
		Fragment: n.Name,
		RawQuery: n.Params.Encode(),
	}

	return u.String(), nil
}
