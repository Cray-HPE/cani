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

# ── add rack ────────────────────────────────────────────────────────

Describe 'cani alpha add rack'

  Describe 'valid slug'
    It 'adds a rack with a known slug'
      When call bin/cani alpha add rack hpe-48u-800mmx1200mm-g2-enterprise-shock-rack --config "$CANI_CONF"
      The status should equal 0
      The stderr should include 'Added rack'
      The stderr should include '1 rack(s) added'
    End
  End

  Describe 'invalid slug'
    It 'rejects an unknown slug'
      When call bin/cani alpha add rack nonexistent-slug
      The status should equal 1
      The stderr should include 'unknown rack slug or part number'
    End
  End

  # ── --role ──────────────────────────────────────────────────────
  # The role belongs in the rack's role field, where show, update and every
  # exporter read it, not in a provider's metadata.

  Describe '--role flag'
    Before 'setup_crud_env'

    # Prints "<role> <provider metadata role>" for each rack that has either,
    # straight from the datastore.
    rack_roles() {
      DS="$CANI_DS" python3 - <<'PY'
import json, os
with open(os.environ["DS"]) as fh:
    racks = json.load(fh)["racks"].values()
for rack in racks:
    buckets = (rack.get("providerMetadata") or {}).values()
    stray = [b.get("role") for b in buckets if isinstance(b, dict) and b.get("role")]
    if rack.get("role") or stray:
        print(rack.get("role"), stray)
PY
    }

    It 'stores the role in the role field and nowhere else'
      bin/cani alpha add rack hpe-48u-800mmx1200mm-g2-enterprise-shock-rack --name role-rack --role StorageRack --config "$CANI_CONF" >/dev/null 2>&1
      When call rack_roles
      The output should equal 'StorageRack []'
    End
  End

  # ── --location ──────────────────────────────────────────────────
  # A location holds what its own content types list, and otherwise what its
  # type holds. The rule is the one the sheet import and the Nautobot export
  # apply, whichever way the content types are spelled.

  Describe '--location'
    Before 'setup_crud_env'
    After 'teardown_test_env'

    add_location() {
      bin/cani alpha add location "$@" --config "$CANI_CONF" >/dev/null 2>&1
    }

    It 'places a rack where the content types list racks'
      add_location section --name row-a --content-types dcim.rack,dcim.device
      When call bin/cani alpha add rack hpe-48u-800mmx1200mm-g2-enterprise-shock-rack --name rack-a --location row-a --config "$CANI_CONF"
      The status should equal 0
      The stderr should include 'Added rack'
    End

    It 'places a rack in a level, which holds racks and devices'
      add_location level --name hall-a
      When call bin/cani alpha add rack hpe-48u-800mmx1200mm-g2-enterprise-shock-rack --name rack-a --location hall-a --config "$CANI_CONF"
      The status should equal 0
      The stderr should include 'Added rack'
    End

    It 'refuses a rack where the content types list none'
      add_location section --name store --content-types module
      When call bin/cani alpha add rack hpe-48u-800mmx1200mm-g2-enterprise-shock-rack --name rack-a --location store --config "$CANI_CONF"
      The status should equal 1
      The stderr should include 'location "store" (section) does not hold racks: its content types allow modules only'
    End
  End

End
