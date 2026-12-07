package devicetypes

import (
	"slices"

	"github.com/google/uuid"
)

// InterfaceSpec defines an interface template in a device/module type.
// When used in inventory, ID and ConnectedCable are populated.
type InterfaceSpec struct {
	ID               uuid.UUID            `yaml:"id,omitempty" json:"id,omitempty"`
	Name             string               `yaml:"name" json:"name"`
	NameTemplate     *string              `yaml:"name_template,omitempty" json:"nameTemplate,omitempty"`
	Type             InterfacesElemType   `yaml:"type" json:"type"`
	Label            string               `yaml:"label,omitempty" json:"label,omitempty"`
	LabelTemplate    *string              `yaml:"label_template,omitempty" json:"labelTemplate,omitempty"`
	Role             string               `yaml:"role,omitempty" json:"role,omitempty"`
	MacAddress       string               `yaml:"mac_address,omitempty" json:"macAddress,omitempty"`
	MgmtOnly         *bool                `yaml:"mgmt_only,omitempty" json:"mgmt_only,omitempty"`
	Tags             []string             `yaml:"tags,omitempty" json:"tags,omitempty"`
	Lag              string               `yaml:"lag,omitempty" json:"lag,omitempty"`
	Mode             string               `yaml:"mode,omitempty" json:"mode,omitempty"`
	UntaggedVLAN     int                  `yaml:"untagged_vlan,omitempty" json:"untaggedVlan,omitempty"`
	TaggedVLANs      []int                `yaml:"tagged_vlans,omitempty" json:"taggedVlans,omitempty"`
	VRF              string               `yaml:"vrf,omitempty" json:"vrf,omitempty"`
	Description      string               `yaml:"description,omitempty" json:"description,omitempty"`
	ConnectedCable   *uuid.UUID           `yaml:"connected_cable,omitempty" json:"connectedCable,omitempty"`
	Status           string               `yaml:"status,omitempty" json:"status,omitempty"`
	Tenant           string               `yaml:"tenant,omitempty" json:"tenant,omitempty"`
	CustomFields     map[string]any       `yaml:"custom_fields,omitempty" json:"customFields,omitempty"`
	ExternalIDs      map[string]uuid.UUID `yaml:"external_ids,omitempty" json:"externalIDs,omitempty"`
	ContentType      string               `yaml:"content_type,omitempty" json:"contentType,omitempty"`
	ProviderMetadata map[string]any       `yaml:"provider_metadata,omitempty" json:"providerMetadata,omitempty"`
}

// CaniInterface represents an instantiated interface on a specific device.
// DeviceID is always the device the interface is reachable through; when
// the interface belongs to a module installed in that device, ModuleID names
// the owning module and DeviceID is the module's parent device.
type CaniInterface struct {
	ID            uuid.UUID          `json:"id" yaml:"id"`
	Name          string             `json:"name" yaml:"name"`
	InterfaceType InterfacesElemType `json:"interfaceType" yaml:"interface_type"`
	DeviceID      uuid.UUID          `json:"deviceId" yaml:"device_id"`
	ModuleID      uuid.UUID          `json:"moduleId,omitempty" yaml:"module_id,omitempty"`

	// Shared metadata (status, role, tags, tenant, custom fields, external IDs, provider metadata)
	ObjectMeta `yaml:",inline"`

	MgmtOnly       bool        `json:"mgmtOnly,omitempty" yaml:"mgmt_only,omitempty"`
	Label          string      `json:"label,omitempty" yaml:"label,omitempty"`
	MacAddress     string      `json:"macAddress,omitempty" yaml:"mac_address,omitempty"`
	Lag            string      `json:"lag,omitempty" yaml:"lag,omitempty"`
	Mode           string      `json:"mode,omitempty" yaml:"mode,omitempty"`
	UntaggedVLAN   int         `json:"untaggedVlan,omitempty" yaml:"untagged_vlan,omitempty"`
	TaggedVLANs    []int       `json:"taggedVlans,omitempty" yaml:"tagged_vlans,omitempty"`
	VRF            string      `json:"vrf,omitempty" yaml:"vrf,omitempty"`
	Description    string      `json:"description,omitempty" yaml:"description,omitempty"`
	ConnectedCable *uuid.UUID  `json:"connectedCable,omitempty" yaml:"connected_cable,omitempty"`
	ContentType    string      `json:"contentType,omitempty" yaml:"content_type,omitempty"` // For cable terminations (e.g., "dcim.interface")
	IPAddresses    []uuid.UUID `json:"-" yaml:"-"`                                          // Rebuilt from CaniIPAddress.Interfaces.
}

