# Adding Hardware

Systems change over time and adding hardware is often needed to expand the available resources. The `add` command supports locations, racks, devices, modules, and cables.

## Add A Location

```shell
# List the location types
cani alpha add location --list-supported-types

# Add a data center, a level in it, and a section on that level
cani alpha add location dc --name my-datacenter
cani alpha add location level --name level-1 --parent my-datacenter
cani alpha add location section --name row-a --parent level-1
```

### What A Location Holds

A location holds racks, devices that stand outside a rack, and spare modules only when its content types list them. A new location starts with the content types of its type:

| Location type | Holds |
|---|---|
| `dc` | racks, devices |
| `level` | racks, devices |
| `section` | racks, devices, modules |

`--content-types` gives a location a list of its own, which then says everything the location holds:

```shell
# A store room that holds spare modules and nothing else
cani alpha add location section --name store --parent level-1 --content-types module
```

Hardware placed at a location that does not hold it is refused:

```text
Error: failed to add module: location "level-1" (level) does not hold modules: its content types allow racks and devices
```

The rule is the same for `add`, `update`, every import and the Nautobot export:

- A location that lists content types holds exactly those.
- A location that lists none holds what its type holds.
- A location of a type the library does not define, as an import from another system may bring, holds anything.

A device mounted in a rack is held by the rack and a module installed in a device by the device, so neither is checked against the location. `rack` and `dcim.rack` are the same content type; the inventory stores the second form.

Hardware that was already at a location that does not hold it stays where it is.

## Add A Rack

```shell
# List available rack types
cani alpha add rack --list-supported-types

# Add a rack, accepting recommended values
cani alpha add rack hpe-48u-800mmx1200mm-g2-enterprise-shock-rack --auto --accept
```

## Add A Device

```shell
# List available device types
cani alpha add device --list-supported-types

# Add a compute blade into a rack
cani alpha add device hpe-crayex-ex420-compute-blade --auto --accept
```

## Add A Module

```shell
# Add a module into a device
cani alpha add module hpe-crayex-ex420-gpu-module --auto --accept
```

## Show The Inventory

Recent additions can be viewed with the `show` command:

```shell
# Show all racks
cani alpha show rack

# Show all devices
cani alpha show device
```
