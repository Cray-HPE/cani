/*
 *
 *  MIT License
 *
 *  (C) Copyright 2026 Hewlett Packard Enterprise Development LP
 *
 *  Permission is hereby granted, free of charge, to any person obtaining a
 *  copy of this software and associated documentation files (the "Software"),
 *  to deal in the Software without restriction, including without limitation
 *  the rights to use, copy, modify, merge, publish, distribute, sublicense,
 *  and/or sell copies of the Software, and to permit persons to whom the
 *  Software is furnished to do so, subject to the following conditions:
 *
 *  The above copyright notice and this permission notice shall be included
 *  in all copies or substantial portions of the Software.
 *
 *  THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 *  IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 *  FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL
 *  THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR
 *  OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE,
 *  ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR
 *  OTHER DEALINGS IN THE SOFTWARE.
 *
 */
package devicetypes

import (
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"
)

// LabelledObject is one object of the inventory with the role and the
// status it carries, which are the two labels checked against the metadata
// catalog.
type LabelledObject struct {
	Kind        string // "device", "rack", "VLAN", ...
	ContentType string // "dcim.device", "dcim.rack", "ipam.vlan", ...
	ID          uuid.UUID
	Name        string
	Role        string
	Status      string
}

// LabelledObjects lists every object that carries a role and a status:
// locations, racks, devices, modules, cables, interfaces, VRFs, VLANs,
// prefixes and IP addresses, by kind and then name.
func (inv *Inventory) LabelledObjects() []LabelledObject {
	objects := slices.Concat(
		labelled(inv.Locations, "location", ContentTypeLocation, func(o *CaniLocationType) (string, *ObjectMeta) { return o.Name, &o.ObjectMeta }),
		labelled(inv.Racks, "rack", ContentTypeRack, func(o *CaniRackType) (string, *ObjectMeta) { return o.Name, &o.ObjectMeta }),
		labelled(inv.Devices, "device", ContentTypeDevice, func(o *CaniDeviceType) (string, *ObjectMeta) { return o.Name, &o.ObjectMeta }),
		labelled(inv.Modules, "module", ContentTypeModule, func(o *CaniModuleType) (string, *ObjectMeta) { return o.Label(), &o.ObjectMeta }),
		labelled(inv.Cables, "cable", ContentTypeCable, func(o *CaniCableType) (string, *ObjectMeta) { return o.Label, &o.ObjectMeta }),
		labelled(inv.Interfaces, "interface", ContentTypeInterface, func(o *CaniInterface) (string, *ObjectMeta) { return o.Name, &o.ObjectMeta }),
		labelled(inv.VRFs, "VRF", ContentTypeVRF, func(o *CaniVRF) (string, *ObjectMeta) { return o.Name, &o.ObjectMeta }),
		labelled(inv.VLANs, "VLAN", ContentTypeVLAN, func(o *CaniVLAN) (string, *ObjectMeta) { return o.Name, &o.ObjectMeta }),
		labelled(inv.Prefixes, "prefix", ContentTypePrefix, func(o *CaniPrefix) (string, *ObjectMeta) { return o.Prefix, &o.ObjectMeta }),
		labelled(inv.IPAddresses, "IP address", ContentTypeIPAddress, func(o *CaniIPAddress) (string, *ObjectMeta) { return o.Address, &o.ObjectMeta }),
	)
	slices.SortFunc(objects, func(a, b LabelledObject) int {
		return strings.Compare(a.Kind+"\x00"+a.Name+"\x00"+a.ID.String(), b.Kind+"\x00"+b.Name+"\x00"+b.ID.String())
	})
	return objects
}

// labelled lists the records of one collection. describe returns a
// record's name and metadata.
func labelled[T any](records map[uuid.UUID]*T, kind, contentType string, describe func(*T) (string, *ObjectMeta)) []LabelledObject {
	objects := make([]LabelledObject, 0, len(records))
	for id, record := range records {
		if record == nil {
			continue
		}
		name, meta := describe(record)
		objects = append(objects, LabelledObject{
			Kind: kind, ContentType: contentType, ID: id, Name: name, Role: meta.Role, Status: meta.Status,
		})
	}
	return objects
}

// labelSet holds names by content type, each under its lower-cased form, so
// that a name is found whatever its case. The content type "" holds the
// names that apply to every content type, as a catalog entry that lists no
// content types does.
type labelSet map[string]map[string]string

// add records the name for the content type.
func (s labelSet) add(contentType, name string) {
	if s[contentType] == nil {
		s[contentType] = make(map[string]string)
	}
	s[contentType][strings.ToLower(name)] = name
}

// has reports whether the name is recorded for the content type or for
// every content type.
func (s labelSet) has(contentType, name string) bool {
	key := strings.ToLower(name)
	_, own := s[contentType][key]
	_, every := s[""][key]
	return own || every
}

