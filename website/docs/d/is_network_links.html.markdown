---
layout: "ibm"
page_title: "IBM : ibm_is_network_links"
description: |-
  Get information about network links
subcategory: "VPC infrastructure"
---

# ibm_is_network_links

Provides a read-only data source to retrieve the list of network links. You can then reference the fields of the data source in other resources within the same configuration by using interpolation syntax.

## Example Usage

```terraform
data "ibm_is_network_links" "example" {
}
```

## Argument Reference

You can specify the following arguments for this data source.

- `resource_group` - (Optional, String) Filters the collection to resources with a `resource_group.id` property matching the specified identifier.

## Attribute Reference

After your data source is created, you can read values from the following attributes.

- `id` - The unique identifier of the data source.
- `network_links` - (List) Collection of network links.
	Nested schema for **network_links**:
	- `active` - (Boolean) Indicates whether this network link is active.
	- `created_at` - (String) The date and time that the network link was created.
	- `crn` - (String) The CRN for this network link.
	- `href` - (String) The URL for this network link.
	- `id` - (String) The unique identifier for this network link.
	- `lifecycle_state` - (String) The lifecycle state of the network link.
	- `name` - (String) The name for this network link. The name is unique across all network links in the region.
	- `profile` - (List) The profile for this network link.
		Nested schema for **profile**:
		- `href` - (String) The URL for this network link profile.
		- `name` - (String) The globally unique name for this network link profile.
		- `resource_type` - (String) The resource type.
	- `resource_type` - (String) The resource type.
	- `target` - (List) The resource provisioned in customer account which is target for network link.
		Nested schema for **target**:
		- `crn` - (String) The CRN for this target resource: an IBM Validation Service resource or a Power IaaS service resource.
		- `deleted` - (List) If present, this property indicates the referenced resource has been deleted, and provides some supplementary information.
			Nested schema for **deleted**:
			- `more_info` - (String) A link to documentation about deleted resources.
		- `resource_type` - (String) The resource type. Possible values include `ibm_validation_service_resource` and `power_iaas_service`.
	- `virtual_network_interface` - (List) The virtual network interface for this network link.
		Nested schema for **virtual_network_interface**:
		- `crn` - (String) The CRN for this virtual network interface.
		- `deleted` - (List) If present, this property indicates the referenced resource has been deleted, and provides some supplementary information.
			Nested schema for **deleted**:
			- `more_info` - (String) A link to documentation about deleted resources.
		- `href` - (String) The URL for this virtual network interface.
		- `id` - (String) The unique identifier for this virtual network interface.
		- `name` - (String) The name for this virtual network interface.
		- `primary_ip` - (List) The primary IP for this virtual network interface.
			Nested schema for **primary_ip**:
			- `address` - (String) The IP address.
			- `deleted` - (List) If present, this property indicates the referenced resource has been deleted, and provides some supplementary information.
				Nested schema for **deleted**:
				- `more_info` - (String) A link to documentation about deleted resources.
			- `href` - (String) The URL for this reserved IP.
			- `id` - (String) The unique identifier for this reserved IP.
			- `name` - (String) The name for this reserved IP.
			- `resource_type` - (String) The resource type.
		- `resource_type` - (String) The resource type.
		- `subnet` - (List) The associated subnet.
			Nested schema for **subnet**:
			- `crn` - (String) The CRN for this subnet.
			- `deleted` - (List) If present, this property indicates the referenced resource has been deleted, and provides some supplementary information.
				Nested schema for **deleted**:
				- `more_info` - (String) A link to documentation about deleted resources.
			- `href` - (String) The URL for this subnet.
			- `id` - (String) The unique identifier for this subnet.
			- `name` - (String) The name for this subnet.
			- `resource_type` - (String) The resource type.
