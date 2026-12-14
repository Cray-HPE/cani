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

# Where cani keeps its files.
#
# Every example runs cani with an emptied environment and a throw-away home
# directory, so the files of whoever runs the suite are never read or written.
# CANI_TYPES_REPOS is set empty so that no example clones a types repository.
#
# What the examples pin down:
#   config directory   CANI_CONFIG_HOME, CANI_HOME, $XDG_CONFIG_HOME/cani,
#                      ~/.config/cani
#   data directory     CANI_DATA_HOME, CANI_HOME, $XDG_DATA_HOME/cani,
#                      ~/.local/share/cani
#   config file        --config, else cani.yml in the config directory
#   datastore          --datastore-path, else the config file's absolute
#                      datastore: value, else canidb.json in the data directory
# and that a config left in ~/.cani by an earlier release stops a command
# instead of being silently replaced by a new, empty one.
#
# The legacy examples start from the files an earlier release leaves behind,
# written by hand or copied from the legacy fixtures. No earlier release is
# run, so what such a binary does on a host that also has this one is covered
# only as far as the files it leaves.

CANI_BIN="${CANI_BIN:-$SHELLSPEC_PROJECT_ROOT/bin/cani}"

#shellcheck disable=SC2317
run_cani() { env -i PATH="$PATH" CANI_TYPES_REPOS= "$@"; }

#shellcheck disable=SC2317
mk_home() { mktemp -d "${SHELLSPEC_TMPBASE:-${TMPDIR:-/tmp}}/cani-xdg.XXXXXX"; }

#shellcheck disable=SC2317
exists() { if [ -e "$1" ]; then printf 'True'; else printf 'False'; fi; }

#shellcheck disable=SC2317
has_key() { if grep -q "^$2:" "$1" 2>/dev/null; then printf 'True'; else printf 'False'; fi; }

#shellcheck disable=SC2317
mentions() { if grep -qi -- "$2" "$1" 2>/dev/null; then printf 'True'; else printf 'False'; fi; }

#shellcheck disable=SC2317
unchanged() { if [ "$(cksum <"$1")" = "$2" ]; then printf 'True'; else printf 'False'; fi; }

#shellcheck disable=SC2317
count_files() { find "$1" -name "$2" | wc -l | tr -d ' '; }

#shellcheck disable=SC2317
is_empty() { if [ -z "$(ls -A "$1")" ]; then printf 'True'; else printf 'False'; fi; }

# visible TAG ENV... reports whether a tag is in the inventory cani reads with
# the given environment.
#shellcheck disable=SC2317
visible() {
  _tag=$1; shift
  if run_cani "$@" "$CANI_BIN" alpha show metadata tag 2>/dev/null | grep -q -- "$_tag"; then
    printf 'True'
  else
    printf 'False'
  fi
}

# seed_legacy_inventory HOME leaves an inventory that holds the tag LEGACY at
# ~/.cani/canidb.json, where releases up to 0.6 kept it.
#shellcheck disable=SC2317
seed_legacy_inventory() {
  mkdir -p "$1/.cani"
  run_cani HOME="$1" "$CANI_BIN" --config "$1/seed.yml" \
    --datastore-path "$1/.cani/canidb.json" alpha add metadata tag LEGACY >/dev/null 2>&1
  rm -f "$1/seed.yml"
}

# seed_legacy HOME [DATASTORE] leaves ~/.cani as a release up to 0.6 did: that
# inventory, and next to it a config with a provider setting and a datastore
# path. The path defaults to the relative one those releases wrote.
#shellcheck disable=SC2317
seed_legacy() {
  seed_legacy_inventory "$1"
  printf 'providers:\n  nautobot:\n    url: https://legacy.example\ndatastore: %s\n' "${2:-.cani/canidb.json}" >"$1/.cani/cani.yml"
}

# run_printed_commands FILE runs the mkdir and mv commands an error printed,
# exactly as printed.
#shellcheck disable=SC2317
run_printed_commands() { grep -E '^  (mkdir|mv) ' "$1" | sh; }

