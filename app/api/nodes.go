package api

import "github.com/WhiZTiM/minidns/app/api/models"

// Nodes tells the API about the nodes of the cluster.
type Nodes interface {
	// Primary returns the name of the primary, and false while there is none.
	Primary() (name string, isKnown bool)
	// IsMember reports whether name is a node of the cluster, reachable or not.
	IsMember(name string) bool
}

// singleNode is a cluster of one, which is always its own primary.
type singleNode string

func (n singleNode) Primary() (string, bool) { return string(n), true }

func (n singleNode) IsMember(name string) bool { return name == string(n) }

// chooseNode returns the name of the node that answers the request, by the rules of RFC 0005.
func (a *API) chooseNode(route *Route, host string) (string, error) {
	if route.ServedBy == ServedByReceiver || route.ServedBy == ServedByReceiverUnlessNamed && host == "" {
		return a.nodeName, nil
	}
	if host == "" {
		host = hostPrimary
	}
	if route.IsWrite && host != hostPrimary {
		return "", NewError(models.CodeWriteRequiresPrimary, `Only the primary accepts changes. Leave out X-Host, or set it to "primary".`)
	}
	switch host {
	case hostSelf, a.nodeName:
		return a.nodeName, nil
	case hostPrimary:
		name, isKnown := a.nodes.Primary()
		if !isKnown {
			return "", NewError(models.CodeNoPrimary, "The cluster has no primary at the moment. Try again in a few seconds.")
		}
		return name, nil
	default:
		if !a.nodes.IsMember(host) {
			return "", NewError(models.CodeUnknownNode, "There is no node %s in this cluster.", host)
		}
		return host, nil
	}
}
