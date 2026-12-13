# 7. Legacy SSH algorithms for IOS-XE NETCONF are per-host opt-in

## Status

Accepted (revised: the image no longer enables `ssh-rsa` for every host)

## Context

The IOS-XE source talks NETCONF over SSH (scrapligo, system transport). Older Cisco devices only offer `ssh-rsa` host keys and public keys, which current OpenSSH disables (issue #498).

## Decision

The runtime image ships no SSH client config of its own. The IOS-XE driver uses `options.WithSSHConfigFileSystem()` (`internal/source/ios-xe/iosxe.go`): `/home/netbox/.ssh/config` when it exists, else `/etc/ssh/ssh_config`. A deployment with a legacy device mounts `/home/netbox/.ssh/config` with a `Host` block for that device only:

```
Host 10.10.1.1
  HostKeyAlgorithms +ssh-rsa
  PubkeyAcceptedAlgorithms +ssh-rsa
```

## Consequences

SHA-1 RSA is off by default and allowed only for the hosts listed in a mounted config.
