package common

import (
	"context"
	"testing"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/netbox/inventory"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/netbox/service"
	"github.com/bl4ko/netbox-ssot/internal/utils"
)

func setupMockServer(t *testing.T) {
	t.Helper()
	mockServer := service.CreateMockServer()
	t.Cleanup(mockServer.Close)
	service.MockNetboxClient.BaseURL = mockServer.URL
}

func testCtx() context.Context {
	return context.WithValue(context.Background(), constants.CtxSourceKey, "test")
}

func TestMatchClusterToTenant_NilRelations(t *testing.T) {
	t.Parallel()
	tenant, err := MatchClusterToTenant(context.Background(), nil, "test-cluster", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tenant != nil {
		t.Errorf("expected nil tenant for nil relations, got %v", tenant)
	}
}

func TestMatchClusterToSite_NilRelations(t *testing.T) {
	t.Parallel()
	site, err := MatchClusterToSite(context.Background(), nil, "test-cluster", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if site != nil {
		t.Errorf("expected nil site for nil relations, got %v", site)
	}
}

func TestMatchVlanToTenant_NilRelations(t *testing.T) {
	t.Parallel()
	tenant, err := MatchVlanToTenant(context.Background(), nil, "test-vlan", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tenant != nil {
		t.Errorf("expected nil tenant for nil relations, got %v", tenant)
	}
}

func TestMatchVlanToSite_NilRelations(t *testing.T) {
	t.Parallel()
	site, err := MatchVlanToSite(context.Background(), nil, "test-vlan", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if site != nil {
		t.Errorf("expected nil site for nil relations, got %v", site)
	}
}

func TestMatchHostToSite_NilRelations(t *testing.T) {
	t.Parallel()
	site, err := MatchHostToSite(context.Background(), nil, "test-host", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if site != nil {
		t.Errorf("expected nil site for nil relations, got %v", site)
	}
}

func TestMatchHostToTenant_NilRelations(t *testing.T) {
	t.Parallel()
	tenant, err := MatchHostToTenant(context.Background(), nil, "test-host", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tenant != nil {
		t.Errorf("expected nil tenant for nil relations, got %v", tenant)
	}
}

func TestMatchHostToRole_NilRelations(t *testing.T) {
	t.Parallel()
	role, err := MatchHostToRole(context.Background(), nil, "test-host", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if role != nil {
		t.Errorf("expected nil role for nil relations, got %v", role)
	}
}

func TestMatchVMToTenant_NilRelations(t *testing.T) {
	t.Parallel()
	tenant, err := MatchVMToTenant(context.Background(), nil, "test-vm", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tenant != nil {
		t.Errorf("expected nil tenant for nil relations, got %v", tenant)
	}
}

func TestMatchVMToRole_NilRelations(t *testing.T) {
	t.Parallel()
	role, err := MatchVMToRole(context.Background(), nil, "test-vm", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if role != nil {
		t.Errorf("expected nil role for nil relations, got %v", role)
	}
}

func TestMatchIPToVRF_NilRelations(t *testing.T) {
	t.Parallel()
	vrf, err := MatchIPToVRF(context.Background(), nil, "10.0.0.1/24", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if vrf != nil {
		t.Errorf("expected nil VRF for nil relations, got %v", vrf)
	}
}

func TestMatchClusterToTenant_NoMatch(t *testing.T) {
	t.Parallel()
	relations := utils.RegexRelations{
		{Regex: "^prod-.*$", Value: "Production"},
	}
	tenant, err := MatchClusterToTenant(context.Background(), nil, "dev-cluster", relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tenant != nil {
		t.Errorf("expected nil tenant for non-matching cluster, got %v", tenant)
	}
}

func TestMatchClusterToSite_NoMatch(t *testing.T) {
	t.Parallel()
	relations := utils.RegexRelations{
		{Regex: "^prod-.*$", Value: "Datacenter1"},
	}
	site, err := MatchClusterToSite(context.Background(), nil, "dev-cluster", relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if site != nil {
		t.Errorf("expected nil site for non-matching cluster, got %v", site)
	}
}

func TestMatchIPToVRF_NoMatch(t *testing.T) {
	t.Parallel()
	relations := utils.RegexRelations{
		{Regex: "^192\\.168\\..*$", Value: "internal-vrf"},
	}
	vrf, err := MatchIPToVRF(context.Background(), nil, "10.0.0.1/24", relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if vrf != nil {
		t.Errorf("expected nil VRF for non-matching IP, got %v", vrf)
	}
}

func TestMatchHostToTenant_NoMatch(t *testing.T) {
	t.Parallel()
	relations := utils.RegexRelations{
		{Regex: "^prod-.*$", Value: "Tenant1"},
	}
	tenant, err := MatchHostToTenant(context.Background(), nil, "dev-host", relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tenant != nil {
		t.Errorf("expected nil tenant, got %v", tenant)
	}
}

func TestMatchHostToRole_NoMatch(t *testing.T) {
	t.Parallel()
	relations := utils.RegexRelations{
		{Regex: "^prod-.*$", Value: "Role1"},
	}
	role, err := MatchHostToRole(context.Background(), nil, "dev-host", relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if role != nil {
		t.Errorf("expected nil role, got %v", role)
	}
}

func TestMatchVMToTenant_NoMatch(t *testing.T) {
	t.Parallel()
	relations := utils.RegexRelations{
		{Regex: "^prod-.*$", Value: "Tenant1"},
	}
	tenant, err := MatchVMToTenant(context.Background(), nil, "dev-vm", relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tenant != nil {
		t.Errorf("expected nil tenant, got %v", tenant)
	}
}

func TestMatchVMToRole_NoMatch(t *testing.T) {
	t.Parallel()
	relations := utils.RegexRelations{
		{Regex: "^prod-.*$", Value: "Role1"},
	}
	role, err := MatchVMToRole(context.Background(), nil, "dev-vm", relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if role != nil {
		t.Errorf("expected nil role, got %v", role)
	}
}

func TestMatchVlanToTenant_NoMatch(t *testing.T) {
	t.Parallel()
	relations := utils.RegexRelations{
		{Regex: "^prod-.*$", Value: "Tenant1"},
	}
	tenant, err := MatchVlanToTenant(context.Background(), nil, "dev-vlan", relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tenant != nil {
		t.Errorf("expected nil tenant, got %v", tenant)
	}
}

func TestMatchVlanToSite_NoMatch(t *testing.T) {
	t.Parallel()
	relations := utils.RegexRelations{
		{Regex: "^prod-.*$", Value: "Site1"},
	}
	site, err := MatchVlanToSite(context.Background(), nil, "dev-vlan", relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if site != nil {
		t.Errorf("expected nil site, got %v", site)
	}
}

func TestMatchClusterToTenant_InvalidRegex(t *testing.T) {
	t.Parallel()
	relations := utils.RegexRelations{
		{Regex: "[invalid", Value: "Tenant1"},
	}
	_, err := MatchClusterToTenant(context.Background(), nil, "test-cluster", relations)
	if err == nil {
		t.Fatal("expected error for invalid regex, got nil")
	}
}

func TestMatchClusterToSite_InvalidRegex(t *testing.T) {
	t.Parallel()
	relations := utils.RegexRelations{
		{Regex: "[invalid", Value: "Site1"},
	}
	_, err := MatchClusterToSite(context.Background(), nil, "test-cluster", relations)
	if err == nil {
		t.Fatal("expected error for invalid regex, got nil")
	}
}

func TestMatchHostToSite_InvalidRegex(t *testing.T) {
	t.Parallel()
	relations := utils.RegexRelations{
		{Regex: "[invalid", Value: "Site1"},
	}
	_, err := MatchHostToSite(context.Background(), nil, "test-host", relations)
	if err == nil {
		t.Fatal("expected error for invalid regex, got nil")
	}
}

func TestMatchHostToTenant_InvalidRegex(t *testing.T) {
	t.Parallel()
	relations := utils.RegexRelations{
		{Regex: "[invalid", Value: "Tenant1"},
	}
	_, err := MatchHostToTenant(context.Background(), nil, "test-host", relations)
	if err == nil {
		t.Fatal("expected error for invalid regex, got nil")
	}
}

func TestMatchHostToRole_InvalidRegex(t *testing.T) {
	t.Parallel()
	relations := utils.RegexRelations{
		{Regex: "[invalid", Value: "Role1"},
	}
	_, err := MatchHostToRole(context.Background(), nil, "test-host", relations)
	if err == nil {
		t.Fatal("expected error for invalid regex, got nil")
	}
}

func TestMatchVMToTenant_InvalidRegex(t *testing.T) {
	t.Parallel()
	relations := utils.RegexRelations{
		{Regex: "[invalid", Value: "Tenant1"},
	}
	_, err := MatchVMToTenant(context.Background(), nil, "test-vm", relations)
	if err == nil {
		t.Fatal("expected error for invalid regex, got nil")
	}
}

func TestMatchVMToRole_InvalidRegex(t *testing.T) {
	t.Parallel()
	relations := utils.RegexRelations{
		{Regex: "[invalid", Value: "Role1"},
	}
	_, err := MatchVMToRole(context.Background(), nil, "test-vm", relations)
	if err == nil {
		t.Fatal("expected error for invalid regex, got nil")
	}
}

func TestMatchVlanToTenant_InvalidRegex(t *testing.T) {
	t.Parallel()
	relations := utils.RegexRelations{
		{Regex: "[invalid", Value: "Tenant1"},
	}
	_, err := MatchVlanToTenant(context.Background(), nil, "test-vlan", relations)
	if err == nil {
		t.Fatal("expected error for invalid regex, got nil")
	}
}

func TestMatchVlanToSite_InvalidRegex(t *testing.T) {
	t.Parallel()
	relations := utils.RegexRelations{
		{Regex: "[invalid", Value: "Site1"},
	}
	_, err := MatchVlanToSite(context.Background(), nil, "test-vlan", relations)
	if err == nil {
		t.Fatal("expected error for invalid regex, got nil")
	}
}

func TestMatchIPToVRF_InvalidRegex(t *testing.T) {
	t.Parallel()
	relations := utils.RegexRelations{
		{Regex: "[invalid", Value: "vrf1"},
	}
	_, err := MatchIPToVRF(context.Background(), nil, "10.0.0.1", relations)
	if err == nil {
		t.Fatal("expected error for invalid regex, got nil")
	}
}

func TestMatchClusterToTenant_MatchExisting(t *testing.T) {
	setupMockServer(t)
	nbi := inventory.MockInventory
	relations := utils.RegexRelations{
		{Regex: "^test-.*$", Value: "existing_tenant1"},
	}
	tenant, err := MatchClusterToTenant(testCtx(), nbi, "test-cluster", relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tenant == nil {
		t.Fatal("expected non-nil tenant")
	}
	if tenant.Name != "existing_tenant1" {
		t.Errorf("expected tenant name 'existing_tenant1', got %q", tenant.Name)
	}
}

func TestMatchClusterToSite_MatchExisting(t *testing.T) {
	setupMockServer(t)
	nbi := inventory.MockInventory
	relations := utils.RegexRelations{
		{Regex: "^test-.*$", Value: "existing_site1"},
	}
	site, err := MatchClusterToSite(testCtx(), nbi, "test-cluster", relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if site == nil {
		t.Fatal("expected non-nil site")
	}
	if site.Name != "existing_site1" {
		t.Errorf("expected site name 'existing_site1', got %q", site.Name)
	}
}

func TestMatchVlanToTenant_MatchExisting(t *testing.T) {
	setupMockServer(t)
	nbi := inventory.MockInventory
	relations := utils.RegexRelations{
		{Regex: "^vlan-.*$", Value: "existing_tenant2"},
	}
	tenant, err := MatchVlanToTenant(testCtx(), nbi, "vlan-100", relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tenant == nil {
		t.Fatal("expected non-nil tenant")
	}
	if tenant.Name != "existing_tenant2" {
		t.Errorf("expected tenant name 'existing_tenant2', got %q", tenant.Name)
	}
}

func TestMatchVlanToSite_MatchExisting(t *testing.T) {
	setupMockServer(t)
	nbi := inventory.MockInventory
	relations := utils.RegexRelations{
		{Regex: "^vlan-.*$", Value: "existing_site2"},
	}
	site, err := MatchVlanToSite(testCtx(), nbi, "vlan-100", relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if site == nil {
		t.Fatal("expected non-nil site")
	}
	if site.Name != "existing_site2" {
		t.Errorf("expected site name 'existing_site2', got %q", site.Name)
	}
}

func TestMatchVMToTenant_MatchExisting(t *testing.T) {
	setupMockServer(t)
	nbi := inventory.MockInventory
	relations := utils.RegexRelations{
		{Regex: "^vm-.*$", Value: "existing_tenant1"},
	}
	tenant, err := MatchVMToTenant(testCtx(), nbi, "vm-web01", relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tenant == nil {
		t.Fatal("expected non-nil tenant")
	}
	if tenant.Name != "existing_tenant1" {
		t.Errorf("expected tenant name 'existing_tenant1', got %q", tenant.Name)
	}
}

func TestMatchClusterToTenant_MatchNew(t *testing.T) {
	setupMockServer(t)
	nbi := inventory.MockInventory
	relations := utils.RegexRelations{
		{Regex: "^prod-.*$", Value: "brand-new-tenant"},
	}
	tenant, err := MatchClusterToTenant(testCtx(), nbi, "prod-cluster", relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tenant == nil {
		t.Fatal("expected non-nil tenant")
	}
}

func TestMatchClusterToSite_MatchNew(t *testing.T) {
	setupMockServer(t)
	nbi := inventory.MockInventory
	relations := utils.RegexRelations{
		{Regex: "^prod-.*$", Value: "brand-new-site"},
	}
	site, err := MatchClusterToSite(testCtx(), nbi, "prod-cluster", relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if site == nil {
		t.Fatal("expected non-nil site")
	}
}

func TestMatchHostToSite_MatchNew(t *testing.T) {
	setupMockServer(t)
	nbi := inventory.MockInventory
	relations := utils.RegexRelations{
		{Regex: "^host-.*$", Value: "new-dc-site"},
	}
	site, err := MatchHostToSite(testCtx(), nbi, "host-01", relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if site == nil {
		t.Fatal("expected non-nil site")
	}
}

func TestMatchHostToTenant_MatchNew(t *testing.T) {
	setupMockServer(t)
	nbi := inventory.MockInventory
	relations := utils.RegexRelations{
		{Regex: "^host-.*$", Value: "new-host-tenant"},
	}
	tenant, err := MatchHostToTenant(testCtx(), nbi, "host-01", relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tenant == nil {
		t.Fatal("expected non-nil tenant")
	}
}

func TestMatchHostToRole_MatchNew(t *testing.T) {
	setupMockServer(t)
	nbi := inventory.MockInventory
	relations := utils.RegexRelations{
		{Regex: "^host-.*$", Value: "new-server-role"},
	}
	role, err := MatchHostToRole(testCtx(), nbi, "host-01", relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if role == nil {
		t.Fatal("expected non-nil role")
	}
}

func TestMatchVMToTenant_MatchNew(t *testing.T) {
	setupMockServer(t)
	nbi := inventory.MockInventory
	relations := utils.RegexRelations{
		{Regex: "^vm-new-.*$", Value: "brand-new-vm-tenant"},
	}
	tenant, err := MatchVMToTenant(testCtx(), nbi, "vm-new-01", relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tenant == nil {
		t.Fatal("expected non-nil tenant")
	}
}

func TestMatchVMToRole_MatchNew(t *testing.T) {
	setupMockServer(t)
	nbi := inventory.MockInventory
	relations := utils.RegexRelations{
		{Regex: "^vm-.*$", Value: "new-vm-role"},
	}
	role, err := MatchVMToRole(testCtx(), nbi, "vm-app01", relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if role == nil {
		t.Fatal("expected non-nil role")
	}
}

func TestMatchVlanToSite_MatchNew(t *testing.T) {
	setupMockServer(t)
	nbi := inventory.MockInventory
	relations := utils.RegexRelations{
		{Regex: "^vlan-new-.*$", Value: "brand-new-vlan-site"},
	}
	site, err := MatchVlanToSite(testCtx(), nbi, "vlan-new-100", relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if site == nil {
		t.Fatal("expected non-nil site")
	}
}

func TestMatchVlanToTenant_MatchNew(t *testing.T) {
	setupMockServer(t)
	nbi := inventory.MockInventory
	relations := utils.RegexRelations{
		{Regex: "^vlan-new-.*$", Value: "brand-new-vlan-tenant"},
	}
	tenant, err := MatchVlanToTenant(testCtx(), nbi, "vlan-new-100", relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tenant == nil {
		t.Fatal("expected non-nil tenant")
	}
}

func TestMatchHostToSite_NoMatchReturnsDefault(t *testing.T) {
	setupMockServer(t)
	nbi := inventory.MockInventory
	relations := utils.RegexRelations{
		{Regex: "^prod-.*$", Value: "prod-site"},
	}
	site, err := MatchHostToSite(testCtx(), nbi, "dev-host", relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if site != nil {
		t.Errorf("expected nil site when no match and no default site, got %v", site)
	}
}

func TestMatchHostToSite_FirstMatchingRelationWins(t *testing.T) {
	setupMockServer(t)
	nbi := inventory.MockInventory
	relations := utils.RegexRelations{
		{Regex: "host-a", Value: "SiteA"},
		{Regex: "host-b", Value: "SiteB"},
		{Regex: ".*", Value: "DefaultSite"},
	}
	for _, tc := range []struct {
		hostName string
		wantSite string
	}{{"host-a", "SiteA"}, {"host-b", "SiteB"}} {
		site, err := MatchHostToSite(testCtx(), nbi, tc.hostName, relations)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if site == nil {
			t.Fatal("expected non-nil site")
		}
		if site.Name != tc.wantSite {
			t.Errorf("host %s: expected site %q, got %q", tc.hostName, tc.wantSite, site.Name)
		}
	}
	site, err := MatchHostToSite(testCtx(), nbi, "other-host", relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if site == nil || site.Name != "DefaultSite" {
		t.Errorf("host other-host: expected site 'DefaultSite', got %v", site)
	}
}

func TestMatchClusterToSite_FirstMatchingRelationWins(t *testing.T) {
	setupMockServer(t)
	nbi := inventory.MockInventory
	relations := utils.RegexRelations{
		{Regex: "cluster-a", Value: "SiteA"},
		{Regex: ".*", Value: "DefaultSite"},
	}
	site, err := MatchClusterToSite(testCtx(), nbi, "cluster-a", relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if site == nil || site.Name != "SiteA" {
		t.Errorf("expected site 'SiteA', got %v", site)
	}
	site, err = MatchClusterToSite(testCtx(), nbi, "other-cluster", relations)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if site == nil || site.Name != "DefaultSite" {
		t.Errorf("expected site 'DefaultSite' for unmatched cluster, got %v", site)
	}
}

func TestMatchIPToVRF_CIDRStripped(t *testing.T) {
	t.Parallel()
	relations := utils.RegexRelations{
		{Regex: "^10\\.0\\..*$", Value: "internal-vrf"},
	}
	_, err := MatchIPToVRF(context.Background(), inventory.MockInventory, "10.0.0.1/24", relations)
	if err == nil {
		t.Fatal("expected error for VRF not found in inventory, got nil")
	}
}

func TestMatchIPToVRF_PlainIP(t *testing.T) {
	t.Parallel()
	relations := utils.RegexRelations{
		{Regex: "^10\\.0\\..*$", Value: "internal-vrf"},
	}
	_, err := MatchIPToVRF(context.Background(), inventory.MockInventory, "10.0.0.1", relations)
	if err == nil {
		t.Fatal("expected error for VRF not found in inventory, got nil")
	}
}

func TestMatchIPToVRF_VRFNotInInventory(t *testing.T) {
	setupMockServer(t)
	nbi := inventory.MockInventory
	relations := utils.RegexRelations{
		{Regex: "^172\\.16\\..*$", Value: "nonexistent-vrf"},
	}
	_, err := MatchIPToVRF(testCtx(), nbi, "172.16.0.1/24", relations)
	if err == nil {
		t.Fatal("expected error for VRF not found in inventory")
	}

	_ = &objects.VRF{
		NetboxObject: objects.NetboxObject{ID: 1},
		Name:         "test-vrf",
	}
}

func TestMatchVlanToGroup_DefaultGroupName_NilRelations(t *testing.T) {
	setupMockServer(t)
	nbi := inventory.MockInventory
	vlanGroup, err := MatchVlanToGroup(testCtx(), nbi, "ovirtmgmt", nil, nil, nil, "DC1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if vlanGroup == nil {
		t.Fatal("expected non-nil vlan group")
	}
	if vlanGroup.Name != "DC1" {
		t.Errorf("expected vlan group name 'DC1', got %q", vlanGroup.Name)
	}
}

func TestMatchVlanToGroup_DefaultGroupName_NoRelationMatch(t *testing.T) {
	setupMockServer(t)
	nbi := inventory.MockInventory
	relations := utils.RegexRelations{
		{Regex: "^prod-.*$", Value: "prod-group"},
	}
	vlanGroup, err := MatchVlanToGroup(testCtx(), nbi, "ovirtmgmt", nil, relations, nil, "DC1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if vlanGroup == nil {
		t.Fatal("expected non-nil vlan group")
	}
	if vlanGroup.Name != "DC1" {
		t.Errorf("expected vlan group name 'DC1', got %q", vlanGroup.Name)
	}
}

func TestMatchVlanToGroup_RelationMatchOverridesDefault(t *testing.T) {
	setupMockServer(t)
	nbi := inventory.MockInventory
	relations := utils.RegexRelations{
		{Regex: "^ovirt.*$", Value: "explicit-group"},
	}
	vlanGroup, err := MatchVlanToGroup(testCtx(), nbi, "ovirtmgmt", nil, relations, nil, "DC1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if vlanGroup == nil {
		t.Fatal("expected non-nil vlan group")
	}
	if vlanGroup.Name != "explicit-group" {
		t.Errorf("expected vlan group name 'explicit-group', got %q", vlanGroup.Name)
	}
}

func TestMatchVlanToGroup_EmptyDefault_NilRelations(t *testing.T) {
	setupMockServer(t)
	nbi := inventory.MockInventory
	vlanGroup, err := MatchVlanToGroup(testCtx(), nbi, "ovirtmgmt", nil, nil, nil, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if vlanGroup == nil {
		t.Fatal("expected non-nil vlan group (default site group)")
	}
}

func TestSelectPrimaryIPs(t *testing.T) {
	t.Parallel()

	ip := func(addr string, status *objects.IPAddressStatus) *objects.IPAddress {
		return &objects.IPAddress{Address: addr, Status: status}
	}

	tests := []struct {
		name             string
		ipv4             []*objects.IPAddress
		ipv6             []*objects.IPAddress
		gw4              string
		gw6              string
		permittedSubnets []string
		ignoredSubnets   []string
		wantIPv4         string
		wantIPv6         string
	}{
		{
			name: "prefers default gateway subnet over earlier addresses",
			ipv4: []*objects.IPAddress{
				ip("172.17.0.1/16", &objects.IPAddressStatusActive),
				ip("10.0.0.5/24", &objects.IPAddressStatusActive),
			},
			ipv6: []*objects.IPAddress{
				ip("fd00::1/64", &objects.IPAddressStatusActive),
				ip("2001:db8::5/64", &objects.IPAddressStatusActive),
			},
			gw4:      "10.0.0.1",
			gw6:      "2001:db8::1",
			wantIPv4: "10.0.0.5/24",
			wantIPv6: "2001:db8::5/64",
		},
		{
			name: "skips link-local and loopback addresses",
			ipv4: []*objects.IPAddress{
				ip("127.0.0.1/8", &objects.IPAddressStatusActive),
				ip("169.254.1.2/16", &objects.IPAddressStatusActive),
				ip("10.0.0.5/24", &objects.IPAddressStatusActive),
			},
			ipv6: []*objects.IPAddress{
				ip("::1/128", &objects.IPAddressStatusActive),
				ip("fe80::1/64", &objects.IPAddressStatusActive),
				ip("2001:db8::5/64", &objects.IPAddressStatusActive),
			},
			wantIPv4: "10.0.0.5/24",
			wantIPv6: "2001:db8::5/64",
		},
		{
			name: "returns nil when only link-local addresses exist",
			ipv4: []*objects.IPAddress{
				ip("169.254.10.20/16", &objects.IPAddressStatusActive),
			},
			ipv6: []*objects.IPAddress{
				ip("fe80::1%eth0/64", &objects.IPAddressStatusActive),
			},
			wantIPv4: "",
			wantIPv6: "",
		},
		{
			name: "respects permitted and ignored subnets",
			ipv4: []*objects.IPAddress{
				ip("172.17.0.1/16", &objects.IPAddressStatusActive),
				ip("192.168.1.10/24", &objects.IPAddressStatusActive),
				ip("10.1.2.3/24", &objects.IPAddressStatusActive),
			},
			permittedSubnets: []string{"10.0.0.0/8", "192.168.0.0/16"},
			ignoredSubnets:   []string{"192.168.1.0/24"},
			wantIPv4:         "10.1.2.3/24",
		},
		{
			name: "prefers non-deprecated over deprecated address",
			ipv6: []*objects.IPAddress{
				ip("2001:db8::10/64", &objects.IPAddressStatusDeprecated),
				ip("2001:db8::20/64", &objects.IPAddressStatusSLAAC),
			},
			wantIPv6: "2001:db8::20/64",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got4, got6 := SelectPrimaryIPs(
				tt.ipv4,
				tt.ipv6,
				tt.gw4,
				tt.gw6,
				tt.permittedSubnets,
				tt.ignoredSubnets,
			)
			var addr4, addr6 string
			if got4 != nil {
				addr4 = got4.Address
			}
			if got6 != nil {
				addr6 = got6.Address
			}
			if addr4 != tt.wantIPv4 {
				t.Errorf("SelectPrimaryIPs() ipv4 = %q, want %q", addr4, tt.wantIPv4)
			}
			if addr6 != tt.wantIPv6 {
				t.Errorf("SelectPrimaryIPs() ipv6 = %q, want %q", addr6, tt.wantIPv6)
			}
		})
	}
}
