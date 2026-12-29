# Netbox-SSOT

[![Go](https://github.com/bl4ko/netbox-ssot/actions/workflows/ci.yml/badge.svg)](https://github.com/bl4ko/netbox-ssot/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/bl4ko/netbox-ssot/graph/badge.svg)](https://codecov.io/gh/bl4ko/netbox-ssot)
![GitHub last commit](https://img.shields.io/github/last-commit/bl4ko/netbox-ssot)
![GitHub Tag](https://img.shields.io/github/v/tag/bl4ko/netbox-ssot)
![GitHub License](https://img.shields.io/github/license/bl4ko/netbox-ssot)

Netbox-ssot is a small but powerful microservice designed to
keep your Netbox instance in sync with external data sources.

It is designed to be run as a cronjob, and will periodically update Netbox
with the latest data from the external sources. It syncs each source in parallel
to speed up the process of syncing.

Currently, the supported external data sources types are:

- [`ovirt`](https://www.ovirt.org/)
- [`vmware`](https://www.vmware.com/products/cloud-infrastructure/vsphere)
- [`dnac`](https://www.cisco.com/site/us/en/products/networking/catalyst-center/index.html)
- [`proxmox`](https://www.proxmox.com/en/)
- [`paloalto`](https://www.paloaltonetworks.com/network-security/next-generation-firewall)
  - PAN-OS firewall
- [`fortigate`](https://www.fortinet.com/products/next-generation-firewall)
- [`fmc`](https://www.cisco.com/site/us/en/products/security/firewalls/firewall-management-center/index.html)
- [`ios-xe`](https://www.cisco.com/c/en/us/products/ios-nx-os-software/ios-xe/index.html)
  - All devices with ios-xe supporting netconf
  - Devices that only offer `ssh-rsa` need a mounted `/home/netbox/.ssh/config` with a per-host `HostKeyAlgorithms +ssh-rsa` block ([ADR 7](docs/adr/0007-legacy-ssh-for-ios-xe.md))
- [`f5`](https://www.f5.com/products/big-ip)
  - F5 BIG-IP LTM virtual servers (VIPs) via iControl REST API
- [`hetznercloud`](https://www.hetzner.com/cloud/)
  - Syncs locations, datacenters, servers, networks, floating IPs
- [`openstack`](https://www.openstack.org/)
  - Syncs clusters, virtual machines, virtual disks, interfaces, and IP addresses

## Compatibility Matrix

> [!WARNING]
> Since netbox introduces breaking changes in minor releases, netbox-ssot also introduces breaking changes in minor releases.
> See the table below for compatibility between netbox-ssot and netbox.

| Version       | Supported Netbox Version |
| ------------- | ------------------------ |
| v1.9.x        | >= 4.2.0                 |
| v1.0.0-v1.8.x | >=4.0.0, < 4.2.0         |
| v0.x.x        | >=3.7.0, < 4.0.0         |

## CLI Flags

| Flag       | Description                                        | Default       |
| ---------- | -------------------------------------------------- | ------------- |
| `--config` | Path to the configuration file                     | `config.yaml` |
| `--dry-run`| Preview changes without writing to Netbox           | `false`       |

### Dry Run

Use the `--dry-run` flag to preview what changes would be made to Netbox without actually applying them.
All read operations (fetching existing Netbox state, connecting to sources) execute normally,
but **all write operations** (create, update, delete) are intercepted and logged instead.

```bash
# Binary
netbox-ssot --config config.yaml --dry-run

# Docker
docker run -v /path/to/config.yaml:/app/config.yaml ghcr.io/bl4ko/netbox-ssot --dry-run

# Kubernetes (one-off Job)
kubectl create job --from=cronjob/netbox-ssot netbox-ssot-dry-run -- /app/netbox-ssot --config /app/config.yaml --dry-run
```

Look for `[DRY-RUN]` entries in the log output to see what would change:

```
INFO DRY-RUN MODE ENABLED: No changes will be written to Netbox
...
INFO [DRY-RUN] Would create objects.Tag at /api/extras/tags/
INFO [DRY-RUN] Would update objects.Device (ID: 42) with: map[name:server01]
INFO [DRY-RUN] Would delete objects.IPAddress (ID: 99) at /api/ipam/ip-addresses/
INFO [DRY-RUN] Would bulk delete 3 objects at /api/dcim/interfaces/
...
INFO DRY-RUN COMPLETE: Review the log above for [DRY-RUN] entries to see what would change
```

> [!NOTE]
> During a dry run, created objects are assigned fake IDs (starting at 100,000,000) to maintain internal index consistency. These IDs are never written to Netbox.

## Configuration

Netbox-ssot is configured via a single yaml file.
The configuration file is divided into three sections:

- [`logger`](#logger): Logger configuration
- [`netbox`](#netbox): Netbox configuration
- [`source`](#source): Array of configuration for each data source

Example configuration can be found [here](#example-config).

### Logger

| Parameter      | Description                                            | Type       | Possible values                  | Default | Required |
| -------------- | ------------------------------------------------------ | ---------- | -------------------------------- | ------- | -------- |
| `logger.level` | Log level                                              | int/string | [0-3] or [debug,info,warn,error] | 1,info  | No       |
| `logger.dest`  | Log output filename. Default `""` representing stdout. | str        | Any valid path                   | ""      | No       |

### Netbox

| Parameter                       | Description                                                                                                                                                                                                                                                                                                                                       | Type     | Possible values | Default       | Required |
| ------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------- | --------------- | ------------- | -------- |
| `netbox.apiToken`               | Netbox API token | str      | Any valid token | ""            | Yes      |
| `netbox.hostname`               | Hostname of your netbox instance (e.g `netbox.example.com`).                                                                                                                                                                                                                                                                                      | str      | Valid hostname  | ""            | Yes      |
| `netbox.port`                   | Port of your netbox instance.                                                                                                                                                                                                                                                                                                                     | int      | 0-65536         | 443           | No       |
| `netbox.httpScheme`             | HTTP scheme of your netbox instance.                                                                                                                                                                                                                                                                                                              | str      | [http, https]   | https         | No       |
| `netbox.validateCert`           | Validate the TLS certificate of your netbox instance.                                                                                                                                                                                                                                                                                             | bool     | [true, false]   | false         | No       |
| `netbox.timeout`                | Max timeout for api call of your netbox instance.                                                                                                                                                                                                                                                                                                 | int      | >=0             | 15            | No       |
| `netbox.removeOrphans`          | If set to **true** all objects, marked with netbox-ssot tag that were not found during this iteration are automatically deleted. If set to **false**, objects that were not found are marked with an **Orphan** tag. We can then use **netbox.removeOrphansAfterDays** to remove the orphans after n days that they were not seen on the sources. | bool     | [true, false]   | true          | No       |
| `netbox.removeOrphansAfterDays` | Specifies the number of days to wait before automatically deleting objects marked as Orphan. This setting is only applicable if netbox.removeOrphans is set to false. A value of 5 means objects are deleted in five days after being marked as Orphan and not found since.                                                                       | int      | >0              | MaxInt        | No       |
| `netbox.tag`                    | Tag to be applied to all objects managed by netbox-ssot.                                                                                                                                                                                                                                                                                          | string   | any             | "netbox-ssot" | No       |
| `netbox.tagColor`               | TagColor for the netbox-ssot tag.                                                                                                                                                                                                                                                                                                                 | string   | any             | "00add8"      | No       |
| `netbox.sourcePriority`         | Array of source names in order of priority. If an object (e.g. Vlan) is found in multiple sources, the first source in the list will be used.                                                                                                                                                                                                     | []string | any             | []            | No       |
| `netbox.caFile`                 | Path to a self signed certificate for netbox.                                                                                                                                                                                                                                                                                                     | string   | Valid path      | ""            | No       |

### Source

> [!NOTE]
> Relations (e.g. `hostSiteRelations`, `clusterSiteRelations`, ...) are **evaluated in declaration order** and the first matching relation wins. Always list specific patterns **before** catch-all patterns (e.g. `.*`).

| Parameter                                | Description                                                                                                              | Source Type                | Type     | Possible values                          | Default    | Required |
|------------------------------------------|--------------------------------------------------------------------------------------------------------------------------|----------------------------| -------- | ---------------------------------------- |------------| -------- |
| `source.name`                            | Name of the data source.                                                                                                 | all                        | str      | any                                      | ""         | Yes      |
| `source.type`                            | Type of the data source.                                                                                                 | all                        | str      | [ovirt, vmware, dnac, proxmox, paloalto, fortigate, fmc, ios-xe, f5] | ""         | Yes      |
| `source.httpScheme`                      | Http scheme for the source                                                                                               | all                        | str      | [ http,https]                            | https      | No       |
| `source.hostname`                        | Hostname of the data source.                                                                                             | all                        | str      | any                                      | ""         | Yes      |
| `source.port`                            | Port of the data source.                                                                                                 | all                        | int      | 0-65536                                  | 443        | No       |
| `source.username`                        | Username of the data source account.                                                                                     | all                        | str      | any                                      | ""         | Yes      |
| `source.password`                        | Password of the data source account.                                                                                     | all                        | str      | any                                      | ""         | Yes      |
| `source.apiToken`                        | API token of the data source account.                                                                                    | [**fortigate**]            | str      | any                                      | ""         | Yes      |
| `source.apiTokenID`                      | Proxmox API token ID (`user@realm!tokenid`). Alternative to `username`/`password` (must be paired with `apiTokenSecret`). If *Privilege Separation* is enabled in Proxmox, grant the token at least `PVEAuditor` on `/`. | [**proxmox**] | str | `user@realm!tokenid` | "" | No |
| `source.apiTokenSecret`                  | Proxmox API token secret (UUID). Must be paired with `apiTokenID` and cannot be combined with `username`/`password`.     | [**proxmox**]              | str      | any                                      | ""         | No       |
| `source.validateCert`                    | Enforce TLS certificate validation.                                                                                      | all                        | bool     | [true, false]                            | false      | No       |
| `source.tagColor`                        | TagColor for the source tag.                                                                                             | all                        | string   | any                                      | Predefined | No       |
| `source.ignoredSubnets`                  | List of subnets, which will be ignored (e.g. IPs won't be synced).                                                       | all                        | []string | any                                      | []         | No       |
| `source.permittedSubnets`                | List of subnets, which will be permitted (e.g. only IPs in these subnets will be synced).                                | all                        | []string | any                                      | []         | No       |
| `source.interfaceFilter`                 | Regex representation of interface names to be ignored (e.g. `(cali\|vxlan\|flannel\|[a-f0-9]{15})`)                      | all                        | string   | any                                      | []         | No       |
| `source.continueOnError`                 | Continue syncing remaining objects even if one sync function fails.                                                       | all                        | bool     | [true, false]                            | false      | No       |
| `source.collectArpData`                  | Collect data from the arp table of the device.                                                                           | [**paloalto**, **ios-xe**] | bool     | [true, false]                            | false      | No       |
| `source.ignoreAssetTags`                 | Don't sync asset tags of devices.                                                                                        | all                        | bool     | [true, false]                            | false      | No       |
| `source.ignoreSerialNumbers`             | Don't sync serial numbers of devices.                                                                                    | all                        | bool     | [true, false]                            | false      | No       |
| `source.ignoreVMTemplates`               | Don't sync vm templates.                                                                                                 | [**vmware**, **proxmox**]  | bool     | [true, false]                            | false      | No       |
| `source.ignoreVMDisks`                   | Don't sync virtual disks.                                                                                                | [**vmware**, **ovirt**, **proxmox**] | bool | [true, false]                        | false      | No       |
| `source.ignoreTags`                      | Don't sync tags from source to NetBox.                                                                                   | [**vmware**]               | bool     | [true, false]                            | false      | No       |
| `source.removeStaleTags`                 | Remove tags from NetBox objects when they are removed on the source. Note: this also removes manually added tags on those objects.| [**vmware**, **proxmox**]  | bool     | [true, false]                            | false      | No       |
| `source.AssignDomainName`                | Suffix node name with `AssignDomainName`.                                                                                | [**proxmox**]              | str      | any                                      | ""         | No       |
| `source.vlanPrefix`                      | Prefix vlan name with `vlanPrefix`.                                                                                      | [**vmware**]               | str      | any                                      | ""         | No       |
| `source.vlanFilter`                      | Regex of port group names whose vlans are not synced (e.g. `^dvs\.VCDVS`).                                                | [**vmware**]               | str      | any                                      | ""         | No       |
| `source.datacenterClusterGroupRelations` | Regex relations in format `regex = clusterGroupName`, that map each datacenter that satisfies regex to clusterGroupname. | [**vmware**, **ovirt**]    | []string | any                                      | []         | No       |
| `source.hostSiteRelations`               | Regex relations in format `regex = siteName`, that map each host that satisfies regex to site.                           | all                        | []string | any                                      | []         | No       |
| `source.clusterSiteRelations`            | Regex relations in format `regex = siteName`, that map each cluster that satisfies regex to site.                        | all                        | []string | any                                      | []         | No       |
| `source.clusterTenantRelations`          | Regex relations in format `regex = tenantName`, that map each cluster that satisfies regex to tenant.                    | all                        | []string | any                                      | []         | No       |
| `source.hostTenantRelations`             | Regex relations in format `regex = tenantName`, that map each host that satisfies regex to tenant.                       | all                        | []string | any                                      | []         | No       |
| `source.hostRoleRelations`               | Regex relations in format `regex = roleName`, that map each host that satisfies regex to device role.                    | all                        | []string | any                                      | []         | No       |
| `source.vmTenantRelations`               | Regex relations in format `regex = tenantName`, that map each vm that satisfies regex to tenant.                         | all                        | []string | any                                      | []         | No       |
| `source.vmRoleRelations`                 | Regex relations in format `regex = roleName`, that map each vm that satisfies regex to device role.                      | all                        | []string | any                                      | []         | No       |
| `source.ipVrfRelations`                  | Regex relations in format `regex = vrfName`, that map each ip that satisfies regex to vrf.                               | [**vmware**, **ovirt**, **proxmox**] | []string | any                                      | []         | No       |
| `source.vlanGroupRelations`              | Regex relations in format `regex = vlanGroup`, that map each vlan that satisfies regex to vlanGroup. For **ovirt**, when no relation matches, the datacenter name is used as the default VLAN Group (ensures correct scoping across multiple datacenters). | all                        | []string | any                                      | []         | No       |
| `source.vlanGroupSiteRelations`          | Regex relations in format `regex = vlanGroup`, that map each vlanGroup that satisfies regex to site.                     | all                        | []string | any                                      | []         | No       |
| `source.vlanSiteRelations`               | Regex relations in format `regex = vlan`, that map each vlan that satisfies regex to site.                               | all                        | []string | any                                      | []         | No       |
| `source.wlanTenantRelations`             | Regex relations in format `regex = tenantName`, that map each wlan that satisfies regex to tenant.                       | [dnac]                     | []string | any                                      | []         | No       |
| `source.customFieldMappings`             | Mappings of format `customFieldName = option`. Currently, supported options are `contact`, `owner`, `description`.       | [**vmware**]               | []string | any                                      | []         | No       |
| `source.defaultIPv4MaskBits`             | Default IPv4 subnet mask bits when not provided by the source (e.g. oVirt guest agent).                                  | [**ovirt**]                | int      | 1-32                                     | 32         | No       |
| `source.defaultIPv6MaskBits`             | Default IPv6 subnet mask bits when not provided by the source (e.g. oVirt guest agent).                                  | [**ovirt**]                | int      | 1-128                                    | 128        | No       |
| `source.targetInterface`                 | Name of the interface on the target VM/Device to assign VIPs to. The target is resolved by looking up the source hostname IP in NetBox. | [**f5**]                   | string   | any                                      | ""         | No       |
| `source.caFile`                          | Path to a self signed certificate for the source.                                                                        | any                        | string   | Valid path                               | ""         | No       |
| `source.projectName`                     | Name of the OpenStack project to scope the authentication ticket to.                                                     | [**openstack**]            | string   | any                                      | ""         | No       |
| `source.projectID`                       | ID of the OpenStack project. Overrides `projectName` if provided.                                                        | [**openstack**]            | string   | any                                      | ""         | No       |
| `source.tenantName`                      | Alias for `projectName`.                                                                                                 | [**openstack**]            | string   | any                                      | ""         | No       |
| `source.tenantID`                        | Alias for `projectID`.                                                                                                   | [**openstack**]            | string   | any                                      | ""         | No       |
| `source.domainName`                      | Domain name for user authentication. If prefixed with `id|`, it acts as `domainID` directly.                             | [**openstack**]            | string   | any                                      | "Default"  | No       |
| `source.domainID`                        | ID of the OpenStack domain for user authentication. Use instead of `domainName` if provided.                             | [**openstack**]            | string   | any                                      | ""         | No       |
| `source.projectDomainName`               | Domain name for project scoping. Defaults to `domainName` if not specified.                                              | [**openstack**]            | string   | any                                      | "Default"  | No       |
| `source.projectDomainID`                 | ID of the project domain for project scoping. Use instead of `projectDomainName` if provided; defaults to `domainID` only when neither `projectDomainName` nor `projectDomainID` is set. | [**openstack**]            | string   | any                                      | ""         | No       |
| `source.clusterName`                     | Name to use when creating the NetBox cluster representation.                                                             | [**openstack**]            | string   | any                                      | "OpenStack Cloud" | No       |
| `source.clusterType`                     | Type categorization string of the cluster to use/create in NetBox.                                                       | [**openstack**]            | string   | any                                      | "OpenStack"| No       |
| `source.clusterGroupName`                | Name to use when creating the NetBox cluster group.                                                                      | [**openstack**]            | string   | any                                      | "OpenStack"| No       |

### Example config

```yaml
logger:
  level: 1
  dest: ""

netbox:
  apiToken: "el1aof2azu6n50ks5zcenp3..."
  hostname: "netbox.example.com"
  httpScheme: http
  port: 443
  timeout: 30
  sourcePriority: ["olvm", "prodvmware", "prodprox", "dnacenter", "testvmware", "pa-uk", "fmc-lab"] # Not required, but recommended

source:
  - name: olvm
    type: ovirt
    hostname: ovirt.example.com
    port: 443
    username: "admin"
    password: "topsecret"
    interfaceFilter: (cali|vxlan|flannel|docker|[a-f0-9]{15})

  - name: prodvmware
    type: vmware
    hostname: vcenter.example.com
    username: user
    password: "top_secret"
    clusterSiteRelations:
      - .* = ExampleSite
    hostSiteRelations:
      - .*_NYC = New York
      - nyc.* = New York
    customFieldMappings: # Here we define map of our custom field names, to 3 option [email, owner, description]
      - Mail = email
      - Creator = owner
      - Description = description

  - name: prodprox
    type: proxmox
    username: svc@pve
    password: changeme
    # Or authenticate with a Proxmox API token instead of username/password:
    # apiTokenID: svc@pve!netbox-ssot
    # apiTokenSecret: "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
    hostname: 192.168.1.254
    port: 8006
    validateCert: false
    clusterSiteRelations:
     - .* = Site

  - name: forti
    type: fortigate
    hostname: forti.example.com
    apiToken: "apitokenhere"
    validateCert: False
    hostTenantRelations:
      - .* = MyTenant
    hostSiteRelations:
      - .* = MyTenant
    vlanTenantRelations:
      - .* = MyTenant

  - name: pa-uk
    type: paloalto
    hostname: 192.168.1.52
    username: user
    password: passw0rd
    hostTenantRelations:
      - .* = MyTenant
    hostSiteRelations:
      - .* = MySite
    vlanTenantRelations:
      - .* = MyTenant
    collectArpData: true

  - name: dnacenter
    type: dnac
    hostname: dnac.example.com
    username: user
    password: "pa$$w0rd"
    vlanTenantRelations:
      - .* = MyTenant

  - name: fmc-lab
    type: fmc
    hostname: 172.16.1.30
    username: user
    password: password
    validateCert: False
    hostTenantRelations:
      - .* = MyTenant
    hostSiteRelations:
      - .* = MySite
    vlanTenantRelations:
      - .* = MyTenant

  - name: cs1
    type: ios-xe
    hostname: 10.10.1.1
    username: user
    password: password
    port: 830
    validateCert: False
    hostTenantRelations:
      - .* = MyTenant
    hostSiteRelations:
      - .* = MySite
    vlanTenantRelations:
      - .* = MyTenant
    collectArpData:
      true

  - name: "My Cloud"
    type: openstack
    hostname: "https://openstack.example:5000/v3"
    username: "user"
    password: "password"
    projectName: "My Project"
    domainName: "Default"              # Domain for user authentication
    projectDomainName: "Project_Domain" # Domain for project scoping (optional, defaults to domainName)
    clusterName: "OS1"
    clusterType: "OpenStack"

```

## Deployment

### Via docker

```bash
docker run -v /path/to/config.yaml:/app/config.yaml ghcr.io/bl4ko/netbox-ssot
```

### Via k8s

Create k8s secret from self defined config.yaml:

```yaml
kubectl create secret generic netbox-ssot-secret --from-file=config.yaml
```

Apply [cronjob](./k8s/cronjob.yaml) with custom settings:

```yaml
kubectl apply -f cronjob.yaml
```

#### Using self signed certificate

Create self signed certificate e.g.:

```yaml
kubectl create secret generic netbox-ssot-cert --from-file=sub.pem=./sub.pem
```

Use [cronjob with cert mounted](./k8s/cronjob_with_cert.yaml):

```yaml
kubectl apply -f cronjob_with_cert.yaml
```
