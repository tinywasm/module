// Package module declares the identity contract shared by every orchestrable
// unit in an isomorphic, CMS-style tinywasm application.
//
// It has zero dependencies and names no external type on purpose: identity is the
// one thing every module has regardless of transport or UI. Capability contracts
// that must name concrete types (a server API over a router, a shell view) are
// declared where those types already live, reusing them instead of duplicating —
// they embed this Module for identity.
package module

// Module is the identity every orchestrable unit shares.
//
// ModelName returns the stable slug used as route key, nav hash and DOM id — the
// same method data models already expose (e.g. ORM structs). It is declared here
// once so that layout skeletons, routers and hosts all reference a single type.
type Module interface {
	ModelName() string
}
