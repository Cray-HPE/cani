#!/usr/bin/env sh
#
# MIT License
#
# (C) Copyright 2023-2024 Hewlett Packard Enterprise Development LP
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
Describe 'INTEGRATION:'

It 'migrates a 0.4.x config to the current format'
	BeforeCall 'setup_migration_env cani_0.4.x.yml'
	When call bin/cani alpha --config "$CANI_CONF"
	The status should equal 0
	The stdout should be present
	The stderr should include 'Migrated legacy config'
	The file "$CANI_CONF" should be exist
	The file "$CANI_CONF.canisave" should be exist
	The contents of file "$CANI_CONF" should include 'providers:'
	The contents of file "$CANI_CONF" should include 'csm:'
	# The 0.4.x fixture names no datastore, so the migrated config names none
	# and the default in the data directory applies.
	The contents of file "$CANI_CONF" should not include 'datastore:'
	The contents of file "$CANI_CONF" should include 'use_simulation'
	The contents of file "$CANI_CONF" should include 'provider_host'
	The contents of file "$CANI_CONF" should include '_legacy:'
	The contents of file "$CANI_CONF" should not include 'session:'
	The contents of file "$CANI_CONF" should not include 'domains:'
End

End
