package upgrade

// A namespace with a database, and the commands of an administrator.

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

const namespace = "f12-chart-test"

type cluster struct{ *rig }

func newCluster(t *testing.T) *cluster {
	node := os.Getenv("F12_KUBE_NODE")
	if node == "" {
		t.Skip("F12_KUBE_NODE is not set")
	}
	r := newRig(t)
	r.backend = node
	r.browser.Timeout = 3 * time.Second // a pod that is gone does not even refuse
	c := &cluster{r}
	c.run("kubectl", "create", "namespace", namespace)
	t.Cleanup(func() { c.run("kubectl", "delete", "namespace", namespace) })
	t.Cleanup(func() {
		if t.Failed() {
			t.Log(c.kubectl("get", "pods,services,endpointslices", "-o", "wide"))
			t.Log(c.kubectl("logs", "-l", "app.kubernetes.io/name=f12", "--tail=15", "--prefix"))
		}
	})
	c.apply(databasePod)
	c.kubectl("create", "secret", "generic", "f12", "--from-literal=database-password=test", "--from-literal=encryption-key="+strings.Repeat("A", 43)+"=")
	c.kubectl("wait", "--for=condition=Ready", "pod/db", "--timeout=60s")
	r.public = node + ":443"
	return c
}

func (c *cluster) run(name string, args ...string) string {
	c.t.Helper()
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		c.t.Fatalf("%s %s: %v %s", name, args[0], err, out)
	}
	return strings.TrimSpace(string(out))
}

func (c *cluster) kubectl(args ...string) string {
	c.t.Helper()
	return c.run("kubectl", append([]string{"-n", namespace}, args...)...)
}

func (c *cluster) apply(text string) {
	c.t.Helper()
	cmd := exec.Command("kubectl", "-n", namespace, "apply", "-f", "-")
	cmd.Stdin = strings.NewReader(text)
	if out, err := cmd.CombinedOutput(); err != nil {
		c.t.Fatalf("%v %s", err, out)
	}
}

func (c *cluster) helm(what, version string) {
	c.t.Helper()
	c.run("helm", what, "f12", os.Getenv("F12_CHART"), "-n", namespace, "--set", "image.registry=test.local,image.tag="+version,
		"--set", "database.url=postgres://f12@db/f12?sslmode=disable")
	c.admin = c.kubectl("get", "service", "f12-control", "-o", "jsonpath={.spec.clusterIP}") + ":8181"
}

// active is the pod that the Service leads to.
func (c *cluster) active() string {
	return c.kubectl("get", "endpointslice", "f12-control", "--ignore-not-found", "-o", "jsonpath={.endpoints[*].targetRef.name}")
}

// kill ends a pod without a chance to say goodbye, which Kubernetes itself never does.
func (c *cluster) kill(pod string) {
	c.t.Helper()
	uid := c.kubectl("get", "pod", pod, "-o", "jsonpath={.metadata.uid}")
	c.run("sudo", "sh", "-c", `kill -9 $(grep -lE "pod($1|$2)" /proc/[0-9]*/cgroup | cut -d/ -f3)`, "kill", uid, strings.ReplaceAll(uid, "-", "_"))
}

func (c *cluster) join(names ...string) {
	c.t.Helper()
	args := []string{"create", "secret", "generic", "f12-join"}
	for _, name := range names {
		var code struct{ Code string }
		if err := c.call("POST", "hosts", map[string]string{"name": name, "group": "default", "address": "f12-control." + namespace + ".svc"}, &code); err != nil {
			c.t.Fatal(err)
		}
		args = append(args, "--from-literal="+name+"="+code.Code)
	}
	c.kubectl(args...)
}

const databasePod = `
apiVersion: v1
kind: Pod
metadata: {name: db, labels: {app: db}}
spec:
  containers:
    - name: db
      image: docker.io/library/postgres:18.7-alpine3.25
      imagePullPolicy: Never
      env: [{name: POSTGRES_USER, value: f12}, {name: POSTGRES_PASSWORD, value: test}]
      readinessProbe: {exec: {command: [pg_isready, -h, 127.0.0.1, -U, f12]}, periodSeconds: 1}
---
apiVersion: v1
kind: Service
metadata: {name: db}
spec: {selector: {app: db}, ports: [{port: 5432}]}
`