# mk_clone DIR SLUG makes DIR look like the clone of a types repository that
# holds one device type.
#shellcheck disable=SC2317
mk_clone() {
  mkdir -p "$1/.git" "$1/device-types/acme"
  printf 'manufacturer: Acme\nmodel: %s\nslug: %s\nu_height: 1\nhardware-type: node\n' "$2" "$2" >"$1/device-types/acme/$2.yaml"
}

# ---------- defaults ----------

#shellcheck disable=SC2317
fresh_install_summary() {
  _h=$(mk_home)
  run_cani HOME="$_h" "$CANI_BIN" alpha add metadata tag FRESH >/dev/null 2>&1
  printf 'exit=%s\n' "$?"
  printf 'config_in_config_dir=%s\n' "$(exists "$_h/.config/cani/cani.yml")"
  printf 'datastore_in_data_dir=%s\n' "$(exists "$_h/.local/share/cani/canidb.json")"
  printf 'legacy_dir_created=%s\n' "$(exists "$_h/.cani")"
  printf 'datastore_key_written=%s\n' "$(has_key "$_h/.config/cani/cani.yml" datastore)"
  printf 'tag_visible=%s\n' "$(visible FRESH HOME="$_h")"
}

# ---------- a config left in ~/.cani ----------

#shellcheck disable=SC2317
legacy_stop_summary() {
  _h=$(mk_home)
  seed_legacy "$_h"
  _cfg=$(cksum <"$_h/.cani/cani.yml")
  _ds=$(cksum <"$_h/.cani/canidb.json")
  run_cani HOME="$_h" XDG_CONFIG_HOME="$_h/.config" "$CANI_BIN" alpha add metadata tag ONE >/dev/null 2>"$_h/stderr1"
  printf 'exit_with_xdg_config_home=%s\n' "$?"
  run_cani HOME="$_h" "$CANI_BIN" alpha add metadata tag TWO >/dev/null 2>"$_h/stderr2"
  printf 'exit_without=%s\n' "$?"
  printf 'error_prints_move=%s%s\n' "$(mentions "$_h/stderr1" "mv '$_h/.cani/cani.yml'")" "$(mentions "$_h/stderr2" "mv '$_h/.cani/cani.yml'")"
  printf 'new_dirs_created=%s%s\n' "$(exists "$_h/.config")" "$(exists "$_h/.local")"
  printf 'config_files=%s\n' "$(count_files "$_h" cani.yml)"
  printf 'legacy_config_unchanged=%s\n' "$(unchanged "$_h/.cani/cani.yml" "$_cfg")"
  printf 'legacy_datastore_unchanged=%s\n' "$(unchanged "$_h/.cani/canidb.json" "$_ds")"
}

# legacy_move_summary DATASTORE runs the commands the error prints, exactly as
# printed, and looks for the old inventory and provider setting afterwards.
#shellcheck disable=SC2317
legacy_move_summary() {
  _h=$(mk_home)
  seed_legacy "$_h" "$1"
  run_cani HOME="$_h" "$CANI_BIN" alpha show metadata tag >/dev/null 2>"$_h/stderr"
  run_printed_commands "$_h/stderr"
  printf 'commands_ran=%s\n' "$?"
  printf 'old_inventory_visible=%s\n' "$(visible LEGACY HOME="$_h")"
  printf 'provider_setting_kept=%s\n' "$(mentions "$_h/.config/cani/cani.yml" legacy.example)"
  printf 'datastore_in_data_dir=%s\n' "$(exists "$_h/.local/share/cani/canidb.json")"
  printf 'relative_datastore_key_left=%s\n' "$(has_key "$_h/.config/cani/cani.yml" datastore)"
}

#shellcheck disable=SC2317
legacy_named_config_summary() {
  _h=$(mk_home)
  seed_legacy "$_h"
  mkdir -p "$_h/proj"
  run_cani HOME="$_h" "$CANI_BIN" --config "$_h/proj/cani.yml" alpha add metadata tag PROJ >/dev/null 2>&1
  printf 'exit=%s\n' "$?"
  printf 'named_config_created=%s\n' "$(exists "$_h/proj/cani.yml")"
}

