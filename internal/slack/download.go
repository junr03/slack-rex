package slack

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"syscall"
	"time"
)

// checkDownloadRedirect applies the same rules to every hop as to the first request.
func checkDownloadRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return errors.New("stopped after 10 redirects")
	}
	if req.URL.Scheme != "https" {
		return fmt.Errorf("refusing redirect to non-https URL %s", req.URL.Redacted())
	}
	if !isSlackAuthURL(req.URL) {
		req.Header.Del("Authorization")
		req.Header.Del("Cookie")
	}
	return nil
}

var sharedAddressSpace = netip.MustParsePrefix("100.64.0.0/10") // carrier NAT, Tailscale

func isPublicAddr(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.IsGlobalUnicast() && !ip.IsPrivate() && !sharedAddressSpace.Contains(ip)
}

// refusePrivateAddr runs after DNS resolution, so a public name pointing at a private address
// is caught too.
func refusePrivateAddr(_, address string, _ syscall.RawConn) error {
	ap, err := netip.ParseAddrPort(address)
	if err != nil {
		return err
	}
	if !isPublicAddr(ap.Addr()) {
		return fmt.Errorf("refusing to download from private network address %s", ap.Addr())
	}
	return nil
}

// publicTransport only reaches public addresses. Behind an HTTP proxy the proxy itself may be
// local and does the DNS lookup, so there only literal addresses can be checked.
type publicTransport struct {
	direct  *http.Transport
	proxied *http.Transport
}

func newPublicTransport(base *http.Transport) *publicTransport {
	direct := base.Clone()
	direct.Proxy = nil
	direct.DialContext = (&net.Dialer{Timeout: 15 * time.Second, Control: refusePrivateAddr}).DialContext
	return &publicTransport{direct: direct, proxied: base.Clone()}
}

func (t *publicTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if t.proxied.Proxy != nil {
		proxy, err := t.proxied.Proxy(req)
		if err != nil {
			return nil, err
		}
		if proxy != nil {
			if ip, err := netip.ParseAddr(req.URL.Hostname()); err == nil && !isPublicAddr(ip) {
				return nil, fmt.Errorf("refusing to download from private network address %s", ip)
			}
			return t.proxied.RoundTrip(req)
		}
	}
	return t.direct.RoundTrip(req)
}
