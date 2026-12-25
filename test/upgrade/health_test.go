package upgrade

// What a load balancer sees when a host starts and stops.

import (
	"net/http"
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

	stop := r.load("app.test")
	stopped := make(chan struct{})
	go func() { defer close(stopped); dockerQuiet("stop", "-t", "40", r.name) }()
	r.eventually("the check to fail", func() bool { return health() == http.StatusServiceUnavailable })
	time.Sleep(2 * time.Second) // a load balancer that asks every second has noticed by now
	stop()                      // which fails if any request did
	<-stopped
}
