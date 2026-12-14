package main

import (
	"slices"
	"sort"
	"strings"

	"github.com/beatzball/swoop/internal/ext"
	"github.com/beatzball/swoop/internal/protocol"
	"github.com/beatzball/swoop/internal/usage"
)

// appsName is the extension whose rows come first at the root, after the
// recent ones: the applications, which are what a launcher is opened for
// most.
const appsName = "apps"

// groupOrder is the order of the groups that end the root list. Window
// comes before Desktop: moving the window you were in is the more common
// of the two. A group not named here comes after them, by title.
var groupOrder = []string{"Window", "Desktop"}

// groupPrefix starts a header's id. It is not ext.Prefix, so a header
// is nobody's row: nothing routes it to an extension.
const groupPrefix = "group/"

// rootGroups maps each extension that names a root group (ext.RootGroupFile)
// to that group's title.
func rootGroups(exts []ext.Extension) map[string]string {
	groups := map[string]string{}
	for _, e := range exts {
		if g := e.RootGroup(); g != "" {
			groups[e.Name] = g
		}
	}
	return groups
}

// rootOrder puts the root's rows in order: the recent ones, newest
// first and marked (usage.Front); then the apps; then every other
// extension's rows; then each group under a header of its title, in
// groupOrder. Within each part the rows go by title. A header with no
// row left under it, all of them recent, is dropped.
//
// With text in the bar (headers false) fzf ranks the rows by how well
// they match, which would leave a header anywhere but over its rows, so
// there are none. The order is still this one: it is fzf's last tiebreak.
func rootOrder(items []protocol.Item, groups map[string]string, recent []string, headers bool) []protocol.Item {
	sort.SliceStable(items, func(i, j int) bool {
		return strings.ToLower(items[i].Title) < strings.ToLower(items[j].Title)
	})
	var apps, rest []protocol.Item
	grouped := map[string][]protocol.Item{}
	var titles []string
	for _, it := range items {
		name, _, _ := ext.Route(it.ID)
		switch g := groups[name]; {
		case g != "":
			if _, seen := grouped[g]; !seen {
				titles = append(titles, g)
			}
			grouped[g] = append(grouped[g], it)
		case name == appsName:
			apps = append(apps, it)
		default:
			rest = append(rest, it)
		}
	}
	sort.SliceStable(titles, func(i, j int) bool { return groupBefore(titles[i], titles[j]) })
	out := make([]protocol.Item, 0, len(items)+len(titles))
	out = append(append(out, apps...), rest...)
	for _, g := range titles {
		if headers {
			out = append(out, protocol.Item{ID: groupPrefix + g, Kind: "group", Title: g})
		}
		out = append(out, grouped[g]...)
	}
	return dropBareHeaders(usage.Front(out, recent, recentCount))
}

// groupBefore says whether group a comes before group b: the ones in
// groupOrder first, in its order, then the rest by title.
func groupBefore(a, b string) bool {
	ia, ib := slices.Index(groupOrder, a), slices.Index(groupOrder, b)
	switch {
	case ia >= 0 && ib >= 0:
		return ia < ib
	case ia >= 0 || ib >= 0:
		return ia >= 0
	}
	return strings.ToLower(a) < strings.ToLower(b)
}

// dropBareHeaders drops each header that has no row under it before the
// next header or the end: the contract says a header always has one.
func dropBareHeaders(items []protocol.Item) []protocol.Item {
	out := items[:0]
	for i, it := range items {
		if it.Kind == "group" && (i+1 == len(items) || items[i+1].Kind == "group") {
			continue
		}
		out = append(out, it)
	}
	return out
}
