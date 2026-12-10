// Copyright IBM Corp. 2025 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package vpc_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
)

// Network links are provisioned outside of Terraform, so these tests require at least one
// network link to exist in the account/region under test.
func TestAccIBMIsNetworkLinksDataSourceBasic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMIsNetworkLinksDataSourceConfigBasic(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.ibm_is_network_links.is_network_links", "network_links.#"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_links.is_network_links", "network_links.0.id"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_links.is_network_links", "network_links.0.crn"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_links.is_network_links", "network_links.0.href"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_links.is_network_links", "network_links.0.name"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_links.is_network_links", "network_links.0.created_at"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_links.is_network_links", "network_links.0.lifecycle_state"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_links.is_network_links", "network_links.0.resource_type"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_links.is_network_links", "network_links.0.profile.0.name"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_links.is_network_links", "network_links.0.target.0.crn"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_links.is_network_links", "network_links.0.target.0.resource_type"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_links.is_network_links", "network_links.0.virtual_network_interface.0.id"),
				),
			},
		},
	})
}

// TestAccIBMIsNetworkLinksDataSourceResourceGroupFilter verifies that the resource_group filter is accepted.
// The result may legitimately be empty, so only the presence of the collection is asserted.
func TestAccIBMIsNetworkLinksDataSourceResourceGroupFilter(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMIsNetworkLinksDataSourceConfigResourceGroup(acc.IsResourceGroupID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.ibm_is_network_links.is_network_links", "resource_group", acc.IsResourceGroupID),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_links.is_network_links", "network_links.#"),
				),
			},
		},
	})
}

// TestAccIBMIsVirtualNetworkInterfacesNetworkLinkTargetDataSource verifies that the virtual network interfaces
// collection exposes the network link reference (including the nested target) for a network link target.
// The collection is not filterable by target, so the entry for the first network link's VNI is selected by id.
func TestAccIBMIsVirtualNetworkInterfacesNetworkLinkTargetDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMIsVirtualNetworkInterfacesNetworkLinkTargetConfig(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckOutput("target_resource_type", "network_link"),
					resource.TestCheckOutput("target_crn_set", "true"),
					resource.TestCheckOutput("target_target_crn_set", "true"),
					resource.TestCheckOutput("target_target_resource_type_set", "true"),
				),
			},
		},
	})
}

func testAccCheckIBMIsNetworkLinksDataSourceConfigResourceGroup(resourceGroupID string) string {
	return fmt.Sprintf(`
		data "ibm_is_network_links" "is_network_links" {
			resource_group = "%s"
		}
	`, resourceGroupID)
}

func testAccCheckIBMIsVirtualNetworkInterfacesNetworkLinkTargetConfig() string {
	return `
		data "ibm_is_network_links" "is_network_links" {
		}
		data "ibm_is_virtual_network_interfaces" "is_vnis" {
		}
		locals {
			link_vni_id = data.ibm_is_network_links.is_network_links.network_links.0.virtual_network_interface.0.id
			link_vni    = [for v in data.ibm_is_virtual_network_interfaces.is_vnis.virtual_network_interfaces : v if v.id == local.link_vni_id][0]
		}
		output "target_resource_type" {
			value = local.link_vni.target.0.resource_type
		}
		output "target_crn_set" {
			value = local.link_vni.target.0.crn != ""
		}
		output "target_target_crn_set" {
			value = local.link_vni.target.0.target.0.crn != ""
		}
		output "target_target_resource_type_set" {
			value = local.link_vni.target.0.target.0.resource_type != ""
		}
	`
}

func testAccCheckIBMIsNetworkLinksDataSourceConfigBasic() string {
	return `
		data "ibm_is_network_links" "is_network_links" {
		}
	`
}
