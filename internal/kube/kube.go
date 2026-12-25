// Package kube makes this control host the only one behind its Kubernetes Service while it is
// active. The hosts that wait are healthy, so readiness cannot tell them apart. It speaks to the
// API server directly: two kinds of requests do not need a client library.
package kube

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"os"
	"time"
)

const (
	accountDir = "/var/run/secrets/kubernetes.io/serviceaccount"
	repeat     = 10 * time.Second // repairs what someone else changed
	answerIn   = 5 * time.Second
	manager    = "f12"
)

// Service is the Service that should lead to this pod. It has no selector of its own.
type Service struct {
	Name  string
	Pod   string
	IP    string
	Ports map[string]int // by the name that the Service gives them

	server     string
	accountDir string
}

// FromEnv returns nil outside of Kubernetes, or if the chart did not ask for this.
func FromEnv(ports map[string]int) (*Service, error) {
	s := &Service{Name: os.Getenv("F12_KUBERNETES_SERVICE"), Pod: os.Getenv("F12_POD_NAME"), IP: os.Getenv("F12_POD_IP"), Ports: ports, accountDir: accountDir}
	if s.Name == "" {
		return nil, nil //nolint:nilnil // documented above
	}
	host, port := os.Getenv("KUBERNETES_SERVICE_HOST"), os.Getenv("KUBERNETES_SERVICE_PORT")
	if s.Pod == "" || s.IP == "" || host == "" || port == "" {
		return nil, errors.New("F12_KUBERNETES_SERVICE also needs F12_POD_NAME and F12_POD_IP, and only works in Kubernetes")
	}
	s.server = "https://" + net.JoinHostPort(host, port)
	return s, nil
}

// Lead keeps the Service pointed at this pod until ctx ends. The next active host then takes it
// over, so there is nothing to undo.
func (s *Service) Lead(ctx context.Context) {
	said := ""
	for {
		problem := ""
		if err := s.take(ctx); err != nil && ctx.Err() == nil {
			problem = err.Error()
		}
		if problem != said {
			said = problem
			if problem != "" {
				slog.Error("the Kubernetes Service does not lead to this control host", "service", s.Name, "err", problem)
			} else {
				slog.Info("the Kubernetes Service leads to this control host again", "service", s.Name)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(repeat):
		}
	}
}

type object map[string]any

// take applies the whole EndpointSlice, so that no address of another host stays in it.
func (s *Service) take(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, answerIn)
	defer cancel()
	c, namespace, err := s.client()
	if err != nil {
		return err
	}
	defer c.CloseIdleConnections()
	ip, err := netip.ParseAddr(s.IP)
	if err != nil {
		return err
	}
	var service struct{ Metadata struct{ UID string } }
	if err := s.call(ctx, c, http.MethodGet, "/api/v1/namespaces/"+namespace+"/services/"+s.Name, nil, &service); err != nil {
		return err
	}
	kind := "IPv6"
	if ip.Is4() {
		kind = "IPv4"
	}
	ports := []object{}
	for name, port := range s.Ports {
		ports = append(ports, object{"name": name, "port": port, "protocol": "TCP"})
	}
	slice := object{
		"apiVersion": "discovery.k8s.io/v1", "kind": "EndpointSlice", "addressType": kind, "ports": ports,
		"metadata": object{
			"name":   s.Name,
			"labels": object{"kubernetes.io/service-name": s.Name, "endpointslice.kubernetes.io/managed-by": manager},
			// It disappears together with the Service.
			"ownerReferences": []object{{"apiVersion": "v1", "kind": "Service", "name": s.Name, "uid": service.Metadata.UID}},
		},
		"endpoints": []object{{"addresses": []string{ip.String()}, "conditions": object{"ready": true},
			"targetRef": object{"kind": "Pod", "namespace": namespace, "name": s.Pod}}},
	}
	path := "/apis/discovery.k8s.io/v1/namespaces/" + namespace + "/endpointslices/" + s.Name + "?force=true&fieldManager=" + manager
	return s.call(ctx, c, http.MethodPatch, path, slice, nil)
}
