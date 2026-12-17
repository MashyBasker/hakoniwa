package plan

import (
	"fmt"
	"net/netip"
	"slices"
)

// Defines the networks and nodes that
// would be spin up.
type Model struct {
	Networks []Net
	Nodes    []Node
}

// a network similar to a home network or LAN
type Net struct {
	Name   string       // name of the network
	Subnet netip.Prefix // address range for the network eg. 10.100.1/24; if nothing is provided address is chosen automatically
	MTU    int          // size of the packets
}

// a devide or interface that connects
type Node struct {
	Name string
	Kind NodeKind // the type of node. Host/Router
	Nets []string // networks in order
	NAT  *NATDecl
}

type NodeKind int

const (
	KindHost NodeKind = iota
	KindRouter
)

type NATDecl struct {
	Kind     NATKind // symmetric or restricted
	Upstream string  // determine which side is the public internet
}

type NATKind int

const (
	PortRestricted NATKind = iota // same port for all destination
	Symmetric                     // new port new destination
)

// stringify node kinds
func (k NodeKind) String() string {
	switch k {
	case KindHost:
		return "host"
	case KindRouter:
		return "router"
	default:
		return fmt.Sprintf("NodeKind(%d)", int(k))
	}
}


// stringify NAT kinds
func (k NATKind) String() string {
	switch k {
	case PortRestricted:
		return "port-restricted"
	case Symmetric:
		return "symmetric"
	default:
		return fmt.Sprintf("NATKind(%d)", int(k))
	}
}

// find a network by name
func (m Model) _network(name string) *Net {
	for _, net := range m.Networks {
		if net.Name == name {
			return &net
		}
	}

	return nil	
}

// find a node by name
func (m Model) _node(name string) *Node {
	for _, node := range m.Nodes {
		if node.Name == name {
			return &node
		}
	} 
	return nil
}


// return all node names that are present in a network
// routers first, hosts second
func (m Model) _members(net string) []Node {
	var routers, hosts []Node
	for _, node := range m.Nodes {
		if slices.Contains(node.Nets, net) {
			if node.Kind == KindRouter {
				routers = append(routers, node)
			}
			if node.Kind == KindHost {
				hosts = append(hosts, node)
			}
		}
	}
	return append(routers, hosts...)
}

