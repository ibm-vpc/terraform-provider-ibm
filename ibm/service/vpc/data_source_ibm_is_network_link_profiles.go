// Copyright IBM Corp. 2025 All Rights Reserved.
// Licensed under the Mozilla Public License v2.0

package vpc

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/IBM/vpc-go-sdk/vpcv1"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/conns"
	"github.com/IBM-Cloud/terraform-provider-ibm/ibm/flex"
)

func DataSourceIBMIsNetworkLinkProfiles() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceIBMIsNetworkLinkProfilesRead,

		Schema: map[string]*schema.Schema{
			"profiles": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "Collection of network link profiles.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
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
						"name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The globally unique name for this network link profile.",
						},
						"resource_type": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The resource type.",
						},
					},
				},
			},
		},
	}
}

func dataSourceIBMIsNetworkLinkProfilesRead(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	vpcClient, err := meta.(conns.ClientSession).VpcV1API()
	if err != nil {
		tfErr := flex.DiscriminatedTerraformErrorf(err, err.Error(), "(Data) ibm_is_network_link_profiles", "read", "initialize-client")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	listNetworkLinkProfilesOptions := &vpcv1.ListNetworkLinkProfilesOptions{}

	var pager *vpcv1.NetworkLinkProfilesPager
	pager, err = vpcClient.NewNetworkLinkProfilesPager(listNetworkLinkProfilesOptions)
	if err != nil {
		tfErr := flex.TerraformErrorf(err, err.Error(), "(Data) ibm_is_network_link_profiles", "read")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	allItems, err := pager.GetAll()
	if err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("NetworkLinkProfilesPager.GetAll() failed %s", err), "(Data) ibm_is_network_link_profiles", "read")
		log.Printf("[DEBUG] %s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	d.SetId(dataSourceIBMIsNetworkLinkProfilesID(d))

	mapSlice := []map[string]interface{}{}
	for i := range allItems {
		mapSlice = append(mapSlice, dataSourceIBMIsNetworkLinkProfileToMap(&allItems[i]))
	}

	if err = d.Set("profiles", mapSlice); err != nil {
		return flex.DiscriminatedTerraformErrorf(err, fmt.Sprintf("Error setting profiles %s", err), "(Data) ibm_is_network_link_profiles", "read", "profiles-set").GetDiag()
	}

	return nil
}

// dataSourceIBMIsNetworkLinkProfilesID returns a reasonable ID for the list.
func dataSourceIBMIsNetworkLinkProfilesID(d *schema.ResourceData) string {
	return time.Now().UTC().String()
}
