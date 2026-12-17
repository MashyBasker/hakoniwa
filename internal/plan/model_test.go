package plan

import (
	"fmt"
	"testing"
	"slices"
)

func TestKindStrings(t *testing.T) {
	cases := []struct {
		got  fmt.Stringer
		want string
	}{
		{KindHost, "host"},
		{KindRouter, "router"},
		{NodeKind(7), "NodeKind(7)"},
		{PortRestricted, "port-restricted"},
		{Symmetric, "symmetric"},
		{NATKind(9), "NATKind(9)"},
	}
	for _, c := range cases {
		if s := c.got.String(); s != c.want {
			t.Errorf("String() = %q, want %q", s, c.want)
		}
	}
}

func TestModelNode(t *testing.T) {
	m := Model{Nodes: []Node{
		{Name: "alice", Kind: KindHost, Nets: []string{"home"}},
		{Name: "gw", Kind: KindRouter, Nets: []string{"home", "internet"}},
		{Name: "gw", Kind: KindHost, Nets: []string{"office"}}, // duplicate: first one wins
	}}

	n := m.node("gw")

	if n == nil || n.Kind != KindRouter || len(n.Nets) != 2 {
		t.Errorf(`node("gw") = %+v; want the router with 2 networks, true`, n)
	}

	n = m.node("alice")
	if n == nil || n.Kind != KindHost {
		t.Errorf(`node("alice") = %+v; want the host, true`, n)
	}
	if m.node("nope") != nil {
		t.Error(`node("nope") found something; want false`)
	}
}

func TestModelNetwork(t *testing.T) {
	m := Model{Networks: []Net{
		{Name: "home", MTU: 1500},
		{Name: "dev", MTU: 9000},
		{Name: "dev", MTU: 1280}, // duplicate: first one wins
	}}

	n := m.network("dev")

	if n == nil || n.MTU != 9000 {
		t.Errorf(`network("dev") = %+v; want MTU 9000, true`, n)
	}
	if m.network("nope") != nil {
		t.Error(`network("nope") found something; want false`)
	}
}


func TestModelMembers(t *testing.T) {
	m := Model{
		Networks: []Net{{Name: "home"}, {Name: "internet"}},
		Nodes: []Node{
			{Name: "alice", Kind: KindHost, Nets: []string{"home"}},
			{Name: "gw1", Kind: KindRouter, Nets: []string{"home", "internet"}},
			{Name: "carol", Kind: KindHost, Nets: []string{"home", "home"}}, // listed twice
			{Name: "gw2", Kind: KindRouter, Nets: []string{"home"}},
			{Name: "srv", Kind: KindHost, Nets: []string{"internet"}},
		},
	}

	var got []string
	for _, n := range m.members("home") {
		got = append(got, n.Name)
	}
	want := []string{"gw1", "gw2", "alice", "carol"}
	if !slices.Equal(got, want) {
		t.Errorf("members(home) = %v, want %v", got, want)
	}

	if got := m.members("nope"); len(got) != 0 {
		t.Errorf("members(nope) = %v, want empty", got)
	}
}


