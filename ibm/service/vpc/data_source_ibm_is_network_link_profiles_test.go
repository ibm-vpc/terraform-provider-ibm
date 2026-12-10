// Copyright IBM Corp. 2025 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package vpc_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
)

func TestAccIBMIsNetworkLinkProfilesDataSourceBasic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMIsNetworkLinkProfilesDataSourceConfigBasic(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.ibm_is_network_link_profiles.is_network_link_profiles", "profiles.#"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_link_profiles.is_network_link_profiles", "profiles.0.family"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_link_profiles.is_network_link_profiles", "profiles.0.bandwidth"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_link_profiles.is_network_link_profiles", "profiles.0.href"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_link_profiles.is_network_link_profiles", "profiles.0.name"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_link_profiles.is_network_link_profiles", "profiles.0.resource_type"),
				),
			},
		},
	})
}

func testAccCheckIBMIsNetworkLinkProfilesDataSourceConfigBasic() string {
	return `
		data "ibm_is_network_link_profiles" "is_network_link_profiles" {
		}
	`
}
