#!/usr/bin/env bash

# read the json payload from the cli via stdin
input=$(cat)

# extract the file_path being modified
file_path=$(echo "$input" | jq -r '.tool_input.file_path // empty')

# check if the modified file is in the backend directory
if [[ "$file_path" == *"backend/"* ]]; then
  # we must write logs to stderr (>&2) so we don't break the json output rule
  echo "Backend file changed ($file_path). Running linter..." >&2
  
  # run your formatting command (sending output to stderr)
  golangci-lint fmt backend/ >&2
fi

# print strictly valid json to stdout to tell the cli to continue
echo '{"decision": "allow"}'
exit 0
