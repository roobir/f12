package upgrade

// What a load balancer sees when a host starts and stops.

import (
	"bufio"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestLoadBalancersNoticeAStopInTime(t *testing.T) {
	r := start(t, "-e", "F12_STOP_DELAY=5s")
	health := func() int {
		c := http.Client{Timeout: time.Second, Transport: &http.Transport{DisableKeepAlives: true}}
		res, err := c.Get("http://" + r.name + ":8183/health")
		if err != nil {
			return 0
		}
		res.Body.Close()
		return res.StatusCode
	}
	r.setUp()
	r.addSite("app.test")
	r.siteWorks("app.test")
	r.eventually("the check to pass", func() bool { return health() == http.StatusOK })
	if got := r.askAsHAProxy(); !strings.HasPrefix(got, "HTTP/1.0 200 ") {
		t.Errorf("HAProxy would take this host for dead: %q", got)
	}

	stop := r.load("app.test")
	stopped := make(chan struct{})
	go func() { defer close(stopped); dockerQuiet("stop", "-t", "40", r.name) }()
	r.eventually("the check to fail", func() bool { return health() == http.StatusServiceUnavailable })
	time.Sleep(2 * time.Second) // a load balancer that asks every second has noticed by now
	stop()                      // which fails if any request did
	<-stopped
}

// askAsHAProxy sends its default check, which is HTTP/1.0 and names no host.
func (r *rig) askAsHAProxy() string {
	c, err := net.DialTimeout("tcp", r.name+":8183", time.Second)
	if err != nil {
		return err.Error()
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(2 * time.Second))
	_, _ = c.Write([]byte("GET /health HTTP/1.0\r\n\r\n"))
	line, _ := bufio.NewReader(c).ReadString('\n')
	return line
}
