/*
 *
 *  MIT License
 *
 *  (C) Copyright 2023-2024 Hewlett Packard Enterprise Development LP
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
package export

// ExporterOpts holds export-specific runtime options.
type ExporterOpts struct {
	DefaultLocation     string
	DefaultRole         string
	DefaultStatus       string
	Merge               bool
	DryRun              bool
	Strict              bool
	CreateDeviceTypes   bool
	CreateLocationTypes bool
	CreateModuleTypes   bool
	CreateLocations     bool
	CreateStatuses      bool
	CreateRoles         bool
	// ProviderMetadataFields are the provider-metadata keys an export sends
	// as custom fields. Provider metadata is otherwise not exported.
	ProviderMetadataFields []ProviderMetadataField
	// DefaultPlatforms maps a manufacturer to the platform sent for a switch
	// or unclassified device of that manufacturer that records none.
	DefaultPlatforms PlatformDefaults
}

// Exporter orchestrates the Nautobot export pipeline.
// It holds the API client, lookup cache, and export options.
type Exporter struct {
	Client  *NautobotClient
	Cache   *LookupCache
	Options *ExporterOpts
}

// customFields returns the custom-field projection the export options ask
// for.
func (e *Exporter) customFields() customFieldProjection {
	if e == nil || e.Options == nil {
		return nil
	}
	return e.Options.ProviderMetadataFields
}

// NewExporter creates a new Exporter with the given client, cache and options.
func NewExporter(client *NautobotClient, cache *LookupCache, opts *ExporterOpts) *Exporter {
	return &Exporter{
		Client:  client,
		Cache:   cache,
		Options: opts,
	}
}
