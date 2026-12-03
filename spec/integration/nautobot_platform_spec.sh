#!/usr/bin/env sh
#
# MIT License
#
# (C) Copyright 2026 Hewlett Packard Enterprise Development LP
#
# Permission is hereby granted, free of charge, to any person obtaining a
# copy of this software and associated documentation files (the "Software"),
# to deal in the Software without restriction, including without limitation
# the rights to use, copy, modify, merge, publish, distribute, sublicense,
# and/or sell copies of the Software, and to permit persons to whom the
# Software is furnished to do so, subject to the following conditions:
#
# The above copyright notice and this permission notice shall be included
# in all copies or substantial portions of the Software.
#
# THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
# IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
# FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL
# THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR
# OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE,
# ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR
# OTHER DEALINGS IN THE SOFTWARE.
#

# Integration test: `cani export nautobot` gives each switch its platform.
#
# Prerequisites:
#   - Nautobot running locally (make nautobot-up)
#   - RUN_EXTERNAL_TESTS=1
#
# Test flow:
#   1. Purge DCIM objects, platforms included, and build an inventory with the
#      CLI. A local type library stands in for the netbox library, whose types
#      carry no `type`: an NVIDIA SN2100 tray holding two SN2100 switches, one
#      given --platform "Cumulus Linux 5.9", and a Juniper QFX. An Aruba 8325
#      comes from the embedded library, whose type declares AOS-CX.
#   2. Export. Each switch carries its platform: AOS-CX from the Aruba type,
#      Cumulus Linux and Junos OS from the manufacturer map, the switch's own
#      Cumulus Linux 5.9. The tray holds devices in bays, so it has none. Each
#      platform is created with no manufacturer, which Nautobot would read as
#      a limit on the device types that may use it.
#   3. Export again: every platform is reused and none is created.
#   4. Set a leaf's platform in Nautobot by hand and change the QFX's in the
#      inventory, then export with --merge: the hand-set platform stays, since
#      the leaf only has its manufacturer's default, and the QFX's arrives.
#   5. Give the QFX a platform Nautobot limits to HPE's device types and export
#      with --merge twice: each run leaves the platform off and counts it, and
#      neither writes the QFX, which keeps the platform it had.
#   6. Import into an empty datastore: each device records the platform
#      Nautobot holds.

