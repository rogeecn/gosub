package subscriber

import (
	"strings"

	"github.com/imroc/req/v3"
	"github.com/rogeecn/gosub/service/utils"
	log "github.com/sirupsen/logrus"
)

type Subscriber struct {
	Name      string
	URL       string
	UserAgent string

	// private data
	rawBody []byte
	nodes   []Node
}

func (s *Subscriber) RawBody() []byte { return s.rawBody }
func (s *Subscriber) Nodes() []Node   { return s.nodes }

// Fetch
func (s *Subscriber) Fetch() error {
	if s.UserAgent == "" {
		s.UserAgent = UA
	}

	client := req.
		C().
		EnableInsecureSkipVerify().
		SetUserAgent(s.UserAgent)

	resp, err := client.R().Get(s.URL)
	if err != nil {
		return err
	}

	if resp.IsErrorState() {
		return resp.Err
	}

	// TODO: 分析  header 获取过期时间和流量使用超出问题

	s.rawBody = resp.Bytes()
	return nil
}

func (s *Subscriber) Parse() error {
	// try base64 decode
	nodes, err := s.v2rayDecode()
	if err != nil {
		return err
	}
	s.nodes = nodes

	return nil
}

func (s *Subscriber) v2rayDecode() ([]Node, error) {
	body, err := utils.Base64Decode(string(s.rawBody))
	if err != nil {
		return nil, err
	}

	nodes := make([]Node, 0)
	// body split into lines
	lines := strings.Split(string(body), "\n")
	for _, line := range lines {
		node, err := ParseNodeFromURL(line)
		if err != nil {
			log.WithError(err).Warnf("parse node failed: %s", line)
			continue
		}
		nodes = append(nodes, node)
	}

	return nodes, nil
}
