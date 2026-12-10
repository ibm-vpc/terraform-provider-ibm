// Copyright IBM Corp. 2025 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package vpc_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
)

// Network links are provisioned outside of Terraform, so these tests require at least one
// network link to exist in the account/region under test.
func TestAccIBMIsNetworkLinkDataSourceBasic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMIsNetworkLinkDataSourceConfigBasic(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.ibm_is_network_link.is_network_link", "network_link"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_link.is_network_link", "active"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_link.is_network_link", "created_at"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_link.is_network_link", "crn"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_link.is_network_link", "href"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_link.is_network_link", "lifecycle_state"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_link.is_network_link", "name"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_link.is_network_link", "resource_type"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_link.is_network_link", "profile.0.name"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_link.is_network_link", "target.0.crn"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_link.is_network_link", "target.0.resource_type"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_link.is_network_link", "virtual_network_interface.0.id"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_link.is_network_link", "virtual_network_interface.0.subnet.0.id"),
				),
			},
		},
	})
}

// TestAccIBMIsNetworkLinkVirtualNetworkInterfaceTargetDataSource verifies that a virtual network interface
// whose target is a network link exposes the network link reference (including the nested target) in
// the virtual network interface data sources.
func TestAccIBMIsNetworkLinkVirtualNetworkInterfaceTargetDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMIsNetworkLinkVNITargetDataSourceConfig(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(
						"data.ibm_is_virtual_network_interface.is_vni", "target.0.id",
						"data.ibm_is_network_link.is_network_link", "id"),
					resource.TestCheckResourceAttrPair(
						"data.ibm_is_virtual_network_interface.is_vni", "target.0.crn",
						"data.ibm_is_network_link.is_network_link", "crn"),
					resource.TestCheckResourceAttr("data.ibm_is_virtual_network_interface.is_vni", "target.0.resource_type", "network_link"),
					resource.TestCheckResourceAttrSet("data.ibm_is_virtual_network_interface.is_vni", "target.0.target.0.crn"),
					resource.TestCheckResourceAttrSet("data.ibm_is_virtual_network_interface.is_vni", "target.0.target.0.resource_type"),
				),
			},
		},
	})
}

func testAccCheckIBMIsNetworkLinkDataSourceConfigBasic() string {
	return `
		data "ibm_is_network_links" "is_network_links" {
		}
		data "ibm_is_network_link" "is_network_link" {
			network_link = data.ibm_is_network_links.is_network_links.network_links.0.id
		}
	`
}

func testAccCheckIBMIsNetworkLinkVNITargetDataSourceConfig() string {
	return `
		data "ibm_is_network_links" "is_network_links" {
		}
		data "ibm_is_network_link" "is_network_link" {
			network_link = data.ibm_is_network_links.is_network_links.network_links.0.id
		}
		data "ibm_is_virtual_network_interface" "is_vni" {
			virtual_network_interface = data.ibm_is_network_link.is_network_link.virtual_network_interface.0.id
		}
	`
}