Describe 'INTEGRATION: Nautobot device platforms'

  nautobot_unreachable() {
    ! curl -sf -H "Authorization: Token ${NAUTOBOT_TOKEN}" \
      "${NAUTOBOT_URL}/status/" >/dev/null 2>&1
  }

  Skip if 'SKIP_EXTERNAL_TESTS is set' [ "${SKIP_EXTERNAL_TESTS:-0}" = "1" ]
  Skip if 'Nautobot is not reachable' nautobot_unreachable

  TYPES_DIR="${CANI_DIR}/platform-types"

  # --- helpers available inside this Describe scope ---

  cani_cfg() { cani alpha "$@" --config "$CANI_CONF" --types-dirs "$TYPES_DIR"; }

  # Device types as the netbox library writes them: no `type`, so only the
  # manufacturer and the bays decide whether a default platform applies.
  write_types() {
    mkdir -p "$TYPES_DIR/device-types/NVIDIA" "$TYPES_DIR/device-types/Juniper"
    cat >"$TYPES_DIR/device-types/NVIDIA/spec-sn2100-tray.yaml" <<'YAML'
manufacturer: NVIDIA
model: Spec SN2100 Dual Chassis
slug: spec-nvidia-sn2100-tray
u_height: 1
subdevice_role: parent
device-bays:
  - name: Bay 1
  - name: Bay 2
YAML
    cat >"$TYPES_DIR/device-types/NVIDIA/spec-sn2100.yaml" <<'YAML'
manufacturer: NVIDIA
model: Spec SN2100
slug: spec-nvidia-sn2100
u_height: 0
subdevice_role: child
interfaces:
  - name: swp1
    type: 100gbase-x-qsfp28
YAML
    cat >"$TYPES_DIR/device-types/Juniper/spec-qfx.yaml" <<'YAML'
manufacturer: Juniper
model: Spec QFX
slug: spec-juniper-qfx
u_height: 1
interfaces:
  - name: et-0/0/0
    type: 100gbase-x-qsfp28
YAML
  }

  build_inventory() {
    write_types &&
    cani_cfg add location dc --name plat-dc &&
    cani_cfg add location level --name plat-level --parent plat-dc &&
    cani_cfg add location section --name plat-section --parent plat-level &&
    cani_cfg add rack hpe-42u-800mmx1200mm-g2-enterprise-shock-rack \
      --location plat-section --name plat-rack &&
    cani_cfg add device hpe-aruba-8325-32c --rack plat-rack --position 10 --name plat-aruba &&
    cani_cfg add device spec-nvidia-sn2100-tray --rack plat-rack --position 12 --name plat-tray &&
    cani_cfg add device spec-nvidia-sn2100 --parent plat-tray --name plat-leaf-a &&
    cani_cfg add device spec-nvidia-sn2100 --parent plat-tray --bay "Bay 2" --name plat-leaf-b \
      --platform "Cumulus Linux 5.9" &&
    cani_cfg add device spec-juniper-qfx --rack plat-rack --position 14 --name plat-qfx
  }

  build_fixture() {
    python3 "$FIXTURES/nautobot/purge_nautobot_dcim.py" && build_inventory
  }

  run_export() { cani_cfg export nautobot "$@" 2>&1; }

  # Print "<device>=<platform>" for the fixture's devices in Nautobot, sorted.
  nb_device_platforms() {
    nb_list "dcim/devices/?name__isw=plat-&depth=1&limit=50" | python3 -c "
import json, sys
devices = json.load(sys.stdin)['results']
print(','.join(sorted(d['name'] + '=' + ((d.get('platform') or {}).get('name') or '') for d in devices)))
"
  }

  # Print "<platform>=<manufacturer>" for every platform Nautobot holds, sorted.
  nb_platforms() {
    nb_list "dcim/platforms/?depth=1&limit=100" | python3 -c "
import json, sys
platforms = json.load(sys.stdin)['results']
print(','.join(sorted(p['name'] + '=' + ((p.get('manufacturer') or {}).get('name') or '') for p in platforms)))
"
  }

  # Create a platform Nautobot limits to <manufacturer>'s device types.
  nb_limited_platform() {
    _maker=$(nb_list "dcim/manufacturers/?name=$2" | python3 -c "import json, sys; print(json.load(sys.stdin)['results'][0]['id'])") &&
    nb_create dcim/platforms/ "{\"name\": \"$1\", \"manufacturer\": {\"id\": \"${_maker}\"}}" >/dev/null
  }

  # Give a Nautobot device a new platform by hand, as an operator would.
  nb_set_platform() {
    _platform=$(nb_create dcim/platforms/ "{\"name\": \"$2\"}" | python3 -c "import json, sys; print(json.load(sys.stdin)['id'])") &&
    _device=$(nb_list "dcim/devices/?name=$1" | python3 -c "import json, sys; print(json.load(sys.stdin)['results'][0]['id'])") &&
    curl -sf -X PATCH -H "Authorization: Token ${NAUTOBOT_TOKEN}" -H "Content-Type: application/json" \
      -d "{\"platform\": {\"id\": \"${_platform}\"}}" "${NAUTOBOT_URL}/dcim/devices/${_device}/" >/dev/null
  }

  # Import into a fresh datastore, keeping the exported one aside.
  import_fresh() {
    mv "$CANI_DS" "$CANI_DS.exported" &&
    cani_cfg import nautobot --no-color </dev/null 2>&1
  }

  # Print "<device>=<platform>" for the fixture's devices in the datastore.
  cani_device_platforms() {
    DS="$CANI_DS" python3 -c "
import json, os
devices = json.load(open(os.environ['DS'])).get('devices', {}).values()
print(','.join(sorted(d['name'] + '=' + d.get('platform', '') for d in devices if d['name'].startswith('plat-'))))
"
  }

  Describe 'fixture'
    It 'purges Nautobot and builds switches from typed and untyped device types'
      BeforeCall setup_nautobot_env
      When call build_fixture
      The status should equal 0
      The output should include 'Purge complete'
      The stderr should include 'in bay "Bay 2"'
    End
  End

  Describe 'export'
    It 'sends two switches their manufacturer default'
      When call run_export
      The status should equal 0
      The output should include "Devices sent their manufacturer's default platform: 2"
      The output should not include 'platforms not sent'
    End

    It 'gives each switch its platform and the tray none'
      When call nb_device_platforms
      The output should equal 'plat-aruba=AOS-CX,plat-leaf-a=Cumulus Linux,plat-leaf-b=Cumulus Linux 5.9,plat-qfx=Junos OS,plat-tray='
    End

    It 'creates each platform once and limits none to a manufacturer'
      When call nb_platforms
      The output should equal 'AOS-CX=,Cumulus Linux 5.9=,Cumulus Linux=,Junos OS='
    End

    It 'reuses every platform on a second export'
      When call run_export
      The status should equal 0
      The output should not include 'Created platform'
    End
  End

  Describe 'merge'
    It 'keeps a platform set by hand and sends one changed in the inventory'
      nb_set_platform plat-leaf-a SONiC
      cani_cfg update device plat-qfx --platform "Junos OS Evolved" >/dev/null 2>&1
      When call run_export --merge
      The status should equal 0
      The output should include 'Created platform: Junos OS Evolved'
    End

    It 'shows the hand-set platform and the changed one in Nautobot'
      When call nb_device_platforms
      The output should equal 'plat-aruba=AOS-CX,plat-leaf-a=SONiC,plat-leaf-b=Cumulus Linux 5.9,plat-qfx=Junos OS Evolved,plat-tray='
    End

    It 'leaves off a platform limited to another manufacturer and counts it'
      nb_limited_platform cani-spec-hpe-only HPE
      cani_cfg update device plat-qfx --platform cani-spec-hpe-only >/dev/null 2>&1
      When call run_export --merge
      The status should equal 0
      The output should include "limited to another manufacturer's device types"
      The output should include 'Device platforms not sent: 1'
      The output should not include 'Updated device: plat-qfx'
    End

    It 'counts it again on the next --merge without writing the device'
      When call run_export --merge
      The status should equal 0
      The output should include 'Device platforms not sent: 1'
      The output should not include 'Updated device: plat-qfx'
    End

    It 'keeps the platform Nautobot accepted on that device'
      When call nb_device_platforms
      The output should equal 'plat-aruba=AOS-CX,plat-leaf-a=SONiC,plat-leaf-b=Cumulus Linux 5.9,plat-qfx=Junos OS Evolved,plat-tray='
    End
  End

  Describe 'import'
    It 'imports into an empty datastore'
      When call import_fresh
      The status should equal 0
      The output should include 'Recorded 4 device platforms'
    End

    It 'records the platform Nautobot holds on each device'
      When call cani_device_platforms
      The output should equal 'plat-aruba=AOS-CX,plat-leaf-a=SONiC,plat-leaf-b=Cumulus Linux 5.9,plat-qfx=Junos OS Evolved,plat-tray='
    End
  End
End
