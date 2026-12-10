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

func DataSourceIBMIsNetworkLink() *schema.Resource {
	networkLinkSchema := dataSourceIBMIsNetworkLinkAttributesSchema()
	// The data source ID is implicit; the network link ID is exposed through the "network_link" argument.
	delete(networkLinkSchema, "id")
	networkLinkSchema["network_link"] = &schema.Schema{
		Type:        schema.TypeString,
		Required:    true,
		Description: "The network link identifier.",
	}
	return &schema.Resource{
		ReadContext: dataSourceIBMIsNetworkLinkRead,
		Schema:      networkLinkSchema,
	}
}

// dataSourceIBMIsNetworkLinkDeletedSchema returns the schema for a `deleted` block.
func dataSourceIBMIsNetworkLinkDeletedSchema() *schema.Schema {
	return &schema.Schema{
		Type:        schema.TypeList,
		Computed:    true,
		Description: "If present, this property indicates the referenced resource has been deleted, and provides some supplementary information.",
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"more_info": {
					Type:        schema.TypeString,
					Computed:    true,
					Description: "A link to documentation about deleted resources.",
				},
			},
		},
	}
}

// dataSourceIBMIsNetworkLinkReferenceSchema returns the schema for a generic reference
// (crn, deleted, href, id, name, resource_type) with the extra properties merged in.
func dataSourceIBMIsNetworkLinkReferenceSchema(description string, extra map[string]*schema.Schema) *schema.Schema {
	attrs := map[string]*schema.Schema{
		"crn": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The CRN for this resource.",
		},
		"deleted": dataSourceIBMIsNetworkLinkDeletedSchema(),
		"href": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The URL for this resource.",
		},
		"id": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The unique identifier for this resource.",
		},
		"name": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The name for this resource.",
		},
		"resource_type": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The resource type.",
		},
	}
	for k, v := range extra {
		attrs[k] = v
	}
	return &schema.Schema{
		Type:        schema.TypeList,
		Computed:    true,
		Description: description,
		Elem:        &schema.Resource{Schema: attrs},
	}
}

// dataSourceIBMIsNetworkLinkAttributesSchema returns the computed attributes of a network link.
func dataSourceIBMIsNetworkLinkAttributesSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"active": {
			Type:        schema.TypeBool,
			Computed:    true,
			Description: "Indicates whether this network link is active.",
		},
		"created_at": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The date and time that the network link was created.",
		},
		"crn": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The CRN for this network link.",
		},
		"href": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The URL for this network link.",
		},
		"id": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The unique identifier for this network link.",
		},
		"lifecycle_state": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The lifecycle state of the network link.",
		},
		"name": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The name for this network link. The name is unique across all network links in the region.",
		},
		"profile": {
			Type:        schema.TypeList,
			Computed:    true,
			Description: "The profile for this network link.",
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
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
		"resource_type": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The resource type.",
		},
		"target": {
			Type:        schema.TypeList,
			Computed:    true,
			Description: "The resource provisioned in customer account which is target for network link.",
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"crn": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: "The CRN for this target resource: an IBM Validation Service resource or a Power IaaS service resource.",
					},
					"deleted": dataSourceIBMIsNetworkLinkDeletedSchema(),
					"resource_type": {
						Type:        schema.TypeString,
						Computed:    true,
						Description: "The resource type.",
					},
				},
			},
		},
		"virtual_network_interface": dataSourceIBMIsNetworkLinkReferenceSchema("The virtual network interface for this network link.", map[string]*schema.Schema{
			"primary_ip": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "The primary IP for this virtual network interface.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"address": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The IP address.",
						},
						"deleted": dataSourceIBMIsNetworkLinkDeletedSchema(),
						"href": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The URL for this reserved IP.",
						},
						"id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The unique identifier for this reserved IP.",
						},
						"name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The name for this reserved IP.",
						},
						"resource_type": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "The resource type.",
						},
					},
				},
			},
			"subnet": dataSourceIBMIsNetworkLinkReferenceSchema("The associated subnet.", nil),
		}),
	}
}

