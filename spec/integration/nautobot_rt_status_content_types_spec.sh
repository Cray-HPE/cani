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

# Export gives a status in Nautobot only the kinds of object that use it.
#
# A Nautobot status lists the content types of the objects that may use it.
# Export used to give every status it found the device, module, rack and IPAM
# content types, and to create every missing status for those six, whatever
# used it. A status Nautobot listed for cables alone came out listing seven,
# and a location given a status the export had to create was refused, because
# the six left locations out.
#
# Prerequisites:
#   - Nautobot running locally (make nautobot-up)
#   - RUN_EXTERNAL_TESTS=1 (make itest-nautobot)
#
# How to read the claims: status_content_types prints the content types
# Nautobot lists for a status, sorted and comma-joined, so a content type the
# export added that no object needs shows up in the comparison.
#
# Walkthrough:
#   a. Reset Nautobot, build the CLI fixture with every create_* key on and
#      register two statuses in the catalog, as an operator would with
#      `add metadata status`: cani-rt-held for devices, cani-rt-shared for
#      locations, racks and devices.
#   b. Create cani-rt-held in Nautobot for dcim.device alone and give it to
#      rt-node-1. Give cani-rt-shared, which Nautobot does not hold, to a new
#      location (rt-annex), to the rack and to rt-node-2. Note what Nautobot
#      lists for Connected, the status of the fixture's cable.
#   c. Export.
#   d. cani-rt-held still lists dcim.device alone, and rt-node-1 carries it.
#   e. cani-rt-shared was created for the location, the first object to use
#      it, then given the rack's and the device's content types, and lists
#      nothing else. The location exists and carries it.
#   f. Connected lists what it listed before the export.

Describe 'INTEGRATION: Nautobot export status content types'

  Skip if 'SKIP_EXTERNAL_TESTS is set' [ "${SKIP_EXTERNAL_TESTS:-0}" = "1" ]
  Skip if 'Nautobot is not reachable' nautobot_unreachable

  status_content_types() {
    nb_list "extras/statuses/?name=$1" | python3 -c 'import json, sys; r = json.load(sys.stdin)["results"]; print(",".join(sorted(r[0]["content_types"])) if r else "absent")'
  }

  # object_status ENDPOINT NAME: the status an object carries, by name.
  object_status() {
    nb_list "$1/?name=$2&depth=1" | python3 -c 'import json, sys; r = json.load(sys.stdin)["results"]; print((r[0].get("status") or {}).get("name", "none") if r else "absent")'
  }

  # a-b. The fixture, the two registered statuses, the one Nautobot holds, and
  # a mark of what Connected lists.
  prepare() {
    rt_begin && rt_reset && rt_build_inventory && rt_write_config &&
    rt_cani add metadata status cani-rt-held --content-types dcim.device &&
    rt_cani add metadata status cani-rt-shared --content-types dcim.location,dcim.rack,dcim.device &&
    rt_py create-status cani-rt-held dcim.device &&
    rt_cani update device rt-node-1 --status cani-rt-held &&
    rt_cani update device rt-node-2 --status cani-rt-shared &&
    rt_cani update rack rt-rack --status cani-rt-shared &&
    rt_cani add location section --name rt-annex --parent rt-level --status cani-rt-shared &&
    status_content_types Connected >"$RT_DIR/connected.mark"
  }

  # Print "Connected unchanged" or the two lists (exit 1).
  connected_unchanged() {
    _now=$(status_content_types Connected)
    if [ "$(cat "$RT_DIR/connected.mark")" = "$_now" ]; then
      echo 'Connected unchanged'
    else
      printf 'Connected changed: %s -> %s\n' "$(cat "$RT_DIR/connected.mark")" "$_now"
      return 1
    fi
  }

  It 'starts from an empty Nautobot, a fresh fixture and one status Nautobot holds'
    When call prepare
    The status should equal 0
    The output should include 'created status cani-rt-held: dcim.device'
    The stderr should include 'Added prefix 10.31.0.0/24'
  End

  # c. create_statuses is on, the setting the old export widened statuses
  # under. The fourth location is the one that carries cani-rt-shared.
  It 'exports'
    When call rt_export
    The status should equal 0
    The output should include 'Created locations: 4'
  End

  # d. A status Nautobot lists for devices, given to a device, keeps
  # dcim.device alone.
  It 'leaves the content types of a status the devices may use alone'
    When call status_content_types cani-rt-held
    The output should equal 'dcim.device'
  End

  It 'gives rt-node-1 that status'
    When call object_status dcim/devices rt-node-1
    The output should equal 'cani-rt-held'
  End

  # e. Created for the location, the first kind to use it, then given the
  # rack's and the device's content types, and none of IPAM's.
  It 'creates a missing status for the kinds of object that use it alone'
    When call status_content_types cani-rt-shared
    The output should equal 'dcim.device,dcim.location,dcim.rack'
  End

  # The old export created the status without dcim.location, and Nautobot
  # refused the location that named it.
  It 'gives the new location that status'
    When call object_status dcim/locations rt-annex
    The output should equal 'cani-rt-shared'
  End

  # f. The cable is Connected, and Connected already lists cables.
  It 'leaves a status Nautobot ships as it was'
    When call connected_unchanged
    The status should equal 0
    The output should equal 'Connected unchanged'
  End

End
