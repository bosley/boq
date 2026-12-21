package object

import "fmt"

// MemberGetter reads a published member from an env or host object.
type MemberGetter interface {
	GetMember(name string) (Object, error)
}

// MemberSetter writes a published member on an env.
type MemberSetter interface {
	SetMember(name string, val Object) error
}

// HostObject is an opaque host resource or record with published members.
type HostObject struct {
	Kind    string
	Label   string
	Ptr     any
	Members map[string]Object
}

// Type returns HostObject's ObjectType.
func (h *HostObject) Type() ObjectType { return HostObjectObj }

// Inspect returns a host-object label.
func (h *HostObject) Inspect() string {
	if h == nil {
		return "<host>"
	}
	if h.Label != "" {
		return "<" + h.Kind + " " + h.Label + ">"
	}
	if h.Kind != "" {
		return "<" + h.Kind + ">"
	}
	return "<host>"
}

// GetMember returns a published member.
func (h *HostObject) GetMember(name string) (Object, error) {
	if h == nil || h.Members == nil {
		return nil, fmt.Errorf("member %s is not exported", name)
	}
	val, ok := h.Members[name]
	if !ok {
		return nil, fmt.Errorf("member %s is not exported", name)
	}
	if val == nil {
		return &Null{}, nil
	}
	return val, nil
}

// NewHostObject builds a host object with the given members.
func NewHostObject(kind, label string, ptr any, members map[string]Object) *HostObject {
	if members == nil {
		members = map[string]Object{}
	}
	return &HostObject{
		Kind:    kind,
		Label:   label,
		Ptr:     ptr,
		Members: members,
	}
}