// OwnerID returns the hardware that owns the interface: the module when
// it is module-owned, otherwise the device.
func (i *CaniInterface) OwnerID() uuid.UUID {
	if i == nil {
		return uuid.Nil
	}
	if i.ModuleID != uuid.Nil {
		return i.ModuleID
	}
	return i.DeviceID
}

func interfaceInstanceFromSpec(iface *InterfaceSpec, deviceID, moduleID uuid.UUID) *CaniInterface {
	mgmtOnly := iface.MgmtOnly != nil && *iface.MgmtOnly
	role := ResolveInterfaceRole(iface.Role, iface.Name, iface.Type, mgmtOnly)
	status := iface.Status
	if status == "" {
		status = string(StatusActive)
	}
	return &CaniInterface{
		ID:            iface.ID,
		Name:          iface.Name,
		InterfaceType: iface.Type,
		DeviceID:      deviceID,
		ModuleID:      moduleID,
		ObjectMeta: ObjectMeta{
			Status:           status,
			Role:             role,
			Tags:             append([]string(nil), iface.Tags...),
			Tenant:           iface.Tenant,
			CustomFields:     iface.CustomFields,
			ExternalIDs:      iface.ExternalIDs,
			ProviderMetadata: iface.ProviderMetadata,
		},
		MgmtOnly:       mgmtOnly,
		Label:          iface.Label,
		MacAddress:     iface.MacAddress,
		Lag:            iface.Lag,
		Mode:           iface.Mode,
		UntaggedVLAN:   iface.UntaggedVLAN,
		TaggedVLANs:    append([]int(nil), iface.TaggedVLANs...),
		VRF:            iface.VRF,
		Description:    iface.Description,
		ConnectedCable: iface.ConnectedCable,
		ContentType:    iface.ContentType,
	}
}

// ConsolePortSpec defines a console port in a device type.
type ConsolePortSpec struct {
	Name string `yaml:"name" json:"name"`
	Type string `yaml:"type" json:"type"`
}

// PowerPortSpec defines a power port in a device type.
type PowerPortSpec struct {
	Name          string `yaml:"name" json:"name"`
	Type          string `yaml:"type" json:"type"`
	MaximumDraw   int    `yaml:"maximum_draw,omitempty" json:"maximum_draw,omitempty"`
	AllocatedDraw int    `yaml:"allocated_draw,omitempty" json:"allocated_draw,omitempty"`
}

// ModuleBaySpec defines a module bay/slot in a device type.
type ModuleBaySpec struct {
	Name     string `yaml:"name" json:"name"`
	Position string `yaml:"position,omitempty" json:"position,omitempty"`
}

// DeviceBaySlugRef is a slug or list of slugs used in allowed/default device-bay fields.
type DeviceBaySlugRef struct {
	Slug  interface{} `yaml:"slug" json:"slug"`
	Types interface{} `yaml:"types,omitempty" json:"types,omitempty"`
}

