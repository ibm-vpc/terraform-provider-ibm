// Copyright IBM Corp. 2025 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package vpc

import (
	"context"
	"fmt"
	"log"

	"github.com/IBM/vpc-go-sdk/vpcv1"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
)

func DataSourceIBMIsNetworkLinkProfile() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceIBMIsNetworkLinkProfileRead,

		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "The network link profile name.",
			},
			"bandwidth": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "The bandwidth (in gigabits per second) for network links with this profile.",
			},
			"family": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The product family this network link profile belongs to.",
			},
			"href": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The URL for this network link profile.",
			},
			"resource_type": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The resource type.",
			},
		},
	}
}

func dataSourceIBMIsNetworkLinkProfileRead(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	vpcClient, err := meta.(conns.ClientSession).VpcV1API()
	if err != nil {
		tfErr := flex.DiscriminatedTerraformErrorf(err, err.Error(), "(Data) ibm_is_network_link_profile", "read", "initialize-client")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	getNetworkLinkProfileOptions := &vpcv1.GetNetworkLinkProfileOptions{}
	getNetworkLinkProfileOptions.SetName(d.Get("name").(string))

	networkLinkProfile, _, err := vpcClient.GetNetworkLinkProfileWithContext(context, getNetworkLinkProfileOptions)
	if err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("GetNetworkLinkProfileWithContext failed: %s", err.Error()), "(Data) ibm_is_network_link_profile", "read")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	d.SetId(*networkLinkProfile.Name)

	profileMap := dataSourceIBMIsNetworkLinkProfileToMap(networkLinkProfile)
	for _, key := range []string{"bandwidth", "family", "href", "name", "resource_type"} {
		if value, ok := profileMap[key]; ok {
			if err = d.Set(key, value); err != nil {
				return flex.DiscriminatedTerraformErrorf(err, fmt.Sprintf("Error setting %s: %s", key, err), "(Data) ibm_is_network_link_profile", "read", fmt.Sprintf("set-%s", key)).GetDiag()
			}
		}
	}

	return nil
}

func dataSourceIBMIsNetworkLinkProfileToMap(model *vpcv1.NetworkLinkProfile) map[string]interface{} {
	modelMap := make(map[string]interface{})
	if model.Bandwidth != nil {
		modelMap["bandwidth"] = flex.IntValue(model.Bandwidth)
	}
	if model.Family != nil {
		modelMap["family"] = *model.Family
	}
	if model.Href != nil {
		modelMap["href"] = *model.Href
	}
	if model.Name != nil {
		modelMap["name"] = *model.Name
	}
	if model.ResourceType != nil {
		modelMap["resource_type"] = *model.ResourceType
	}
	return modelMap
}
