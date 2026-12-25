package upgrade

// The Helm chart on a throwaway cluster that already has the images. It needs kubectl and helm, and
// must run on a node of the cluster, as a user who may use sudo to kill a pod the hard way:
//   F12_KUBE_NODE=<address of this machine> F12_CHART=deploy/helm/f12 upgrade.test -test.run Kubernetes

import (
	"strings"
	"testing"
	"time"
)

func TestKubernetes(t *testing.T) {
	c := newCluster(t)
	c.helm("install", "0.1.0")
	c.kubectl("rollout", "status", "deployment/f12-control", "--timeout=60s")
	c.setUpFrom(func() string { return c.kubectl("logs", "-l", "app.kubernetes.io/component=control", "--tail=-1") })
	c.addSite("app.test")
	if ready := c.kubectl("get", "statefulset", "f12-proxy", "-o", "jsonpath={.status.readyReplicas}"); ready != "" && ready != "0" {
		t.Errorf("%s proxies want traffic before they have settings", ready)
	}
	c.join("f12-proxy-0", "f12-proxy-1")
	c.kubectl("rollout", "status", "statefulset/f12-proxy", "--timeout=150s")
	c.hostsAre("f12-proxy-0=current f12-proxy-1=current")
	c.siteWorks("app.test")

	stop := c.load("app.test")
	first := c.active()
	t.Logf("%s is active and dies", first)
	c.kill(first)
	began := time.Now()
	c.eventually("an active host", func() bool { return c.call("GET", "status", nil, nil) == nil })
	t.Logf("%s took over after %s", c.active(), time.Since(began).Round(100*time.Millisecond))
	c.hostsAre("f12-proxy-0=current f12-proxy-1=current")

	c.helm("upgrade", "0.1.1")
	c.kubectl("rollout", "status", "deployment/f12-control", "--timeout=150s")
	c.kubectl("rollout", "status", "statefulset/f12-proxy", "--timeout=150s")
	if images := c.kubectl("get", "pods", "-l", "app.kubernetes.io/name=f12", "-o", "jsonpath={..spec.containers[0].image}"); strings.Contains(images, ":0.1.0") {
		t.Errorf("after the update: %s", images)
	}
	c.eventually("the active host", func() bool { return c.call("GET", "status", nil, nil) == nil })
	c.hostsAre("f12-proxy-0=current f12-proxy-1=current")
	c.must("POST", "publish", map[string]string{"comment": "after"})
	stop()

	c.run("helm", "uninstall", "f12", "-n", namespace, "--wait")
	c.eventually("nothing to be left", func() bool {
		return c.kubectl("get", "endpointslices", "-l", "kubernetes.io/service-name=f12-control", "-o", "name") == ""
	})
}