// Slugs returns the referenced slugs as a string slice.
func (r DeviceBaySlugRef) Slugs() []string {
	switch v := r.Slug.(type) {
	case string:
		return []string{v}
	case []interface{}:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

// AllowedTypes returns the allowed hardware-type strings as a slice.
func (r DeviceBaySlugRef) AllowedTypes() []string {
	switch v := r.Types.(type) {
	case string:
		return []string{v}
	case []interface{}:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

// DeviceBaySpec defines a device bay (U-slot) in a rack or device type.
// Provider-specific YAML keys (e.g. "ordinal") are captured in Extra.
type DeviceBaySpec struct {
	Name     string            `yaml:"name" json:"name"`
	Position string            `yaml:"position,omitempty" json:"position,omitempty"`
	Allowed  *DeviceBaySlugRef `yaml:"allowed,omitempty" json:"allowed,omitempty"`
	Default  *DeviceBaySlugRef `yaml:"default,omitempty" json:"default,omitempty"`
	Extra    map[string]any    `yaml:",inline" json:"extra,omitempty"`
}

// Admits reports whether a device with the slug may be installed in the bay:
// a bay that lists no allowed slugs admits any device.
func (s *DeviceBaySpec) Admits(slug string) bool {
	if s == nil || s.Allowed == nil {
		return true
	}
	allowed := s.Allowed.Slugs()
	return len(allowed) == 0 || slices.Contains(allowed, slug)
}

// Identification provides alternate manufacturer/model combinations for lookup.
type Identification struct {
	Manufacturer string `yaml:"manufacturer" json:"manufacturer"`
	Model        string `yaml:"model" json:"model"`
}

// InterfacesElemType represents the type of network interface.
type InterfacesElemType string

const (
	InterfacesElemTypeA1000BaseT       InterfacesElemType = "1000base-t"
	InterfacesElemTypeA1000BaseKx      InterfacesElemType = "1000base-kx"
	InterfacesElemTypeA10GbaseT        InterfacesElemType = "10gbase-t"
	InterfacesElemTypeA10GbaseXSfpp    InterfacesElemType = "10gbase-x-sfpp"
	InterfacesElemTypeA25GbaseXSfp28   InterfacesElemType = "25gbase-x-sfp28"
	InterfacesElemTypeA40GbaseXQsfpp   InterfacesElemType = "40gbase-x-qsfpp"
	InterfacesElemTypeA100GbaseXQsfp28 InterfacesElemType = "100gbase-x-qsfp28"
	InterfacesElemTypeA200GbaseXQsfp56 InterfacesElemType = "200gbase-x-qsfp56"
	InterfacesElemTypeA400GbaseXQsfpdd InterfacesElemType = "400gbase-x-qsfpdd"
	InterfacesElemTypeA400GbaseXOsfp   InterfacesElemType = "400gbase-x-osfp"
	InterfacesElemTypeVirtual          InterfacesElemType = "virtual"
	InterfacesElemTypeLag              InterfacesElemType = "lag"
)

var validInterfaceTypes = map[InterfacesElemType]bool{
	InterfacesElemTypeA1000BaseT:       true,
	InterfacesElemTypeA1000BaseKx:      true,
	InterfacesElemTypeA10GbaseT:        true,
	InterfacesElemTypeA10GbaseXSfpp:    true,
	InterfacesElemTypeA25GbaseXSfp28:   true,
	InterfacesElemTypeA40GbaseXQsfpp:   true,
	InterfacesElemTypeA100GbaseXQsfp28: true,
	InterfacesElemTypeA200GbaseXQsfp56: true,
	InterfacesElemTypeA400GbaseXQsfpdd: true,
	InterfacesElemTypeA400GbaseXOsfp:   true,
	InterfacesElemTypeVirtual:          true,
	InterfacesElemTypeLag:              true,
}

// IsValidInterfaceType reports whether t is a recognized interface type.
func IsValidInterfaceType(t string) bool {
	return validInterfaceTypes[InterfacesElemType(t)]
}

// IsConfiguredInterfaceType reports whether t is an interface a source
// configures on top of hardware — a LAG, or a virtual interface such as an
// SVI or a loopback — rather than a port the hardware itself supplies.
func IsConfiguredInterfaceType(t InterfacesElemType) bool {
	return t == InterfacesElemTypeLag || t == InterfacesElemTypeVirtual
}
