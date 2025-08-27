package subscriber

import (
	"encoding/json"
	"net/url"

	"github.com/pkg/errors"
	"github.com/rogeecn/gosub/service/utils"
)

type nodeVmess struct {
	V    string `json:"v,omitempty"`
	Ps   string `json:"ps,omitempty"`
	Add  string `json:"add,omitempty"`
	Port string `json:"port,omitempty"`
	ID   string `json:"id,omitempty"`
	Aid  string `json:"aid,omitempty"`
	Scy  string `json:"scy,omitempty"`
	Net  string `json:"net,omitempty"`
	Type string `json:"type,omitempty"`
	Host string `json:"host,omitempty"`
	Path string `json:"path,omitempty"`
	TLS  string `json:"tls,omitempty"`
	Sni  string `json:"sni,omitempty"`
	Alpn string `json:"alpn,omitempty"`
	Fp   string `json:"fp,omitempty"`
}

func (n *nodeVmess) GetName() string {
	return n.Ps
}

func (n *nodeVmess) SetName(name string) {
	n.Ps = name
}

func (n *nodeVmess) FromURL(input string) error {
	u, err := url.Parse(input)
	if err != nil {
		return errors.Wrapf(err, "parse failed %s", input)
	}

	d, err := utils.Base64Decode(u.Host)
	if err != nil {
		return errors.Wrapf(err, "parse vmess failed: %s", input)
	}

	return json.Unmarshal(d, n)
}

// URL
func (n *nodeVmess) URL() (string, error) {
	j, err := json.Marshal(n)
	if err != nil {
		return "", err
	}

	return "vmess://" + utils.Base64Encode(j), nil
}