#shellcheck disable=SC2317
legacy_cani_home_summary() {
  _h=$(mk_home)
  seed_legacy "$_h" "$1"
  printf 'old_inventory_visible=%s\n' "$(visible LEGACY HOME="$_h" CANI_HOME="$_h/.cani")"
  printf 'new_dirs_created=%s%s\n' "$(exists "$_h/.config")" "$(exists "$_h/.local")"
  printf 'datastore_key_now_absolute=%s\n' "$(grep -c "^datastore: $_h/.cani/canidb.json" "$_h/.cani/cani.yml")"
}

# The old config names its datastore by a full path inside ~/.cani, as configs
# written before 0.6 and the ones migrated from them do.
#shellcheck disable=SC2317
legacy_full_path_summary() {
  _h=$(mk_home)
  seed_legacy_inventory "$_h"
  printf 'providers:\n  nautobot:\n    url: https://legacy.example\ndatastore: %s/.cani/canidb.json\n' "$_h" >"$_h/.cani/cani.yml"
  run_cani HOME="$_h" "$CANI_BIN" alpha show metadata tag >/dev/null 2>"$_h/stderr"
  printf 'first_run_exit=%s\n' "$?"
  printf 'error_moves_datastore=%s\n' "$(mentions "$_h/stderr" "mv '$_h/.cani/canidb.json'")"
  run_printed_commands "$_h/stderr"
  printf 'commands_ran=%s\n' "$?"
  printf 'old_inventory_visible=%s\n' "$(visible LEGACY HOME="$_h")"
  run_cani HOME="$_h" "$CANI_BIN" alpha add metadata tag AFTER >/dev/null 2>&1
  printf 'inventories=%s\n' "$(count_files "$_h" canidb.json)"
}

# legacy_format_summary FIXTURE puts a config in a 0.1-0.5 format in ~/.cani,
# then runs the printed commands and one more command. The fixtures name paths
# in /tmp/.cani or in the ~/.cani of whoever wrote them; each is pointed at the
# throw-away home first.
#shellcheck disable=SC2317
legacy_format_summary() {
  _h=$(mk_home)
  seed_legacy_inventory "$_h"
  sed "s|: /.*/\.cani/|: $_h/.cani/|" "$FIXTURES/cani/configs/$1" >"$_h/.cani/cani.yml"
  run_cani HOME="$_h" "$CANI_BIN" alpha show metadata tag >/dev/null 2>"$_h/stderr1"
  printf 'first_run_exit=%s\n' "$?"
  printf 'error_moves_datastore=%s\n' "$(mentions "$_h/stderr1" "mv '$_h/.cani/canidb.json'")"
  run_printed_commands "$_h/stderr1"
  run_cani HOME="$_h" "$CANI_BIN" alpha show metadata tag >"$_h/stdout2" 2>"$_h/stderr2"
  printf 'second_run_exit=%s\n' "$?"
  printf 'config_migrated=%s\n' "$(mentions "$_h/stderr2" 'Migrated legacy config')"
  printf 'old_format_backed_up=%s\n' "$(exists "$_h/.config/cani/cani.yml.canisave")"
  printf 'old_inventory_visible=%s\n' "$(mentions "$_h/stdout2" LEGACY)"
  printf 'datastore_in_data_dir=%s\n' "$(exists "$_h/.local/share/cani/canidb.json")"
  printf 'inventories=%s\n' "$(count_files "$_h" canidb.json)"
}

# The new layout is in use, and then something leaves ~/.cani as an older cani
# would: a config and an inventory of its own.
#shellcheck disable=SC2317
older_cani_after_move_summary() {
  _h=$(mk_home)
  run_cani HOME="$_h" "$CANI_BIN" alpha add metadata tag NEW >/dev/null 2>&1
  seed_legacy "$_h"
  _cfg=$(cksum <"$_h/.cani/cani.yml")
  _ds=$(cksum <"$_h/.cani/canidb.json")
  run_cani HOME="$_h" "$CANI_BIN" alpha add metadata tag AGAIN >/dev/null 2>&1
  printf 'exit=%s\n' "$?"
  printf 'new_inventory_used=%s%s\n' "$(visible NEW HOME="$_h")" "$(visible AGAIN HOME="$_h")"
  printf 'old_inventory_read=%s\n' "$(visible LEGACY HOME="$_h")"
  printf 'old_files_unchanged=%s%s\n' "$(unchanged "$_h/.cani/cani.yml" "$_cfg")" "$(unchanged "$_h/.cani/canidb.json" "$_ds")"
}

