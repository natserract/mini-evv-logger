#!/bin/bash

# In a bash script, set -e is a command that enables the "exit immediately" option. When this option is set, the script will terminate immediately if any command within the script exits with a non-zero status (indicating an error).
set -e

readonly service="$1"
readonly mode="${2:-prod}"  # Default to 'prod' if no second argument is provided

# Run the service
if [[ "$mode" == "dev" ]]; then
    if ! command -v air &> /dev/null; then
        echo "Error: 'air' is not installed. Install it with 'make install-tools'"
        exit 1
    fi
    echo "Running service '$service' in development mode using air..."
    air
    else
    echo "Running service '$service' in using go run..."
    go run "./main.go"
fi
