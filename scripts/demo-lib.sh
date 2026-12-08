#!/usr/bin/env bash
# Shared helpers for the Demo workflow. Sourced, never executed directly.
# Needs: GNOKEY, GNOLAND_CHAIN_ID, GNOLAND_RPC, DEMO_KEY_NAME, DEMO_KEY_HOME.

gas_with_margin() {
  local suggested_gas="$1"
  local gas_wanted="$(((suggested_gas * 130 + 99) / 100))"
  if (( gas_wanted > 20000000 )); then
    gas_wanted=20000000
  fi
  printf '%s' "$gas_wanted"
}

gas_fee_for_wanted() {
  local gas_wanted="$1"
  local minimum_fee="$(((gas_wanted + 999) / 1000))"
  local gas_fee="$(((minimum_fee * 110 + 99) / 100))"
  printf '%sugnot' "$gas_fee"
}

# call_realm LABEL PKGPATH FUNC SEND [ARGS...]
# Simulates for gas, broadcasts, and sets CALL_HASH and CALL_RESULT.
CALL_RESULT=""
CALL_HASH=""
call_realm() {
  local label="$1" package="$2" function="$3" send_amount="$4"
  shift 4
  local -a command_args simulation_args
  command_args=(maketx call -pkgpath "$package" -func "$function")
  if [[ -n "$send_amount" ]]; then
    command_args+=(-send "$send_amount")
  fi
  local argument
  for argument in "$@"; do
    command_args+=(-args "$argument")
  done

  local simulation_output suggested_gas gas_wanted gas_fee
  local simulation_gas_wanted=20000000 simulation_gas_fee
  simulation_gas_fee="$(gas_fee_for_wanted "$simulation_gas_wanted")"
  simulation_args=("${command_args[@]}" -gas-fee "$simulation_gas_fee" -gas-wanted "$simulation_gas_wanted"
    -chainid "$GNOLAND_CHAIN_ID" -remote "$GNOLAND_RPC" -simulate only
    -insecure-password-stdin "$DEMO_KEY_NAME" --home "$DEMO_KEY_HOME")
  simulation_output=""
  if ! simulation_output="$(printf '\n' | "$GNOKEY" "${simulation_args[@]}" 2>&1)"; then
    echo "::warning::Simulation command failed for $label; checking its output for a gas recommendation."
    printf '%s\n' "$simulation_output"
  fi
  suggested_gas="$(printf '%s\n' "$simulation_output" | sed -nE \
    -e 's/.*suggested gas-wanted[^:]*:[[:space:]]*([0-9]+).*/\1/p' \
    -e 's/.*suggested, with 5% margin:[[:space:]]*([0-9]+).*/\1/p' | tail -n 1)"
  if [[ "$suggested_gas" =~ ^[0-9]+$ ]]; then
    gas_wanted="$(gas_with_margin "$suggested_gas")"
  else
    echo "::warning::Could not parse simulated gas for $label; using 10000000."
    gas_wanted=10000000
  fi
  gas_fee="$(gas_fee_for_wanted "$gas_wanted")"
  printf 'Gas for %s: suggested=%s submitted=%s fee=%s\n' "$label" "${suggested_gas:-unavailable}" "$gas_wanted" "$gas_fee"

  command_args+=(-gas-fee "$gas_fee" -gas-wanted "$gas_wanted" -chainid "$GNOLAND_CHAIN_ID"
    -remote "$GNOLAND_RPC" -broadcast -insecure-password-stdin "$DEMO_KEY_NAME" --home "$DEMO_KEY_HOME")
  local output
  if ! output="$(printf '\n' | "$GNOKEY" "${command_args[@]}" 2>&1)"; then
    printf '%s\n' "$output" >&2
    echo "::error::$label failed."
    exit 1
  fi
  CALL_HASH="$(printf '%s\n' "$output" | sed -nE 's/^[[:space:]]*TX HASH:[[:space:]]*([^[:space:]]+).*$/\1/p' | tail -n 1)"
  if [[ -z "$CALL_HASH" ]]; then
    printf '%s\n' "$output" >&2
    echo "::error::$label returned no transaction hash."
    exit 1
  fi
  CALL_RESULT="$(printf '%s\n' "$output" | sed -nE 's/^\((.*) string\)$/\1/p' | head -n 1 | tr -d '"')"
  printf '%s TX HASH: %s\n' "$label" "$CALL_HASH"
  printf -- '- **%s:** `%s`\n' "$label" "$CALL_HASH" >> "$GITHUB_STEP_SUMMARY"
}

