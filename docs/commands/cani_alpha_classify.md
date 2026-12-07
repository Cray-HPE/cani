## cani alpha classify

Classify unclassified devices in the inventory

### Synopsis

Scan the local inventory for devices that have no type from the hardware
library, which is every device with no device type slug, and interactively
assign one. Such a device has no model, or keeps a model the library does
not know: a free-text label from a sheet or a bill of materials. Its name,
model, hardware type, manufacturer and role rank the suggested types.

Examples:
  # Interactively classify all unclassified devices
  cani alpha classify

  # Auto-accept suggestions with score >= 90
  cani alpha classify --auto

  # Only classify devices matching a name pattern
  cani alpha classify --filter "ncn-.*"

```
cani alpha classify [flags]
```

### Options

```
      --auto             Auto-accept top suggestion if score >= threshold
      --auto-score int   Minimum score for --auto acceptance (0-100) (default 90)
      --filter string    Regex filter on device name
  -h, --help             help for classify
```

### Options inherited from parent commands

```
      --config string         config file (default $XDG_CONFIG_HOME/cani/cani.yml)
      --datastore string      datastore type (json, postgres) (default "json")
      --debug                 enable debug mode
      --strict                require a resolved device type (slug) for all devices (default true)
      --types-dirs strings    local directories with additional hardware types
      --types-repo-pull       pull latest changes from types repos on startup
      --types-repos strings   git repo URLs with additional hardware types
```

### SEE ALSO

* [cani alpha](cani_alpha.md)	 - Run commands that are considered unstable.

