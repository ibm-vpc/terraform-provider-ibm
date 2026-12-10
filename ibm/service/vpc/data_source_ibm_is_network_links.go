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

func DataSourceIBMIsNetworkLinks() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceIBMIsNetworkLinksRead,

		Schema: map[string]*schema.Schema{
			"resource_group": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Filters the collection to resources with a `resource_group.id` property matching the specified identifier.",
			},
			"network_links": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "Collection of network links.",
				Elem: &schema.Resource{
					Schema: dataSourceIBMIsNetworkLinkAttributesSchema(),
				},
			},
		},
	}
}

func dataSourceIBMIsNetworkLinksRead(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	vpcClient, err := meta.(conns.ClientSession).VpcV1API()
	if err != nil {
		tfErr := flex.DiscriminatedTerraformErrorf(err, err.Error(), "(Data) ibm_is_network_links", "read", "initialize-client")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	listNetworkLinksOptions := &vpcv1.ListNetworkLinksOptions{}
	if resourceGroup, ok := d.GetOk("resource_group"); ok {
		listNetworkLinksOptions.SetResourceGroupID(resourceGroup.(string))
	}

	var pager *vpcv1.NetworkLinksPager
	pager, err = vpcClient.NewNetworkLinksPager(listNetworkLinksOptions)
	if err != nil {
		tfErr := flex.TerraformErrorf(err, err.Error(), "(Data) ibm_is_network_links", "read")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	allItems, err := pager.GetAll()
	if err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("NetworkLinksPager.GetAll() failed %s", err), "(Data) ibm_is_network_links", "read")
		log.Printf("[DEBUG] %s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	d.SetId(dataSourceIBMIsNetworkLinksID(d))

	mapSlice := []map[string]interface{}{}
	for i := range allItems {
		modelMap, err := dataSourceIBMIsNetworkLinkToMap(&allItems[i])
		if err != nil {
			return flex.DiscriminatedTerraformErrorf(err, err.Error(), "(Data) ibm_is_network_links", "read", "network_links-to-map").GetDiag()
		}
		mapSlice = append(mapSlice, modelMap)
	}

	if err = d.Set("network_links", mapSlice); err != nil {
		return flex.DiscriminatedTerraformErrorf(err, fmt.Sprintf("Error setting network_links %s", err), "(Data) ibm_is_network_links", "read", "network_links-set").GetDiag()
	}

	return nil
}

// dataSourceIBMIsNetworkLinksID returns a reasonable ID for the list.
func dataSourceIBMIsNetworkLinksID(d *schema.ResourceData) string {
	return time.Now().UTC().String()
}