# query_string EXPR: the string value of a read-only expression.
query_string() {
  local expression="$1" response payload value
  response="$("$GNOKEY" query vm/qeval_json --data "$expression" -remote "$GNOLAND_RPC" 2>&1)" || {
    printf '%s\n' "$response" >&2
    echo "::error::Could not query Onyx expression: $expression"
    return 1
  }
  payload="$(printf '%s\n' "$response" | awk '/^data:/ { sub(/^data:[[:space:]]*/, ""); print; found=1; next } found { print }')"
  value="$(jq -r 'if type == "array" and length > 0 then (.[0].V.value // "") elif (.results | type) == "array" and (.results | length) > 0 then (.results[0].V.value // "") else error("missing qeval value") end' <<< "$payload")" || {
    printf 'Unexpected qeval_json response for %s:\n%s\n' "$expression" "$response" >&2
    return 1
  }
  printf '%s' "$value"
}

# query_int EXPR: the integer value of a read-only expression.
query_int() {
  local expression="$1" response value
  response="$("$GNOKEY" query vm/qeval --data "$expression" -remote "$GNOLAND_RPC" 2>&1)" || {
    printf '%s\n' "$response" >&2
    echo "::error::Could not query Onyx expression: $expression"
    return 1
  }
  value="$(printf '%s\n' "$response" | sed -nE 's/^data: \((-?[0-9]+) [a-z0-9]+\)$/\1/p' | head -n 1)"
  if [[ ! "$value" =~ ^-?[0-9]+$ ]]; then
    printf 'Unexpected qeval response for %s:\n%s\n' "$expression" "$response" >&2
    return 1
  fi
  printf '%s' "$value"
}

# expect_queue EXPECTED_ROWS...: the due queue must hold exactly these rows.
expect_queue() {
  local queue row
  queue="$(query_string "$BELLRINGER_PATH.DueBellQueue(100)")"
  printf 'Due queue:\n%s\n' "$queue"
  local -A expected=()
  for row in "$@"; do
    expected["$row"]=1
  done
  local seen=0
  while IFS= read -r row; do
    [[ -z "$row" ]] && continue
    if [[ -z "${expected[$row]:-}" ]]; then
      echo "::error::Unexpected due bell in the keeper queue: $row (refusing to ring someone else's bell in a demo run)."
      exit 1
    fi
    seen=$((seen + 1))
  done <<< "$queue"
  if (( seen != $# )); then
    echo "::error::Expected $# demo bell(s) to be due, found $seen."
    exit 1
  fi
}

# run_keeper_once TITLE: one keeper poll, receipts appended to the summary.
run_keeper_once() {
  echo "### $1" >> "$GITHUB_STEP_SUMMARY"
  local log_file
  log_file="$(mktemp)"
  # KEEPER_STRICT=1: the demo checks rings on chain, so an RPC outage must fail
  # loudly here instead of being skipped like a scheduled tick.
  if ! (cd keeper && KEEPER_MODE=once KEEPER_STRICT=1 go run .) > "$log_file" 2>&1; then
    cat "$log_file"
    echo "::error::Keeper run failed."
    exit 1
  fi
  cat "$log_file"
  grep -E 'ringing bell|TX HASH' "$log_file" | sed -E 's/^[0-9\/: ]+//; s/^/- /' >> "$GITHUB_STEP_SUMMARY"
  rm -f "$log_file"
}
