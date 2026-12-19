package pagespeed

import (
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Gate decides per crawl request whether PageSpeed may be used. Requests from
// trusted networks/hosts are unlimited; all other clients share a daily
// budget (PAGESPEED_EXTERNAL_DAILY_LIMIT). When the budget is used up the
// crawl simply runs without PageSpeed.
//
// The client address is the LAST X-Forwarded-For entry (the one the reverse
// proxy appended) or the TCP peer; earlier entries and X-Real-IP can be set
// by the client and are ignored.
type Gate struct {
	enabled        bool
	dailyLimit     int // < 0: unlimited
	unlimitedNets  []*net.IPNet
	unlimitedHosts []string
	resolve        func(host string) ([]net.IP, error)
	now            func() time.Time

	mutex sync.Mutex
	day   string
	used  int
}

// NewGateFromEnv reads:
//
//	PAGESPEED_EXTERNAL_DAILY_LIMIT  crawls per day with PageSpeed for other clients (default: unlimited)
//	PAGESPEED_UNLIMITED_CIDRS       space/comma separated networks without limit (loopback and private ranges are always included)
//	PAGESPEED_UNLIMITED_HOSTS       host names whose current IPs have no limit (e.g. your DynDNS name)
func NewGateFromEnv(enabled bool) *Gate {
	limit := -1
	if value := strings.TrimSpace(os.Getenv("PAGESPEED_EXTERNAL_DAILY_LIMIT")); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			limit = parsed
		}
	}
	return NewGate(enabled, limit, splitList(os.Getenv("PAGESPEED_UNLIMITED_CIDRS")), splitList(os.Getenv("PAGESPEED_UNLIMITED_HOSTS")))
}

// NewGate builds a gate; loopback and private networks are always unlimited
// (the host itself, the Docker bridge, the LAN).
func NewGate(enabled bool, dailyLimit int, cidrs, hosts []string) *Gate {
	gate := &Gate{
		enabled:        enabled,
		dailyLimit:     dailyLimit,
		unlimitedHosts: hosts,
		resolve:        net.LookupIP,
		now:            time.Now,
	}
	for _, cidr := range append([]string{"127.0.0.0/8", "::1/128", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7"}, cidrs...) {
		if _, network, err := net.ParseCIDR(cidr); err == nil {
			gate.unlimitedNets = append(gate.unlimitedNets, network)
		}
	}
	return gate
}

// SetResolver replaces DNS resolution (tests).
func (g *Gate) SetResolver(resolve func(host string) ([]net.IP, error)) { g.resolve = resolve }

// SetClock replaces the clock (tests).
func (g *Gate) SetClock(now func() time.Time) { g.now = now }

// Allow reports whether this crawl request may use PageSpeed and, for
// limited clients, consumes one unit of the daily budget.
func (g *Gate) Allow(request *http.Request) bool {
	if g == nil || !g.enabled {
		return false
	}
	ip := ClientIP(request)
	if g.unlimited(ip) || g.dailyLimit < 0 {
		return true
	}

	g.mutex.Lock()
	defer g.mutex.Unlock()
	today := g.now().Format("2006-01-02")
	if g.day != today {
		g.day, g.used = today, 0
	}
	if g.used >= g.dailyLimit {
		log.Printf("[pagespeed] daily limit for external clients reached (%d), crawling without PageSpeed", g.dailyLimit)
		return false
	}
	g.used++
	log.Printf("[pagespeed] external client: %d of %d PageSpeed crawls used today", g.used, g.dailyLimit)
	return true
}

func (g *Gate) unlimited(ip net.IP) bool {
	if ip == nil {
		return false
	}
	for _, network := range g.unlimitedNets {
		if network.Contains(ip) {
			return true
		}
	}
	for _, host := range g.unlimitedHosts {
		addresses, err := g.resolve(host)
		if err != nil {
			continue
		}
		for _, address := range addresses {
			if address.Equal(ip) {
				return true
			}
		}
	}
	return false
}

// ClientIP returns the address of the client as seen by the reverse proxy.
func ClientIP(request *http.Request) net.IP {
	if forwarded := request.Header.Get("X-Forwarded-For"); forwarded != "" {
		parts := strings.Split(forwarded, ",")
		if ip := net.ParseIP(strings.TrimSpace(parts[len(parts)-1])); ip != nil {
			return ip
		}
	}
	host, _, err := net.SplitHostPort(request.RemoteAddr)
	if err != nil {
		host = request.RemoteAddr
	}
	return net.ParseIP(host)
}

func splitList(value string) []string {
	return strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == ' ' || r == '\n' || r == '\t' })
}
