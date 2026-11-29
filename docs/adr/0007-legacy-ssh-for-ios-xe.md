# 7. Allow legacy SSH algorithms for IOS-XE NETCONF

## Status

Accepted

## Context

The IOS-XE source talks NETCONF over SSH (scrapligo, system transport). Older Cisco devices only offer `ssh-rsa` host keys and public keys, which current OpenSSH disables (issue #498).

## Decision

The runtime image installs `openssh` and writes `/home/netbox/.ssh/config` with `HostKeyAlgorithms +ssh-rsa` and `PubkeyAcceptedKeyTypes +ssh-rsa` (`Dockerfile`). The IOS-XE driver reads that file through `options.WithSSHConfigFile("~/.ssh/config")` (`internal/source/ios-xe/iosxe.go`).

## Consequences

SHA-1 RSA is accepted for every SSH host the container connects to. Removing the config breaks older IOS-XE devices.
