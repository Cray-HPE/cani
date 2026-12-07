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

# ── update rack ─────────────────────────────────────────────────────

Describe 'cani alpha update rack'
  Before 'setup_crud_env'

  Describe 'valid name'
    It 'updates a rack by name'
      When call bin/cani alpha update rack test-rack --description "updated description" --config "$CANI_CONF"
      The status should equal 0
      The stderr should include 'Updated rack'
    End
  End

  Describe 'invalid name'
    It 'rejects an unknown name'
      When call bin/cani alpha update rack nonexistent-name --description "x" --config "$CANI_CONF"
      The status should equal 1
      The stderr should include 'no item found matching'
    End
  End

  # ── --u-height flag ─────────────────────────────────────────────

  Describe '--u-height'
    It 'updates the rack height'
      When call bin/cani alpha update rack test-rack --u-height 48 --config "$CANI_CONF"
      The status should equal 0
      The stderr should include 'Updated rack'
    End
  End

  # ── --location flag (re-parenting) ─────────────────────────────

  Describe '--location'
    It 're-parents a rack to a different location'
      When call bin/cani alpha update rack test-rack --location removable-location --config "$CANI_CONF"
      The status should equal 0
      The stderr should include 'Updated rack'
    End

    It 'refuses a location that does not hold racks'
      bin/cani alpha add location section --name store --content-types module --config "$CANI_CONF" >/dev/null 2>&1
      When call bin/cani alpha update rack test-rack --location store --config "$CANI_CONF"
      The status should equal 1
      The stderr should include 'location "store" (section) does not hold racks: its content types allow modules only'
    End
  End

End