# ---------- what older scripts and configs rely on ----------

#shellcheck disable=SC2317
legacy_named_old_config_summary() {
  _h=$(mk_home)
  seed_legacy "$_h" "$1"
  run_cani HOME="$_h" "$CANI_BIN" --config "$_h/.cani/cani.yml" alpha show metadata tag >"$_h/stdout" 2>/dev/null
  printf 'exit=%s\n' "$?"
  printf 'old_inventory_visible=%s\n' "$(mentions "$_h/stdout" LEGACY)"
  printf 'new_dirs_created=%s%s\n' "$(exists "$_h/.config")" "$(exists "$_h/.local")"
  printf 'datastore_key_now_absolute=%s\n' "$(grep -c "^datastore: $_h/.cani/canidb.json" "$_h/.cani/cani.yml")"
}

#shellcheck disable=SC2317
relative_datastore_flag_summary() {
  _h=$(mk_home)
  mkdir -p "$_h/cwd" "$_h/proj"
  (cd "$_h/cwd" && run_cani HOME="$_h" "$CANI_BIN" --config "$_h/proj/cani.yml" --datastore-path inv/site-a.json alpha add metadata tag REL >/dev/null 2>&1)
  printf 'exit=%s\n' "$?"
  printf 'under_working_directory=%s\n' "$(exists "$_h/cwd/inv/site-a.json")"
  printf 'next_to_config=%s\n' "$(exists "$_h/proj/site-a.json")"
}

# One clone of the same repository in each place, each holding a type of its
# own. Nothing is fetched: cloning and pulling are both off.
#shellcheck disable=SC2317
types_location_summary() {
  _h=$(mk_home)
  mkdir -p "$_h/proj"
  mk_clone "$_h/.local/share/cani/types-cache/example.invalid-acme-library" acme-data-widget
  mk_clone "$_h/.cani/types-cache/example.invalid-acme-library" acme-legacy-widget
  env -i PATH="$PATH" HOME="$_h" CANI_TYPES_REPOS=https://example.invalid/acme/library.git \
    "$CANI_BIN" --config "$_h/proj/cani.yml" alpha add device acme-data-widget >/dev/null 2>&1
  printf 'type_in_data_dir_clone=%s\n' "$?"
  env -i PATH="$PATH" HOME="$_h" CANI_TYPES_REPOS=https://example.invalid/acme/library.git \
    "$CANI_BIN" --config "$_h/proj/cani.yml" alpha add device acme-legacy-widget >/dev/null 2>"$_h/stderr"
  printf 'type_in_legacy_clone=%s\n' "$?"
  printf 'error_says_unknown=%s\n' "$(mentions "$_h/stderr" 'unknown device slug')"
}

# The inventory is the orphan fixture with one orphan left in it, so that the
# command asks one question. Each answer is read through a buffer of its own,
# which swallows a second answer when both arrive down a pipe.
#shellcheck disable=SC2317
orphan_plan_summary() {
  _h=$(mk_home)
  mkdir -p "$_h/proj" "$_h/.local/share/cani"
  SRC="$FIXTURES/cani/orphan_inventory.json" DST="$_h/.local/share/cani/canidb.json" python3 - <<'PY'
import json
import os

with open(os.environ["SRC"], encoding="utf-8") as f:
    inv = json.load(f)
inv["racks"] = {k: v for k, v in inv["racks"].items() if v["name"] != "orphan-rack"}
with open(os.environ["DST"], "w", encoding="utf-8") as f:
    json.dump(inv, f)
PY
  printf '1\n' |
    run_cani HOME="$_h" "$CANI_BIN" --config "$_h/proj/cani.yml" alpha update orphans --dry-run >/dev/null 2>&1
  printf 'exit=%s\n' "$?"
  printf 'plans_next_to_datastore=%s\n' "$(count_files "$_h/.local/share/cani" 'resolve-plan_*.json')"
  printf 'plans_next_to_config=%s\n' "$(count_files "$_h/proj" 'resolve-plan_*.json')"
}