func dataSourceIBMIsNetworkLinkRead(context context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	vpcClient, err := meta.(conns.ClientSession).VpcV1API()
	if err != nil {
		tfErr := flex.DiscriminatedTerraformErrorf(err, err.Error(), "(Data) ibm_is_network_link", "read", "initialize-client")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	getNetworkLinkOptions := &vpcv1.GetNetworkLinkOptions{}
	getNetworkLinkOptions.SetID(d.Get("network_link").(string))

	networkLink, _, err := vpcClient.GetNetworkLinkWithContext(context, getNetworkLinkOptions)
	if err != nil {
		tfErr := flex.TerraformErrorf(err, fmt.Sprintf("GetNetworkLinkWithContext failed: %s", err.Error()), "(Data) ibm_is_network_link", "read")
		log.Printf("[DEBUG]\n%s", tfErr.GetDebugMessage())
		return tfErr.GetDiag()
	}

	d.SetId(*networkLink.ID)

	networkLinkMap, err := dataSourceIBMIsNetworkLinkToMap(networkLink)
	if err != nil {
		return flex.DiscriminatedTerraformErrorf(err, err.Error(), "(Data) ibm_is_network_link", "read", "network-link-to-map").GetDiag()
	}
	for key, value := range networkLinkMap {
		if key == "id" {
			continue
		}
		if err = d.Set(key, value); err != nil {
			return flex.DiscriminatedTerraformErrorf(err, fmt.Sprintf("Error setting %s: %s", key, err), "(Data) ibm_is_network_link", "read", fmt.Sprintf("set-%s", key)).GetDiag()
		}
	}

	return nil
}

func dataSourceIBMIsNetworkLinkToMap(model *vpcv1.NetworkLink) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.Active != nil {
		modelMap["active"] = *model.Active
	}
	if model.CreatedAt != nil {
		modelMap["created_at"] = flex.DateTimeToString(model.CreatedAt)
	}
	if model.CRN != nil {
		modelMap["crn"] = *model.CRN
	}
	if model.Href != nil {
		modelMap["href"] = *model.Href
	}
	if model.ID != nil {
		modelMap["id"] = *model.ID
	}
	if model.LifecycleState != nil {
		modelMap["lifecycle_state"] = *model.LifecycleState
	}
	if model.Name != nil {
		modelMap["name"] = *model.Name
	}
	if model.Profile != nil {
		profileMap := make(map[string]interface{})
		if model.Profile.Href != nil {
			profileMap["href"] = *model.Profile.Href
		}
		if model.Profile.Name != nil {
			profileMap["name"] = *model.Profile.Name
		}
		if model.Profile.ResourceType != nil {
			profileMap["resource_type"] = *model.Profile.ResourceType
		}
		modelMap["profile"] = []map[string]interface{}{profileMap}
	}
	if model.ResourceType != nil {
		modelMap["resource_type"] = *model.ResourceType
	}
	if model.Target != nil {
		targetMap, err := networkLinkTargetResourceReferenceToMap(model.Target)
		if err != nil {
			return modelMap, err
		}
		modelMap["target"] = []map[string]interface{}{targetMap}
	}
	if model.VirtualNetworkInterface != nil {
		vniMap, err := dataSourceIBMIsNetworkLinkVirtualNetworkInterfaceReferenceToMap(model.VirtualNetworkInterface)
		if err != nil {
			return modelMap, err
		}
		modelMap["virtual_network_interface"] = []map[string]interface{}{vniMap}
	}
	return modelMap, nil
}

func dataSourceIBMIsNetworkLinkDeletedToMap(model *vpcv1.Deleted) map[string]interface{} {
	modelMap := make(map[string]interface{})
	if model.MoreInfo != nil {
		modelMap["more_info"] = *model.MoreInfo
	}
	return modelMap
}

