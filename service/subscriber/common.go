package subscriber

const UA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/58.0.3029.110 Safari/537.3"

type Format string

const (
	// clash/v2ray
	FormatClash Format = "clash"
	FormatV2Ray Format = "v2ray"
)