# cani does not expand ~. The one path under ~/ it accepts is the one the
# README showed, which earlier releases read as a file next to the config.
#shellcheck disable=SC2317
unexpanded_tilde_summary() {
  _h=$(mk_home)
  mkdir -p "$_h/.config/cani"
  printf 'datastore: ~/inventories/site-a.json\n' >"$_h/.config/cani/cani.yml"
  run_cani HOME="$_h" "$CANI_BIN" alpha add metadata tag TILDE >/dev/null 2>"$_h/stderr"
  _rc=$?
  if [ "$_rc" -ne 0 ]; then printf 'refused=True\n'; else printf 'refused=False\n'; fi
  printf 'error_names_absolute=%s\n' "$(mentions "$_h/stderr" 'must be an absolute path')"
  printf 'datastores_written=%s\n' "$(count_files "$_h" '*.json')"
}

# ---------- overrides ----------

#shellcheck disable=SC2317
cani_home_summary() {
  _h=$(mk_home)
  run_cani HOME="$_h" CANI_HOME="$_h/one" "$CANI_BIN" alpha add metadata tag ONE >/dev/null 2>&1
  printf 'exit1=%s\n' "$?"
  printf 'config_in_cani_home=%s\n' "$(exists "$_h/one/cani.yml")"
  printf 'datastore_in_cani_home=%s\n' "$(exists "$_h/one/canidb.json")"
  printf 'default_dirs_created=%s%s\n' "$(exists "$_h/.config")" "$(exists "$_h/.local")"
  run_cani HOME="$_h" CANI_HOME="$_h/one" CANI_DATA_HOME="$_h/data" "$CANI_BIN" alpha add metadata tag TWO >/dev/null 2>&1
  printf 'exit2=%s\n' "$?"
  printf 'datastore_in_cani_data_home=%s\n' "$(exists "$_h/data/canidb.json")"
  printf 'config_files=%s\n' "$(count_files "$_h" cani.yml)"
}

#shellcheck disable=SC2317
named_config_summary() {
  _h=$(mk_home)
  mkdir -p "$_h/proj"
  run_cani HOME="$_h" "$CANI_BIN" --config "$_h/proj/cani.yml" alpha add metadata tag PROJ >/dev/null 2>&1
  printf 'exit=%s\n' "$?"
  printf 'config_at_named_path=%s\n' "$(exists "$_h/proj/cani.yml")"
  printf 'datastore_in_data_dir=%s\n' "$(exists "$_h/.local/share/cani/canidb.json")"
  printf 'datastore_next_to_config=%s\n' "$(exists "$_h/proj/canidb.json")"
  printf 'datastore_key_written=%s\n' "$(has_key "$_h/proj/cani.yml" datastore)"
}

# ---------- the XDG variables ----------

#shellcheck disable=SC2317
no_home_xdg_summary() {
  _h=$(mk_home)
  mkdir -p "$_h/cwd"
  (cd "$_h/cwd" && run_cani XDG_CONFIG_HOME="$_h/c" XDG_DATA_HOME="$_h/d" "$CANI_BIN" alpha add metadata tag NH >/dev/null 2>&1)
  printf 'exit=%s\n' "$?"
  printf 'config_under_xdg=%s\n' "$(exists "$_h/c/cani/cani.yml")"
  printf 'datastore_under_xdg=%s\n' "$(exists "$_h/d/cani/canidb.json")"
  printf 'cwd_left_empty=%s\n' "$(is_empty "$_h/cwd")"
}

