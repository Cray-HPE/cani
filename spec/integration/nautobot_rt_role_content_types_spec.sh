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

# Export gives a role in Nautobot only the kinds of object that use it.
#
# A Nautobot role lists the content types of the objects that may use it.
# Export used to give every role it found the device and IPAM content types,
# and to create every missing role for devices, interfaces and IPAM, whatever
# used it, so a role registered for devices reached Nautobot listing four.
#
# Prerequisites:
#   - Nautobot running locally (make nautobot-up)
#   - RUN_EXTERNAL_TESTS=1 (make itest-nautobot)
#
# How to read the claims: role_content_types prints the content types
# Nautobot lists for a role, sorted and comma-joined, so a content type the
# export added that no object needs shows up in the comparison.
#
# Walkthrough:
#   a. Reset Nautobot, build the CLI fixture with every create_* key on and
#      register two roles in the catalog, as an operator would with
#      `add metadata role`: cani-rt-spine for devices, cani-rt-shared for
#      racks, devices and interfaces.
#   b. Create cani-rt-spine in Nautobot for dcim.device alone and give it to
#      rt-node-1. Give cani-rt-shared, which Nautobot does not hold, to the
#      rack, to rt-node-2 and to rt-node-2's Gig-E 1.
#   c. Export.
#   d. cani-rt-spine still lists dcim.device alone, and rt-node-1 carries it.
#   e. cani-rt-shared was created and extended for the rack, the device and
#      the interface that use it, and lists nothing else.

Describe 'INTEGRATION: Nautobot export role content types'

  Skip if 'SKIP_EXTERNAL_TESTS is set' [ "${SKIP_EXTERNAL_TESTS:-0}" = "1" ]
  Skip if 'Nautobot is not reachable' nautobot_unreachable

  # a-b. The fixture, the two registered roles, and the one Nautobot holds.
  prepare() {
    rt_begin && rt_reset && rt_build_inventory && rt_write_config &&
    rt_cani add metadata role cani-rt-spine --content-types dcim.device &&
    rt_cani add metadata role cani-rt-shared --content-types dcim.rack,dcim.device,dcim.interface &&
    rt_py create-role cani-rt-spine dcim.device &&
    rt_cani update device rt-node-1 --role cani-rt-spine &&
    rt_cani update device rt-node-2 --role cani-rt-shared &&
    rt_cani update rack rt-rack --role cani-rt-shared &&
    rt_cani update interface --device rt-node-2 --name 'Gig-E 1' --role cani-rt-shared
  }

  role_content_types() {
    nb_list "extras/roles/?name=$1" | python3 -c 'import json, sys; r = json.load(sys.stdin)["results"]; print(",".join(sorted(r[0]["content_types"])) if r else "absent")'
  }

  device_role() {
    nb_list "dcim/devices/?name=$1&depth=1" | python3 -c 'import json, sys; r = json.load(sys.stdin)["results"]; print((r[0].get("role") or {}).get("name", "none") if r else "absent")'
  }

  It 'starts from an empty Nautobot, a fresh fixture and one role Nautobot holds'
    When call prepare
    The status should equal 0
    The output should include 'created role cani-rt-spine: dcim.device'
    The stderr should include 'Added prefix 10.31.0.0/24'
  End

  # c. create_roles is on, the setting the old export widened roles under.
  It 'exports'
    When call rt_export
    The status should equal 0
    The output should include 'Created locations: 3'
  End

  # d. The reviewer's case: a role Nautobot lists for devices, given to a
  # device, keeps dcim.device alone.
  It 'leaves the content types of a role the devices may use alone'
    When call role_content_types cani-rt-spine
    The output should equal 'dcim.device'
  End

  It 'gives rt-node-1 that role'
    When call device_role rt-node-1
    The output should equal 'cani-rt-spine'
  End

  # e. Created for the rack, the first kind to use it, then given the device's
  # and the interface's content types, and none of IPAM's.
  It 'creates a missing role for the kinds of object that use it alone'
    When call role_content_types cani-rt-shared
    The output should equal 'dcim.device,dcim.interface,dcim.rack'
  End

End
