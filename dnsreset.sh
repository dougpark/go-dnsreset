#!/bin/bash

# Script to flush DNS cache and restart mDNSResponder

# Check if the script is run with sudo privileges
if [[ $EUID -ne 0 ]]; then
  echo "This script requires sudo privileges.  Please run with 'sudo ./script_name.sh'"
  exit 1
fi

# Execute the commands
echo "Flushing DNS cache and restarting mDNSResponder..."
dscacheutil -flushcache
killall -HUP mDNSResponder

# Optional: Add a delay to allow the commands to finish
# sleep 2

echo "DNS cache flushed and mDNSResponder restarted."

exit 0
