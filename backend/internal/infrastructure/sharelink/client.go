package sharelink

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"ogs/internal/guide"
)

const timeout = 5 * time.Second

type site struct {
	host string
	path *regexp.Regexp
}

var (
	tiktok    = site{host: "www.tiktok.com", path: regexp.MustCompile(`^/t/\w+/?$`)}
	facebook  = site{host: "www.facebook.com", path: regexp.MustCompile(`^/share/(?:[rv]/)?[\w-]+/?$`)}
	instagram = site{host: "www.instagram.com", path: regexp.MustCompile(`^/share/(?:(?:reel|p)/)?[\w-]+/?$`)}
	code      = regexp.MustCompile(`^/[\w-]+/?$`)

	sites = map[string]site{
		"vm.tiktok.com": {host: "vm.tiktok.com", path: code},
		"vt.tiktok.com": {host: "vt.tiktok.com", path: code},
		"fb.watch":      {host: "fb.watch", path: code},
		"tiktok.com":    tiktok,
		"facebook.com":  facebook,
		"instagram.com": instagram,
	}
)

var _ guide.ShareLinks = (*Client)(nil)

type Client struct {
	http *http.Client
}

func New() *Client {
	return &Client{http: &http.Client{
		Timeout:       timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (c *Client) Follow(ctx context.Context, link string) (string, error) {
	address, ok := addressOf(link)
	if !ok {
		return "", guide.ErrNotShareLink
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return "", fmt.Errorf("follow share link: %w", err)
	}
	req.Header.Set("User-Agent", "OGS")

	res, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: %w", guide.ErrShareLinkUnavailable, err)
	}
	defer res.Body.Close()

	target, err := res.Location()
	if err != nil || target.Scheme != "https" {
		return "", guide.ErrVideoNotFound
	}
	return target.String(), nil
}

func addressOf(link string) (string, bool) {
	u, err := url.Parse(link)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return "", false
	}
	host := strings.ToLower(u.Host)
	for _, prefix := range []string{"www.", "m.", "web."} {
		host = strings.TrimPrefix(host, prefix)
	}
	s, ok := sites[host]
	if !ok || !s.path.MatchString(u.Path) {
		return "", false
	}
	return "https://" + s.host + u.Path, true
}