// names returns the names recorded for the content type and for every
// content type, sorted.
func (s labelSet) names(contentType string) []string {
	var names []string
	for _, name := range s[contentType] {
		names = append(names, name)
	}
	for _, name := range s[""] {
		names = append(names, name)
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// registeredLabels indexes catalog entries by the content types they are
// registered for.
func registeredLabels(entries []MetadataEntry) labelSet {
	set := labelSet{}
	for _, entry := range entries {
		if len(entry.ContentTypes) == 0 {
			set.add("", entry.Name)
		}
		for _, contentType := range entry.ContentTypes {
			set.add(QualifyContentType(contentType), entry.Name)
		}
	}
	return set
}

// LabelCatalog is what an inventory knows of roles and statuses: the
// entries its metadata catalog registers, and the values its objects carry
// already. It judges a role or a status given to an object; the merge asks
// it of every provider's result, and a provider may ask it earlier, as it
// reads its source, to report a refusal where the value was written
// (Inventory.LabelCatalogAfter).
type LabelCatalog struct {
	roles, statuses         labelSet // registered in the catalog
	usedRoles, usedStatuses labelSet // carried by an object of the content type
}

// newLabelCatalog reads the catalog registered in metadata and the roles
// and statuses the objects of inUse carry. Either may be nil.
func newLabelCatalog(metadata *InventoryMetadata, inUse *Inventory) *LabelCatalog {
	catalog := &LabelCatalog{roles: labelSet{}, statuses: labelSet{}, usedRoles: labelSet{}, usedStatuses: labelSet{}}
	if metadata != nil {
		catalog.roles, catalog.statuses = registeredLabels(metadata.Roles), registeredLabels(metadata.Statuses)
	}
	if inUse == nil {
		return catalog
	}
	for _, object := range inUse.LabelledObjects() {
		if object.Role != "" {
			catalog.usedRoles.add(object.ContentType, object.Role)
		}
		if object.Status != "" {
			catalog.usedStatuses.add(object.ContentType, object.Status)
		}
	}
	return catalog
}

// Status judges a status for an object of the content type. A builtin
// status, one the catalog registers for the content type, and one an object
// of that content type already carries are known. Any other status is
// refused when the catalog registers statuses for the content type, and
// when it is one edit from a known status, which is a typing mistake far
// more often than a new status. Otherwise it is new to the inventory and
// accepted, with a notice.
func (c *LabelCatalog) Status(contentType, status string) (notice string, err error) {
	contentType = QualifyContentType(contentType)
	if status == "" || IsValidStatus(status) || c.statuses.has(contentType, status) || c.usedStatuses.has(contentType, status) {
		return "", nil
	}
	known := append(builtinStatusNames(), c.statuses.names(contentType)...)
	meant := didYouMean(status, append(known, c.usedStatuses.names(contentType)...))
	if len(c.statuses.names(contentType)) > 0 || meant != "" {
		reason := fmt.Sprintf("status %q is not a builtin status or a registered %s status%s", status, contentType, meant)
		return "", &LabelRefusal{Label: "status", Name: status, ContentType: contentType, reason: reason}
	}
	return fmt.Sprintf("new status %q for %s", status, contentType), nil
}

// Role judges a role for an object of the content type. A role the catalog
// registers for the content type, one an object of that content type
// already carries, and a well-known interface role are known. Any other
// role is refused when the catalog registers roles for the content type:
// the catalog then says which roles there are. With no such catalog there
// is nothing to check the role against, and it is accepted with a notice.
func (c *LabelCatalog) Role(contentType, role string) (notice string, err error) {
	contentType = QualifyContentType(contentType)
	if role == "" || c.roles.has(contentType, role) || c.usedRoles.has(contentType, role) {
		return "", nil
	}
	if contentType == ContentTypeInterface && ValidateInterfaceRole(role) == "" {
		return "", nil
	}
	registered := c.roles.names(contentType)
	meant := didYouMean(role, append(registered, c.usedRoles.names(contentType)...))
	if len(registered) > 0 {
		reason := fmt.Sprintf("role %q is not registered for %s%s", role, contentType, meant)
		return "", &LabelRefusal{Label: "role", Name: role, ContentType: contentType, reason: reason}
	}
	return fmt.Sprintf("new role %q for %s%s", role, contentType, meant), nil
}

// builtinStatusNames returns the names of the builtin statuses.
func builtinStatusNames() []string {
	names := make([]string, len(AllStatuses))
	for i, status := range AllStatuses {
		names[i] = string(status)
	}
	return names
}

// CheckLabels judges the role and the status given to an object of the
// content type ("dcim.device", "ipam.vlan", ...) against what the inventory
// knows: its metadata catalog, the builtin statuses and interface roles,
// and the values its objects of that content type already carry. It returns
// an error for a value the inventory refuses and a notice for each value
// that is new to it and accepted. An empty role or status is not judged.
func (inv *Inventory) CheckLabels(contentType, role, status string) (notices []string, err error) {
	catalog := newLabelCatalog(inv.Metadata, inv)
	roleNotice, roleErr := catalog.Role(contentType, role)
	statusNotice, statusErr := catalog.Status(contentType, status)
	for _, notice := range []string{roleNotice, statusNotice} {
		if notice != "" {
			notices = append(notices, notice)
		}
	}
	switch {
	case roleErr != nil && statusErr != nil:
		return notices, fmt.Errorf("%w; %w", roleErr, statusErr)
	case roleErr != nil:
		return notices, roleErr
	}
	return notices, statusErr
}
