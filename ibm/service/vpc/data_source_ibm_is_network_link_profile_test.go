// Copyright IBM Corp. 2025 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package vpc_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"

	acc "github.com/IBM-Cloud/terraform-provider-ibm/ibm/acctest"
)

func TestAccIBMIsNetworkLinkProfileDataSourceBasic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:  func() { acc.TestAccPreCheck(t) },
		Providers: acc.TestAccProviders,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckIBMIsNetworkLinkProfileDataSourceConfigBasic(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.ibm_is_network_link_profile.is_network_link_profile", "name"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_link_profile.is_network_link_profile", "bandwidth"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_link_profile.is_network_link_profile", "family"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_link_profile.is_network_link_profile", "href"),
					resource.TestCheckResourceAttrSet("data.ibm_is_network_link_profile.is_network_link_profile", "resource_type"),
					resource.TestCheckResourceAttrPair(
						"data.ibm_is_network_link_profile.is_network_link_profile", "name",
						"data.ibm_is_network_link_profiles.is_network_link_profiles", "profiles.0.name"),
				),
			},
		},
	})
}

func testAccCheckIBMIsNetworkLinkProfileDataSourceConfigBasic() string {
	return `
		data "ibm_is_network_link_profiles" "is_network_link_profiles" {
		}
		data "ibm_is_network_link_profile" "is_network_link_profile" {
			name = data.ibm_is_network_link_profiles.is_network_link_profiles.profiles.0.name
		}
	`
}