#shellcheck disable=SC2317
no_home_summary() {
  _h=$(mk_home)
  mkdir -p "$_h/cwd"
  (cd "$_h/cwd" && run_cani "$CANI_BIN" alpha add metadata tag NONE >/dev/null 2>"$_h/stderr")
  _rc=$?
  if [ "$_rc" -ne 0 ]; then printf 'failed=True\n'; else printf 'failed=False\n'; fi
  printf 'error_names_home=%s\n' "$(mentions "$_h/stderr" 'HOME')"
  printf 'cwd_left_empty=%s\n' "$(is_empty "$_h/cwd")"
}

#shellcheck disable=SC2317
relative_xdg_summary() {
  _h=$(mk_home)
  mkdir -p "$_h/cwd"
  (cd "$_h/cwd" && run_cani HOME="$_h" XDG_CONFIG_HOME=rel XDG_DATA_HOME=rel "$CANI_BIN" alpha add metadata tag REL >/dev/null 2>&1)
  printf 'exit=%s\n' "$?"
  printf 'config_in_default=%s\n' "$(exists "$_h/.config/cani/cani.yml")"
  printf 'datastore_in_default=%s\n' "$(exists "$_h/.local/share/cani/canidb.json")"
  printf 'cwd_left_empty=%s\n' "$(is_empty "$_h/cwd")"
}