// networkLinkTargetResourceReferenceToMap converts any NetworkLinkTargetResourceReference subtype to a map.
// It is shared with the virtual network interface resource and data sources.
func networkLinkTargetResourceReferenceToMap(modelIntf vpcv1.NetworkLinkTargetResourceReferenceIntf) (map[string]interface{}, error) {
	var crn, resourceType *string
	var deleted *vpcv1.Deleted
	switch model := modelIntf.(type) {
	case *vpcv1.NetworkLinkTargetResourceReference:
		crn, resourceType, deleted = model.CRN, model.ResourceType, model.Deleted
	case *vpcv1.NetworkLinkTargetResourceReferenceIBMValidationServiceResourceReference:
		crn, resourceType, deleted = model.CRN, model.ResourceType, model.Deleted
	case *vpcv1.NetworkLinkTargetResourceReferencePowerIaasServiceReference:
		crn, resourceType, deleted = model.CRN, model.ResourceType, model.Deleted
	default:
		return nil, fmt.Errorf("Unrecognized vpcv1.NetworkLinkTargetResourceReferenceIntf subtype encountered")
	}
	modelMap := make(map[string]interface{})
	if crn != nil {
		modelMap["crn"] = *crn
	}
	if resourceType != nil {
		modelMap["resource_type"] = *resourceType
	}
	if deleted != nil {
		modelMap["deleted"] = []map[string]interface{}{dataSourceIBMIsNetworkLinkDeletedToMap(deleted)}
	}
	return modelMap, nil
}

func dataSourceIBMIsNetworkLinkVirtualNetworkInterfaceReferenceToMap(model *vpcv1.VirtualNetworkInterfaceReference) (map[string]interface{}, error) {
	modelMap := make(map[string]interface{})
	if model.CRN != nil {
		modelMap["crn"] = *model.CRN
	}
	if model.Deleted != nil {
		modelMap["deleted"] = []map[string]interface{}{dataSourceIBMIsNetworkLinkDeletedToMap(model.Deleted)}
	}
	if model.Href != nil {
		modelMap["href"] = *model.Href
	}
	if model.ID != nil {
		modelMap["id"] = *model.ID
	}
	if model.Name != nil {
		modelMap["name"] = *model.Name
	}
	if model.PrimaryIP != nil {
		primaryIPMap := make(map[string]interface{})
		if model.PrimaryIP.Address != nil {
			primaryIPMap["address"] = *model.PrimaryIP.Address
		}
		if model.PrimaryIP.Deleted != nil {
			primaryIPMap["deleted"] = []map[string]interface{}{dataSourceIBMIsNetworkLinkDeletedToMap(model.PrimaryIP.Deleted)}
		}
		if model.PrimaryIP.Href != nil {
			primaryIPMap["href"] = *model.PrimaryIP.Href
		}
		if model.PrimaryIP.ID != nil {
			primaryIPMap["id"] = *model.PrimaryIP.ID
		}
		if model.PrimaryIP.Name != nil {
			primaryIPMap["name"] = *model.PrimaryIP.Name
		}
		if model.PrimaryIP.ResourceType != nil {
			primaryIPMap["resource_type"] = *model.PrimaryIP.ResourceType
		}
		modelMap["primary_ip"] = []map[string]interface{}{primaryIPMap}
	}
	if model.ResourceType != nil {
		modelMap["resource_type"] = *model.ResourceType
	}
	if model.Subnet != nil {
		subnetMap := make(map[string]interface{})
		if model.Subnet.CRN != nil {
			subnetMap["crn"] = *model.Subnet.CRN
		}
		if model.Subnet.Deleted != nil {
			subnetMap["deleted"] = []map[string]interface{}{dataSourceIBMIsNetworkLinkDeletedToMap(model.Subnet.Deleted)}
		}
		if model.Subnet.Href != nil {
			subnetMap["href"] = *model.Subnet.Href
		}
		if model.Subnet.ID != nil {
			subnetMap["id"] = *model.Subnet.ID
		}
		if model.Subnet.Name != nil {
			subnetMap["name"] = *model.Subnet.Name
		}
		if model.Subnet.ResourceType != nil {
			subnetMap["resource_type"] = *model.Subnet.ResourceType
		}
		modelMap["subnet"] = []map[string]interface{}{subnetMap}
	}
	return modelMap, nil
}
