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
package nautobot

import (
	"fmt"

	"github.com/Cray-HPE/cani/internal/config"
	"github.com/Cray-HPE/cani/pkg/provider/nautobot/export"
)

// keyDefaultPlatforms is the config key of the manufacturer platform map.
const keyDefaultPlatforms = "default_platforms"

// builtinDefaultPlatforms is the manufacturer platform map an export uses
// until the config file sets one: the operating system each switch vendor
// ships. HPE is not a key because HPE also makes servers; the HPE Aruba CX
// device types declare their platform themselves.
func builtinDefaultPlatforms() map[string]string {
	return map[string]string{
		"Aruba":                "AOS-CX",
		"HPE Aruba":            "AOS-CX",
		"HPE Aruba Networking": "AOS-CX",
		"Juniper":              "Junos OS",
		"Mellanox":             "Cumulus Linux",
		"NVIDIA":               "Cumulus Linux",
	}
}

// platformDefaults returns the export's manufacturer platform map: the
// config file's default_platforms when the file sets the key, which replaces
// the built-in map, and the built-in map otherwise.
func (p *Nautobot) platformDefaults() (export.PlatformDefaults, error) {
	configured := p.Options.DefaultPlatforms
	if raw, ok := config.GetNestedValue(providerSlug, keyDefaultPlatforms); ok {
		parsed, err := platformMapFromConfig(raw)
		if err != nil {
			return nil, err
		}
		configured = parsed
	}
	return export.NewPlatformDefaults(configured)
}

// platformMapFromConfig reads default_platforms as the config file holds it.
// A key with no value is an empty map; a value that is not a map, and an
// entry whose platform is not text, are refused by name.
func platformMapFromConfig(raw any) (map[string]string, error) {
	if raw == nil {
		return map[string]string{}, nil
	}
	entries, ok := raw.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%s: want a map of manufacturer to platform, got %T", keyDefaultPlatforms, raw)
	}
	platforms := make(map[string]string, len(entries))
	for manufacturer, value := range entries {
		platform, ok := value.(string)
		if !ok {
			return nil, fmt.Errorf("%s.%s: want a platform name, got %T", keyDefaultPlatforms, manufacturer, value)
		}
		platforms[manufacturer] = platform
	}
	return platforms, nil
}