Describe 'where cani keeps its files'

  Describe 'defaults'
    It 'puts the config in ~/.config/cani and the datastore in ~/.local/share/cani, and writes no datastore path into the config'
      When call fresh_install_summary
      The output should include 'exit=0'
      The output should include 'config_in_config_dir=True'
      The output should include 'datastore_in_data_dir=True'
      The output should include 'legacy_dir_created=False'
      The output should include 'datastore_key_written=False'
      The output should include 'tag_visible=True'
    End
  End

  Describe 'a config left in ~/.cani by an earlier release'
    It 'stops with move commands, with or without XDG_CONFIG_HOME exported, and creates and changes nothing'
      When call legacy_stop_summary
      The output should include 'exit_with_xdg_config_home=1'
      The output should include 'exit_without=1'
      The output should include 'error_prints_move=TrueTrue'
      The output should include 'new_dirs_created=FalseFalse'
      The output should include 'config_files=1'
      The output should include 'legacy_config_unchanged=True'
      The output should include 'legacy_datastore_unchanged=True'
    End

    It 'does not stop a command that names its config with --config'
      When call legacy_named_config_summary
      The output should include 'exit=0'
      The output should include 'named_config_created=True'
    End

    # The datastore values such a config holds when the user chose no path: the
    # one earlier releases wrote into every config, and the one the README
    # showed. Those releases read both as canidb.json next to the config file.
    Describe 'that names its datastore as earlier releases wrote or documented it'
      Parameters:value '.cani/canidb.json' '~/.cani/canidb.json'

      It "reads the old inventory and provider settings again once the printed commands have been run ($1)"
        When call legacy_move_summary "$1"
        The output should include 'commands_ran=0'
        The output should include 'old_inventory_visible=True'
        The output should include 'provider_setting_kept=True'
        The output should include 'datastore_in_data_dir=True'
        The output should include 'relative_datastore_key_left=False'
      End

      It "keeps working in place with CANI_HOME=~/.cani, rewriting $1 as the full path"
        When call legacy_cani_home_summary "$1"
        The output should include 'old_inventory_visible=True'
        The output should include 'new_dirs_created=FalseFalse'
        The output should include 'datastore_key_now_absolute=1'
      End
    End

    It 'prints no move for a datastore the old config names by a full path, so the inventory is still read afterwards'
      When call legacy_full_path_summary
      The output should include 'first_run_exit=1'
      The output should include 'error_moves_datastore=False'
      The output should include 'commands_ran=0'
      The output should include 'old_inventory_visible=True'
      The output should include 'inventories=1'
    End

    # A 0.1-0.3 config names its datastore in full, so the datastore stays. A
    # 0.4 or 0.5 config names none, so the datastore moves to the data
    # directory. The second column is whether it moves.
    Describe 'in the format of a release before 0.6'
      Parameters
        cani_0.1.x.yml False
        cani_0.2.x.yml False
        cani_0.3.x.yml False
        cani_0.4.x.yml True
        cani_0.5.x.yml True
      End

      It "stops on $1 too, migrates it where it lands, and reads the old inventory again"
        When call legacy_format_summary "$1"
        The output should include 'first_run_exit=1'
        The output should include "error_moves_datastore=$2"
        The output should include 'second_run_exit=0'
        The output should include 'config_migrated=True'
        The output should include 'old_format_backed_up=True'
        The output should include 'old_inventory_visible=True'
        The output should include "datastore_in_data_dir=$2"
        The output should include 'inventories=1'
      End
    End

    It 'ignores files an older cani leaves in ~/.cani once the new config exists, and does not touch them'
      When call older_cani_after_move_summary
      The output should include 'exit=0'
      The output should include 'new_inventory_used=TrueTrue'
      The output should include 'old_inventory_read=False'
      The output should include 'old_files_unchanged=TrueTrue'
    End
  End

  Describe 'what older scripts and configs rely on'
    Describe 'a script that names the old config with --config'
      Parameters:value '.cani/canidb.json' '~/.cani/canidb.json'

      It "reads the inventory next to that config, which says $1"
        When call legacy_named_old_config_summary "$1"
        The output should include 'exit=0'
        The output should include 'old_inventory_visible=True'
        The output should include 'new_dirs_created=FalseFalse'
        The output should include 'datastore_key_now_absolute=1'
      End
    End

    It 'takes a relative --datastore-path from the working directory, not from the directory of the config file'
      When call relative_datastore_flag_summary
      The output should include 'exit=0'
      The output should include 'under_working_directory=True'
      The output should include 'next_to_config=False'
    End

    It 'reads type repositories from the data directory and not from ~/.cani/types-cache'
      When call types_location_summary
      The output should include 'type_in_data_dir_clone=0'
      The output should include 'type_in_legacy_clone=1'
      The output should include 'error_says_unknown=True'
    End

    It 'writes an orphan plan next to the datastore, not next to the config file'
      When call orphan_plan_summary
      The output should include 'exit=0'
      The output should include 'plans_next_to_datastore=1'
      The output should include 'plans_next_to_config=0'
    End

    It 'refuses any other datastore path under ~/, which cani does not expand, without writing a datastore'
      When call unexpanded_tilde_summary
      The output should include 'refused=True'
      The output should include 'error_names_absolute=True'
      The output should include 'datastores_written=0'
    End
  End

  Describe 'overrides'
    It 'keeps everything in CANI_HOME, and the datastore in CANI_DATA_HOME when that is set too'
      When call cani_home_summary
      The output should include 'exit1=0'
      The output should include 'config_in_cani_home=True'
      The output should include 'datastore_in_cani_home=True'
      The output should include 'default_dirs_created=FalseFalse'
      The output should include 'exit2=0'
      The output should include 'datastore_in_cani_data_home=True'
      The output should include 'config_files=1'
    End

    It 'lets --config name the config file while the datastore stays in the data directory'
      When call named_config_summary
      The output should include 'exit=0'
      The output should include 'config_at_named_path=True'
      The output should include 'datastore_in_data_dir=True'
      The output should include 'datastore_next_to_config=False'
      The output should include 'datastore_key_written=False'
    End
  End

  Describe 'the XDG variables'
    It 'uses absolute XDG_CONFIG_HOME and XDG_DATA_HOME without a home directory, and writes nothing to the working directory'
      When call no_home_xdg_summary
      The output should include 'exit=0'
      The output should include 'config_under_xdg=True'
      The output should include 'datastore_under_xdg=True'
      The output should include 'cwd_left_empty=True'
    End

    It 'fails and names HOME when nothing says where the directories are, instead of writing ./.cani'
      When call no_home_summary
      The output should include 'failed=True'
      The output should include 'error_names_home=True'
      The output should include 'cwd_left_empty=True'
    End

    It 'ignores relative XDG values, as the specification requires'
      When call relative_xdg_summary
      The output should include 'exit=0'
      The output should include 'config_in_default=True'
      The output should include 'datastore_in_default=True'
      The output should include 'cwd_left_empty=True'
    End
  End
End
