// Package kube wraps client-go for the engine: typed + dynamic clients and a
// REST mapper that understands kubectl-style resource names (deploy, netpol,
// backups.data.cka.io).
package kube

import (
	"fmt"
	"strings"
	"sync"

	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/discovery/cached/memory"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/restmapper"
	"k8s.io/client-go/tools/clientcmd"
)

type Client struct {
	Config    *rest.Config
	Clientset kubernetes.Interface
	Dynamic   dynamic.Interface

	mu       sync.Mutex
	disco    discovery.CachedDiscoveryInterface
	deferred *restmapper.DeferredDiscoveryRESTMapper
	mapper   meta.RESTMapper
}

func New(kubeconfig string) (*Client, error) {
	cfg, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
	if err != nil {
		return nil, err
	}
	cfg.QPS, cfg.Burst = 50, 100
	cs, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, err
	}
	dyn, err := dynamic.NewForConfig(cfg)
	if err != nil {
		return nil, err
	}
	dc, err := discovery.NewDiscoveryClientForConfig(cfg)
	if err != nil {
		return nil, err
	}
	cached := memory.NewMemCacheClient(dc)
	base := restmapper.NewDeferredDiscoveryRESTMapper(cached)
	return &Client{
		Config: cfg, Clientset: cs, Dynamic: dyn,
		disco:    cached,
		deferred: base,
		mapper:   restmapper.NewShortcutExpander(base, cached, nil),
	}, nil
}

// Resolve maps "deploy", "Deployment", "deployments.apps" or
// "backups.data.cka.io" to a GVR and whether it is namespaced.
func (c *Client) Resolve(resource string) (schema.GroupVersionResource, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	gvr, namespaced, err := c.resolve(resource)
	if err != nil {
		// CRDs created during the attempt: refresh discovery and the mapper once
		c.disco.Invalidate()
		c.deferred.Reset()
		gvr, namespaced, err = c.resolve(resource)
	}
	return gvr, namespaced, err
}

func (c *Client) resolve(resource string) (schema.GroupVersionResource, bool, error) {
	gr := schema.ParseGroupResource(strings.ToLower(resource))
	gvr, err := c.mapper.ResourceFor(gr.WithVersion(""))
	if err != nil {
		return schema.GroupVersionResource{}, false, fmt.Errorf("unknown resource %q: %w", resource, err)
	}
	m, err := c.mapper.RESTMapping(schema.GroupKind{Group: gvr.Group, Kind: c.kindFor(gvr)}, gvr.Version)
	if err != nil {
		return gvr, true, nil
	}
	return gvr, m.Scope.Name() == meta.RESTScopeNameNamespace, nil
}

func (c *Client) kindFor(gvr schema.GroupVersionResource) string {
	k, err := c.mapper.KindFor(gvr)
	if err != nil {
		return ""
	}
	return k.Kind
}
